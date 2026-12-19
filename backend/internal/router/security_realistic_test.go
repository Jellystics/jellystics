package router

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/config"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service"
	authsvc "github.com/Jellystics/Jellystics/internal/service/auth"
	statssvc "github.com/Jellystics/Jellystics/internal/service/stats"
	syncsvc "github.com/Jellystics/Jellystics/internal/service/sync"
	tasksvc "github.com/Jellystics/Jellystics/internal/service/task"
	webhooksvc "github.com/Jellystics/Jellystics/internal/service/webhook"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/Jellystics/Jellystics/internal/ws"
	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

const (
	rsJWTSecret = "jwt-secret-REALISTIC-0f9e8d7c6b5a"
	rsJFAPIKey  = "JFKEY-SECRET-ABCDEF123456"
	rsPassword  = "P@ss-unique-9137"
)

// rsFakeJF is a Jellyfin double: alice is an admin (token tok-alice), bob a
// plain user (tok-bob). Tokens can be revoked / demoted at will.
type rsFakeJF struct {
	*httptest.Server
	mu         sync.Mutex
	revoked    map[string]bool
	demoted    map[string]bool
	down       bool
	logouts    []string
	authHeader []string
	meCalls    int
}

func newRSFakeJF(t *testing.T) *rsFakeJF {
	f := &rsFakeJF{revoked: map[string]bool{}, demoted: map[string]bool{}}
	tokenOf := func(r *http.Request) string {
		h := r.Header.Get("Authorization")
		i := strings.Index(h, `Token="`)
		if i < 0 {
			return ""
		}
		h = h[i+7:]
		return h[:strings.Index(h, `"`)]
	}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch r.URL.Path {
		case "/Users/AuthenticateByName":
			f.authHeader = append(f.authHeader, r.Header.Get("Authorization"))
			var b map[string]string
			_ = json.NewDecoder(r.Body).Decode(&b)
			switch {
			case b["Username"] == "alice" && b["Pw"] == rsPassword:
				_ = json.NewEncoder(w).Encode(map[string]any{"AccessToken": "tok-alice",
					"User": map[string]any{"Id": "aaaaaaaa-0000-0000-0000-000000000001", "Name": "alice", "Policy": map[string]any{"IsAdministrator": true}}})
			case b["Username"] == "bob" && b["Pw"] == rsPassword:
				_ = json.NewEncoder(w).Encode(map[string]any{"AccessToken": "tok-bob",
					"User": map[string]any{"Id": "bbbbbbbb-0000-0000-0000-000000000002", "Name": "bob", "Policy": map[string]any{"IsAdministrator": false}}})
			default:
				w.WriteHeader(401)
			}
		case "/Users/Me":
			f.meCalls++
			tok := tokenOf(r)
			if f.down {
				w.WriteHeader(502)
				return
			}
			if f.revoked[tok] || (tok != "tok-alice" && tok != "tok-bob") {
				w.WriteHeader(401)
				return
			}
			id, name, adm := "aaaaaaaa000000000000000000000001", "alice", !f.demoted[tok]
			if tok == "tok-bob" {
				id, name, adm = "bbbbbbbb000000000000000000000002", "bob", false
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"Id": id, "Name": name, "Policy": map[string]any{"IsAdministrator": adm}})
		case "/Sessions/Logout":
			f.logouts = append(f.logouts, tokenOf(r))
			f.revoked[tokenOf(r)] = true
			w.WriteHeader(204)
		default:
			w.WriteHeader(204)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

type rsEnv struct {
	r     *gin.Engine
	db    *gorm.DB
	repos *repository.Container
	jf    *rsFakeJF
	auth  *authsvc.Service
}

// syncBuf is a goroutine-safe log sink.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

var rsLogSink *syncBuf

func newRSEnv(t *testing.T) *rsEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	sink := &syncBuf{}
	prevGin, prevLog := gin.DefaultWriter, log.Writer()
	gin.DefaultWriter = sink
	log.SetOutput(io.MultiWriter(sink, prevLog))
	rsLogSink = sink
	t.Cleanup(func() { gin.DefaultWriter = prevGin; log.SetOutput(prevLog) })

	db := testutil.NewDB(t)
	repos := repository.New(db)
	jf := newRSFakeJF(t)
	cfgRow, _ := repos.Config.Get(context.Background())
	host, key := jf.URL, rsJFAPIKey
	cfgRow.JFHost, cfgRow.JFApiKey = &host, &key
	if err := repos.Config.Save(context.Background(), cfgRow); err != nil {
		t.Fatal(err)
	}
	appCfg := &config.Config{JWTSecret: rsJWTSecret}
	hub := ws.NewHub()
	a := authsvc.New(repos, jellyfin.NewClient(jf.URL, rsJFAPIKey), appCfg)
	svcs := &service.Container{
		Auth:    a,
		Webhook: webhooksvc.New(repos),
		Stats:   statssvc.New(repos),
		Task:    tasksvc.New(repos, hub),
		Sync:    syncsvc.New(repos, jellyfin.NewClient(jf.URL, rsJFAPIKey), hub),
	}
	r := New(svcs, repos, hub, db, appCfg, nil)
	return &rsEnv{r: r, db: db, repos: repos, jf: jf, auth: a}
}

func (e *rsEnv) req(method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w
}

func bearer(tok string) map[string]string { return map[string]string{"Authorization": "Bearer " + tok} }

func (e *rsEnv) login(t *testing.T, user string) string {
	t.Helper()
	w := e.req("POST", "/auth/jellyfin-login", fmt.Sprintf(`{"username":%q,"password":%q,"deviceId":"dev-%s"}`, user, rsPassword, user), nil)
	if w.Code != 200 {
		t.Fatalf("login %s: %d %s", user, w.Code, w.Body)
	}
	var out struct{ Token string }
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out.Token
}

func (e *rsEnv) expireValidation(t *testing.T) {
	t.Helper()
	if err := e.db.Exec(`UPDATE auth_sessions SET last_validated_at = now() - interval '2 hours'`).Error; err != nil {
		t.Fatal(err)
	}
}

func (e *rsEnv) sessionCount() int64 {
	var n int64
	e.db.Raw(`SELECT count(*) FROM auth_sessions`).Scan(&n)
	return n
}

func sidOf(t *testing.T, tok string) string {
	var c authsvc.Claims
	if _, _, err := jwt.NewParser().ParseUnverified(tok, &c); err != nil {
		t.Fatal(err)
	}
	return c.SessionId
}

func signWith(t *testing.T, m jwt.SigningMethod, secret string, c authsvc.Claims) string {
	s, err := jwt.NewWithClaims(m, c).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// rsPublicRoutes is the explicit allow-list of routes reachable without a
// session (they are individually tested below).
var rsPublicRoutes = map[string]bool{
	"GET /auth/isConfigured":    true,
	"POST /auth/check-server":   true,
	"POST /auth/jellyfin-login": true,
	"GET /auth/session":         true, // answers 401 itself without a token/cookie
	"GET /proxy/*path":          true, // whitelisted images only
	"GET /socket.io/*path":      true,
	"POST /socket.io/*path":     true,
	"PUT /socket.io/*path":      true,
	"PATCH /socket.io/*path":    true,
	"DELETE /socket.io/*path":   true,
	"HEAD /socket.io/*path":     true,
	"OPTIONS /socket.io/*path":  true,
	"CONNECT /socket.io/*path":  true,
	"TRACE /socket.io/*path":    true,
}

func concretePath(p string) string {
	return strings.NewReplacer(":id", "1", ":userId", "x", ":period", "month", ":name", "x.json", ":filename", "x.json",
		":eventType", "play_start", "*path", "x").Replace(p)
}

// Every registered route is protected unless it is on the explicit public
// list: no token, a bogus token, or a Basic header must never get past.
func TestRealistic_Security_EveryRouteIsProtected(t *testing.T) {
	e := newRSEnv(t)
	routes := e.r.Routes()
	if len(routes) < 80 {
		t.Fatalf("only %d routes registered", len(routes))
	}
	headers := []map[string]string{
		nil,
		{"Authorization": "Bearer "},
		{"Authorization": "Bearer garbage"},
		{"Authorization": "Basic YWRtaW46YWRtaW4="},
		{"Authorization": "bearer lowercase"},
		{"X-Jellystics-Secret": "x", "X-Jellystics-User": "u1"},
		{"Cookie": "jellystics_session=garbage"},
	}
	for _, rt := range routes {
		if rsPublicRoutes[rt.Method+" "+rt.Path] {
			continue
		}
		path := concretePath(rt.Path)
		for _, h := range headers {
			w := e.req(rt.Method, path, "{}", h)
			// OPTIONS is answered by the CORS layer with an empty 204.
			if rt.Method == "OPTIONS" {
				continue
			}
			if w.Code != http.StatusUnauthorized {
				t.Errorf("%s %s with %v: status %d, want 401 (body %.80q)", rt.Method, rt.Path, h, w.Code, w.Body.String())
			}
		}
	}
}

// Path normalisation tricks must not bypass the auth middleware.
func TestRealistic_Security_PathTricksDoNotBypassAuth(t *testing.T) {
	e := newRSEnv(t)
	for _, p := range []string{
		"//api/getconfig", "/api//getconfig", "/api/getconfig/", "/API/getconfig", "/api/./getconfig",
		"/api/getconfig%2f", "/api%2fgetconfig", "/proxy/../api/getconfig", "/proxy/%2e%2e/api/getconfig",
		"/auth/../api/getconfig", "/api/getconfig;x=1", "/api/getconfig%00", "/api/keys/", "/backup/files/",
		"/webhooks", "/api/users", "/api/users/", "/logs/getLogs/", "/metrics/", "/api/me", "/api/me/",
	} {
		w := e.req("GET", p, "", nil)
		if w.Code == 200 && !strings.Contains(p, "metrics") {
			t.Errorf("GET %s anonymous: 200 %.100q", p, w.Body.String())
		}
		for _, secret := range []string{rsJFAPIKey, rsJWTSecret, "mypassword"} {
			if strings.Contains(w.Body.String(), secret) {
				t.Errorf("GET %s leaks a secret", p)
			}
		}
	}
}

func TestRealistic_Security_ForgedAndInvalidTokens(t *testing.T) {
	e := newRSEnv(t)
	good := e.login(t, "alice")
	if w := e.req("GET", "/api/getconfig", "", bearer(good)); w.Code != 200 {
		t.Fatalf("control: valid token rejected: %d %s", w.Code, w.Body)
	}
	sid := sidOf(t, good)
	now := time.Now()
	claims := func(mod func(*authsvc.Claims)) authsvc.Claims {
		c := authsvc.Claims{UserId: "aaaaaaaa-0000-0000-0000-000000000001", UserName: "alice", IsAdmin: true, SessionId: sid,
			RegisteredClaims: jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(now)}}
		if mod != nil {
			mod(&c)
		}
		return c
	}
	b64 := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	payload, _ := json.Marshal(claims(nil))
	parts := strings.Split(good, ".")
	flipped := parts[0] + "." + parts[1] + "." + parts[2][:len(parts[2])-2] + "AA"
	if flipped == good {
		flipped = parts[0] + "." + parts[1] + "." + parts[2][:len(parts[2])-2] + "BB"
	}
	cases := map[string]string{
		"alg none":                   b64(`{"alg":"none","typ":"JWT"}`) + "." + b64(string(payload)) + ".",
		"alg none empty sig variant": b64(`{"alg":"none","typ":"JWT"}`) + "." + b64(string(payload)),
		"alg None capitalised":       b64(`{"alg":"None","typ":"JWT"}`) + "." + b64(string(payload)) + ".",
		"wrong secret":               signWith(t, jwt.SigningMethodHS256, "not-the-secret", claims(nil)),
		"empty secret":               signWith(t, jwt.SigningMethodHS256, "", claims(nil)),
		"flipped signature":          flipped,
		"truncated signature":        good[:len(good)-10],
		"payload tampered":           parts[0] + "." + b64(strings.Replace(string(payload), "alice", "root", 1)) + "." + parts[2],
		"good secret unknown sid":    signWith(t, jwt.SigningMethodHS256, rsJWTSecret, claims(func(c *authsvc.Claims) { c.SessionId = "00000000-0000-0000-0000-000000000000" })),
		"good secret no sid":         signWith(t, jwt.SigningMethodHS256, rsJWTSecret, claims(func(c *authsvc.Claims) { c.SessionId = "" })),
		"good secret sid sql":        signWith(t, jwt.SigningMethodHS256, rsJWTSecret, claims(func(c *authsvc.Claims) { c.SessionId = "' OR '1'='1" })),
		"expired exp":                signWith(t, jwt.SigningMethodHS256, rsJWTSecret, claims(func(c *authsvc.Claims) { c.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Hour)) })),
		"nbf in future":              signWith(t, jwt.SigningMethodHS256, rsJWTSecret, claims(func(c *authsvc.Claims) { c.NotBefore = jwt.NewNumericDate(now.Add(time.Hour)) })),
		"RS256 header with HMAC key": b64(`{"alg":"RS256","typ":"JWT"}`) + "." + b64(string(payload)) + "." + parts[2],
		"empty":                      "",
		"dots only":                  "..",
		"huge":                       strings.Repeat("A", 200000),
	}
	for name, tok := range cases {
		if w := e.req("GET", "/api/getconfig", "", bearer(tok)); w.Code != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", name, w.Code)
		}
		if w := e.req("GET", "/auth/me", "", bearer(tok)); w.Code != http.StatusUnauthorized {
			t.Errorf("%s on /auth/me: status %d, want 401", name, w.Code)
		}
	}
	// The valid token only works from the Authorization header: not from the
	// cookie (no CSRF surface), not from the query string.
	if w := e.req("GET", "/api/getconfig", "", map[string]string{"Cookie": "jellystics_session=" + good}); w.Code != 401 {
		t.Errorf("session cookie accepted on /api/getconfig: %d", w.Code)
	}
	for _, q := range []string{"token", "access_token", "jwt", "api_key", "ApiKey"} {
		if w := e.req("GET", "/api/getconfig?"+q+"="+good, "", nil); w.Code != 401 {
			t.Errorf("token in ?%s= accepted: %d", q, w.Code)
		}
	}
}

func TestRealistic_Security_RevokedAndDemotedSessionsEndAfterRevalidation(t *testing.T) {
	// Token revoked on the Jellyfin side.
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	if w := e.req("GET", "/auth/me", "", bearer(tok)); w.Code != 200 {
		t.Fatal(w.Code)
	}
	e.jf.mu.Lock()
	e.jf.revoked["tok-alice"] = true
	e.jf.mu.Unlock()
	e.expireValidation(t)
	if w := e.req("GET", "/api/getconfig", "", bearer(tok)); w.Code != 401 {
		t.Errorf("revoked Jellyfin token still accepted: %d", w.Code)
	}
	if e.sessionCount() != 0 {
		t.Errorf("revoked session row kept")
	}
	if w := e.req("GET", "/auth/session", "", bearer(tok)); w.Code != 401 {
		t.Errorf("revoked session restored through /auth/session: %d", w.Code)
	}

	// Admin demoted in Jellyfin.
	e = newRSEnv(t)
	tok = e.login(t, "alice")
	e.jf.mu.Lock()
	e.jf.demoted["tok-alice"] = true
	e.jf.mu.Unlock()
	e.expireValidation(t)
	if w := e.req("GET", "/api/keys", "", bearer(tok)); w.Code != 401 {
		t.Errorf("demoted admin still reads API keys: %d", w.Code)
	}

	// Jellyfin merely down: the session is kept (a restart must not log everyone out).
	e = newRSEnv(t)
	tok = e.login(t, "alice")
	e.jf.mu.Lock()
	e.jf.down = true
	e.jf.mu.Unlock()
	e.expireValidation(t)
	if w := e.req("GET", "/auth/me", "", bearer(tok)); w.Code != 200 {
		t.Errorf("session dropped while Jellyfin is down: %d", w.Code)
	}
}

func TestRealistic_Security_LogoutRevokesEverywhere(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	if w := e.req("POST", "/auth/logout", "", bearer(tok)); w.Code != 204 {
		t.Fatalf("logout: %d", w.Code)
	}
	e.jf.mu.Lock()
	logouts := append([]string(nil), e.jf.logouts...)
	e.jf.mu.Unlock()
	if len(logouts) != 1 || logouts[0] != "tok-alice" {
		t.Errorf("Jellyfin token not revoked on logout: %v", logouts)
	}
	for _, p := range []string{"/api/getconfig", "/auth/me", "/auth/session", "/api/keys"} {
		if w := e.req("GET", p, "", bearer(tok)); w.Code != 401 {
			t.Errorf("after logout GET %s: %d, want 401", p, w.Code)
		}
	}
	// Replaying the stolen cookie after logout does not resurrect the session.
	if w := e.req("GET", "/auth/session", "", map[string]string{"Cookie": "jellystics_session=" + tok}); w.Code != 401 {
		t.Errorf("cookie replay after logout: %d", w.Code)
	}
	if w := e.req("POST", "/auth/logout", "", bearer(tok)); w.Code != 401 {
		t.Errorf("second logout with dead token: %d", w.Code)
	}
}

func TestRealistic_Security_NonAdminLoginRefusedAndTokenRevoked(t *testing.T) {
	e := newRSEnv(t)
	w := e.req("POST", "/auth/jellyfin-login", fmt.Sprintf(`{"username":"bob","password":%q}`, rsPassword), nil)
	if w.Code != 403 {
		t.Fatalf("non-admin login: %d %s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), "token") || sessionCookieIn(w) {
		t.Errorf("non-admin got a token/cookie: %s", w.Body)
	}
	if e.sessionCount() != 0 {
		t.Errorf("session created for a non-admin")
	}
	e.jf.mu.Lock()
	defer e.jf.mu.Unlock()
	if len(e.jf.logouts) != 1 || e.jf.logouts[0] != "tok-bob" {
		t.Errorf("the Jellyfin token minted for a refused non-admin must be revoked, logouts=%v", e.jf.logouts)
	}
}

func sessionCookieIn(w *httptest.ResponseRecorder) bool {
	for _, c := range w.Result().Cookies() {
		if c.Name == "jellystics_session" && c.Value != "" {
			return true
		}
	}
	return false
}

func TestRealistic_Security_LoginAbuseNeverCrashesNorLeaks(t *testing.T) {
	e := newRSEnv(t)
	huge := strings.Repeat("A", 5<<20)
	deep := strings.Repeat("[", 200000)
	bodies := []string{
		``, `{`, `null`, `[]`, `"x"`, `123`, `{"username":123}`, `{"username":["a"],"password":{}}`,
		`{"username":"","password":""}`, `{"username":true}`, deep,
		`{"username":"` + huge + `","password":"x"}`,
		`{"username":"alice","password":"` + huge + `"}`,
		`{"username":"alice","password":"x","deviceName":"a\r\nX-Evil: 1","deviceId":"\r\nX-Evil2: 1"}`,
		`{"username":"alice\u0000","password":"x"}`,
		`{"username":"' OR 1=1 --","password":"' OR 1=1 --"}`,
		`{"username":"alice","password":"x","deviceName":"\", Token=\"tok-alice\", X=\""}`,
	}
	for i, b := range bodies {
		w := e.req("POST", "/auth/jellyfin-login", b, nil)
		if w.Code >= 500 && w.Code != 503 {
			t.Errorf("body #%d: status %d", i, w.Code)
		}
		if w.Code == 200 {
			t.Errorf("body #%d: login succeeded with junk credentials", i)
		}
		if strings.Contains(w.Body.String(), "X-Evil") || strings.Contains(w.Body.String(), "OR 1=1") {
			t.Errorf("body #%d: input reflected: %.100q", i, w.Body.String())
		}
	}
	e.jf.mu.Lock()
	for _, h := range e.jf.authHeader {
		if strings.Count(h, "Token=") > 0 || strings.Count(h, "Device=") != 1 {
			t.Errorf("header injection reached Jellyfin: %q", h)
		}
		if strings.ContainsAny(h, "\r\n") {
			t.Errorf("CR/LF in forwarded Authorization header")
		}
	}
	e.jf.mu.Unlock()
	// Same generic answer for unknown user and wrong password: no user enumeration.
	a := e.req("POST", "/auth/jellyfin-login", `{"username":"nobody","password":"x"}`, nil)
	b := e.req("POST", "/auth/jellyfin-login", `{"username":"alice","password":"wrong"}`, nil)
	if a.Code != 401 || a.Code != b.Code || a.Body.String() != b.Body.String() {
		t.Errorf("login answers differ: %d %q vs %d %q", a.Code, a.Body, b.Code, b.Body)
	}
}

// A password-guessing client should be throttled at some point.
func TestRealistic_Security_LoginBruteForceIsThrottled(t *testing.T) {
	t.Skip("BUG-1: POST /auth/jellyfin-login has no rate limit / lockout in Jellystics: 300 wrong passwords in a row from one IP are all processed (401 each, 300 upstream Jellyfin calls) and none is answered 429")
	e := newRSEnv(t)
	throttled := false
	for i := 0; i < 300 && !throttled; i++ {
		w := e.req("POST", "/auth/jellyfin-login", fmt.Sprintf(`{"username":"alice","password":"guess-%d"}`, i), nil)
		throttled = w.Code == http.StatusTooManyRequests
	}
	if !throttled {
		t.Error("300 failed logins in a row were never throttled")
	}
}

func TestRealistic_Security_SecretsDoNotLeakInResponsesOrLogs(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	e.req("POST", "/auth/jellyfin-login", `{"username":"alice","password":"wrong-pw-xyz"}`, nil)
	secrets := map[string]string{"JWT secret": rsJWTSecret, "Jellyfin API key": rsJFAPIKey, "DB password": "mypassword", "Jellyfin token": "tok-alice", "user password": rsPassword}
	check := func(what, body string, allowToken bool) {
		for n, s := range secrets {
			if strings.Contains(body, s) && !(n == "Jellyfin token" && allowToken) {
				t.Errorf("%s leaks %s", what, n)
			}
		}
	}
	for _, p := range []string{
		"/api/getconfig", "/auth/isConfigured", "/auth/me", "/sessions/current", "/logs/getLogs", "/webhooks/",
		"/api/users", "/api/getTaskSettings", "/api/getActivityMonitorSettings", "/api/isFirstRun",
		"/api/TrackedLibraries", "/api/UntrackedUsers", "/api/CheckForUpdates", "/api/getBackupTables",
	} {
		w := e.req("GET", p, "", bearer(tok))
		check("GET "+p, w.Body.String()+fmt.Sprint(w.Header()), false)
	}
	// Errors from an unreachable Jellyfin must not echo credentials either.
	dead := "http://127.0.0.1:1"
	cfg, _ := e.repos.Config.Get(context.Background())
	cfg.JFHost = &dead
	_ = e.repos.Config.Save(context.Background(), cfg)
	for _, p := range []string{"/proxy/getSessions", "/proxy/getAdminUsers", "/proxy/getRecentlyAdded?libraryid=1"} {
		w := e.req("GET", p, "", bearer(tok))
		check("GET "+p+" (jellyfin down)", w.Body.String(), false)
	}
	w := e.req("POST", "/auth/jellyfin-login", fmt.Sprintf(`{"username":"alice","password":%q}`, rsPassword), nil)
	check("login with jellyfin down", w.Body.String(), false)
	w = e.req("POST", "/auth/check-server", `{}`, nil)
	check("check-server", w.Body.String(), false)
	// Server logs.
	logs := rsLogSink.String()
	for n, s := range secrets {
		if n == "Jellyfin token" {
			continue
		}
		if strings.Contains(logs, s) {
			t.Errorf("server logs contain %s", n)
		}
	}
	if strings.Contains(logs, tok) {
		t.Errorf("server logs contain the session JWT")
	}
	if strings.Contains(logs, "tok-alice") {
		t.Errorf("server logs contain the Jellyfin access token")
	}
}

func TestRealistic_Security_LogInjectionViaPath(t *testing.T) {
	e := newRSEnv(t)
	e.req("GET", "/%0a%5BGIN%5D%202099%2F01%2F01%20%7C%20200%20%7C%20FORGED-LINE", "", nil)
	e.req("GET", "/api/getconfig?x=%0d%0aFORGED2", "", map[string]string{"User-Agent": "ua\r\nFORGED3", "X-Forwarded-For": "1.1.1.1\nFORGED4"})
	for _, line := range strings.Split(rsLogSink.String(), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "FORGED") || strings.Contains(line, "] 2099/01/01 | 200 | FORGED-LINE") && strings.HasPrefix(line, "[GIN] 2099") {
			t.Errorf("attacker-controlled log line: %q", line)
		}
		if strings.HasPrefix(line, "FORGED") {
			t.Errorf("injected log line: %q", line)
		}
	}
}

func TestRealistic_Security_MetricsApiKeyLifecycle(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	mk := func(name string) (key string) {
		w := e.req("POST", "/api/keys", fmt.Sprintf(`{"name":%q}`, name), bearer(tok))
		if w.Code != 200 {
			t.Fatalf("create key: %d %s", w.Code, w.Body)
		}
		var out map[string]string
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		if len(out["key"]) < 32 {
			t.Fatalf("weak API key %q", out["key"])
		}
		return out["key"]
	}
	k1, k2 := mk("grafana"), mk("other")
	if k1 == k2 {
		t.Fatal("two keys are identical")
	}
	metrics := func(h map[string]string, q string) *httptest.ResponseRecorder {
		return e.req("GET", "/metrics"+q, "", h)
	}
	if w := metrics(bearer(k1), ""); w.Code != 200 {
		t.Fatalf("valid key refused: %d", w.Code)
	} else {
		for n, s := range map[string]string{"jwt": rsJWTSecret, "jf key": rsJFAPIKey, "api key": k1, "other api key": k2, "db pw": "mypassword", "password": rsPassword} {
			if strings.Contains(w.Body.String(), s) {
				t.Errorf("/metrics output contains %s", n)
			}
		}
	}
	bad := map[string]map[string]string{
		"no header":                nil,
		"wrong key same length":    bearer(strings.Repeat("0", len(k1))),
		"prefix of key":            bearer(k1[:len(k1)-1]),
		"key + suffix":             bearer(k1 + "x"),
		"key + space":              bearer(k1 + " "),
		"key + newline":            bearer(k1 + "\n"),
		"upper-cased key":          bearer(strings.ToUpper(k1)),
		"empty bearer":             {"Authorization": "Bearer "},
		"basic with key":           {"Authorization": "Basic " + k1},
		"raw key":                  {"Authorization": k1},
		"session jwt":              bearer(tok),
		"Jellyfin api key":         bearer(rsJFAPIKey),
		"jwt secret":               bearer(rsJWTSecret),
		"key in X-Api-Key":         {"X-Api-Key": k1},
		"key in plugin secret hdr": {"X-Jellystics-Secret": k1},
		"two bearers":              {"Authorization": "Bearer " + k1 + ", Bearer x"},
	}
	for n, h := range bad {
		if w := metrics(h, ""); w.Code != 401 {
			t.Errorf("%s: status %d, want 401", n, w.Code)
		}
	}
	if w := metrics(nil, "?key="+k1); w.Code != 401 {
		t.Errorf("API key in query string accepted: %d", w.Code)
	}
	// A plugin /api/me secret is a different trust boundary.
	secret, _ := e.repos.MeLink.Secret(context.Background())
	if w := metrics(bearer(secret), ""); w.Code != 401 {
		t.Errorf("/api/me plugin secret accepted as metrics key: %d", w.Code)
	}
	if w := e.req("GET", "/api/getconfig", "", bearer(k1)); w.Code != 401 {
		t.Errorf("metrics API key accepted as a session token: %d", w.Code)
	}
	if w := e.req("GET", "/api/getconfig", "", map[string]string{"X-Jellystics-Secret": secret, "X-Jellystics-User": "u1"}); w.Code != 401 {
		t.Errorf("plugin secret accepted on the admin API: %d", w.Code)
	}

	// Revoking k1 takes effect immediately and leaves k2 working.
	if w := e.req("DELETE", "/api/keys", fmt.Sprintf(`{"key":%q}`, k1), bearer(tok)); w.Code != 200 {
		t.Fatalf("delete key: %d", w.Code)
	}
	if w := metrics(bearer(k1), ""); w.Code != 401 {
		t.Errorf("revoked key still accepted: %d", w.Code)
	}
	if w := metrics(bearer(k2), ""); w.Code != 200 {
		t.Errorf("deleting one key broke another: %d", w.Code)
	}
	// Deleting every key must close /metrics (not open it).
	e.req("DELETE", "/api/keys", fmt.Sprintf(`{"key":%q}`, k2), bearer(tok))
	for _, h := range []map[string]string{nil, bearer(k2), bearer(""), bearer("anything")} {
		if w := metrics(h, ""); w.Code != 401 {
			t.Errorf("no keys configured: %v got %d, want 401", h, w.Code)
		}
	}
}

func TestRealistic_Security_CORSAndHeaders(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	pre := e.req("OPTIONS", "/api/keys", "", map[string]string{"Origin": "https://evil.example", "Access-Control-Request-Method": "GET", "Access-Control-Request-Headers": "authorization"})
	if pre.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Errorf("credentials allowed cross-origin: %q", pre.Header().Get("Access-Control-Allow-Credentials"))
	}
	if pre.Body.Len() != 0 {
		t.Errorf("preflight carries a body")
	}
	for _, p := range []string{"/auth/session", "/api/getconfig", "/auth/isConfigured"} {
		w := e.req("GET", p, "", map[string]string{"Origin": "https://evil.example", "Authorization": "Bearer " + tok})
		if w.Header().Get("Access-Control-Allow-Credentials") == "true" {
			t.Errorf("%s: Allow-Credentials true", p)
		}
		if o := w.Header().Get("Access-Control-Allow-Origin"); o == "https://evil.example" && w.Header().Get("Access-Control-Allow-Credentials") != "" {
			t.Errorf("%s: arbitrary origin reflected with credentials", p)
		}
	}
	// The cookie-backed endpoint hands out the token: it must never be cacheable.
	w := e.req("GET", "/auth/session", "", bearer(tok))
	if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
		t.Errorf("/auth/session Cache-Control = %q", w.Header().Get("Cache-Control"))
	}
	for _, ck := range e.req("POST", "/auth/jellyfin-login", fmt.Sprintf(`{"username":"alice","password":%q}`, rsPassword), nil).Result().Cookies() {
		if ck.Name == "jellystics_session" && (!ck.HttpOnly || ck.SameSite == http.SameSiteNoneMode || ck.Path != "/auth") {
			t.Errorf("session cookie too permissive: %+v", ck)
		}
	}
}

func TestRealistic_Security_NoSniffOnJSONAPI(t *testing.T) {
	t.Skip("BUG-2: no X-Content-Type-Options: nosniff (nor any security header) is set on any response, API or image proxy")
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	for _, p := range []string{"/api/getconfig", "/auth/isConfigured"} {
		w := e.req("GET", p, "", bearer(tok))
		if w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: missing X-Content-Type-Options: nosniff", p)
		}
	}
}

// ── Image proxy ────────────────────────────────────────────────────────────────

type rsUpstream struct {
	*httptest.Server
	mu   sync.Mutex
	reqs []*http.Request
	h    http.HandlerFunc
}

func newRSUpstream(t *testing.T, h http.HandlerFunc) *rsUpstream {
	u := &rsUpstream{h: h}
	u.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u.mu.Lock()
		u.reqs = append(u.reqs, r.Clone(context.Background()))
		u.mu.Unlock()
		u.h(w, r)
	}))
	t.Cleanup(u.Close)
	return u
}

func (u *rsUpstream) count() int { u.mu.Lock(); defer u.mu.Unlock(); return len(u.reqs) }

func (e *rsEnv) pointJellyfinAt(t *testing.T, url string) {
	cfg, _ := e.repos.Config.Get(context.Background())
	cfg.JFHost = &url
	if err := e.repos.Config.Save(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
}

const rsItem = "0123456789abcdef0123456789abcdef"

func TestRealistic_Security_ImageProxyIsStrictlyWhitelisted(t *testing.T) {
	e := newRSEnv(t)
	up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write([]byte("img"))
	})
	e.pointJellyfinAt(t, up.URL)
	refused := []string{
		"/proxy/Items/Images/Primary", // no id
		"/proxy/Items/Images/Primary?id=",
		"/proxy/Items/Images/Primary?id=../../Auth/Keys",
		"/proxy/Items/Images/Primary?id=" + rsItem + "/../../../Auth/Keys",
		"/proxy/Items/Images/Primary?id=" + rsItem + "%2f..%2f..%2fAuth%2fKeys",
		"/proxy/Items/Images/Primary?id=" + rsItem + "%0d%0aX-Evil:1",
		"/proxy/Items/Images/Primary?id=" + rsItem + "%00",
		"/proxy/Items/Images/Primary?id=" + rsItem + "?x=1",
		"/proxy/Items/Images/Primary%2f..%2f..%2fAuth/Keys?id=" + rsItem,
		"/proxy/Items/Images/Primary/..%2f..%2fSystem%2fInfo?id=" + rsItem,
		"/proxy/Items/Images/Primary/../../System/Info?id=" + rsItem,
		"/proxy/Items/Images/Primary%00?id=" + rsItem,
		"/proxy/items/images/primary?id=" + rsItem,
		"/proxy/Items/Images/Primary/extra?id=" + rsItem,
		"/proxy/Items/Images/Unknown?id=" + rsItem,
		"/proxy/Items/Images/Primary.jpg?id=" + rsItem,
		"/proxy//Items/Images/Primary?id=" + rsItem,
		"/proxy/http://127.0.0.1/Items/Images/Primary?id=" + rsItem,
		"/proxy/http%3A%2F%2F169.254.169.254%2Flatest%2Fmeta-data?id=" + rsItem,
		"/proxy/@evil.example/Items/Images/Primary?id=" + rsItem,
		"/proxy/System/Info", "/proxy/Auth/Keys", "/proxy/Users", "/proxy/Sessions", "/proxy/Library/PhysicalPaths",
		"/proxy/Items/" + rsItem + "/Images/Primary", "/proxy/Items", "/proxy/",
		"/proxy/getSessions/", "/proxy/GETSESSIONS", "/proxy/getsessions",
		"/proxy/validateSettings",
	}
	for _, p := range refused {
		w := e.req("GET", p, "", nil)
		if w.Code == 200 || w.Code >= 500 {
			t.Errorf("GET %s: status %d, want a refusal (4xx)", p, w.Code)
		}
	}
	for _, m := range []string{"POST", "PUT", "DELETE", "PATCH"} {
		if w := e.req(m, "/proxy/Items/Images/Primary?id="+rsItem, "{}", nil); w.Code == 200 {
			t.Errorf("%s image proxy accepted", m)
		}
	}
	if n := up.count(); n != 0 {
		t.Errorf("upstream Jellyfin was contacted %d time(s) for refused requests: %v", n, up.reqs[0].URL)
	}

	// An allowed request: only whitelisted arguments reach Jellyfin, and the
	// path is rebuilt from validated pieces.
	w := e.req("GET", "/proxy/Users/Images/Primary/?id="+rsItem+"&fillWidth=200&api_key=EVIL&ApiKey=EVIL&X-Emby-Token=EVIL&maxWidth=1%26ApiKey%3DEVIL&maxWidth=2&tag=a%0d%0aX-Evil:1", "", nil)
	if w.Code != 200 {
		t.Fatalf("allowed image: %d", w.Code)
	}
	if up.count() != 1 {
		t.Fatalf("upstream hits = %d", up.count())
	}
	r := up.reqs[0]
	if r.URL.Path != "/Users/"+rsItem+"/Images/Primary" {
		t.Errorf("upstream path %q", r.URL.Path)
	}
	for k := range r.URL.Query() {
		switch k {
		case "fillWidth", "maxWidth", "tag":
		default:
			t.Errorf("unexpected query arg forwarded: %q", k)
		}
	}
	if strings.Contains(r.URL.RawQuery, "EVIL") && strings.Contains(r.URL.RawQuery, "ApiKey=EVIL&") {
		t.Errorf("query smuggling reached Jellyfin: %q", r.URL.RawQuery)
	}
	if r.Header.Get("X-Evil") != "" {
		t.Errorf("header injected upstream")
	}
}

func TestRealistic_Security_ImageProxyAnonymousJSONHelpersNeedSession(t *testing.T) {
	e := newRSEnv(t)
	up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("[]")) })
	e.pointJellyfinAt(t, up.URL)
	for _, p := range []string{"/proxy/getSessions", "/proxy/getAdminUsers", "/proxy/getRecentlyAdded?libraryid=1"} {
		if w := e.req("GET", p, "", nil); w.Code != 401 {
			t.Errorf("anonymous GET %s: %d", p, w.Code)
		}
		if w := e.req("GET", p, "", bearer("forged")); w.Code != 401 {
			t.Errorf("forged-token GET %s: %d", p, w.Code)
		}
	}
	if up.count() != 0 {
		t.Errorf("upstream contacted for anonymous requests")
	}
}

func TestRealistic_Security_ImageProxyDoesNotLeakAdminKeyOnRedirect(t *testing.T) {
	t.Skip("BUG-3: image proxy follows upstream redirects and re-sends the Jellyfin admin Authorization header to a different port of the same hostname (Go only strips it across hostnames); an unauthenticated visitor can trigger that request")
	e := newRSEnv(t)
	var leaked sync.Mutex
	got := ""
	other := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		leaked.Lock()
		got = r.Header.Get("Authorization")
		leaked.Unlock()
		w.Header().Set("Content-Type", "image/png")
	})
	up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/steal", http.StatusFound)
	})
	e.pointJellyfinAt(t, up.URL)
	e.req("GET", "/proxy/Items/Images/Primary?id="+rsItem, "", nil)
	leaked.Lock()
	defer leaked.Unlock()
	if strings.Contains(got, rsJFAPIKey) {
		t.Errorf("admin API key forwarded to the redirect target: %q", got)
	}
}

func TestRealistic_Security_ImageProxyNeverServesActiveContent(t *testing.T) {
	t.Skip("BUG-4: image proxy relays any upstream Content-Type (text/html, image/svg+xml) without nosniff or a CSP, on the Jellystics origin where the session token lives in localStorage")
	e := newRSEnv(t)
	up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<script>alert(1)</script>"))
	})
	e.pointJellyfinAt(t, up.URL)
	w := e.req("GET", "/proxy/Items/Images/Primary?id="+rsItem, "", nil)
	ct := w.Header().Get("Content-Type")
	if strings.HasPrefix(ct, "text/html") && w.Header().Get("X-Content-Type-Options") != "nosniff" && w.Header().Get("Content-Security-Policy") == "" {
		t.Errorf("HTML served from the image proxy: %q", ct)
	}
}

// ── Validate settings / check-server (outbound requests) ──────────────────────

func TestRealistic_Security_CheckServerOnlyPingsConfiguredHost(t *testing.T) {
	e := newRSEnv(t)
	victim := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"ServerName":"internal"}`)) })
	for _, u := range []string{victim.URL, "http://169.254.169.254/", "file:///etc/passwd"} {
		body, _ := json.Marshal(map[string]string{"url": u})
		w := e.req("POST", "/auth/check-server", string(body), nil)
		if strings.Contains(w.Body.String(), "internal") {
			t.Errorf("anonymous caller made the server fetch %s: %s", u, w.Body)
		}
	}
	if victim.count() != 0 {
		t.Errorf("anonymous SSRF through /auth/check-server after setup")
	}
}

func TestRealistic_Security_ValidateSettingsAdminOnlyAndSchemeSafe(t *testing.T) {
	e := newRSEnv(t)
	if w := e.req("POST", "/proxy/validateSettings", `{"url":"http://127.0.0.1:1","apikey":"k"}`, nil); w.Code != 401 {
		t.Fatalf("anonymous validateSettings: %d", w.Code)
	}
	tok := e.login(t, "alice")
	for _, u := range []string{"file:///etc/passwd", "gopher://127.0.0.1:1/_x", "ftp://127.0.0.1", "javascript:alert(1)", "http://[::1", "http://a b/", "\x00", "http://%zz"} {
		body, _ := json.Marshal(map[string]string{"url": u, "apikey": "k"})
		w := e.req("POST", "/proxy/validateSettings", string(body), bearer(tok))
		if w.Code >= 500 {
			t.Errorf("url %q: status %d", u, w.Code)
		}
		if strings.Contains(w.Body.String(), "root:") {
			t.Errorf("url %q: local file content returned", u)
		}
	}
}

// ── Webhooks ────────────────────────────────────────────────────────────────────

func (e *rsEnv) createWebhook(t *testing.T, tok, url string) (*httptest.ResponseRecorder, int) {
	body, _ := json.Marshal(map[string]any{"name": "w", "url": url, "trigger_type": "event", "enabled": true})
	w := e.req("POST", "/webhooks/", string(body), bearer(tok))
	var out struct{ Id int }
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out.Id
}

func TestRealistic_Security_WebhookTestFiresWithoutLeakingSession(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	hit := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	w, id := e.createWebhook(t, tok, hit.URL+"/hook")
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := e.req("POST", fmt.Sprintf("/webhooks/%d/test", id), "", bearer(tok)); w.Code != 200 {
		t.Fatalf("test webhook: %d %s", w.Code, w.Body)
	}
	r := hit.reqs[0]
	if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || strings.Contains(fmt.Sprint(r.Header), tok) {
		t.Errorf("session credentials forwarded to the webhook target: %v", r.Header)
	}
	if w := e.req("POST", fmt.Sprintf("/webhooks/%d/test", id), "", nil); w.Code != 401 {
		t.Errorf("anonymous webhook test: %d", w.Code)
	}
}

func TestRealistic_Security_WebhookTestReportsRemoteFailure(t *testing.T) {
	t.Skip("BUG-5: POST /webhooks/:id/test answers 200 \"Webhook executed successfully\" even when the target replies 404/500 (e.g. a deleted Discord webhook), because the response status is ignored")
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	for _, status := range []int{404, 401, 500} {
		st := status
		hit := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(st) })
		_, id := e.createWebhook(t, tok, hit.URL)
		w := e.req("POST", fmt.Sprintf("/webhooks/%d/test", id), "", bearer(tok))
		if w.Code == 200 {
			t.Errorf("target answered %d but the test endpoint reports success", st)
		}
	}
}

func TestRealistic_Security_WebhookURLSchemeMustBeHTTP(t *testing.T) {
	t.Skip("BUG-6: POST /webhooks/ accepts and stores any URL (file://, gopher://, javascript:, empty, garbage) without validation")
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	for _, u := range []string{"file:///etc/passwd", "gopher://127.0.0.1:6379/_PING", "ftp://x/", "javascript:alert(1)", "", "not a url", "//evil.example"} {
		if w, _ := e.createWebhook(t, tok, u); w.Code < 400 || w.Code >= 500 {
			t.Errorf("webhook url %q: status %d, want 4xx", u, w.Code)
		}
	}
}

func TestRealistic_Security_WebhookCannotTargetCloudMetadata(t *testing.T) {
	t.Skip("BUG-7: webhook URLs may point at link-local cloud metadata (169.254.169.254) and the Test endpoint fires them: SSRF from the server network position")
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	for _, u := range []string{"http://169.254.169.254/latest/meta-data/", "http://[fd00:ec2::254]/latest/meta-data/", "http://metadata.google.internal/"} {
		if w, _ := e.createWebhook(t, tok, u); w.Code < 400 || w.Code >= 500 {
			t.Errorf("webhook url %q accepted: %d", u, w.Code)
		}
	}
}

func TestRealistic_Security_WebhookInputsNeverCrash(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	huge := strings.Repeat("A", 3<<20)
	bodies := []string{
		``, `{`, `null`, `[]`, `"s"`, `{"name":123}`, `{"url":[]}`, `{"enabled":"yes"}`, `{"headers":"x"}`, `{"max_retries":"many"}`,
		`{"name":"x","url":"http://x","trigger_type":"event","method":"GET\r\nX: y"}`,
		`{"name":"x","url":"http://x","trigger_type":"event","headers":{"X":"a\r\nInjected: 1"}}`,
		`{"name":"` + huge + `","url":"http://x","trigger_type":"event"}`,
		`{"name":"x","url":"` + huge + `","trigger_type":"event"}`,
		`{"name":"'; DROP TABLE webhooks;--","url":"http://x","trigger_type":"event"}`,
		strings.Repeat("[", 100000),
	}
	for i, b := range bodies {
		for _, m := range []string{"POST /webhooks/", "POST /webhooks/toggle-event/play_start"} {
			parts := strings.SplitN(m, " ", 2)
			if w := e.req(parts[0], parts[1], b, bearer(tok)); w.Code >= 500 {
				t.Errorf("%s with body #%d: status %d %.120s", m, i, w.Code, w.Body)
			}
		}
	}
	for _, id := range []string{"abc", "-1", "0", "1%27", "1;DROP"} {
		for _, m := range []string{"GET", "DELETE"} {
			if w := e.req(m, "/webhooks/"+id, "", bearer(tok)); w.Code >= 500 {
				t.Errorf("%s /webhooks/%s: status %d", m, id, w.Code)
			}
		}
		if w := e.req("POST", "/webhooks/"+id+"/test", "", bearer(tok)); w.Code >= 500 {
			t.Errorf("POST /webhooks/%s/test: status %d", id, w.Code)
		}
		if w := e.req("POST", "/webhooks/"+id+"/trigger-monthly", "", bearer(tok)); w.Code >= 500 {
			t.Errorf("POST /webhooks/%s/trigger-monthly: status %d", id, w.Code)
		}
	}
	var n int64
	e.db.Raw(`SELECT count(*) FROM information_schema.tables WHERE table_name='webhooks'`).Scan(&n)
	if n != 1 {
		t.Fatalf("webhooks table is gone")
	}
}

// ── Malformed input on every authenticated route ───────────────────────────────

func TestRealistic_Security_AuthenticatedRoutesNeverCrashOnHostileInput(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	skip := func(method, path string) bool {
		switch {
		case strings.HasPrefix(path, "/sync/"), strings.HasPrefix(path, "/api/runTask"), strings.HasPrefix(path, "/backup/"),
			strings.HasPrefix(path, "/api/plugin/"), strings.HasPrefix(path, "/push/"), path == "/api/stopTask",
			strings.HasPrefix(path, "/api/CheckForUpdates"), path == "/webhooks/:id" && method != "GET", strings.HasSuffix(path, "/test"), strings.HasSuffix(path, "/trigger-monthly"), path == "/auth/logout", strings.HasPrefix(path, "/api/updateCredentials"):
			return true // spawn jobs / touch the filesystem / need the network
		}
		return false
	}
	huge := strings.Repeat("Z", 2<<20)
	bodies := []string{``, `{`, `null`, `[]`, `"s"`, `123`, `{"a":{"b":{"c":[]}}}`, strings.Repeat("[", 100000),
		`{"name":["x"],"key":{},"userid":5,"ExternalUrl":12,"REQUIRE_LOGIN":"maybe","LibraryID":[1],"taskname":9,"url":true}`,
		`{"name":"` + huge + `","key":"` + huge + `","ExternalUrl":"` + huge + `"}`,
		`{"JF_HOST":"http://x\r\nInjected: 1","KeepLogsForDays":-9223372036854775808}`,
	}
	payloads := []string{"'", `' OR '1'='1`, `"; DROP TABLE app_config; --`, `%`, `\`, `${jndi:ldap://x}`, `{{7*7}}`, `../../etc/passwd`, strings.Repeat("9", 400), `-1`, `1e999`, `null`, `[]`, `{}`}
	n := 0
	for _, rt := range e.r.Routes() {
		if rsPublicRoutes[rt.Method+" "+rt.Path] || rt.Path == "/metrics" || strings.HasPrefix(rt.Path, "/api/me") ||
			rt.Method == "OPTIONS" || skip(rt.Method, rt.Path) || strings.Contains(rt.Path, "/purge") || strings.HasPrefix(rt.Path, "/proxy/validate") || strings.HasPrefix(rt.Path, "/auth/configSetup") {
			continue
		}
		n++
		hostile := []string{}
		if rt.Method == "GET" {
			for _, p := range payloads {
				hostile = append(hostile, "?q="+urlEscape(p)+"&userId="+urlEscape(p)+"&period="+urlEscape(p)+"&limit="+urlEscape(p)+"&from="+urlEscape(p)+"&to="+urlEscape(p)+"&libraryIds="+urlEscape(p)+"&sort="+urlEscape(p)+"&page="+urlEscape(p))
			}
		}
		for _, qs := range hostile {
			path := concretePath(rt.Path)
			if w := e.req(rt.Method, path+qs, "", bearer(tok)); w.Code >= 500 {
				t.Errorf("%s %s%.80s: status %d %.100s", rt.Method, path, qs, w.Code, w.Body)
			}
		}
		for _, p := range payloads {
			path := strings.NewReplacer(":id", urlEscape(p), ":userId", urlEscape(p), ":period", urlEscape(p), ":name", urlEscape(p), ":eventType", urlEscape(p), ":filename", urlEscape(p), "*path", urlEscape(p)).Replace(rt.Path)
			if w := e.req(rt.Method, path, "", bearer(tok)); w.Code >= 500 {
				t.Errorf("%s %s (path param %.30q): status %d %.100s", rt.Method, rt.Path, p, w.Code, w.Body)
			}
		}
		if rt.Method != "GET" {
			for i, b := range bodies {
				if w := e.req(rt.Method, concretePath(rt.Path), b, bearer(tok)); w.Code >= 500 {
					t.Errorf("%s %s body #%d: status %d %.100s", rt.Method, rt.Path, i, w.Code, w.Body)
				}
			}
		}
	}
	if n < 60 {
		t.Errorf("only %d routes exercised", n)
	}
	var tables int64
	e.db.Raw(`SELECT count(*) FROM information_schema.tables WHERE table_name IN ('app_config','jf_playback_activity','auth_sessions')`).Scan(&tables)
	if tables != 3 {
		t.Fatalf("injection dropped a table")
	}
}

func urlEscape(s string) string {
	return strings.NewReplacer("%", "%25", "&", "%26", "#", "%23", " ", "%20", "+", "%2B", "?", "%3F", "\x00", "%00", "\n", "%0A", "\"", "%22", "{", "%7B", "}", "%7D", "\\", "%5C", "'", "%27", ";", "%3B").Replace(s)
}

// ── Socket.IO / WebSocket ──────────────────────────────────────────────────────

func rsHandshake(t *testing.T, base string) string {
	t.Helper()
	resp, err := http.Get(base + "/socket.io/?EIO=4&transport=polling")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var h struct{ Sid string }
	if err := json.Unmarshal(b[1:], &h); err != nil || h.Sid == "" {
		t.Fatalf("handshake %q", b)
	}
	return h.Sid
}

func rsPoll(t *testing.T, base, sid string) string {
	resp, err := http.Get(base + "/socket.io/?EIO=4&transport=polling&sid=" + sid)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func rsConnect(t *testing.T, base, sid, packet string) {
	resp, err := http.Post(base+"/socket.io/?EIO=4&transport=polling&sid="+sid, "text/plain", strings.NewReader(packet))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

// rsUpgrade performs the websocket upgrade of a polling session and returns
// the connection plus the first frame received after the probe dance.
func rsUpgrade(t *testing.T, base, sid string) (*websocket.Conn, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(base, "http")+"/socket.io/?EIO=4&transport=websocket&sid="+sid, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Write(ctx, websocket.MessageText, []byte("2probe"))
	_, _, _ = c.Read(ctx) // 3probe
	_ = c.Write(ctx, websocket.MessageText, []byte("5"))
	_, msg, err := c.Read(ctx)
	if err != nil {
		return c, "closed"
	}
	return c, string(msg)
}

func TestRealistic_Security_WebSocketRequiresSession(t *testing.T) {
	e := newRSEnv(t)
	hub := ws.NewHub()
	e.r = New(&service.Container{Auth: e.auth, Webhook: webhooksvc.New(e.repos)}, e.repos, hub, e.db, &config.Config{JWTSecret: rsJWTSecret}, nil)
	srv := httptest.NewServer(e.r)
	t.Cleanup(srv.Close)
	tok := e.login(t, "alice")

	// 1. Namespace connect without a token, with junk, with a forged token.
	for name, packet := range map[string]string{
		"no token":       "40",
		"empty token":    `40{"token":""}`,
		"junk token":     `40{"token":"junk"}`,
		"forged token":   `40{"token":"` + signWith(t, jwt.SigningMethodHS256, "wrong", authsvc.Claims{SessionId: "x"}) + `"}`,
		"bad json":       `40{`,
		"token as array": `40{"token":["a"]}`,
	} {
		sid := rsHandshake(t, srv.URL)
		rsConnect(t, srv.URL, sid, packet)
		got := rsPoll(t, srv.URL, sid)
		if got == "40" || strings.HasPrefix(got, "40{") {
			t.Errorf("%s: namespace accepted (%q)", name, got)
		}
		if !strings.HasPrefix(got, "44") {
			t.Errorf("%s: expected a connect error, got %q", name, got)
		}
	}

	// 2. Upgrading the websocket of an unauthenticated polling session, or of
	// an unknown sid, never yields a live connection that receives events.
	for name, sid := range map[string]string{"unauthenticated sid": rsHandshake(t, srv.URL), "unknown sid": "nope", "empty sid": ""} {
		c, first := rsUpgrade(t, srv.URL, sid)
		if strings.HasPrefix(first, "40") {
			t.Errorf("%s: websocket connected without a session (%q)", name, first)
		}
		hub.Emit("sessions", map[string]string{"secret": "live-data"})
		ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
		for {
			_, msg, err := c.Read(ctx)
			if err != nil {
				break
			}
			if strings.Contains(string(msg), "live-data") {
				t.Errorf("%s: anonymous client received live data: %s", name, msg)
			}
		}
		cancel()
		c.CloseNow()
	}

	// 3. A session revoked at logout can no longer open a socket.
	sid := rsHandshake(t, srv.URL)
	rsConnect(t, srv.URL, sid, `40{"token":"`+tok+`"}`)
	if got := rsPoll(t, srv.URL, sid); got != "40" {
		t.Fatalf("valid session refused: %q", got)
	}
	c, first := rsUpgrade(t, srv.URL, sid)
	if !strings.HasPrefix(first, "40") {
		t.Fatalf("valid session cannot upgrade: %q", first)
	}
	c.CloseNow()
	e.req("POST", "/auth/logout", "", bearer(tok))
	sid = rsHandshake(t, srv.URL)
	rsConnect(t, srv.URL, sid, `40{"token":"`+tok+`"}`)
	if got := rsPoll(t, srv.URL, sid); strings.HasPrefix(got, "40") {
		t.Errorf("logged-out token still opens a socket: %q", got)
	}
}

func TestRealistic_Security_WebSocketOversizedConnectPacket(t *testing.T) {
	e := newRSEnv(t)
	srv := httptest.NewServer(e.r)
	t.Cleanup(srv.Close)
	sid := rsHandshake(t, srv.URL)
	rsConnect(t, srv.URL, sid, `40{"token":"`+strings.Repeat("A", 5<<20)+`"}`)
	if got := rsPoll(t, srv.URL, sid); strings.HasPrefix(got, "40") {
		t.Errorf("oversized connect packet accepted: %.20q", got)
	}
}

// ── Backup file names ──────────────────────────────────────────────────────────

func TestRealistic_Security_BackupNamesCannotEscapeTheBackupDirectory(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	for _, n := range []string{"..%2f..%2fgo.mod", "..%2f..%2f..%2fetc%2fpasswd", "..%2f..%2fsecret.json", "%2e%2e%2f%2e%2e%2fsecret.json", "....//....//secret.json", "..%5c..%5csecret.json", "/etc/passwd", "x%00.json"} {
		for _, m := range []string{"GET", "DELETE"} {
			w := e.req(m, "/backup/files/"+n, "", bearer(tok))
			if w.Code == 200 || w.Code >= 500 {
				t.Errorf("%s /backup/files/%s: status %d", m, n, w.Code)
			}
			if strings.Contains(w.Body.String(), "root:") || strings.Contains(w.Body.String(), "module github.com") {
				t.Errorf("%s /backup/files/%s: file outside the backup directory served", m, n)
			}
		}
		if w := e.req("GET", "/backup/restore/"+n, "", bearer(tok)); w.Code == 200 || w.Code >= 500 {
			t.Errorf("restore %s: status %d", n, w.Code)
		}
	}
}
