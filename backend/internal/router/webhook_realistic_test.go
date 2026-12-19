package router

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestRealistic_Security_WebhookSSRFThroughTheAPI(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	for _, u := range []string{
		"http://169.254.169.254/latest/meta-data/", "http://[fe80::1]/", "http://[::ffff:169.254.169.254]/",
		"http://2852039166/", "http://0xa9fea9fe/", "http://0251.0376.0251.0376/", "http://100.100.100.200/",
	} {
		w, _ := e.createWebhook(t, tok, u)
		if w.Code != 400 {
			t.Errorf("create %q: %d %.120s, want 400", u, w.Code, w.Body)
		}
	}
	// A redirecting target cannot be used to reach the metadata address.
	redir := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
	})
	_, id := e.createWebhook(t, tok, redir.URL)
	if w := e.req("POST", fmt.Sprintf("/webhooks/%d/test", id), "", bearer(tok)); w.Code != 400 {
		t.Errorf("redirect to metadata: %d %.120s, want 400", w.Code, w.Body)
	}
	// LAN / loopback targets stay allowed.
	ok := newRSUpstream(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	if w, _ := e.createWebhook(t, tok, ok.URL); w.Code != 201 {
		t.Errorf("loopback target refused: %d %s", w.Code, w.Body)
	}
	if w, _ := e.createWebhook(t, tok, "http://192.168.1.50:8123/api/webhook/x"); w.Code != 201 {
		t.Errorf("RFC1918 target refused: %d %s", w.Code, w.Body)
	}
}

func TestRealistic_Security_WebhookErrorsNeverLeakSQL(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	_, id := e.createWebhook(t, tok, "http://192.168.1.1/h")
	for _, c := range []struct{ m, p, b string }{
		{"PUT", fmt.Sprintf("/webhooks/%d", id), `{}`},
		{"PUT", fmt.Sprintf("/webhooks/%d", id), `null`},
		{"PUT", fmt.Sprintf("/webhooks/%d", id), `{"url":"file:///x"}`},
		{"PUT", "/webhooks/99999999999999999999", `{"name":"x"}`},
		{"DELETE", "/webhooks/99999999999999999999", ""},
		{"DELETE", "/webhooks/%00", ""},
		{"POST", "/webhooks/", `{"name":"a\u0000b","url":"http://x","trigger_type":"event"}`},
		{"POST", "/webhooks/", `{"url":"http://x"}`},
	} {
		w := e.req(c.m, c.p, c.b, bearer(tok))
		if w.Code != 400 && w.Code != 404 {
			t.Errorf("%s %s %s: %d, want 400/404", c.m, c.p, c.b, w.Code)
		}
		for _, s := range []string{"SQLSTATE", "pq:", "null value in column", "violates", "constraint"} {
			if strings.Contains(w.Body.String(), s) {
				t.Errorf("%s %s %s leaks %q: %.150s", c.m, c.p, c.b, s, w.Body)
			}
		}
	}
	// {"name":"x"} is a valid partial update.
	if w := e.req("PUT", fmt.Sprintf("/webhooks/%d", id), `{"name":"x"}`, bearer(tok)); w.Code != 200 {
		t.Errorf("partial update: %d %s", w.Code, w.Body)
	}
}
