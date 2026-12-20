package webhook_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	webhooksvc "github.com/Jellystics/Jellystics/internal/service/webhook"
)

func TestValidateURL_Allowed(t *testing.T) {
	for _, u := range []string{
		"http://example.com/hook",
		"https://discord.com/api/webhooks/123/abc_DEF-ghi",
		"HTTP://EXAMPLE.com/",
		"http://example.com:8080/a/b?x=1&y=2#frag",
		"https://example.com:443",
		"http://[2001:db8::1]/hook",
		"http://[2001:db8::1]:8123/api/webhook/x",
		"http://8.8.8.8/",
		// LAN and loopback targets are a product requirement.
		"http://192.168.1.10:8123/api/webhook/abc",
		"http://10.0.0.5/ntfy/topic",
		"http://172.16.0.9:8080/gotify/message",
		"http://127.0.0.1:9000/",
		"http://localhost:9000/",
		"http://[::1]:9000/",
		"http://homeassistant.local:8123/api",
		"http://x",
	} {
		if _, err := webhooksvc.ValidateURL(u); err != nil {
			t.Errorf("ValidateURL(%q) = %v, want accepted", u, err)
		}
	}
}

func TestValidateURL_Forbidden(t *testing.T) {
	cases := map[string]string{
		// exotic schemes
		"file:///etc/passwd":                  "scheme",
		"gopher://127.0.0.1:6379/_PING":       "scheme",
		"ftp://example.com/":                  "scheme",
		"javascript:alert(1)":                 "scheme",
		"data:text/plain,hi":                  "scheme",
		"dict://127.0.0.1:11211/":             "scheme",
		"ldap://example.com/":                 "scheme",
		"ws://example.com/":                   "scheme",
		"jar:http://example.com/!/":           "scheme",
		"//evil.example":                      "scheme",
		"example.com/hook":                    "scheme",
		"":                                    "empty",
		"not a url":                           "chars",
		"http://exa mple.com/":                "chars",
		"http://example.com/\r\nHost: evil":   "chars",
		"http://example.com/\x00":             "chars",
		"http:///path":                        "host",
		"http://":                             "host",
		"http://:8080/":                       "host",
		"https://user:pass@example.com/":      "credentials",
		"http://user@example.com/":            "credentials",
		"http://example.com:99999/":           "port",
		"http://example.com:0/":               "port",
		"http://" + strings.Repeat("a", 2100): "long",
		// metadata / link-local, many spellings
		"http://169.254.169.254/latest/meta-data/": "blocked",
		"http://169.254.0.1/":                      "blocked",
		"http://169.254.255.254:8080/x":            "blocked",
		"https://169.254.169.254/":                 "blocked",
		"http://[fe80::1]/":                        "blocked",
		"http://[fe80::a00:27ff:fe4e:66a1]:80/":    "blocked",
		"http://[febf::1]/":                        "blocked",
		"http://[::ffff:169.254.169.254]/":         "blocked",
		"http://[::ffff:a9fe:a9fe]/":               "blocked",
		"http://[fd00:ec2::254]/latest/meta-data/": "blocked",
		"http://100.100.100.200/latest/meta-data/": "blocked",
		"http://2852039166/":                       "blocked", // decimal
		"http://0xa9fea9fe/":                       "blocked", // hex
		"http://0251.0376.0251.0376/":              "blocked", // octal
		"http://0xA9.0xFE.0xA9.0xFE/":              "blocked", // hex dotted
		"http://169.254.43518/":                    "blocked", // 3 parts
		"http://169.16689662/":                     "blocked", // 2 parts
		"http://0251.254.169.254/":                 "blocked", // mixed
		"http://169.254.169.254./":                 "blocked", // trailing dot
		"http://metadata.google.internal/":         "blocked",
		"http://METADATA.GOOGLE.INTERNAL./":        "blocked",
		"http://metadata.goog/":                    "blocked",
	}
	for u, why := range cases {
		_, err := webhooksvc.ValidateURL(u)
		if err == nil {
			t.Errorf("ValidateURL(%q) accepted (%s)", u, why)
			continue
		}
		if !webhooksvc.IsValidationError(err) {
			t.Errorf("ValidateURL(%q): %v is not a validation error", u, err)
		}
		if why == "blocked" && !errors.Is(err, webhooksvc.ErrBlockedTarget) {
			t.Errorf("ValidateURL(%q): want ErrBlockedTarget, got %v", u, err)
		}
	}
}

func TestIsBlockedIP(t *testing.T) {
	for ip, want := range map[string]bool{
		"169.254.169.254": true, "169.254.0.0": true, "fe80::1": true, "::ffff:169.254.169.254": true,
		"fd00:ec2::254": true, "100.100.100.200": true, "fe80::1%eth0": true,
		"127.0.0.1": false, "::1": false, "10.1.2.3": false, "172.16.5.5": false, "192.168.0.1": false,
		"8.8.8.8": false, "169.253.255.255": false, "100.100.100.201": false, "fd00:ec2::255": false,
		"::ffff:192.168.1.1": false, "2001:db8::1": false,
	} {
		a, err := netip.ParseAddr(ip)
		if err != nil {
			t.Fatalf("parse %q: %v", ip, err)
		}
		if got := webhooksvc.IsBlockedIP(a); got != want {
			t.Errorf("IsBlockedIP(%s) = %v, want %v", ip, got, want)
		}
	}
}

// fakeResolver maps host names to fixed addresses and can be swapped between
// calls to simulate DNS rebinding.
type fakeResolver struct {
	addrs atomic.Value // map[string][]netip.Addr
	calls atomic.Int32
}

func newFakeResolver(m map[string][]string) *fakeResolver {
	r := &fakeResolver{}
	r.set(m)
	return r
}

func (r *fakeResolver) set(m map[string][]string) {
	out := map[string][]netip.Addr{}
	for h, l := range m {
		for _, s := range l {
			out[h] = append(out[h], netip.MustParseAddr(s))
		}
	}
	r.addrs.Store(out)
}

func (r *fakeResolver) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	r.calls.Add(1)
	if a, ok := r.addrs.Load().(map[string][]netip.Addr)[host]; ok {
		return a, nil
	}
	return nil, errors.New("no such host")
}

func TestCheckURL_ResolvedAddress(t *testing.T) {
	svc := webhooksvc.New(nil)
	svc.SetResolver(newFakeResolver(map[string][]string{
		"evil.test":    {"169.254.169.254"},
		"mixed.test":   {"93.184.216.34", "169.254.169.254"},
		"mapped.test":  {"::ffff:169.254.169.254"},
		"v6ll.test":    {"fe80::1"},
		"lan.test":     {"192.168.1.20"},
		"loop.test":    {"127.0.0.1"},
		"public.test":  {"93.184.216.34"},
		"alibaba.test": {"100.100.100.200"},
	}))
	for h, wantErr := range map[string]bool{
		"evil.test": true, "mixed.test": true, "mapped.test": true, "v6ll.test": true, "alibaba.test": true,
		"lan.test": false, "loop.test": false, "public.test": false,
		"unresolvable.test": false, // not an error at creation time; the dial guard still applies
	} {
		err := svc.CheckURL(t.Context(), "http://"+h+"/hook")
		if wantErr && !errors.Is(err, webhooksvc.ErrBlockedTarget) {
			t.Errorf("%s: want ErrBlockedTarget, got %v", h, err)
		}
		if !wantErr && err != nil {
			t.Errorf("%s: unexpected error %v", h, err)
		}
	}
}

func TestSend_TargetResponses(t *testing.T) {
	svc := webhooksvc.New(nil)
	big := strings.Repeat("S3CRET", 500000) // ~3 MB
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{"200", 200, "ok", false},
		{"201", 201, "", false},
		{"204", 204, "", false},
		{"301-no-location", 304, "", false},
		{"400", 400, "bad", true},
		{"401", 401, "unauthorized", true},
		{"404", 404, `{"message":"Unknown Webhook","code":10015}`, true},
		{"429", 429, "slow down", true},
		{"500", 500, "boom", true},
		{"503-huge-body", 503, big, true},
		{"200-huge-body", 200, big, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			res, err := svc.Send(t.Context(), "POST", srv.URL, nil, strings.NewReader(`{}`))
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if res == nil || res.Status != tc.status {
				t.Fatalf("result = %+v, want status %d", res, tc.status)
			}
			if len(res.Snippet) > webhooksvc.MaxResponseSnippet {
				t.Errorf("snippet is %d bytes, cap is %d", len(res.Snippet), webhooksvc.MaxResponseSnippet)
			}
		})
	}
}

func TestSend_HeadersAndMethod(t *testing.T) {
	svc := webhooksvc.New(nil)
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())
		w.WriteHeader(204)
	}))
	defer srv.Close()
	_, err := svc.Send(t.Context(), "PUT", srv.URL, map[string]string{
		"X-Token": "abc", "Bad\r\nName": "x", "X-Inject": "a\r\nEvil: 1",
	}, strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != "PUT" || got.Header.Get("X-Token") != "abc" || got.Header.Get("Content-Type") != "application/json" {
		t.Errorf("request = %s %v", got.Method, got.Header)
	}
	if got.Header.Get("Evil") != "" || got.Header.Get("X-Inject") != "" {
		t.Errorf("header injection reached the target: %v", got.Header)
	}
}

func TestSend_Timeout(t *testing.T) {
	prev := webhooksvc.SendTimeout
	webhooksvc.SendTimeout = 150 * time.Millisecond
	t.Cleanup(func() { webhooksvc.SendTimeout = prev })
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	start := time.Now()
	res, err := webhooksvc.New(nil).Send(t.Context(), "POST", srv.URL, nil, strings.NewReader(`{}`))
	if err == nil || res != nil {
		t.Fatalf("want timeout error, got res=%+v err=%v", res, err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("timeout not bounded: %v", d)
	}
	if strings.Contains(err.Error(), srv.URL) {
		t.Errorf("error leaks the target url: %v", err)
	}
}

func TestSend_SlowBodyIsBounded(t *testing.T) {
	prev := webhooksvc.SendTimeout
	webhooksvc.SendTimeout = 300 * time.Millisecond
	t.Cleanup(func() { webhooksvc.SendTimeout = prev })
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		for i := 0; i < 100 && r.Context().Err() == nil; i++ {
			_, _ = w.Write([]byte("x"))
			w.(http.Flusher).Flush()
			time.Sleep(50 * time.Millisecond)
		}
	}))
	defer srv.Close()
	start := time.Now()
	_, _ = webhooksvc.New(nil).Send(t.Context(), "POST", srv.URL, nil, strings.NewReader(`{}`))
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("slow body not bounded: %v", d)
	}
}

func TestSend_RejectsForbiddenTargetsWithoutConnecting(t *testing.T) {
	svc := webhooksvc.New(nil)
	for _, u := range []string{
		"http://169.254.169.254/latest/meta-data/", "http://[fe80::1]/", "http://[::ffff:169.254.169.254]/",
		"http://2852039166/", "http://0xa9fea9fe/", "file:///etc/passwd", "", "http://user:p@example.com/",
	} {
		res, err := svc.Send(t.Context(), "POST", u, nil, strings.NewReader(`{}`))
		if err == nil || res != nil || !webhooksvc.IsValidationError(err) {
			t.Errorf("Send(%q) = %+v, %v; want validation error", u, res, err)
		}
	}
}

func TestSend_RedirectToForbiddenAddressIsRefused(t *testing.T) {
	for _, loc := range []string{
		"http://169.254.169.254/latest/meta-data/",
		"http://[fe80::1]/",
		"http://[::ffff:169.254.169.254]/",
		"http://2852039166/",
		"file:///etc/passwd",
		"gopher://127.0.0.1:6379/_PING",
	} {
		for _, code := range []int{301, 302, 303, 307, 308} {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, loc, code)
			}))
			res, err := webhooksvc.New(nil).Send(t.Context(), "POST", srv.URL, nil, strings.NewReader(`{}`))
			srv.Close()
			if err == nil {
				t.Errorf("redirect %d to %s followed (res=%+v)", code, loc, res)
			} else if !webhooksvc.IsValidationError(err) {
				t.Errorf("redirect %d to %s: want validation error, got %v", code, loc, err)
			}
		}
	}
}

func TestSend_RedirectToAllowedTargetIsFollowedAndBounded(t *testing.T) {
	var final atomic.Int32
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		final.Add(1)
		w.WriteHeader(204)
	}))
	defer dst.Close()
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, dst.URL+"/landed", http.StatusFound)
	}))
	defer src.Close()
	if _, err := webhooksvc.New(nil).Send(t.Context(), "POST", src.URL, nil, strings.NewReader(`{}`)); err != nil {
		t.Fatalf("redirect to a loopback target: %v", err)
	}
	if final.Load() != 1 {
		t.Errorf("redirect target hits = %d, want 1", final.Load())
	}

	var loop *httptest.Server
	loop = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, loop.URL+"/again", http.StatusFound)
	}))
	defer loop.Close()
	if _, err := webhooksvc.New(nil).Send(t.Context(), "POST", loop.URL, nil, strings.NewReader(`{}`)); err == nil {
		t.Error("redirect loop must fail")
	}
}

// DNS rebinding: the name passes the creation-time check (public/LAN address)
// but resolves to the metadata address when the request is actually sent.
func TestSend_DNSRebindingIsBlockedAtConnectTime(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(204)
	}))
	defer srv.Close()
	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]
	target := "http://rebind.test:" + port + "/hook"

	res := newFakeResolver(map[string][]string{"rebind.test": {"127.0.0.1"}})
	svc := webhooksvc.New(nil)
	svc.SetResolver(res)

	if err := svc.CheckURL(t.Context(), target); err != nil {
		t.Fatalf("creation-time check: %v", err)
	}
	if _, err := svc.Send(t.Context(), "POST", target, nil, strings.NewReader(`{}`)); err != nil {
		t.Fatalf("first send (loopback answer): %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d, want 1", hits.Load())
	}

	// The attacker flips the record.
	res.set(map[string][]string{"rebind.test": {"169.254.169.254"}})
	if _, err := svc.Send(t.Context(), "POST", target, nil, strings.NewReader(`{}`)); !errors.Is(err, webhooksvc.ErrBlockedTarget) {
		t.Fatalf("rebound send: want ErrBlockedTarget, got %v", err)
	}
	// Round-robin answer containing one bad address is refused as a whole.
	res.set(map[string][]string{"rebind.test": {"127.0.0.1", "169.254.169.254"}})
	if _, err := svc.Send(t.Context(), "POST", target, nil, strings.NewReader(`{}`)); !errors.Is(err, webhooksvc.ErrBlockedTarget) {
		t.Fatalf("mixed answer: want ErrBlockedTarget, got %v", err)
	}
	if hits.Load() != 1 {
		t.Errorf("target reached after rebinding: hits = %d", hits.Load())
	}
}

// A redirect to a *host name* that resolves to a forbidden address is stopped
// by the dial guard (the literal-IP check cannot see it).
func TestSend_RedirectToNameResolvingToForbiddenIP(t *testing.T) {
	res := newFakeResolver(map[string][]string{"meta.test": {"169.254.169.254"}})
	svc := webhooksvc.New(nil)
	svc.SetResolver(res)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://meta.test/latest/meta-data/", http.StatusFound)
	}))
	defer srv.Close()
	if _, err := svc.Send(t.Context(), "POST", srv.URL, nil, strings.NewReader(`{}`)); !errors.Is(err, webhooksvc.ErrBlockedTarget) {
		t.Fatalf("want ErrBlockedTarget, got %v", err)
	}
}

func TestSend_ErrorDoesNotEchoSecretURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL + "/api/webhooks/123/TOKEN-SECRET"
	srv.Close() // connection refused
	_, err := webhooksvc.New(nil).Send(t.Context(), "POST", url, nil, strings.NewReader(`{}`))
	if err == nil {
		t.Fatal("want connection error")
	}
	if strings.Contains(err.Error(), "TOKEN-SECRET") {
		t.Errorf("error leaks the webhook token: %v", err)
	}
}

type modelsWebhook = models.Webhook

func TestValidate_Definition(t *testing.T) {
	svc := webhooksvc.New(nil)
	ok := func() *modelsWebhook {
		return &modelsWebhook{Name: "n", TriggerType: "event", Url: "http://192.168.1.2/x", Method: "POST"}
	}
	if err := svc.Validate(t.Context(), ok()); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	for name, mut := range map[string]func(*modelsWebhook){
		"empty name":      func(w *modelsWebhook) { w.Name = "  " },
		"long name":       func(w *modelsWebhook) { w.Name = strings.Repeat("n", 256) },
		"no trigger":      func(w *modelsWebhook) { w.TriggerType = "" },
		"bad method":      func(w *modelsWebhook) { w.Method = "GET\r\nX: y" },
		"retries < 0":     func(w *modelsWebhook) { w.MaxRetries = -1 },
		"retries huge":    func(w *modelsWebhook) { w.MaxRetries = 1 << 40 },
		"nul in name":     func(w *modelsWebhook) { w.Name = "a\x00b" },
		"nul in headers":  func(w *modelsWebhook) { w.Headers = []byte(`{"X":"a\u0000b"}`) },
		"headers string":  func(w *modelsWebhook) { w.Headers = []byte(`"x"`) },
		"header crlf":     func(w *modelsWebhook) { w.Headers = []byte(`{"X":"a\r\nInjected: 1"}`) },
		"payload array":   func(w *modelsWebhook) { w.Payload = []byte(`[1]`) },
		"events not list": func(w *modelsWebhook) { w.DiscordEvents = []byte(`{"a":1}`) },
		"metadata url":    func(w *modelsWebhook) { w.Url = "http://169.254.169.254/" },
	} {
		w := ok()
		mut(w)
		if err := svc.Validate(t.Context(), w); err == nil || !webhooksvc.IsValidationError(err) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}
