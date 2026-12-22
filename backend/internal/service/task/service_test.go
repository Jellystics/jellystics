package task

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/Jellystics/Jellystics/internal/ws"
)

// newSvc builds a task.Service backed by a fresh test DB. The hub has no
// connected clients so Emit is a safe no-op.
func newSvc(t *testing.T) (*Service, *repository.Container) {
	t.Helper()
	db := testutil.NewDB(t)
	repos := repository.New(db)
	return New(repos, ws.NewHub()), repos
}

// findLog returns the jf_logging row with the given name (most recent first).
func findLog(t *testing.T, repos *repository.Container, name string) (result string, ok bool) {
	t.Helper()
	logs, err := repos.Log.List(context.Background(), 50)
	if err != nil {
		t.Fatalf("Log.List: %v", err)
	}
	for _, l := range logs {
		if l.Name != nil && *l.Name == name {
			if l.Result != nil {
				return *l.Result, true
			}
			return "", true
		}
	}
	return "", false
}

func TestRun_StatusTransitions(t *testing.T) {
	svc, _ := newSvc(t)

	if got := svc.Status(); got != StatusIdle {
		t.Fatalf("initial status = %q, want %q", got, StatusIdle)
	}

	var duringStatus Status
	err := svc.Run(context.Background(), "Full Jellyfin Sync", func(ctx context.Context) error {
		duringStatus = svc.Status()
		return nil
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if duringStatus != StatusRunning {
		t.Errorf("status during fn = %q, want %q", duringStatus, StatusRunning)
	}
	if got := svc.Status(); got != StatusIdle {
		t.Errorf("status after Run = %q, want %q", got, StatusIdle)
	}
}

func TestRun_SuccessWritesLog(t *testing.T) {
	svc, repos := newSvc(t)

	ran := false
	err := svc.Run(context.Background(), "Backup", func(ctx context.Context) error {
		ran = true
		return nil
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !ran {
		t.Fatal("fn was not executed")
	}
	result, ok := findLog(t, repos, "Backup")
	if !ok {
		t.Fatal("no jf_logging row written for Backup")
	}
	if result != "success" {
		t.Errorf("Result = %q, want success", result)
	}
}

func TestRun_ErrorWritesFailedLogAndReturnsError(t *testing.T) {
	svc, repos := newSvc(t)

	wantErr := errors.New("boom")
	err := svc.Run(context.Background(), "Recently Added Sync", func(ctx context.Context) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Run error = %v, want %v", err, wantErr)
	}
	result, ok := findLog(t, repos, "Recently Added Sync")
	if !ok {
		t.Fatal("no jf_logging row written for failed task")
	}
	if result != "failed" {
		t.Errorf("Result = %q, want failed", result)
	}
	// Status must return to idle even after an error.
	if got := svc.Status(); got != StatusIdle {
		t.Errorf("status after failed Run = %q, want %q", got, StatusIdle)
	}
}

// startBlocked runs a task that holds its turn until release is closed.
func startBlocked(t *testing.T, svc *Service, name string) (release chan struct{}, done chan error) {
	t.Helper()
	release, done = make(chan struct{}), make(chan error, 1)
	started := make(chan struct{})
	go func() {
		done <- svc.Run(context.Background(), name, func(ctx context.Context) error {
			close(started)
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("first task did not start in time")
	}
	return release, done
}

func wait(t *testing.T, done chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("task did not finish in time")
		return nil
	}
}

// A task that collides with another one waits for its turn instead of being
// dropped, and the same task is never queued twice.
func TestRun_CollidingTaskWaitsAndRuns(t *testing.T) {
	svc, repos := newSvc(t)
	release, firstDone := startBlocked(t, svc, "Full Jellyfin Sync")

	var runs atomic.Int32
	secondDone := make(chan error, 1)
	go func() {
		secondDone <- svc.Run(context.Background(), "Backup", func(context.Context) error {
			runs.Add(1)
			return nil
		})
	}()
	deadline := time.Now().Add(2 * time.Second)
	for !queued(svc, "Backup") {
		if time.Now().After(deadline) {
			t.Fatal("colliding task was not queued")
		}
		time.Sleep(5 * time.Millisecond)
	}
	// Same task again, while waiting and while running: not queued.
	for _, name := range []string{"Backup", "Full Jellyfin Sync"} {
		if err := svc.Run(context.Background(), name, func(context.Context) error {
			t.Errorf("duplicate %q ran", name)
			return nil
		}); err != nil {
			t.Errorf("duplicate %q: %v", name, err)
		}
	}
	if runs.Load() != 0 || !svc.Busy() {
		t.Fatalf("waiting task: runs = %d, busy = %v", runs.Load(), svc.Busy())
	}

	close(release)
	if err := wait(t, firstDone); err != nil {
		t.Fatal(err)
	}
	if err := wait(t, secondDone); err != nil {
		t.Fatal(err)
	}
	if runs.Load() != 1 {
		t.Errorf("waiting task ran %d times, want 1", runs.Load())
	}
	if result, ok := findLog(t, repos, "Backup"); !ok || result != "success" {
		t.Errorf("Backup log = %q (%v)", result, ok)
	}
	if svc.Status() != StatusIdle || svc.Busy() {
		t.Errorf("after both: status = %q busy = %v", svc.Status(), svc.Busy())
	}
}

func queued(s *Service, name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pending[name]
}

func TestRun_PanicIsRecordedAndTheNextTaskRuns(t *testing.T) {
	svc, repos := newSvc(t)
	err := svc.Run(context.Background(), "Backup", func(context.Context) error { panic("boom") })
	if err == nil {
		t.Fatal("a panic must be reported as an error")
	}
	if result, _ := findLog(t, repos, "Backup"); result != "failed" {
		t.Errorf("log result = %q, want failed", result)
	}
	ran := false
	_ = svc.Run(context.Background(), "Backup", func(context.Context) error { ran = true; return nil })
	if !ran || svc.Status() != StatusIdle {
		t.Errorf("after a panic: ran = %v, status = %q", ran, svc.Status())
	}
}

func TestRun_LogStaysValidJSONWithQuotedErrors(t *testing.T) {
	svc, repos := newSvc(t)
	_ = svc.Run(context.Background(), "Backup", func(context.Context) error {
		return errors.New(`Get "http://jf/Users": refused`)
	})
	logs, err := repos.Log.List(context.Background(), 1)
	if err != nil || len(logs) != 1 || logs[0].Log == nil {
		t.Fatalf("logs = %v, %v", logs, err)
	}
	var lines []struct{ Message string }
	if err := json.Unmarshal([]byte(*logs[0].Log), &lines); err != nil || !strings.Contains(lines[0].Message, `"http://jf/Users"`) {
		t.Errorf("log is not the expected JSON (%v): %s", err, *logs[0].Log)
	}
}

func TestCancel_StopsTheRunningTask(t *testing.T) {
	svc, repos := newSvc(t)
	if svc.Cancel() {
		t.Error("Cancel on an idle service must report false")
	}
	_, done := startBlocked(t, svc, "Backup")
	if !svc.Cancel() {
		t.Fatal("Cancel reported nothing running")
	}
	if err := wait(t, done); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if result, _ := findLog(t, repos, "Backup"); result != "failed" {
		t.Errorf("log result = %q, want failed", result)
	}
}

func TestShutdown_DropsWaitingAndCancelsTheRunningTask(t *testing.T) {
	svc, _ := newSvc(t)
	_, running := startBlocked(t, svc, "Full Jellyfin Sync")
	waiting := make(chan error, 1)
	go func() {
		waiting <- svc.Run(context.Background(), "Backup", func(context.Context) error {
			t.Error("waiting task ran during shutdown")
			return nil
		})
	}()
	for !queued(svc, "Backup") {
		time.Sleep(5 * time.Millisecond)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	svc.Shutdown(ctx)
	if err := wait(t, waiting); !errors.Is(err, ErrShuttingDown) {
		t.Errorf("waiting task: %v", err)
	}
	if err := wait(t, running); !errors.Is(err, context.Canceled) {
		t.Errorf("running task: %v", err)
	}
	if err := svc.Run(context.Background(), "Backup", func(context.Context) error { return nil }); !errors.Is(err, ErrShuttingDown) {
		t.Errorf("Run after Shutdown: %v", err)
	}
}

// TestSetFireFunc_SuccessEvents asserts task_start and task_complete fire on a
// successful run. fireEvent runs the callback in a goroutine, so events are
// collected over a buffered channel and drained with a timeout.
func TestSetFireFunc_SuccessEvents(t *testing.T) {
	svc, _ := newSvc(t)

	events := make(chan string, 8)
	svc.SetFireFunc(func(ctx context.Context, eventType string, data map[string]any) {
		events <- eventType
	})

	if err := svc.Run(context.Background(), "Backup", func(ctx context.Context) error {
		return nil
	}); err != nil {
		t.Fatalf("Run error: %v", err)
	}

	got := collectEvents(t, events, 2)
	if !got["task_start"] {
		t.Error("task_start event did not fire")
	}
	if !got["task_complete"] {
		t.Error("task_complete event did not fire")
	}
	if got["task_failed"] {
		t.Error("task_failed fired on a successful run")
	}
}

// TestSetFireFunc_FailureEvents asserts task_start and task_failed fire (and
// task_complete does not) when the task fn returns an error.
func TestSetFireFunc_FailureEvents(t *testing.T) {
	svc, _ := newSvc(t)

	events := make(chan string, 8)
	svc.SetFireFunc(func(ctx context.Context, eventType string, data map[string]any) {
		events <- eventType
	})

	_ = svc.Run(context.Background(), "Recently Added Sync", func(ctx context.Context) error {
		return errors.New("kaboom")
	})

	got := collectEvents(t, events, 2)
	if !got["task_start"] {
		t.Error("task_start event did not fire")
	}
	if !got["task_failed"] {
		t.Error("task_failed event did not fire")
	}
	if got["task_complete"] {
		t.Error("task_complete fired on a failed run")
	}
}

// collectEvents drains at least want events (or times out) and returns the set
// of event types seen. It waits a short extra window to catch any stragglers so
// we can assert on events that must NOT appear.
func collectEvents(t *testing.T, ch <-chan string, want int) map[string]bool {
	t.Helper()
	seen := map[string]bool{}
	deadline := time.After(3 * time.Second)
	for len(seen) < want {
		select {
		case ev := <-ch:
			seen[ev] = true
		case <-deadline:
			t.Fatalf("timed out waiting for events; got %v, want at least %d", seen, want)
		}
	}
	// Drain a brief tail to catch any unexpected extra events.
	settle := time.After(150 * time.Millisecond)
	for {
		select {
		case ev := <-ch:
			seen[ev] = true
		case <-settle:
			return seen
		}
	}
}

// The running task ending at the very moment of the shutdown must not let a
// waiting one start.
func TestShutdown_NeverStartsAWaitingTask(t *testing.T) {
	for range 5 {
		svc, _ := newSvc(t)
		release, running := startBlocked(t, svc, "Full Jellyfin Sync")
		waiting := make(chan error, 1)
		go func() {
			waiting <- svc.Run(context.Background(), "Backup", func(context.Context) error {
				t.Error("waiting task ran during shutdown")
				return nil
			})
		}()
		for !queued(svc, "Backup") {
			time.Sleep(time.Millisecond)
		}
		svc.mu.Lock()
		svc.closed = true
		svc.mu.Unlock()
		close(release)
		if err := wait(t, running); err != nil {
			t.Fatal(err)
		}
		if err := wait(t, waiting); !errors.Is(err, ErrShuttingDown) {
			t.Errorf("waiting task: %v", err)
		}
	}
}
