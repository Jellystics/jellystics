package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func secEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.Recovery(), SecurityHeaders(), RejectBadEncoding())
	r.GET("/ok/:id", func(c *gin.Context) { c.String(200, c.Param("id")) })
	r.GET("/files/*rest", func(c *gin.Context) { c.String(200, c.Param("rest")) })
	r.GET("/boom", func(c *gin.Context) { panic("boom") })
	return r
}

func do(r http.Handler, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", target, nil))
	return w
}

func TestSecurityHeaders_OnSuccessErrorPanicAnd404(t *testing.T) {
	r := secEngine()
	for _, target := range []string{"/ok/1", "/nope", "/boom", "/ok/%00", "/ok/1?x=%ff"} {
		w := do(r, target)
		if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Referrer-Policy") != "no-referrer" {
			t.Errorf("%s (%d): headers %v", target, w.Code, w.Header())
		}
	}
	if w := do(r, "/boom"); w.Code != 500 {
		t.Errorf("panic route: %d", w.Code)
	}
}

func TestRejectBadEncoding(t *testing.T) {
	r := secEngine()
	reject := []string{
		"/ok/%00", "/ok/a%00b", "/ok/%c3%28", "/ok/%ff", "/ok/%e2%28%a1", "/ok/%f0%28%8c%28",
		"/files/a/%00/b", "/files/%C0%AF", "/nope%00", "/%00",
		"/ok/1?q=%00", "/ok/1?q=a%00", "/ok/1?%00=1", "/ok/1?q=%ff", "/ok/1?q=%c3%28", "/ok/1?a=1&a=%00",
		"/ok/1?q=%00%00%00", "/ok/1?q=%0", // truncated escape next to... see below
	}
	for _, p := range reject[:len(reject)-1] {
		if w := do(r, p); w.Code != 400 || !strings.Contains(w.Body.String(), "error") {
			t.Errorf("%s: %d %q, want 400 JSON", p, w.Code, w.Body)
		}
	}
	accept := []string{
		"/ok/1", "/ok/caf%C3%A9", "/ok/%E6%97%A5", "/ok/%2500", "/ok/100%25", "/ok/a%20b", "/ok/%F0%9F%98%80",
		"/files/a/b/c", "/ok/1?q=%C3%A9", "/ok/1?q=%2500", "/ok/1?q=a+b", "/ok/1?q=%26%3D", "/ok/1?empty=",
	}
	for _, p := range accept {
		if w := do(r, p); w.Code != 200 {
			t.Errorf("%s: %d, want 200", p, w.Code)
		}
	}
	// Truncated escapes are malformed, not NUL: the stdlib/handlers decide,
	// but it must never be a 5xx.
	if w := do(r, "/ok/1?q=%0"); w.Code >= 500 {
		t.Errorf("truncated escape: %d", w.Code)
	}
}

// ── LoginLimiter ─────────────────────────────────────────────────────────────

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

func newTestLimiter(cfg LoginLimiterConfig) (*LoginLimiter, *clock) {
	c := &clock{t: time.Unix(1_700_000_000, 0)}
	l := NewLoginLimiter(cfg)
	l.now = c.now
	return l, c
}

func TestLoginLimiter_ThresholdWindowAndRetryAfter(t *testing.T) {
	l, c := newTestLimiter(LoginLimiterConfig{})
	for i := 0; i < 10; i++ {
		if w := l.Check("1.1.1.1", "alice"); w != 0 {
			t.Fatalf("blocked after %d failures", i)
		}
		l.Fail("1.1.1.1", "alice")
		c.add(10 * time.Second) // failures at t=0,10,...,90s
	}
	// now = 100s; oldest failure was at 0s -> allowed again at 300s
	w := l.Check("1.1.1.1", "alice")
	if w != 200*time.Second {
		t.Fatalf("wait = %v, want 200s", w)
	}
	c.add(199 * time.Second)
	if l.Check("1.1.1.1", "alice") == 0 {
		t.Errorf("unblocked 1s early")
	}
	c.add(1 * time.Second) // 300s: the oldest failure leaves the window
	if w := l.Check("1.1.1.1", "alice"); w != 0 {
		t.Errorf("still blocked at window end: %v", w)
	}
	// Sliding, not fixed: the 9 other failures still count.
	l.Fail("1.1.1.1", "alice")
	if l.Check("1.1.1.1", "alice") == 0 {
		t.Errorf("window is not sliding: 10 failures in the last 300s but not blocked")
	}
}

func TestLoginLimiter_SuccessResetsPairAndUserButNotIP(t *testing.T) {
	l, _ := newTestLimiter(LoginLimiterConfig{PerPair: 3, PerIP: 5, PerUser: 100})
	acq := func(u string) {
		if l.Acquire("a", u) != 0 {
			t.Fatalf("unexpectedly blocked: %s", u)
		}
	}
	acq("alice")
	acq("alice")
	l.Success("a", "alice") // clears pair+user, cancels its own IP record (IP=1)
	acq("alice")
	acq("alice")
	if l.Check("a", "alice") != 0 {
		t.Errorf("success did not reset the pair counter")
	}
	acq("bob")
	acq("bob") // IP=5: earlier failures of the IP were not wiped
	if l.Check("a", "carol") == 0 {
		t.Errorf("per-IP counter was reset by a success")
	}
}

func TestLoginLimiter_AcquireIsAtomicAndReleaseRefunds(t *testing.T) {
	l, _ := newTestLimiter(LoginLimiterConfig{PerPair: 3})
	var wg sync.WaitGroup
	var mu sync.Mutex
	passed := 0
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Acquire("ip", "alice") == 0 {
				mu.Lock()
				passed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if passed != 3 {
		t.Errorf("%d parallel attempts passed, want exactly 3", passed)
	}
	// Refused attempts are not recorded; Release refunds an attempt.
	l2, _ := newTestLimiter(LoginLimiterConfig{PerPair: 2})
	l2.Acquire("ip", "u")
	l2.Release("ip", "u")
	l2.Acquire("ip", "u")
	if l2.Acquire("ip", "u") != 0 {
		t.Errorf("released attempt still counted")
	}
	if l2.Acquire("ip", "u") == 0 {
		t.Errorf("third attempt should be blocked")
	}
}

func TestLoginLimiter_Independence(t *testing.T) {
	l, _ := newTestLimiter(LoginLimiterConfig{PerPair: 3, PerIP: 6, PerUser: 6})
	for i := 0; i < 3; i++ {
		l.Fail("ip1", "alice")
	}
	if l.Check("ip1", "alice") == 0 {
		t.Fatal("pair not blocked")
	}
	if l.Check("ip2", "alice") != 0 {
		t.Error("other IP blocked by a pair limit")
	}
	if l.Check("ip1", "bob") != 0 {
		t.Error("other user blocked by a pair limit")
	}
	// Username normalisation.
	if l.Check("ip1", "  ALICE ") == 0 {
		t.Error("case/space variants evade the limiter")
	}
	// Per-IP spraying: 6 distinct users.
	for i := 0; i < 6; i++ {
		l.Fail("ip3", fmt.Sprint("u", i))
	}
	if l.Check("ip3", "fresh") == 0 {
		t.Error("spraying not blocked")
	}
	if l.Check("ip4", "fresh") != 0 {
		t.Error("spraying from ip3 blocked ip4")
	}
	// Per-user over many IPs.
	for i := 0; i < 6; i++ {
		l.Fail(fmt.Sprint("ipx", i), "victim")
	}
	if l.Check("ipnew", "victim") == 0 {
		t.Error("distributed guessing not blocked")
	}
	if l.Check("ipnew", "someoneelse") != 0 {
		t.Error("distributed guessing against victim blocked someone else")
	}
}

func TestLoginLimiter_PurgesExpiredEntries(t *testing.T) {
	l, c := newTestLimiter(LoginLimiterConfig{})
	for i := 0; i < 5000; i++ {
		l.Fail(fmt.Sprintf("10.0.%d.%d", i/250, i%250), fmt.Sprint("user", i))
	}
	if l.Size() < 15000 {
		t.Fatalf("size = %d", l.Size())
	}
	c.add(6 * time.Minute)
	// Keys never seen again must still be released by an unrelated call.
	l.Check("other", "other")
	if got := l.Size(); got != 0 {
		t.Errorf("%d entries left after the window", got)
	}
	// Steady state under churn stays bounded by the window's traffic.
	max := 0
	for i := 0; i < 20000; i++ {
		l.Fail(fmt.Sprintf("ip%d", i), fmt.Sprint("u", i))
		c.add(100 * time.Millisecond) // 10 req/s -> 3000 per 5 min window
		if s := l.Size(); s > max {
			max = s
		}
	}
	if max > 3*(3000+800) { // three tables, window + sweep slack
		t.Errorf("table grew to %d entries", max)
	}
}

func TestLoginLimiter_HardCapOnTrackedKeys(t *testing.T) {
	l, _ := newTestLimiter(LoginLimiterConfig{MaxEntries: 100})
	for i := 0; i < 10000; i++ {
		l.Fail(fmt.Sprint("ip", i), fmt.Sprint("u", i))
	}
	if l.Size() > 300 {
		t.Errorf("size %d exceeds 3 x cap", l.Size())
	}
	// An already tracked key keeps being counted even when the table is full.
	for i := 0; i < 10; i++ {
		l.Fail("ip0", "u0")
	}
	if l.Check("ip0", "u0") == 0 {
		t.Error("tracked key lost once the table is full")
	}
}

func TestLoginLimiter_ConcurrentUse(t *testing.T) {
	l := NewLoginLimiter(LoginLimiterConfig{})
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				ip, u := fmt.Sprint("ip", i%7), fmt.Sprint("u", (i+g)%11)
				l.Check(ip, u)
				l.Fail(ip, u)
				if i%50 == 0 {
					l.Success(ip, u)
				}
				l.Size()
			}
		}(g)
	}
	wg.Wait()
}
