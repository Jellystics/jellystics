package handler_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Jellystics/Jellystics/internal/config"
	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
)

// A client that half-closes its connection cancels the request context, so the
// config cannot be read. That must not fall back to the caller's URL.
func TestCheckServer_UnreadableConfigNeverFetchesTheCallerURL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := testutil.NewDB(t)
	repos := repository.New(db)
	cfg, err := repos.Config.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	host := "http://jellyfin.invalid"
	cfg.JFHost = &host
	if err := repos.Config.Save(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	internal := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	t.Cleanup(internal.Close)

	r := gin.New()
	r.POST("/auth/check-server", handler.NewFrontendAuthHandler(repos, &config.Config{}, nil).CheckServer)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	req := httptest.NewRequest(http.MethodPost, "/auth/check-server",
		strings.NewReader(fmt.Sprintf(`{"url":"%s/admin?x="}`, internal.URL))).WithContext(ctx)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d %s, want 503", w.Code, w.Body)
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("caller URL fetched %d time(s)", n)
	}
}
