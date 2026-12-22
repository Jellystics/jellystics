package handler_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
)

func TestSetTaskSettings_RejectsAnUnusableCron(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repos := repository.New(testutil.NewDB(t))
	r := gin.New()
	r.POST("/api/setTaskSettings", handler.NewConfigApiHandler(repos, nil).SetTaskSettings)
	for _, expr := range []string{"99 99 * * *", "* * *", "TZ=UTC", "nope"} {
		w := postJSON(t, r, "/api/setTaskSettings", `{"taskname":"Full Jellyfin Sync","cronExpression":"`+expr+`"}`)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "invalid cron expression") {
			t.Errorf("%q: %d %s", expr, w.Code, w.Body)
		}
	}
	cfg, err := repos.Config.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cfg.Settings), "99 99") {
		t.Errorf("rejected expression was saved: %s", cfg.Settings)
	}
}
