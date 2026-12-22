package router

import (
	"context"
	"strings"
	"testing"
)

// A manual trigger while a task runs is refused, not silently dropped.
func TestManualTaskTriggersAnswer409WhileBusy(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")

	release, started, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		_ = e.tasks.Run(context.Background(), "Backup", func(context.Context) error {
			close(started)
			<-release
			return nil
		})
	}()
	<-started
	defer func() { close(release); <-done }()

	for _, p := range []string{"/api/runTask/Full%20Jellyfin%20Sync", "/sync/full", "/sync/libraries"} {
		w := e.req("POST", p, "", bearer(tok))
		if w.Code != 409 || !strings.Contains(w.Body.String(), `"error"`) {
			t.Errorf("POST %s while busy: %d %s", p, w.Code, w.Body)
		}
	}
	if w := e.req("POST", "/api/runTask/Full%20Jellyfin%20Sync", "", nil); w.Code != 401 {
		t.Errorf("anonymous caller must not learn the task state: %d", w.Code)
	}
}
