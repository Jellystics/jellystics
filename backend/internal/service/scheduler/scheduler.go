package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service/task"
	"github.com/robfig/cron/v3"
)

// TaskRunner wraps the functions needed to run each task by name.
type TaskRunner interface {
	RunByName(ctx context.Context, name string) error
}

// fullSyncTask is always scheduled (no opt-in toggle).
const fullSyncTask = "Full Jellyfin Sync"

// defaultFullSyncCron is used when no cronExpression is configured for the full sync.
const defaultFullSyncCron = "0 0 * * *"

// optionalDefaultCron holds the default cron for optional tasks (used only when enabled).
var optionalDefaultCron = map[string]string{
	"Recently Added Sync":                     "0 * * * *",
	"Backup":                                  "0 3 * * *",
	"Jellyfin Playback Reporting Plugin Sync": "0 4 * * *",
}

// Scheduler reads cron expressions from app_config and schedules tasks accordingly.
type Scheduler struct {
	repos  *repository.Container
	runner TaskRunner

	mu         sync.Mutex // guards c and background (Reload runs from HTTP handlers)
	c          *cron.Cron
	background []backgroundJob
	stopped    bool
}

// panicLogger reports job panics recovered by cron.Recover.
var panicLogger = cron.PrintfLogger(log.Default())

// backgroundJob is a lightweight recurring job (e.g. the Jellystics plugin
// sync every 30 s). Unlike tasks it does not go through the task runner (no
// jf_logging entry, never blocked by a running task). It is enabled by
// default; settings Tasks[name].enabled = false disables it.
type backgroundJob struct {
	name, spec string
	fn         func(context.Context)
}

// AddBackground registers a background job, scheduled on the next Start /
// Reload. spec is a cron spec such as "@every 30s".
func (s *Scheduler) AddBackground(name, spec string, fn func(context.Context)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.background = append(s.background, backgroundJob{name: name, spec: spec, fn: fn})
}

func New(repos *repository.Container, runner TaskRunner) *Scheduler {
	return &Scheduler{repos: repos, runner: runner}
}

// Start loads task settings from the DB and launches the cron scheduler.
// Call this once at startup. Call Reload() to pick up settings changes at runtime.
func (s *Scheduler) Start(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	s.stop()
	// Recover: a panicking job must not crash the process.
	s.c = cron.New(cron.WithChain(cron.Recover(panicLogger)))
	s.scheduleBackground(ctx)

	settings, err := s.loadTaskSettings(ctx)
	if err != nil {
		log.Printf("[scheduler] failed to load task settings: %v", err)
		s.c.Start() // background jobs still run
		return
	}

	for name, expr := range settings {
		if expr == "" {
			continue
		}
		taskName := name
		cronExpr := expr
		// A stored expression that cannot be scheduled must not silently turn
		// the task off: fall back to its default.
		if err := ValidateCron(cronExpr); err != nil {
			log.Printf("[scheduler] task %q: %v, using its default", taskName, err)
			if cronExpr = optionalDefaultCron[taskName]; taskName == fullSyncTask {
				cronExpr = defaultFullSyncCron
			}
		}
		if _, err := s.c.AddFunc(cronExpr, func() {
			if err := s.runner.RunByName(context.Background(), taskName); err != nil {
				log.Printf("[scheduler] task %q failed: %v", taskName, err)
			}
		}); err != nil {
			log.Printf("[scheduler] invalid cron expression %q for task %q: %v", cronExpr, taskName, err)
			continue
		}
		log.Printf("[scheduler] scheduled %q with expression %q", taskName, cronExpr)
	}

	s.c.Start()
	log.Printf("[scheduler] started with %d task(s)", len(s.c.Entries()))
}

// ValidateCron reports whether expr can be scheduled (5 fields or @every etc.).
func ValidateCron(expr string) (err error) {
	// robfig/cron panics on a "TZ=..." prefix without a space.
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("invalid cron expression %q", expr)
		}
	}()
	if _, err := cron.ParseStandard(expr); err != nil {
		return fmt.Errorf("invalid cron expression %q: %w", expr, err)
	}
	return nil
}

// Stop ends scheduling for good (a later Reload does nothing). The returned
// context is done once the running jobs have returned.
func (s *Scheduler) Stop() context.Context {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	if s.c == nil {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		return ctx
	}
	return s.c.Stop()
}

// Reload stops the existing scheduler and restarts it with fresh settings from the DB.
func (s *Scheduler) Reload(ctx context.Context) {
	s.Start(ctx)
}

// stop must be called with s.mu held.
func (s *Scheduler) stop() {
	if s.c != nil {
		s.c.Stop()
	}
}

func (s *Scheduler) scheduleBackground(ctx context.Context) {
	for _, j := range s.background {
		if s.backgroundDisabled(ctx, j.name) {
			log.Printf("[scheduler] background job %q disabled in settings", j.name)
			continue
		}
		fn := j.fn
		// SkipIfStillRunning: a slow run (initial catch-up) never piles up.
		// Recover inside it, or a panic would never release its run slot.
		job := cron.NewChain(cron.SkipIfStillRunning(cron.DiscardLogger), cron.Recover(panicLogger)).Then(cron.FuncJob(func() {
			fn(context.Background())
		}))
		if _, err := s.c.AddJob(j.spec, job); err != nil {
			log.Printf("[scheduler] invalid spec %q for background job %q: %v", j.spec, j.name, err)
		}
	}
}

// backgroundDisabled reports whether settings.Tasks[name].enabled is
// explicitly false.
func (s *Scheduler) backgroundDisabled(ctx context.Context, name string) bool {
	cfg, err := s.repos.Config.Get(ctx)
	if err != nil || len(cfg.Settings) == 0 {
		return false
	}
	var settings struct {
		Tasks map[string]struct {
			Enabled *bool `json:"enabled"`
		} `json:"Tasks"`
	}
	if json.Unmarshal(cfg.Settings, &settings) != nil {
		return false
	}
	e, ok := settings.Tasks[name]
	return ok && e.Enabled != nil && !*e.Enabled
}

func (s *Scheduler) loadTaskSettings(ctx context.Context) (map[string]string, error) {
	cfg, err := s.repos.Config.Get(ctx)
	if err != nil {
		return nil, err
	}

	var settings map[string]interface{}
	if len(cfg.Settings) > 0 {
		_ = json.Unmarshal(cfg.Settings, &settings)
	}
	// Absent on a fresh install: reading the nil maps gives the defaults.
	tasks, _ := settings["Tasks"].(map[string]interface{})

	result := make(map[string]string)

	// Full Jellyfin Sync: always scheduled, default 0 0 * * *.
	fullSyncExpr := defaultFullSyncCron
	if entry, ok := tasks[fullSyncTask].(map[string]interface{}); ok {
		if expr, ok := entry["cronExpression"].(string); ok && expr != "" {
			fullSyncExpr = expr
		}
	}
	result[fullSyncTask] = fullSyncExpr

	// Optional tasks: only schedule when enabled: true.
	for name := range optionalDefaultCron {
		entry, _ := tasks[name].(map[string]interface{})
		if entry == nil {
			continue
		}
		enabled, _ := entry["enabled"].(bool)
		if !enabled {
			continue
		}
		expr, _ := entry["cronExpression"].(string)
		if expr == "" {
			expr = optionalDefaultCron[name]
		}
		result[name] = expr
	}
	return result, nil
}

// Runner is a concrete TaskRunner backed by task.Service and a dispatch function.
type Runner struct {
	taskSvc  *task.Service
	dispatch func(ctx context.Context, name string) error
}

func NewRunner(taskSvc *task.Service, dispatch func(ctx context.Context, name string) error) *Runner {
	return &Runner{taskSvc: taskSvc, dispatch: dispatch}
}

func (r *Runner) RunByName(ctx context.Context, name string) error {
	return r.dispatch(ctx, name)
}
