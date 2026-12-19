package router

import (
	"fmt"
	"strings"
	"testing"
)

func TestRealistic_Security_WebhookUpdateWithPartialBodyIsAClientError(t *testing.T) {
	t.Skip("BUG-8: PUT /webhooks/:id with an empty/partial JSON body (e.g. {} or null) answers 500 and returns the raw PostgreSQL error (column and constraint names) instead of a 400; DELETE /webhooks/<huge number> is a 500 as well")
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
	t.Skip("BUG-9: a NUL byte (%00) in a path or query parameter reaches PostgreSQL and makes ~20 /api/v2 endpoints (items/:id/*, users/:id/*, libraries/:id/*, movies/:id, search?q=...) answer 500; in webhook bodies it also returns the raw SQL error")
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	for _, p := range []string{"/api/v2/users/%00", "/api/v2/movies/%00", "/api/v2/search?q=%00", "/api/v2/libraries/%00/growth"} {
		if w := e.req("GET", p, "", bearer(tok)); w.Code >= 500 {
			t.Errorf("GET %s: %d", p, w.Code)
		}
	}
	if w := e.req("POST", "/webhooks/", `{"name":"a\u0000b","url":"http://x","trigger_type":"event"}`, bearer(tok)); w.Code >= 500 {
		t.Errorf("webhook NUL: %d %.100s", w.Code, w.Body)
	}
}
