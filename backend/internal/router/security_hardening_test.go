package router

// Tests of the "security hardening" batch: NUL / invalid UTF-8 rejection,
// security headers, login throttling, image-proxy confinement and the
// constant-time /metrics key check. They are written from the expected
// behaviour and run against the whole router (router.New).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
)

var routeParam = regexp.MustCompile(`[:*][A-Za-z0-9_]+`)

// ── NUL / invalid UTF-8 on every route ───────────────────────────────────────

func TestHardening_BadEncodingRejectedOnEveryRoute(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	routes := e.r.Routes()
	if len(routes) < 50 {
		t.Fatalf("only %d routes registered", len(routes))
	}
	bad := []string{"%00", "a%00b", "%c3%28", "%ff", "%e2%28%a1", "x%00"}
	for _, rt := range routes {
		for _, v := range bad {
			// bad value in every path parameter
			p := routeParam.ReplaceAllString(rt.Path, "x"+v)
			if p == rt.Path { // no parameter: bad value in the query string instead
				p += "?q=" + v
			}
			for _, auth := range []map[string]string{nil, bearer(tok)} {
				w := e.req(rt.Method, p, "", auth)
				if w.Code != 400 {
					t.Errorf("%s %s (auth=%v): %d, want 400 %.80s", rt.Method, p, auth != nil, w.Code, w.Body)
				}
			}
			// bad value in the query string of any route (key and value)
			for _, q := range []string{"?q=" + v, "?" + v + "=1", "?a=1&b=" + v} {
				base := routeParam.ReplaceAllString(rt.Path, "ok")
				if w := e.req(rt.Method, base+q, "", bearer(tok)); w.Code != 400 {
					t.Errorf("%s %s%s: %d, want 400", rt.Method, base, q, w.Code)
				}
			}
		}
	}
}

func TestHardening_BadEncodingBodyIsJSONAndNoHandlerRuns(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	w := e.req("GET", "/api/v2/users/%00", "", bearer(tok))
	if w.Code != 400 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("got %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	if strings.Contains(w.Body.String(), "SQLSTATE") || strings.Contains(w.Body.String(), "\x00") {
		t.Errorf("body leaks details: %q", w.Body)
	}
	// An unauthenticated caller gets the 400 too (it runs before auth), and a
	// POST with a valid body but a NUL in the path never reaches the handler.
	var before int64
	e.db.Raw(`SELECT count(*) FROM webhooks`).Scan(&before)
	e.req("POST", "/webhooks/%00", `{"name":"n","url":"http://x","trigger_type":"event"}`, bearer(tok))
	var after int64
	e.db.Raw(`SELECT count(*) FROM webhooks`).Scan(&after)
	if before != after {
		t.Errorf("a rejected request changed state")
	}
}

// Legitimate, hostile-looking but valid input is still served.
func TestHardening_EscapedButValidInputStillWorks(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	for _, p := range []string{
		"/api/v2/search?q=caf%C3%A9",                   // valid UTF-8
		"/api/v2/search?q=%E6%97%A5%E6%9C%AC%E8%AA%9E", // CJK
		"/api/v2/search?q=100%25",                      // literal percent
		"/api/v2/search?q=%2500",                       // literal "%00" text
		"/api/v2/users/%2500",
		"/api/v2/search?q=a+b%26c",
	} {
		if w := e.req("GET", p, "", bearer(tok)); w.Code >= 500 {
			t.Errorf("GET %s: %d", p, w.Code)
		}
	}
	// %2500 and double-encoded forms are literal text: never a 5xx, on any route.
	for _, rt := range e.r.Routes() {
		p := routeParam.ReplaceAllString(rt.Path, "x%2500y")
		if p == rt.Path {
			p += "?q=%2500"
		}
		if w := e.req(rt.Method, p, "", bearer(tok)); w.Code >= 500 {
			t.Errorf("%s %s: %d %.80s", rt.Method, p, w.Code, w.Body)
		}
	}
}

// ── security headers ─────────────────────────────────────────────────────────

func TestHardening_SecurityHeadersOnEveryResponse(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	check := func(what string, w *httptest.ResponseRecorder) {
		t.Helper()
		if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s (%d): X-Content-Type-Options = %q", what, w.Code, got)
		}
		if got := w.Header().Get("Referrer-Policy"); got != "no-referrer" {
			t.Errorf("%s (%d): Referrer-Policy = %q", what, w.Code, got)
		}
	}
	for _, rt := range e.r.Routes() {
		p := routeParam.ReplaceAllString(rt.Path, "ok")
		check("anon "+rt.Method+" "+p, e.req(rt.Method, p, "", nil))
		check("authed "+rt.Method+" "+p, e.req(rt.Method, p, "", bearer(tok)))
		check("bad-enc "+rt.Method+" "+p, e.req(rt.Method, p+"?q=%00", "", nil))
	}
	check("404", e.req("GET", "/definitely/not/here", "", nil))
	check("405", e.req("PATCH", "/api/getconfig", "", bearer(tok)))
	check("401", e.req("GET", "/api/getconfig", "", nil))
	check("401 forged", e.req("GET", "/api/getconfig", "", bearer("forged")))
	check("bad JSON 400", e.req("POST", "/auth/jellyfin-login", "{not json", nil))
	check("CORS preflight", e.req("OPTIONS", "/api/getconfig", "", map[string]string{"Origin": "https://x"}))
	check("proxy 404", e.req("GET", "/proxy/nothing", "", nil))
	check("metrics 401", e.req("GET", "/metrics", "", nil))
	check("isConfigured", e.req("GET", "/auth/isConfigured", "", nil))
}

// ── login throttling ─────────────────────────────────────────────────────────

func (e *rsEnv) loginAs(ip, user, pw string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/auth/jellyfin-login",
		strings.NewReader(fmt.Sprintf(`{"username":%q,"password":%q}`, user, pw)))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = ip + ":40000"
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w
}

func (e *rsEnv) upstreamAuthCalls() int {
	e.jf.mu.Lock()
	defer e.jf.mu.Unlock()
	return len(e.jf.authHeader)
}

func TestHardening_LoginThrottleThresholdAndRetryAfter(t *testing.T) {
	e := newRSEnv(t)
	for i := 1; i <= 10; i++ {
		if w := e.loginAs("198.51.100.1", "alice", "bad", nil); w.Code != 401 {
			t.Fatalf("failure #%d answered %d, want 401 (throttled too early)", i, w.Code)
		}
	}
	calls := e.upstreamAuthCalls()
	w := e.loginAs("198.51.100.1", "alice", "bad", nil)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("11th attempt: %d, want 429", w.Code)
	}
	ra, err := strconv.Atoi(w.Header().Get("Retry-After"))
	if err != nil || ra < 1 || ra > 300+1 {
		t.Errorf("Retry-After = %q", w.Header().Get("Retry-After"))
	}
	// Even the correct password is refused while throttled, without any
	// upstream Jellyfin call.
	if w := e.loginAs("198.51.100.1", "alice", rsPassword, nil); w.Code != 429 {
		t.Errorf("correct password while throttled: %d", w.Code)
	}
	if e.upstreamAuthCalls() != calls {
		t.Errorf("throttled attempts reached Jellyfin")
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("429 lacks security headers")
	}
}

func TestHardening_LoginSuccessResetsCounter(t *testing.T) {
	e := newRSEnv(t)
	for round := 0; round < 3; round++ {
		for i := 0; i < 9; i++ {
			if w := e.loginAs("198.51.100.2", "alice", "bad", nil); w.Code != 401 {
				t.Fatalf("round %d fail #%d: %d", round, i, w.Code)
			}
		}
		if w := e.loginAs("198.51.100.2", "alice", rsPassword, nil); w.Code != 200 {
			t.Fatalf("round %d success: %d", round, w.Code)
		}
	}
}

func TestHardening_LoginIPsAndUsersAreIndependent(t *testing.T) {
	e := newRSEnv(t)
	for i := 0; i < 11; i++ {
		e.loginAs("198.51.100.3", "alice", "bad", nil)
	}
	if w := e.loginAs("198.51.100.3", "alice", "bad", nil); w.Code != 429 {
		t.Fatalf("alice@A not throttled: %d", w.Code)
	}
	// Another IP: still free to try (and to log in).
	if w := e.loginAs("198.51.100.4", "alice", rsPassword, nil); w.Code != 200 {
		t.Errorf("alice from another IP: %d", w.Code)
	}
	// Another user from the throttled IP, correct password: not blocked.
	if w := e.loginAs("198.51.100.3", "bob", rsPassword, nil); w.Code != 403 {
		t.Errorf("bob's correct password from the throttled IP: (non-admin bob: 403 = not throttled) %d", w.Code)
	}
}

func TestHardening_LoginUsernameCaseAndSpacesDoNotEvadeThrottle(t *testing.T) {
	e := newRSEnv(t)
	names := []string{"alice", "ALICE", "Alice", " alice", "alice ", "aLiCe"}
	for i := 0; i < 11; i++ {
		e.loginAs("198.51.100.5", names[i%len(names)], "bad", nil)
	}
	if w := e.loginAs("198.51.100.5", "ALICE ", "bad", nil); w.Code != 429 {
		t.Errorf("case/space variants evaded the limiter: %d", w.Code)
	}
}

func TestHardening_LoginForwardedForIsNotTrusted(t *testing.T) {
	e := newRSEnv(t)
	// A client rotating X-Forwarded-For / X-Real-IP must not get a fresh budget.
	for i := 0; i < 10; i++ {
		e.loginAs("198.51.100.6", "alice", "bad", map[string]string{
			"X-Forwarded-For": fmt.Sprintf("10.9.8.%d", i), "X-Real-IP": fmt.Sprintf("10.7.7.%d", i)})
	}
	if w := e.loginAs("198.51.100.6", "alice", "bad", map[string]string{"X-Forwarded-For": "203.0.113.77"}); w.Code != 429 {
		t.Errorf("spoofed X-Forwarded-For gave a fresh budget: %d", w.Code)
	}
	// And a victim cannot be framed through a forged header either: an
	// attacker claiming to be the victim's IP burns only its own budget.
	for i := 0; i < 12; i++ {
		e.loginAs("198.51.100.7", "bob", "bad", map[string]string{"X-Forwarded-For": "198.51.100.99"})
	}
	if w := e.loginAs("198.51.100.99", "bob", rsPassword, nil); w.Code != 403 {
		t.Errorf("victim IP throttled through a forged header: (non-admin bob: 403 = not throttled) %d", w.Code)
	}
}

func TestHardening_LoginPasswordSprayingAndDistributedGuessing(t *testing.T) {
	e := newRSEnv(t)
	// One IP spraying many usernames hits the per-IP limit.
	for i := 0; i < 50; i++ {
		e.loginAs("198.51.100.8", fmt.Sprintf("user%d", i), "bad", nil)
	}
	if w := e.loginAs("198.51.100.8", "user-new", "bad", nil); w.Code != 429 {
		t.Errorf("spraying not throttled: %d", w.Code)
	}
	// Many IPs guessing one account hit the per-username limit...
	for i := 0; i < 50; i++ {
		e.loginAs(fmt.Sprintf("203.0.113.%d", i+1), "alice", "bad", nil)
	}
	if w := e.loginAs("203.0.113.200", "alice", "bad", nil); w.Code != 429 {
		t.Errorf("distributed guessing not throttled: %d", w.Code)
	}
	// ...but only that account.
	if w := e.loginAs("203.0.113.200", "bob", rsPassword, nil); w.Code != 403 {
		t.Errorf("another account affected: %d", w.Code)
	}
}

func TestHardening_LoginUnreachableJellyfinIsNotCountedAsFailure(t *testing.T) {
	e := newRSEnv(t)
	e.jf.Close()
	for i := 0; i < 15; i++ {
		if w := e.loginAs("198.51.100.9", "alice", rsPassword, nil); w.Code == 429 {
			t.Fatalf("outage counted against the user at attempt %d", i)
		}
	}
}

func TestHardening_LoginThrottleUnderConcurrency(t *testing.T) {
	e := newRSEnv(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[int]int{}
	for i := 0; i < 60; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			w := e.loginAs("198.51.100.10", "alice", "bad", nil)
			mu.Lock()
			codes[w.Code]++
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	if codes[200] != 0 || codes[401] == 0 || codes[429] == 0 {
		t.Errorf("codes = %v", codes)
	}
	// The attempt is recorded before the upstream call: no overshoot.
	if codes[401] != 10 || codes[429] != 50 {
		t.Errorf("codes = %v", codes)
	}
}

// ── image proxy ──────────────────────────────────────────────────────────────

func (e *rsEnv) getImage() *httptest.ResponseRecorder {
	return e.req("GET", "/proxy/Items/Images/Primary?id="+rsItem, "", nil)
}

func TestHardening_ProxyRefusesRedirectsOutsideTheOrigin(t *testing.T) {
	cases := map[string]func(other *rsUpstream) string{
		"other port": func(o *rsUpstream) string { return o.URL + "/steal" },
		"other host": func(o *rsUpstream) string {
			return strings.Replace(o.URL, "127.0.0.1", "localhost", 1) + "/steal"
		},
		"https": func(o *rsUpstream) string { return strings.Replace(o.URL, "http://", "https://", 1) + "/steal" },
		"ip6": func(o *rsUpstream) string {
			return "http://[::1]:" + o.URL[strings.LastIndex(o.URL, ":")+1:] + "/steal"
		},
		"userinfo": func(o *rsUpstream) string { return strings.Replace(o.URL, "http://", "http://u:p@", 1) + "/steal" },
	}
	for name, target := range cases {
		t.Run(name, func(t *testing.T) {
			e := newRSEnv(t)
			var mu sync.Mutex
			var got []string
			other := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				got = append(got, r.Header.Get("Authorization"))
				mu.Unlock()
				w.Header().Set("Content-Type", "image/png")
				w.Write([]byte("\x89PNG\r\n\x1a\n"))
			})
			for _, code := range []int{301, 302, 303, 307, 308} {
				up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, target(other), code)
				})
				e.pointJellyfinAt(t, up.URL)
				w := e.getImage()
				if w.Code != 502 {
					t.Errorf("%d redirect: status %d, want 502", code, w.Code)
				}
				if w.Header().Get("Location") != "" {
					t.Errorf("Location relayed to the browser")
				}
			}
			mu.Lock()
			defer mu.Unlock()
			if len(got) != 0 {
				t.Errorf("redirect target was contacted (Authorization %q)", got)
			}
		})
	}
}

func TestHardening_ProxyFollowsOnlySameOriginRedirectsAndBoundsThem(t *testing.T) {
	e := newRSEnv(t)
	var hits int
	var mu sync.Mutex
	up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		switch r.URL.Path {
		case "/loop":
			http.Redirect(w, r, "/loop", 302)
		case "/moved":
			w.Header().Set("Content-Type", "image/png")
			w.Write([]byte("\x89PNG\r\n\x1a\nxx"))
		default:
			if strings.HasSuffix(r.URL.Path, "/Images/Primary") && r.URL.Query().Get("tag") == "loop" {
				http.Redirect(w, r, "/loop", 302)
				return
			}
			http.Redirect(w, r, "/moved", 302)
		}
	})
	e.pointJellyfinAt(t, up.URL)
	if w := e.getImage(); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("same-origin redirect: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	hits = 0
	if w := e.req("GET", "/proxy/Items/Images/Primary?id="+rsItem+"&tag=loop", "", nil); w.Code != 502 {
		t.Errorf("redirect loop: %d", w.Code)
	}
	if hits > 6 {
		t.Errorf("redirect loop followed %d times", hits)
	}
}

func TestHardening_ProxyContentTypeAllowList(t *testing.T) {
	png := "\x89PNG\r\n\x1a\n" + strings.Repeat("x", 32)
	type tc struct {
		ct, body string
		want     int
	}
	cases := []tc{
		{"image/png", png, 200}, {"image/jpeg", "\xff\xd8\xff\xe0" + png, 200}, {"image/webp", "RIFF\x00\x00\x00\x00WEBPVP8 ", 200},
		{"image/gif", "GIF89a" + png, 200}, {"image/avif", "\x00\x00\x00\x1cftypavif" + png, 200},
		{"IMAGE/PNG", png, 200}, {"image/png; charset=binary", png, 200},
		{"text/html", "<script>alert(1)</script>", 415},
		{"text/html; charset=utf-8", "<html>", 415},
		{"image/svg+xml", `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`, 415},
		{"image/svg+xml; charset=utf-8", "<svg/>", 415},
		{"application/xhtml+xml", "<html/>", 415}, {"text/xml", "<a/>", 415}, {"application/xml", "<a/>", 415},
		{"application/javascript", "alert(1)", 415}, {"text/javascript", "alert(1)", 415},
		{"application/json", "{}", 415}, {"text/plain", "hello", 415},
		{"application/octet-stream", png, 415}, {"application/pdf", "%PDF-1.4", 415},
		{"image/x-icon", png, 415}, {"image/bmp", png, 415}, {"image/tiff", png, 415},
		{"image/", png, 415}, {"image", png, 415}, {"", png, 415}, {"image/png image/svg+xml", png, 415},
		{"image/pngx", png, 415}, {"xximage/png", png, 415}, {"multipart/x-mixed-replace", png, 415},
		// declared as an image but the bytes are a document
		{"image/png", "<!DOCTYPE html><html><script>alert(1)</script>", 415},
		{"image/jpeg", "  <html><body onload=alert(1)>", 415},
		{"image/gif", "<?xml version='1.0'?><svg/>", 415},
	}
	e := newRSEnv(t)
	var c tc
	up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		if c.ct != "" {
			w.Header()["Content-Type"] = []string{c.ct}
		} else {
			w.Header()["Content-Type"] = nil // no Content-Type at all
		}
		w.Write([]byte(c.body))
	})
	e.pointJellyfinAt(t, up.URL)
	for i, cc := range cases {
		c = cc
		w := e.getImage()
		name := fmt.Sprintf("#%d %q", i, c.ct)
		if w.Code != c.want {
			t.Errorf("%s: status %d, want %d", name, w.Code, c.want)
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: no nosniff", name)
		}
		if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "sandbox") {
			t.Errorf("%s: CSP = %q", name, csp)
		}
		if c.want != 200 && (w.Body.Len() != 0 || strings.Contains(w.Header().Get("Content-Type"), "html")) {
			t.Errorf("%s: refused response still carries upstream content: %q %q", name, w.Header().Get("Content-Type"), w.Body)
		}
		if c.want == 200 && (!strings.HasPrefix(w.Header().Get("Content-Type"), "image/") || w.Body.String() != c.body) {
			t.Errorf("%s: relayed %q %d bytes", name, w.Header().Get("Content-Type"), w.Body.Len())
		}
	}
}

func TestHardening_ProxySizeLimit(t *testing.T) {
	big := bytes.Repeat([]byte{0x89}, 17<<20)
	for _, tc := range []struct {
		name  string
		write func(w http.ResponseWriter)
	}{
		{"declared length", func(w http.ResponseWriter) {
			w.Header().Set("Content-Length", strconv.Itoa(len(big)))
			w.Write(big)
		}},
		{"chunked, no length", func(w http.ResponseWriter) {
			w.(http.Flusher).Flush()
			w.Write(big)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newRSEnv(t)
			up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "image/png")
				tc.write(w)
			})
			e.pointJellyfinAt(t, up.URL)
			w := e.getImage()
			if w.Code != 502 || w.Body.Len() != 0 {
				t.Errorf("oversized image: %d, %d body bytes", w.Code, w.Body.Len())
			}
		})
	}
	// A big-but-allowed image (8 MiB) still passes.
	e := newRSEnv(t)
	ok := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{1}, 8<<20)...)
	up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(ok)
	})
	e.pointJellyfinAt(t, up.URL)
	if w := e.getImage(); w.Code != 200 || w.Body.Len() != len(ok) {
		t.Errorf("8 MiB image: %d, %d bytes", w.Code, w.Body.Len())
	}
}

func TestHardening_ProxyDoesNotRelayDangerousUpstreamHeaders(t *testing.T) {
	e := newRSEnv(t)
	up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Type", "image/png")
		h.Add("Set-Cookie", "session=evil; Path=/")
		h.Set("Content-Disposition", "attachment; filename=evil.html")
		h.Set("Content-Security-Policy", "default-src *")
		h.Set("X-Content-Type-Options", "")
		h.Set("Access-Control-Allow-Origin", "https://evil.example")
		h.Set("Access-Control-Allow-Credentials", "true")
		h.Set("Refresh", "0; url=https://evil.example")
		h.Set("Link", "<https://evil.example>; rel=preload")
		h.Set("X-Evil", "1")
		h.Set("Cache-Control", "public, max-age=60")
		h.Set("ETag", `"abc"`)
		w.Write([]byte("\x89PNG\r\n\x1a\n"))
	})
	e.pointJellyfinAt(t, up.URL)
	w := e.getImage()
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	for _, h := range []string{"Set-Cookie", "Content-Disposition", "Refresh", "Link", "X-Evil", "Access-Control-Allow-Credentials"} {
		if v := w.Header().Get(h); v != "" {
			t.Errorf("%s relayed: %q", h, v)
		}
	}
	if v := w.Header().Get("Access-Control-Allow-Origin"); v == "https://evil.example" {
		t.Errorf("upstream CORS header relayed")
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("our protective headers overridden: %v", w.Header())
	}
	if w.Header().Get("Cache-Control") != "public, max-age=60" || w.Header().Get("ETag") != `"abc"` {
		t.Errorf("caching headers dropped: %v", w.Header())
	}
}

func TestHardening_ProxyUpstreamErrorsNeverRelayBodies(t *testing.T) {
	for _, code := range []int{400, 401, 403, 404, 500, 503} {
		e := newRSEnv(t)
		code := code
		up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.Header().Set("Set-Cookie", "a=b")
			w.WriteHeader(code)
			w.Write([]byte("<script>alert(1)</script> JFKEY-SECRET-ABCDEF123456"))
		})
		e.pointJellyfinAt(t, up.URL)
		w := e.getImage()
		if w.Code != code || w.Body.Len() != 0 || w.Header().Get("Set-Cookie") != "" || w.Header().Get("Content-Type") != "" {
			t.Errorf("upstream %d: got %d %q ct=%q", code, w.Code, w.Body, w.Header().Get("Content-Type"))
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("upstream %d: no nosniff", code)
		}
	}
}

func TestHardening_ProxyUpstreamDownIs502(t *testing.T) {
	e := newRSEnv(t)
	up := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {})
	e.pointJellyfinAt(t, up.URL)
	up.Close()
	if w := e.getImage(); w.Code != 502 {
		t.Errorf("upstream down: %d", w.Code)
	}
}

// ── /metrics key comparison ──────────────────────────────────────────────────

func saveKeys(t *testing.T, keys ...string) *gin.Engine {
	t.Helper()
	repos, r := metricsRouter(t)
	var ks []map[string]string
	for i, k := range keys {
		ks = append(ks, map[string]string{"key": k, "name": fmt.Sprint("k", i)})
	}
	raw, _ := json.Marshal(ks)
	cfg, err := repos.Config.Get(context.Background())
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	cfg.ApiKeys = datatypes.JSON(raw)
	if err := repos.Config.Save(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestHardening_MetricsKeyComparison(t *testing.T) {
	const key = "abcdefghijklmnop"
	r := saveKeys(t, "other-key-0001", key, "third")
	for name, tc := range map[string]struct {
		hdr  string
		want int
	}{
		"right key":                {"Bearer " + key, 200},
		"first of several":         {"Bearer other-key-0001", 200},
		"last of several":          {"Bearer third", 200},
		"same length, 1 differs":   {"Bearer abcdefghijklmnoq", 401},
		"same length, 1st differs": {"Bearer zbcdefghijklmnop", 401},
		"shorter prefix":           {"Bearer abcdefghijklmno", 401},
		"longer (key + junk)":      {"Bearer " + key + "x", 401},
		"much longer":              {"Bearer " + strings.Repeat("a", 100000), 401},
		"empty token":              {"Bearer ", 401},
		"only spaces":              {"Bearer  ", 401},
		"leading space":            {"Bearer  " + key, 401},
		"trailing space":           {"Bearer " + key + " ", 401},
		"wrong case key":           {"Bearer ABCDEFGHIJKLMNOP", 401},
		"lowercase scheme":         {"bearer " + key, 401},
		"basic scheme":             {"Basic " + key, 401},
		"no header":                {"", 401},
		"NUL":                      {"Bearer " + key + "\x00", 401},
	} {
		if got := doMetrics(t, r, tc.hdr); got != tc.want {
			t.Errorf("%s: %d, want %d", name, got, tc.want)
		}
	}
	// Several Authorization headers: only the first is looked at, and a wrong
	// first one must not be rescued by a right second one being merged.
	req := httptest.NewRequest("GET", "/metrics", nil)
	req.Header.Add("Authorization", "Bearer wrong")
	req.Header.Add("Authorization", "Bearer "+key)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Errorf("wrong then right header: %d", w.Code)
	}
	if w.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Errorf("WWW-Authenticate missing")
	}
}

func TestHardening_MetricsEmptyStoredKeyNeverMatches(t *testing.T) {
	r := saveKeys(t, "", "real-key-1234")
	for _, h := range []string{"Bearer ", "Bearer", "Bearer  ", ""} {
		if got := doMetrics(t, r, h); got != 401 {
			t.Errorf("%q with an empty stored key: %d", h, got)
		}
	}
	if got := doMetrics(t, r, "Bearer real-key-1234"); got != 200 {
		t.Errorf("real key: %d", got)
	}
}
