package webhook_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	webhooksvc "github.com/Jellystics/Jellystics/internal/service/webhook"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"gorm.io/datatypes"
)

// newHook creates an enabled webhook subscribed to task_complete whose URL
// runs onHit while the request is in flight.
func newHook(t *testing.T, repos *repository.Container, onHit func(id int)) *models.Webhook {
	t.Helper()
	wh := &models.Webhook{
		Name: "H", TriggerType: "event", Enabled: true,
		DiscordEvents: datatypes.JSON(`["task_complete"]`),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		onHit(wh.Id)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	wh.Url = srv.URL
	if err := repos.Webhook.Create(t.Context(), wh); err != nil {
		t.Fatalf("create: %v", err)
	}
	return wh
}

// TestFire_KeepsConcurrentDisable verifies Fire only stamps last_triggered and
// does not write back the stale row it read before the HTTP call.
func TestFire_KeepsConcurrentDisable(t *testing.T) {
	repos := repository.New(testutil.NewDB(t))
	svc := webhooksvc.New(repos)
	newHook(t, repos, func(id int) {
		cur, err := repos.Webhook.GetByID(t.Context(), id)
		if err != nil {
			t.Errorf("get: %v", err)
			return
		}
		cur.Enabled = false
		cur.Name = "renamed"
		if err := repos.Webhook.Update(t.Context(), cur); err != nil {
			t.Errorf("update: %v", err)
		}
	})

	if errs := svc.Fire(t.Context(), "task_complete", nil); len(errs) != 0 {
		t.Fatalf("fire errors: %v", errs)
	}
	hooks, _ := repos.Webhook.List(t.Context())
	if len(hooks) != 1 {
		t.Fatalf("hooks = %d, want 1", len(hooks))
	}
	if hooks[0].Enabled || hooks[0].Name != "renamed" {
		t.Errorf("concurrent edit reverted: enabled=%v name=%q", hooks[0].Enabled, hooks[0].Name)
	}
	if hooks[0].LastTriggered == nil {
		t.Error("last_triggered not set")
	}
}

// TestFire_DoesNotRecreateDeleted verifies a webhook deleted while its request
// is in flight stays deleted.
func TestFire_DoesNotRecreateDeleted(t *testing.T) {
	repos := repository.New(testutil.NewDB(t))
	svc := webhooksvc.New(repos)
	newHook(t, repos, func(id int) {
		if err := repos.Webhook.Delete(t.Context(), id); err != nil {
			t.Errorf("delete: %v", err)
		}
	})

	if errs := svc.Fire(t.Context(), "task_complete", nil); len(errs) != 0 {
		t.Fatalf("fire errors: %v", errs)
	}
	if hooks, _ := repos.Webhook.List(t.Context()); len(hooks) != 0 {
		t.Errorf("deleted webhook re-created: %+v", hooks)
	}
}
