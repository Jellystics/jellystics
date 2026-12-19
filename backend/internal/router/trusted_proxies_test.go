package router

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// clientIPFor returns the client IP gin reports for a request that arrives from
// peer carrying the given X-Forwarded-For.
func clientIPFor(t *testing.T, trusted, peer, xff string) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	applyTrustedProxies(r, trusted)
	r.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = peer + ":4321"
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return strings.TrimSpace(w.Body.String())
}

func TestTrustedProxies_ClientIPFollowsDeclaredProxiesOnly(t *testing.T) {
	cases := []struct {
		name, trusted, peer, xff, want string
	}{
		{"no proxy declared: header ignored", "", "10.0.0.5", "1.2.3.4", "10.0.0.5"},
		{"direct client, no header", "", "203.0.113.9", "", "203.0.113.9"},
		{"spoofed header from an arbitrary peer", "", "198.51.100.7", "9.9.9.9", "198.51.100.7"},
		{"declared proxy (CIDR): header believed", "10.0.0.0/8", "10.0.0.5", "1.2.3.4", "1.2.3.4"},
		{"declared proxy (single IP): header believed", "10.0.0.5", "10.0.0.5", "1.2.3.4", "1.2.3.4"},
		{"peer outside the declared proxies: header ignored", "10.0.0.0/8", "198.51.100.7", "1.2.3.4", "198.51.100.7"},
		{"several entries and spaces", " 192.168.1.1 , 10.0.0.0/8 ", "10.0.0.5", "1.2.3.4", "1.2.3.4"},
		{"chain through trusted proxies keeps the first untrusted hop", "10.0.0.0/8", "10.0.0.5", "1.2.3.4, 10.0.0.9", "1.2.3.4"},
		{"client-supplied hop before the real one is not trusted", "10.0.0.0/8", "10.0.0.5", "6.6.6.6, 1.2.3.4", "1.2.3.4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := clientIPFor(t, c.trusted, c.peer, c.xff); got != c.want {
				t.Errorf("ClientIP = %q, want %q", got, c.want)
			}
		})
	}
}

// A value gin cannot parse must not widen trust, and must be visible in the log.
func TestTrustedProxies_InvalidValueTrustsNobodyAndIsLogged(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })

	for _, bad := range []string{"not-an-ip", "10.0.0.0/99", "10.0.0.5, garbage", "*"} {
		buf.Reset()
		if got := clientIPFor(t, bad, "10.0.0.5", "1.2.3.4"); got != "10.0.0.5" {
			t.Errorf("trusted=%q: ClientIP = %q, want the TCP peer 10.0.0.5", bad, got)
		}
		if !strings.Contains(buf.String(), "JELLYSTICS_TRUSTED_PROXIES") {
			t.Errorf("trusted=%q: the invalid value is not logged: %q", bad, buf.String())
		}
	}
}

func TestTrustedProxies_ParsingDropsEmptyEntries(t *testing.T) {
	got := trustedProxies(" , 10.0.0.1 ,, 192.168.0.0/16 , ")
	if len(got) != 2 || got[0] != "10.0.0.1" || got[1] != "192.168.0.0/16" {
		t.Errorf("trustedProxies = %v", got)
	}
	if got := trustedProxies(""); len(got) != 0 || got == nil {
		t.Errorf("empty value must give an empty, non-nil list (nobody trusted): %#v", got)
	}
}
