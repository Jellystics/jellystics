package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/config"
	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
)

// fakeJellyfin simulates the auth-related Jellyfin endpoints.
type fakeJellyfin struct {
	mu       sync.Mutex
	tokens   map[string]bool // valid tokens
	admin    bool
	down     bool
	lastAuth string // Authorization header of the last login

	forbidden bool // /Users/Me answers 403 (disabled user, or a WAF in front)
	disabled  bool // user disabled, as seen with the API key on /Users
	meCalls   int
}

func (f *fakeJellyfin) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.down {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		token := ""
		if i := strings.Index(r.Header.Get("Authorization"), `Token="`); i >= 0 {
			rest := r.Header.Get("Authorization")[i+7:]
			token = rest[:strings.Index(rest, `"`)]
		}
		switch r.URL.Path {
		case "/Users/AuthenticateByName":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["Pw"] != "good" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			f.lastAuth = r.Header.Get("Authorization")
			tok := "tok-" + body["Username"]
			f.tokens[tok] = true
			_ = json.NewEncoder(w).Encode(map[string]any{
				"AccessToken": tok,
				"User":        map[string]any{"Id": "u1", "Name": body["Username"], "Policy": map[string]any{"IsAdministrator": f.admin}},
			})
		case "/Users/Me":
			f.meCalls++
			if f.forbidden {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if !f.tokens[token] {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"Id": "u1", "Name": "alice", "Policy": map[string]any{"IsAdministrator": f.admin}})
		case "/Users":
			if token != "api-key" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"Id": "U1", "Name": "alice", "Policy": map[string]any{"IsAdministrator": f.admin, "IsDisabled": f.disabled}},
			})
		case "/Sessions/Logout":
			delete(f.tokens, token)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
}

func setup(t *testing.T) (*Service, *fakeJellyfin, *time.Time) {
	t.Helper()
	db := testutil.NewDB(t)
	repos := repository.New(db)
	fj := &fakeJellyfin{tokens: map[string]bool{}, admin: true}
	srv := httptest.NewServer(fj.handler())
	t.Cleanup(srv.Close)

	ctx := context.Background()
	cfg, err := repos.Config.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	host, key := srv.URL, "api-key"
	cfg.JFHost = &host
	cfg.JFApiKey = &key
	if err := repos.Config.Save(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	clock := time.Now()
	svc := New(repos, nil, &config.Config{JWTSecret: "s"})
	svc.now = func() time.Time { return clock }
	return svc, fj, &clock
}

func TestLogin_UsesPerBrowserDeviceId(t *testing.T) {
	svc, fj, _ := setup(t)
	if _, err := svc.Login(context.Background(), "alice", "good", "abc123", "Jellystics (Firefox)"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fj.lastAuth, `DeviceId="jellystics-abc123"`) {
		t.Errorf("login header %q does not carry the browser device id", fj.lastAuth)
	}
}

func TestLogin_RejectsBadPasswordAndNonAdmin(t *testing.T) {
	svc, fj, _ := setup(t)
	if _, err := svc.Login(context.Background(), "alice", "bad", "d", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("bad password: err = %v", err)
	}
	fj.admin = false
	if _, err := svc.Login(context.Background(), "bob", "good", "d", ""); !errors.Is(err, ErrNotAdmin) {
		t.Errorf("non-admin: err = %v", err)
	}
	if fj.tokens["tok-bob"] {
		t.Error("non-admin login must revoke the Jellyfin token it obtained")
	}
}

// The session must outlive the old 24 h JWT and end only when Jellyfin revokes the token.
func TestAuthenticate_FollowsJellyfinTokenLifetime(t *testing.T) {
	svc, fj, clock := setup(t)
	ctx := context.Background()
	tok, err := svc.Login(ctx, "alice", "good", "d1", "")
	if err != nil {
		t.Fatal(err)
	}

	*clock = clock.Add(30 * 24 * time.Hour) // a month later, token still valid in Jellyfin
	if _, err := svc.Authenticate(ctx, tok); err != nil {
		t.Fatalf("session should still be valid after 30 days: %v", err)
	}

	fj.down = true // Jellyfin restarting: keep the session
	*clock = clock.Add(10 * time.Minute)
	if _, err := svc.Authenticate(ctx, tok); err != nil {
		t.Fatalf("Jellyfin unreachable must not log out: %v", err)
	}
	fj.down = false

	delete(fj.tokens, "tok-alice") // device removed in Jellyfin dashboard
	*clock = clock.Add(10 * time.Minute)
	if _, err := svc.Authenticate(ctx, tok); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("revoked token: err = %v, want ErrSessionExpired", err)
	}
}

func TestAuthenticate_DemotedUserLosesAccess(t *testing.T) {
	svc, fj, clock := setup(t)
	ctx := context.Background()
	tok, _ := svc.Login(ctx, "alice", "good", "d1", "")
	fj.admin = false
	*clock = clock.Add(revalidateEvery + time.Second)
	if _, err := svc.Authenticate(ctx, tok); err == nil {
		t.Fatal("demoted user must lose access")
	}
}

func TestLogout_RevokesJellyfinToken(t *testing.T) {
	svc, fj, _ := setup(t)
	ctx := context.Background()
	tok, _ := svc.Login(ctx, "alice", "good", "d1", "")
	claims, err := svc.Authenticate(ctx, tok)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Logout(ctx, claims); err != nil {
		t.Fatal(err)
	}
	if fj.tokens["tok-alice"] {
		t.Error("Jellyfin token not revoked on logout")
	}
	if _, err := svc.Authenticate(ctx, tok); err == nil {
		t.Error("token still accepted after logout")
	}
}

func TestAuthenticate_RejectsLegacyTokenWithoutSession(t *testing.T) {
	svc, _, _ := setup(t)
	legacy, _ := svc.sign(Claims{UserId: "u1", IsAdmin: true})
	if _, err := svc.Authenticate(context.Background(), legacy); err == nil {
		t.Error("legacy token without session id must be rejected")
	}
}

func TestPruneIdleSessions_RevokesAbandonedTokens(t *testing.T) {
	svc, fj, clock := setup(t)
	ctx := context.Background()
	tok, _ := svc.Login(ctx, "alice", "good", "d1", "")
	*clock = clock.Add(SessionMaxIdle + time.Hour)
	n, err := svc.PruneIdleSessions(ctx)
	if err != nil || n != 1 {
		t.Fatalf("pruned %d, err %v", n, err)
	}
	if fj.tokens["tok-alice"] {
		t.Error("Jellyfin token of a pruned session must be revoked")
	}
	if _, err := svc.Authenticate(ctx, tok); err == nil {
		t.Error("pruned session still accepted")
	}
}

// A 403 can come from a reverse proxy or WAF: the session ends only when the
// API key confirms the user is disabled.
func TestAuthenticate_ForbiddenIsConfirmedWithApiKey(t *testing.T) {
	svc, fj, clock := setup(t)
	ctx := context.Background()
	tok, _ := svc.Login(ctx, "alice", "good", "d1", "")

	fj.forbidden = true
	*clock = clock.Add(revalidateEvery + time.Second)
	if _, err := svc.Authenticate(ctx, tok); err != nil {
		t.Fatalf("403 for an active admin must keep the session: %v", err)
	}

	fj.disabled = true
	*clock = clock.Add(revalidateEvery + time.Second)
	if _, err := svc.Authenticate(ctx, tok); !errors.Is(err, ErrNotAdmin) {
		t.Fatalf("disabled user: err = %v, want ErrNotAdmin", err)
	}
	fj.forbidden, fj.disabled = false, false
	if _, err := svc.Authenticate(ctx, tok); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("session of a disabled user must be gone: err = %v", err)
	}
}

// A dashboard load fires many requests at once: Jellyfin is asked once.
func TestAuthenticate_ConcurrentRevalidationAsksJellyfinOnce(t *testing.T) {
	svc, fj, clock := setup(t)
	ctx := context.Background()
	tok, _ := svc.Login(ctx, "alice", "good", "d1", "")
	*clock = clock.Add(revalidateEvery + time.Second)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.Authenticate(ctx, tok); err != nil {
				t.Errorf("Authenticate: %v", err)
			}
		}()
	}
	wg.Wait()
	fj.mu.Lock()
	defer fj.mu.Unlock()
	if fj.meCalls != 1 {
		t.Errorf("Jellyfin asked %d times, want 1", fj.meCalls)
	}
}

func TestSessionMaxIdle_IsLong(t *testing.T) {
	if SessionMaxIdle < 365*24*time.Hour {
		t.Errorf("SessionMaxIdle = %v: sessions must last like Jellyfin's", SessionMaxIdle)
	}
}

// brokenSessions fails like a database that is restarting.
type brokenSessions struct{ repository.AuthSessionRepository }

func (brokenSessions) Get(context.Context, string) (*models.AuthSession, error) {
	return nil, errors.New("dial tcp: connection refused")
}

func TestAuthenticate_DatabaseDownKeepsSession(t *testing.T) {
	svc := New(&repository.Container{AuthSession: brokenSessions{}}, nil, &config.Config{JWTSecret: "s"})
	tok, _ := svc.sign(Claims{UserId: "u1", IsAdmin: true, SessionId: "sid"})
	if _, err := svc.Authenticate(context.Background(), tok); !errors.Is(err, ErrAuthUnavailable) {
		t.Fatalf("err = %v, want ErrAuthUnavailable", err)
	}
}

// A burst of requests on a session Jellyfin has just revoked: every request is
// refused, none of them is let through on a stale copy, and Jellyfin is asked
// only once.
func TestAuthenticate_ConcurrentRevalidationOfRevokedSession(t *testing.T) {
	svc, fj, clock := setup(t)
	ctx := context.Background()
	tok, _ := svc.Login(ctx, "alice", "good", "d1", "")
	fj.mu.Lock()
	delete(fj.tokens, "tok-alice")
	fj.meCalls = 0
	fj.mu.Unlock()
	*clock = clock.Add(revalidateEvery + time.Second)

	var wg sync.WaitGroup
	errs := make([]error, 20)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = svc.Authenticate(ctx, tok)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if !errors.Is(err, ErrSessionExpired) {
			t.Errorf("request %d: err = %v, want ErrSessionExpired", i, err)
		}
	}
	fj.mu.Lock()
	defer fj.mu.Unlock()
	if fj.meCalls != 1 {
		t.Errorf("Jellyfin asked %d times, want 1", fj.meCalls)
	}
}

// Sessions are checked once per window, not once per request.
func TestAuthenticate_RevalidatesOncePerWindow(t *testing.T) {
	svc, fj, clock := setup(t)
	ctx := context.Background()
	tok, _ := svc.Login(ctx, "alice", "good", "d1", "")
	fj.mu.Lock()
	fj.meCalls = 0
	fj.mu.Unlock()
	for window := 1; window <= 3; window++ {
		*clock = clock.Add(revalidateEvery + time.Second)
		for i := 0; i < 5; i++ {
			if _, err := svc.Authenticate(ctx, tok); err != nil {
				t.Fatalf("window %d: %v", window, err)
			}
		}
		fj.mu.Lock()
		got := fj.meCalls
		fj.mu.Unlock()
		if got != window {
			t.Errorf("after window %d: Jellyfin asked %d times, want %d", window, got, window)
		}
	}
}

// A Jellyfin that cannot answer is not asked again by every request.
func TestAuthenticate_BacksOffWhileJellyfinCannotAnswer(t *testing.T) {
	svc, fj, clock := setup(t)
	ctx := context.Background()
	tok, err := svc.Login(ctx, "alice", "good", "d1", "")
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(slow.Close)
	cfg, err := svc.repos.Config.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	good := *cfg.JFHost
	cfg.JFHost = &slow.URL
	if err := svc.repos.Config.Save(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	*clock = clock.Add(revalidateEvery + time.Second)
	for range 4 {
		if _, err := svc.Authenticate(ctx, tok); err != nil {
			t.Fatal(err)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("Jellyfin asked %d times within the back-off, want 1", n)
	}
	*clock = clock.Add(revalidateBackoff)
	if _, err := svc.Authenticate(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 2 {
		t.Errorf("Jellyfin asked %d times after the back-off, want 2", n)
	}

	// Once Jellyfin answers again, a revoked token is still caught.
	cfg.JFHost = &good
	if err := svc.repos.Config.Save(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	delete(fj.tokens, "tok-alice")
	*clock = clock.Add(revalidateBackoff)
	if _, err := svc.Authenticate(ctx, tok); !errors.Is(err, ErrSessionExpired) {
		t.Errorf("revoked token: %v", err)
	}
}
