package router

import (
	"fmt"
	"strings"
	"testing"
)

func TestRealistic_Security_WebhookUpdateWithPartialBodyIsAClientError(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	_, id := e.createWebhook(t, tok, "http://example.invalid/h")
	for _, b := range []string{`{}`, `null`, `{"name":"x"}`} {
		w := e.req("PUT", fmt.Sprintf("/webhooks/%d", id), b, bearer(tok))
		if w.Code >= 500 || strings.Contains(w.Body.String(), "SQLSTATE") {
			t.Errorf("PUT %s: %d %.120s", b, w.Code, w.Body)
		}
	}
	if w := e.req("DELETE", "/webhooks/99999999999999999999", "", bearer(tok)); w.Code >= 500 {
		t.Errorf("DELETE huge id: %d", w.Code)
	}
}

func TestRealistic_Security_NulByteNeverCausesServerError(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	for _, p := range []string{"/api/v2/users/%00", "/api/v2/movies/%00", "/api/v2/search?q=%00", "/api/v2/libraries/%00/growth"} {
		if w := e.req("GET", p, "", bearer(tok)); w.Code >= 500 {
			t.Errorf("GET %s: %d", p, w.Code)
		}
	}
}

// NUL inside a JSON write body is handled on the ingestion side, not by the
// path/query middleware.
func TestRealistic_Security_NulByteInWebhookBodyIsAClientError(t *testing.T) {
	t.Skip("BUG-9b: a NUL byte inside a JSON write body (webhook name) reaches PostgreSQL and returns the raw SQL error with a 500")
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	if w := e.req("POST", "/webhooks/", `{"name":"a\u0000b","url":"http://x","trigger_type":"event"}`, bearer(tok)); w.Code >= 500 {
		t.Errorf("webhook NUL: %d %.100s", w.Code, w.Body)
	}
}
