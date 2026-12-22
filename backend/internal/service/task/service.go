package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/ws"
	"github.com/google/uuid"
)

type Status string

const (
	StatusIdle    Status = "idle"
	StatusRunning Status = "running"
)

// ErrShuttingDown is returned by Run once Shutdown has been called.
var ErrShuttingDown = errors.New("task service is shutting down")

// FireFunc is a callback that fires a webhook event. Set via SetFireFunc to
// avoid circular service dependencies.
type FireFunc func(ctx context.Context, eventType string, data map[string]any)

// Service manages background tasks (full sync, session watchdog, etc.)
type Service struct {
	repos  *repository.Container
	hub    *ws.Hub
	fireFn FireFunc

	mu     sync.Mutex
	status Status
	// pending holds the names of the tasks running or waiting for their turn.
	pending map[string]bool
	// cancel stops the running task, nil when idle.
	cancel context.CancelFunc
	closed bool

	// turn is held by the running task; waiters are served in arrival order.
	turn     chan struct{}
	stopping chan struct{} // closed by Shutdown
	active   sync.WaitGroup
}

func New(repos *repository.Container, hub *ws.Hub) *Service {
	return &Service{
		repos:    repos,
		hub:      hub,
		status:   StatusIdle,
		pending:  map[string]bool{},
		turn:     make(chan struct{}, 1),
		stopping: make(chan struct{}),
	}
}

// SetFireFunc wires the webhook fire callback after all services are initialised.
func (s *Service) SetFireFunc(fn FireFunc) {
	s.fireFn = fn
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// Busy reports whether a task is running or waiting to run.
func (s *Service) Busy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.pending) > 0
}

// Cancel asks the running task to stop by cancelling its context. It reports
// false when no task is running.
func (s *Service) Cancel() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel == nil {
		return false
	}
	s.cancel()
	return true
}

// Shutdown refuses new tasks, drops the waiting ones and waits for the running
// one. When ctx ends first, the running task is cancelled.
func (s *Service) Shutdown(ctx context.Context) {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		close(s.stopping)
	}
	s.mu.Unlock()
	done := make(chan struct{})
	go func() {
		s.active.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		s.Cancel()
		select { // let it record its failure
		case <-done:
		case <-time.After(time.Second):
		}
	}
}

func (s *Service) log(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("[task] %s", msg)
	s.hub.Emit("TaskLog", msg)
}

func (s *Service) fireEvent(ctx context.Context, eventType string, data map[string]any) {
	if s.fireFn != nil {
		go s.fireFn(ctx, eventType, data)
	}
}

// acquire registers name and waits until no other task runs. It reports false
// when the same task is already running or waiting, which makes a second run
// pointless.
func (s *Service) acquire(ctx context.Context, name string) (bool, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return false, ErrShuttingDown
	}
	if s.pending[name] {
		s.mu.Unlock()
		log.Printf("[task] [%s] already running or waiting, not queued twice", name)
		return false, nil
	}
	s.pending[name] = true
	s.active.Add(1)
	s.mu.Unlock()

	var err error
	select {
	case s.turn <- struct{}{}:
	default:
		s.log("[%s] Waiting for the running task to finish", name)
		select {
		case s.turn <- struct{}{}:
		case <-ctx.Done():
			err = ctx.Err()
		case <-s.stopping:
			err = ErrShuttingDown
		}
	}
	// The turn may have come free at the moment Shutdown was called.
	if err == nil && s.isClosed() {
		<-s.turn
		err = ErrShuttingDown
	}
	if err != nil {
		s.forget(name)
		return false, err
	}
	return true, nil
}

func (s *Service) isClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

func (s *Service) forget(name string) {
	s.mu.Lock()
	delete(s.pending, name)
	s.mu.Unlock()
	s.active.Done()
}

// call runs fn, turning a panic into an error so that the task is recorded as
// failed and the next ones still run.
func call(ctx context.Context, fn func(context.Context) error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[task] panic: %v\n%s", r, debug.Stack())
			err = fmt.Errorf("task panicked: %v", r)
		}
	}()
	return fn(ctx)
}

// logLine is the JSON stored in jf_logging."Log".
func logLine(color, message string) string {
	b, _ := json.Marshal([]struct {
		Color   string `json:"color"`
		Message string
	}{{color, message}})
	return string(b)
}

// Run executes fn, one task at a time: while another task runs, this one waits
// for its turn. A task already running or waiting under the same name is not
// queued again (Run returns nil). fn receives a context that Cancel cancels.
// It inserts a jf_logging entry on start and updates it on completion (matching old Node.js behaviour).
func (s *Service) Run(ctx context.Context, name string, fn func(context.Context) error) error {
	ok, err := s.acquire(ctx, name)
	if !ok {
		return err
	}
	runCtx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.status, s.cancel = StatusRunning, cancel
	s.mu.Unlock()
	defer func() {
		cancel()
		<-s.turn
		s.forget(name)
	}()
	// The log entry and the webhooks must survive a cancelled task.
	ctx = context.WithoutCancel(ctx)

	s.log("[%s] Task started", name)
	s.fireEvent(ctx, "task_start", map[string]any{"name": name})

	// Insert start log entry into jf_logging.
	logID := uuid.New().String()
	startTime := time.Now().UTC().Format(time.RFC3339)
	taskType := ptr("Task")
	execType := ptr("Manual")
	resultRunning := ptr("running")
	dur := int64(0)
	initLog := ptr(`[{}]`)

	startEntry := &models.JFLogging{
		Id:            logID,
		Name:          ptr(name),
		Type:          taskType,
		ExecutionType: execType,
		Duration:      &dur,
		TimeRun:       &startTime,
		Log:           initLog,
		Result:        resultRunning,
	}
	_ = s.repos.Log.Insert(ctx, startEntry)

	start := time.Now()
	err = call(runCtx, fn)
	elapsed := time.Since(start)
	s.mu.Lock()
	s.status, s.cancel = StatusIdle, nil
	s.mu.Unlock()

	// Update the log entry with final result.
	result := "success"
	logMessage := logLine("lawngreen", fmt.Sprintf("Task completed in %dms", elapsed.Milliseconds()))
	if err != nil {
		result = "failed"
		logMessage = logLine("red", fmt.Sprintf("Task failed after %dms: %s", elapsed.Milliseconds(), err.Error()))
		s.log("[%s] Task failed after %dms: %s", name, elapsed.Milliseconds(), err.Error())
	} else {
		s.log("[%s] Task completed in %dms", name, elapsed.Milliseconds())
	}

	finalDur := int64(elapsed.Seconds())
	finalEntry := &models.JFLogging{
		Id:            logID,
		Name:          ptr(name),
		Type:          taskType,
		ExecutionType: execType,
		Duration:      &finalDur,
		TimeRun:       &startTime,
		Log:           ptr(logMessage),
		Result:        ptr(result),
	}
	_ = s.repos.Log.Upsert(ctx, finalEntry)

	// Fire webhook events.
	eventData := map[string]any{
		"name":     name,
		"duration": fmt.Sprintf("%dms", elapsed.Milliseconds()),
	}
	if err != nil {
		s.fireEvent(ctx, "task_failed", eventData)
	} else {
		s.fireEvent(ctx, "task_complete", eventData)
		if name == "Backup" {
			s.fireEvent(ctx, "backup_complete", map[string]any{"task": name})
		}
	}

	// Emit task-specific event so the frontend SocketNotifier can show toast notifications.
	taskEventNames := map[string]string{
		"Full Jellyfin Sync":                      "FullSyncTask",
		"Recently Added Sync":                     "PartialSyncTask",
		"Backup":                                  "BackupTask",
		"Jellyfin Playback Reporting Plugin Sync": "PlaybackSyncTask",
	}
	if eventName, ok := taskEventNames[name]; ok {
		if err != nil {
			s.hub.Emit(eventName, map[string]string{"type": "Error", "message": "Task failed: " + err.Error()})
		} else {
			s.hub.Emit(eventName, map[string]string{"type": "Success", "message": fmt.Sprintf("Task completed in %dms", elapsed.Milliseconds())})
		}
	}

	return err
}

func ptr(s string) *string { return &s }
