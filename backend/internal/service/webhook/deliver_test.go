package webhook

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"gorm.io/datatypes"
)

// A real event is sent the way the webhook is configured, like Test, and a
// failed delivery is logged.
func TestFire_UsesMethodHeadersAndPayload(t *testing.T) {
	repos := repository.New(testutil.NewDB(t))
	s := New(repos)
	type request struct{ method, auth, body string }
	got := map[string]request{}
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got[r.URL.Path] = request{r.Method, r.Header.Get("Authorization"), string(b)}
		if r.URL.Path == "/broken" {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(target.Close)
	ctx := context.Background()
	events := datatypes.JSON(`["task_complete"]`)
	custom := &models.Webhook{Name: "custom", Url: target.URL + "/custom", Method: "PUT", TriggerType: "event", Enabled: true,
		Headers: datatypes.JSON(`{"Authorization":"Bearer t"}`), Payload: datatypes.JSON(`{"msg": "done"}`), DiscordEvents: events}
	discord := &models.Webhook{Name: "discord", Url: target.URL + "/discord", TriggerType: "discord", Enabled: true, DiscordEvents: events}
	broken := &models.Webhook{Name: "broken one", Url: target.URL + "/broken", TriggerType: "discord", Enabled: true, DiscordEvents: events}
	for _, wh := range []*models.Webhook{custom, discord, broken} {
		if err := s.Create(ctx, wh); err != nil {
			t.Fatal(err)
		}
	}
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	if errs := s.Fire(ctx, "task_complete", map[string]any{"name": "Backup"}); len(errs) != 1 {
		t.Fatalf("errors = %v, want the broken target only", errs)
	}
	if r := got["/custom"]; r.method != "PUT" || r.auth != "Bearer t" || strings.ReplaceAll(r.body, " ", "") != `{"msg":"done"}` {
		t.Errorf("custom webhook got %+v", r)
	}
	if r := got["/discord"]; r.method != "POST" || !strings.Contains(r.body, `"embeds"`) {
		t.Errorf("discord webhook got %+v", r)
	}
	if out := logs.String(); !strings.Contains(out, "broken one") || !strings.Contains(out, "HTTP 500") {
		t.Errorf("failed delivery not logged: %q", out)
	}
}
