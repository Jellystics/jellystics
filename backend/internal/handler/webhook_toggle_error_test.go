package handler_test

import (
	"net/http"
	"testing"

	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service"
	webhooksvc "github.com/Jellystics/Jellystics/internal/service/webhook"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
)

func TestWebhookToggleEvent_ReportsSaveFailures(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := testutil.NewDB(t)
	repos := repository.New(db)
	r := gin.New()
	r.POST("/toggle/:eventType", handler.NewWebhookHandler(&service.Container{Webhook: webhooksvc.New(repos)}).ToggleEvent)
	for _, q := range []string{
		`INSERT INTO webhooks (name, url, trigger_type, event_type) VALUES ('w', 'http://x', 'event', 'task_start')`,
		`CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'no'; END $$`,
		`CREATE TRIGGER refuse BEFORE INSERT OR UPDATE ON webhooks FOR EACH ROW EXECUTE FUNCTION refuse()`,
	} {
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	for path, body := range map[string]string{
		"/toggle/task_start":  `{"enabled":false}`,                           // update
		"/toggle/task_failed": `{"enabled":true,"url":"http://new.example"}`, // create
	} {
		if w := postJSON(t, r, path, body); w.Code != http.StatusInternalServerError {
			t.Errorf("%s: %d %s, want 500", path, w.Code, w.Body)
		}
	}
}
