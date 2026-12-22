package router

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Only the two upload routes may receive more than maxBodyBytes.
func TestBodyLimitExemptsOnlyUploads(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	big := `{"username":"` + strings.Repeat("a", maxBodyBytes) + `"}`
	if w := e.req("POST", "/auth/jellyfin-login", big, nil); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("anonymous oversized login: %d", w.Code)
	}
	for _, p := range uploadRoutes {
		if !slices.ContainsFunc(e.r.Routes(), func(r gin.RouteInfo) bool { return r.Method == "POST" && r.Path == p }) {
			t.Errorf("upload route %s does not exist", p)
		}
		if w := e.req("POST", p, big, bearer(tok)); w.Code == http.StatusRequestEntityTooLarge {
			t.Errorf("%s: upload refused by the body limit", p)
		}
	}
}
