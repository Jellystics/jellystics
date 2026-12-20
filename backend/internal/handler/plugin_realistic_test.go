package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service/pluginsync"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
)

// pluginEnv wires the plugin handlers on a database whose Jellyfin host is
// the given fake server.
func pluginEnv(t *testing.T, srv *httptest.Server) (*pluginsync.Service, *gin.Engine) {
	t.Helper()
	db := testutil.NewDB(t)
	if srv != nil {
		if err := db.Exec(`UPDATE app_config SET "JF_HOST" = ? WHERE "ID" = 1`, srv.URL).Error; err != nil {
			t.Fatal(err)
		}
	}
	svc := pluginsync.New(repository.New(db))
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/api/plugin/status", handler.PluginStatus(svc))
	r.POST("/api/plugin/push-history", handler.PluginPushHistory(svc))
	r.GET("/api/plugin/push-history/status", handler.PluginPushStatus(svc))
	r.POST("/api/plugin/resync", handler.PluginResync(svc))
	return svc, r
}

func call(r *gin.Engine, method, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(method, target, nil))
	return w
}

// jfServer is a Jellyfin answering the plugin routes with the given handlers.
func jfServer(t *testing.T, info func(w http.ResponseWriter)) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/Jellystics/Info", func(w http.ResponseWriter, r *http.Request) { info(w) })
	mux.HandleFunc("/Jellystics/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"items":[],"next":0,"hasMore":false}`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// No plugin installed: the status says so, nothing claims to be healthy, and
// the history push is refused with a clear conflict instead of an error.
func TestRealistic_Sync_HandlersWithoutPlugin(t *testing.T) {
	srv := jfServer(t, func(w http.ResponseWriter) { http.Error(w, "not found", http.StatusNotFound) })
	svc, r := pluginEnv(t, srv)
	if _, err := svc.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	w := call(r, http.MethodGet, "/api/plugin/status")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d %s", w.Code, w.Body.String())
	}
	var st map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st["detected"] != false || st["healthy"] != false || st["playsSynced"] != 0.0 {
		t.Fatalf("status = %v", st)
	}
	if w := call(r, http.MethodPost, "/api/plugin/push-history"); w.Code != http.StatusConflict {
		t.Fatalf("push without plugin: %d %s", w.Code, w.Body.String())
	}
	if w := call(r, http.MethodGet, "/api/plugin/push-history/status"); w.Code != http.StatusOK {
		t.Fatalf("push status: %d", w.Code)
	}
}

// A plugin speaking a newer schema is ignored (never half-read) and flagged.
func TestRealistic_Sync_HandlersIncompatiblePlugin(t *testing.T) {
	srv := jfServer(t, func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"pluginVersion":"9.0.0.0","schemaVersion":99,"cursor":5}`)
	})
	svc, r := pluginEnv(t, srv)
	if _, err := svc.Run(t.Context()); err == nil {
		t.Fatal("an incompatible plugin must be reported")
	}
	var st map[string]any
	_ = json.Unmarshal(call(r, http.MethodGet, "/api/plugin/status").Body.Bytes(), &st)
	if st["healthy"] != false || st["detected"] != true || st["lastError"] == nil || !strings.Contains(fmt.Sprint(st["lastError"]), "incompatible") {
		t.Fatalf("status = %v", st)
	}
	if w := call(r, http.MethodPost, "/api/plugin/push-history"); w.Code != http.StatusConflict {
		t.Fatalf("push to incompatible plugin: %d %s", w.Code, w.Body.String())
	}
}

// Jellyfin down: status endpoint still answers, push is a 502 not a hang.
func TestRealistic_Sync_HandlersUnreachableJellyfin(t *testing.T) {
	srv := jfServer(t, func(w http.ResponseWriter) {})
	srv.Close()
	svc, r := pluginEnv(t, srv)
	start := time.Now()
	if _, err := svc.Run(t.Context()); err == nil {
		t.Fatal("unreachable plugin must be an error")
	}
	if time.Since(start) > 10*time.Second {
		t.Fatalf("took %v", time.Since(start))
	}
	if w := call(r, http.MethodGet, "/api/plugin/status"); w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if w := call(r, http.MethodPost, "/api/plugin/push-history"); w.Code != http.StatusBadGateway && w.Code != http.StatusConflict {
		t.Fatalf("push with Jellyfin down: %d %s", w.Code, w.Body.String())
	}
}

// Jellyfin not configured at all (fresh install): everything answers cleanly.
func TestRealistic_Sync_HandlersJellyfinNotConfigured(t *testing.T) {
	svc, r := pluginEnv(t, nil)
	if _, err := svc.Run(t.Context()); err != nil {
		t.Fatalf("run without Jellyfin must be a no-op: %v", err)
	}
	if w := call(r, http.MethodGet, "/api/plugin/status"); w.Code != http.StatusOK {
		t.Fatalf("status %d %s", w.Code, w.Body.String())
	}
	if w := call(r, http.MethodPost, "/api/plugin/push-history"); w.Code != http.StatusConflict {
		t.Fatalf("push: %d %s", w.Code, w.Body.String())
	}
	if w := call(r, http.MethodPost, "/api/plugin/resync"); w.Code != http.StatusAccepted {
		t.Fatalf("resync: %d", w.Code)
	}
	svc.WaitResync()
}
