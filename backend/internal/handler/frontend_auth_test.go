package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Jellystics/Jellystics/internal/config"
	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/middleware"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service/auth"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
)

// fakeJellyfinLogin accepts alice/good and keeps its token valid.
func fakeJellyfinLogin() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Users/AuthenticateByName":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"AccessToken": "tok",
				"User":        map[string]any{"Id": "u1", "Name": "alice", "Policy": map[string]any{"IsAdministrator": true}},
			})
		case "/Users/Me":
			_ = json.NewEncoder(w).Encode(map[string]any{"Id": "u1", "Name": "alice", "Policy": map[string]any{"IsAdministrator": true}})
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
}

func sessionCookieOf(w *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == "jellystics_session" {
			return c
		}
	}
	return nil
}

// Safari wipes localStorage after 7 days without a visit: the HttpOnly
// session cookie set at login brings the token back.
func TestSession_RestoresTokenFromCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := testutil.NewDB(t)
	repos := repository.New(db)
	jf := fakeJellyfinLogin()
	t.Cleanup(jf.Close)
	cfg, err := repos.Config.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	cfg.JFHost = &jf.URL
	if err := repos.Config.Save(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	appCfg := &config.Config{JWTSecret: "s"}
	h := handler.NewFrontendAuthHandler(repos, appCfg, auth.New(repos, nil, appCfg))
	r := gin.New()
	r.POST("/auth/jellyfin-login", h.JellyfinLogin)
	r.GET("/auth/session", h.Session)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/auth/jellyfin-login", strings.NewReader(`{"username":"alice","password":"good"}`)))
	if w.Code != http.StatusOK {
		t.Fatalf("login: %d %s", w.Code, w.Body)
	}
	var login struct{ Token string }
	_ = json.Unmarshal(w.Body.Bytes(), &login)
	ck := sessionCookieOf(w)
	if ck == nil || !ck.HttpOnly || ck.Path != "/auth" || ck.MaxAge < 365*24*3600 || ck.Value != login.Token {
		t.Fatalf("login cookie = %+v, want long-lived HttpOnly /auth cookie holding the token", ck)
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: ck.Name, Value: ck.Value})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var got struct{ Token, UserName string }
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != http.StatusOK || got.Token != login.Token || got.UserName != "alice" {
		t.Fatalf("restore: %d %s", w.Code, w.Body)
	}
	if sessionCookieOf(w) == nil {
		t.Error("restore must renew the cookie")
	}

	req = httptest.NewRequest(http.MethodGet, "/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: ck.Name, Value: "forged"})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized || w.Header().Get(middleware.AuthHeader) != "invalid" {
		t.Fatalf("bad cookie: %d", w.Code)
	}
	if c := sessionCookieOf(w); c == nil || c.MaxAge >= 0 {
		t.Errorf("bad cookie must be cleared, got %+v", c)
	}
}
