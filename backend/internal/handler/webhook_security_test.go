package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service"
	webhooksvc "github.com/Jellystics/Jellystics/internal/service/webhook"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
)

type whEnv struct {
	r     *gin.Engine
	repos *repository.Container
	svc   *webhooksvc.Service
}

func newWHEnv(t *testing.T) *whEnv {
	t.Helper()
	repos := repository.New(testutil.NewDB(t))
	svc := webhooksvc.New(repos)
	h := handler.NewWebhookHandler(&service.Container{Webhook: svc})
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/webhooks/", h.List)
	r.GET("/webhooks/event-status", h.EventStatus)
	r.POST("/webhooks/toggle-event/:eventType", h.ToggleEvent)
	r.GET("/webhooks/:id", h.Get)
	r.POST("/webhooks/", h.Create)
	r.PUT("/webhooks/:id", h.Update)
	r.DELETE("/webhooks/:id", h.Delete)
	r.POST("/webhooks/:id/test", h.Test)
	r.POST("/webhooks/:id/trigger-monthly", h.TriggerMonthly)
	return &whEnv{r: r, repos: repos, svc: svc}
}

func (e *whEnv) do(method, path, body string) *httptest.ResponseRecorder {
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w
}

func (e *whEnv) create(t *testing.T, url string) int {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"name": "w", "url": url, "trigger_type": "event", "enabled": true})
	w := e.do("POST", "/webhooks/", string(b))
	if w.Code != http.StatusCreated {
		t.Fatalf("create %q: %d %s", url, w.Code, w.Body)
	}
	var out models.Webhook
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out.Id
}

func (e *whEnv) count(t *testing.T) int {
	l, err := e.repos.Webhook.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return len(l)
}

// assertNoSQLLeak fails when a response body exposes database internals.
func assertNoSQLLeak(t *testing.T, ctx string, w *httptest.ResponseRecorder) {
	t.Helper()
	body := strings.ToLower(w.Body.String())
	for _, needle := range []string{
		"sqlstate", "pq:", "pgx", "gorm", "violates", "constraint", "not-null", "null value in column",
		"column \"", "relation \"", "syntax error", "invalid input syntax", "out of range", "webhooks_",
		"bot_username", "retry_on_failure", "last_triggered", "bot_avatar_url",
	} {
		if strings.Contains(body, needle) {
			t.Errorf("%s: response leaks %q: %.200s", ctx, needle, w.Body)
		}
	}
}

func TestWebhookCreate_URLTable(t *testing.T) {
	e := newWHEnv(t)
	accepted := []string{
		"http://example.com/hook", "https://example.com:8443/a/b?x=1", "http://[2001:db8::1]:8123/x",
		"http://192.168.1.10:8123/api/webhook/abc", "http://10.0.0.5/topic", "http://172.16.3.4:8080/message",
		"http://127.0.0.1:9000/", "http://localhost:9000/", "http://[::1]:9000/",
	}
	for _, u := range accepted {
		b, _ := json.Marshal(map[string]any{"name": "n", "url": u, "trigger_type": "event"})
		if w := e.do("POST", "/webhooks/", string(b)); w.Code != http.StatusCreated {
			t.Errorf("%q: %d %.150s, want 201", u, w.Code, w.Body)
		}
	}
	forbidden := []string{
		"", "not a url", "//evil.example", "file:///etc/passwd", "gopher://127.0.0.1:6379/_PING", "ftp://x/",
		"javascript:alert(1)", "data:text/plain,x", "dict://127.0.0.1:11211/", "ldap://x/", "http://", "http:///x",
		"https://user:pw@example.com/", "http://169.254.169.254/latest/meta-data/", "http://169.254.0.1/",
		"http://[fe80::1]/", "http://[::ffff:169.254.169.254]/", "http://[fd00:ec2::254]/",
		"http://100.100.100.200/", "http://2852039166/", "http://0xa9fea9fe/", "http://0251.0376.0251.0376/",
		"http://169.254.43518/", "http://metadata.google.internal/",
	}
	before := e.count(t)
	for _, u := range forbidden {
		b, _ := json.Marshal(map[string]any{"name": "n", "url": u, "trigger_type": "event"})
		w := e.do("POST", "/webhooks/", string(b))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%q: %d %.150s, want 400", u, w.Code, w.Body)
		}
		assertNoSQLLeak(t, u, w)
	}
	if after := e.count(t); after != before {
		t.Errorf("forbidden URLs were stored: %d -> %d rows", before, after)
	}
}

func TestWebhookCreate_MissingUrlFieldIs400(t *testing.T) {
	e := newWHEnv(t)
	for _, b := range []string{`{"name":"x","trigger_type":"event"}`, `{"name":"x","trigger_type":"event","url":null}`, `{}`, `null`, `[]`, ``, `{`} {
		w := e.do("POST", "/webhooks/", b)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%q: %d, want 400", b, w.Code)
		}
		assertNoSQLLeak(t, b, w)
	}
}

func TestWebhookCreate_HostResolvingToMetadataIsRefused(t *testing.T) {
	e := newWHEnv(t)
	e.svc.SetResolver(fakeResolver{"evil.test": "169.254.169.254", "lan.test": "192.168.1.20"})
	if w := e.do("POST", "/webhooks/", `{"name":"x","url":"http://evil.test/h","trigger_type":"event"}`); w.Code != 400 {
		t.Errorf("evil.test: %d %s", w.Code, w.Body)
	}
	if w := e.do("POST", "/webhooks/", `{"name":"x","url":"http://lan.test/h","trigger_type":"event"}`); w.Code != 201 {
		t.Errorf("lan.test: %d %s", w.Code, w.Body)
	}
}

type fakeResolver map[string]string

func (f fakeResolver) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	if ip, ok := f[host]; ok {
		return []netip.Addr{netip.MustParseAddr(ip)}, nil
	}
	return nil, errors.New("no such host")
}

// A name that is harmless at creation but later resolves to the metadata
// address must be refused when the webhook is fired.
func TestWebhookTest_DNSRebindingRefusedAtSend(t *testing.T) {
	e := newWHEnv(t)
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1); w.WriteHeader(204) }))
	defer srv.Close()
	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]
	e.svc.SetResolver(fakeResolver{"rebind.test": "127.0.0.1"})
	id := e.create(t, "http://rebind.test:"+port+"/h")
	if w := e.do("POST", fmt.Sprintf("/webhooks/%d/test", id), ""); w.Code != 200 || hits.Load() != 1 {
		t.Fatalf("first test: %d %s hits=%d", w.Code, w.Body, hits.Load())
	}
	e.svc.SetResolver(fakeResolver{"rebind.test": "169.254.169.254"})
	w := e.do("POST", fmt.Sprintf("/webhooks/%d/test", id), "")
	if w.Code != http.StatusBadRequest {
		t.Errorf("rebound test: %d %s, want 400", w.Code, w.Body)
	}
	if w := e.do("POST", fmt.Sprintf("/webhooks/%d/trigger-monthly", id), ""); w.Code != http.StatusBadRequest {
		t.Errorf("rebound monthly: %d %s, want 400", w.Code, w.Body)
	}
	if hits.Load() != 1 {
		t.Errorf("target hit after rebinding: %d", hits.Load())
	}
}

// A row already in the database (created before validation existed, or by an
// import/restore) must still be refused at send time.
func TestWebhookTest_LegacyForbiddenRowIsRefused(t *testing.T) {
	e := newWHEnv(t)
	for _, u := range []string{"http://169.254.169.254/latest/meta-data/", "file:///etc/passwd", "", "http://[fe80::1]/", "gopher://127.0.0.1:6379/_x"} {
		wh := &models.Webhook{Name: "legacy", Url: u, TriggerType: "event", Enabled: true}
		if err := e.repos.Webhook.Create(t.Context(), wh); err != nil {
			t.Fatal(err)
		}
		for _, ep := range []string{"test", "trigger-monthly"} {
			w := e.do("POST", fmt.Sprintf("/webhooks/%d/%s", wh.Id, ep), "")
			if w.Code != http.StatusBadRequest {
				t.Errorf("url %q %s: %d %.150s, want 400", u, ep, w.Code, w.Body)
			}
			assertNoSQLLeak(t, u, w)
		}
	}
}

func TestWebhookTest_RedirectToMetadataIsRefused(t *testing.T) {
	e := newWHEnv(t)
	for _, code := range []int{301, 302, 307} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", code)
		}))
		id := e.create(t, srv.URL)
		w := e.do("POST", fmt.Sprintf("/webhooks/%d/test", id), "")
		srv.Close()
		if w.Code != http.StatusBadRequest {
			t.Errorf("redirect %d: %d %s, want 400", code, w.Code, w.Body)
		}
	}
}

func TestWebhookTest_ReportsTargetStatus(t *testing.T) {
	e := newWHEnv(t)
	huge := strings.Repeat("TOPSECRET-", 200000) // ~2 MB
	for _, tc := range []struct {
		status int
		body   string
		want   int
	}{
		{200, "ok", 200}, {201, "", 200}, {204, "", 200}, {302, "", 200},
		{400, "bad", 502}, {401, "no", 502}, {403, "no", 502}, {404, `{"message":"Unknown Webhook"}`, 502},
		{429, "slow", 502}, {500, "boom", 502}, {503, huge, 502},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		}))
		id := e.create(t, srv.URL)
		w := e.do("POST", fmt.Sprintf("/webhooks/%d/test", id), "")
		srv.Close()
		if w.Code != tc.want {
			t.Errorf("target %d: endpoint answered %d %.150s, want %d", tc.status, w.Code, w.Body, tc.want)
			continue
		}
		if tc.want == 502 {
			var out struct {
				Error    string `json:"error"`
				Status   int    `json:"status"`
				Response string `json:"response"`
			}
			_ = json.Unmarshal(w.Body.Bytes(), &out)
			if out.Status != tc.status || !strings.Contains(out.Error, fmt.Sprint(tc.status)) {
				t.Errorf("target %d: body does not say what was received: %.200s", tc.status, w.Body)
			}
			if w.Body.Len() > 2048 {
				t.Errorf("target %d: response of %d bytes relays the upstream body", tc.status, w.Body.Len())
			}
		}
		if tc.want == 200 && !strings.Contains(w.Body.String(), "executed successfully") {
			t.Errorf("target %d: %s", tc.status, w.Body)
		}
	}
}

func TestWebhookTest_TimeoutIsBoundedAndNot500(t *testing.T) {
	prev := webhooksvc.SendTimeout
	webhooksvc.SendTimeout = 200 * time.Millisecond
	t.Cleanup(func() { webhooksvc.SendTimeout = prev })
	e := newWHEnv(t)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	id := e.create(t, srv.URL+"/secret-token")
	start := time.Now()
	w := e.do("POST", fmt.Sprintf("/webhooks/%d/test", id), "")
	if w.Code != http.StatusBadGateway {
		t.Errorf("timeout: %d %s, want 502", w.Code, w.Body)
	}
	if time.Since(start) > 3*time.Second {
		t.Errorf("not bounded: %v", time.Since(start))
	}
	if strings.Contains(w.Body.String(), "secret-token") {
		t.Errorf("the target URL (which may hold a token) is echoed: %s", w.Body)
	}
}

func TestWebhookTest_ConnectionRefusedIs502(t *testing.T) {
	e := newWHEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	u := srv.URL + "/api/webhooks/1/TOKEN123"
	srv.Close()
	id := e.create(t, u)
	w := e.do("POST", fmt.Sprintf("/webhooks/%d/test", id), "")
	if w.Code != http.StatusBadGateway || strings.Contains(w.Body.String(), "TOKEN123") {
		t.Errorf("%d %s", w.Code, w.Body)
	}
}

func TestWebhookTest_SendsCustomMethodHeadersAndDiscordPayload(t *testing.T) {
	e := newWHEnv(t)
	var gotMethod, gotAuth, gotCT string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotAuth, gotCT = r.Method, r.Header.Get("X-Auth"), r.Header.Get("Content-Type")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(204)
	}))
	defer srv.Close()
	b, _ := json.Marshal(map[string]any{
		"name": "ha", "url": srv.URL, "trigger_type": "event", "method": "PUT",
		"headers": map[string]string{"X-Auth": "tok"}, "bot_username": "bot",
	})
	w := e.do("POST", "/webhooks/", string(b))
	var wh models.Webhook
	_ = json.Unmarshal(w.Body.Bytes(), &wh)
	if w := e.do("POST", fmt.Sprintf("/webhooks/%d/test", wh.Id), ""); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if gotMethod != "PUT" || gotAuth != "tok" || gotCT != "application/json" {
		t.Errorf("method=%s auth=%s ct=%s", gotMethod, gotAuth, gotCT)
	}
	if gotBody["username"] != "bot" {
		t.Errorf("test payload lacks Discord username: %v", gotBody)
	}
	if embeds, _ := gotBody["embeds"].([]any); len(embeds) != 1 {
		t.Errorf("test payload lacks the Discord embed: %v", gotBody)
	}
}

func TestWebhookTriggerMonthly(t *testing.T) {
	e := newWHEnv(t)
	var gotBody map[string]any
	status := 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(status)
	}))
	defer srv.Close()
	id := e.create(t, srv.URL)
	w := e.do("POST", fmt.Sprintf("/webhooks/%d/trigger-monthly", id), "")
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if c, _ := gotBody["content"].(string); !strings.Contains(c, "Monthly Report") {
		t.Errorf("payload = %v", gotBody)
	}
	if embeds, _ := gotBody["embeds"].([]any); len(embeds) != 1 {
		t.Errorf("embeds = %v", gotBody["embeds"])
	}
	status = 404
	if w := e.do("POST", fmt.Sprintf("/webhooks/%d/trigger-monthly", id), ""); w.Code != http.StatusBadGateway {
		t.Errorf("target 404: %d %s, want 502", w.Code, w.Body)
	}
	// disabled
	if w := e.do("PUT", fmt.Sprintf("/webhooks/%d", id), `{"enabled":false}`); w.Code != 200 {
		t.Fatalf("disable: %d %s", w.Code, w.Body)
	}
	if w := e.do("POST", fmt.Sprintf("/webhooks/%d/trigger-monthly", id), ""); w.Code != http.StatusNotFound {
		t.Errorf("disabled: %d, want 404", w.Code)
	}
	// unknown, empty URL
	if w := e.do("POST", "/webhooks/424242/trigger-monthly", ""); w.Code != http.StatusNotFound {
		t.Errorf("unknown: %d", w.Code)
	}
	empty := &models.Webhook{Name: "e", Url: "", TriggerType: "event", Enabled: true}
	_ = e.repos.Webhook.Create(t.Context(), empty)
	for _, ep := range []string{"trigger-monthly", "test"} {
		if w := e.do("POST", fmt.Sprintf("/webhooks/%d/%s", empty.Id, ep), ""); w.Code != http.StatusBadRequest {
			t.Errorf("empty url %s: %d %s, want 400", ep, w.Code, w.Body)
		}
	}
}

func TestWebhookUpdate_PartialBodies(t *testing.T) {
	e := newWHEnv(t)
	id := e.create(t, "http://192.168.1.2/orig")
	path := fmt.Sprintf("/webhooks/%d", id)

	for _, b := range []string{`{}`, `null`, `[]`, `"x"`, `1`, ``, `{`, `{"name":123}`, `{"enabled":"yes"}`, `{"max_retries":"many"}`, `{"max_retries":99999999999}`, `{"max_retries":-1}`,
		`{"name":""}`, `{"url":""}`, `{"url":"file:///etc/passwd"}`, `{"url":"http://169.254.169.254/"}`, `{"headers":"x"}`, `{"method":"GET\r\nX: y"}`,
		`{"name":"a\u0000b"}`, `{"discord_events":{"a":1}}`} {
		w := e.do("PUT", path, b)
		if w.Code != http.StatusBadRequest {
			t.Errorf("PUT %.40q: %d %.150s, want 400", b, w.Code, w.Body)
		}
		assertNoSQLLeak(t, "PUT "+b, w)
	}
	// Nothing changed.
	cur, _ := e.repos.Webhook.GetByID(t.Context(), id)
	if cur.Name != "w" || cur.Url != "http://192.168.1.2/orig" || !cur.Enabled {
		t.Errorf("rejected updates altered the row: %+v", cur)
	}

	// Partial update keeps every other field.
	if w := e.do("PUT", path, `{"name":"renamed"}`); w.Code != 200 {
		t.Fatalf("rename: %d %s", w.Code, w.Body)
	}
	cur, _ = e.repos.Webhook.GetByID(t.Context(), id)
	if cur.Name != "renamed" || cur.Url != "http://192.168.1.2/orig" || cur.TriggerType != "event" || !cur.Enabled || cur.Method != "POST" {
		t.Errorf("after rename: %+v", cur)
	}
	if w := e.do("PUT", path, `{"enabled":false}`); w.Code != 200 {
		t.Fatalf("disable: %d %s", w.Code, w.Body)
	}
	cur, _ = e.repos.Webhook.GetByID(t.Context(), id)
	if cur.Enabled || cur.Name != "renamed" {
		t.Errorf("after disable: %+v", cur)
	}
	if w := e.do("PUT", path, `{"url":"https://example.com/new","headers":{"X":"1"},"max_retries":5}`); w.Code != 200 {
		t.Fatalf("url: %d %s", w.Code, w.Body)
	}
	cur, _ = e.repos.Webhook.GetByID(t.Context(), id)
	if cur.Url != "https://example.com/new" || cur.MaxRetries != 5 || !strings.Contains(string(cur.Headers), `"X"`) || cur.Enabled {
		t.Errorf("after url: %+v", cur)
	}
	// null on JSON columns / strings keeps the stored value; id and created_at are server-owned.
	created := cur.CreatedAt
	if w := e.do("PUT", path, `{"headers":null,"payload":null,"discord_events":null,"name":null,"id":999,"created_at":"2001-01-01T00:00:00Z"}`); w.Code != 200 {
		t.Fatalf("nulls: %d %s", w.Code, w.Body)
	}
	cur, _ = e.repos.Webhook.GetByID(t.Context(), id)
	if cur.Id != id || cur.Name != "renamed" || !strings.Contains(string(cur.Headers), `"X"`) || !cur.CreatedAt.Equal(created) {
		t.Errorf("after nulls: %+v", cur)
	}
	if _, err := e.repos.Webhook.GetByID(t.Context(), 999); err == nil {
		t.Error("body id created/moved a row")
	}
	// Unknown fields are ignored.
	if w := e.do("PUT", path, `{"name":"n2","bogus":1}`); w.Code != 200 {
		t.Errorf("unknown field: %d %s", w.Code, w.Body)
	}
}

func TestWebhookUpdate_LegacyForbiddenURLCanStillBeToggled(t *testing.T) {
	e := newWHEnv(t)
	legacy := &models.Webhook{Name: "old", Url: "http://169.254.169.254/x", TriggerType: "event", Enabled: true}
	_ = e.repos.Webhook.Create(t.Context(), legacy)
	if w := e.do("PUT", fmt.Sprintf("/webhooks/%d", legacy.Id), `{"enabled":false}`); w.Code != 200 {
		t.Errorf("disable legacy: %d %s", w.Code, w.Body)
	}
	if w := e.do("PUT", fmt.Sprintf("/webhooks/%d", legacy.Id), `{"url":"http://169.254.169.254/y"}`); w.Code != 400 {
		t.Errorf("re-submitting a forbidden url: %d", w.Code)
	}
}

func TestWebhookIDs_NeverServerErrorNorSQLLeak(t *testing.T) {
	e := newWHEnv(t)
	for _, id := range []string{
		"abc", "-1", "0", "1.5", "1e3", "99999999999999999999", "2147483648", "9223372036854775808", "%00", "1%00", "%20", "1%27", "1;DROP", "0x10", "+1",
	} {
		for _, m := range []struct{ method, suffix, body string }{
			{"GET", "", ""}, {"DELETE", "", ""}, {"PUT", "", `{"name":"x"}`}, {"POST", "/test", ""}, {"POST", "/trigger-monthly", ""},
		} {
			w := e.do(m.method, "/webhooks/"+id+m.suffix, m.body)
			if w.Code != 400 && w.Code != 404 {
				t.Errorf("%s /webhooks/%s%s: %d, want 400/404", m.method, id, m.suffix, w.Code)
			}
			assertNoSQLLeak(t, m.method+" "+id, w)
		}
	}
	// Valid but nonexistent id.
	if w := e.do("GET", "/webhooks/424242", ""); w.Code != 404 {
		t.Errorf("get unknown: %d", w.Code)
	}
	if w := e.do("PUT", "/webhooks/424242", `{"name":"x"}`); w.Code != 404 {
		t.Errorf("put unknown: %d", w.Code)
	}
	if w := e.do("DELETE", "/webhooks/424242", ""); w.Code >= 500 {
		t.Errorf("delete unknown: %d", w.Code)
	}
}

func TestWebhookCreate_NulAndHugeNeverLeakSQL(t *testing.T) {
	e := newWHEnv(t)
	huge := strings.Repeat("A", 1<<20)
	for _, b := range []string{
		`{"name":"a\u0000b","url":"http://x","trigger_type":"event"}`,
		`{"name":"x","url":"http://x","trigger_type":"event","payload":{"a":"\u0000"}}`,
		`{"name":"x","url":"http://x","trigger_type":"event","headers":{"X":"\u0000"}}`,
		`{"name":"x","url":"http://x","trigger_type":"event","max_retries":99999999999}`,
		`{"name":"x","url":"http://x","trigger_type":"event","method":"` + huge + `"}`,
		`{"name":"` + huge + `","url":"http://x","trigger_type":"event"}`,
		`{"name":"x","url":"http://x","trigger_type":"` + huge + `"}`,
		`{"name":"x","url":"http://x","trigger_type":"event","event_type":"` + huge + `"}`,
		`{"name":"x","url":"http://x","trigger_type":"event","bot_avatar_url":"` + huge + `"}`,
	} {
		w := e.do("POST", "/webhooks/", b)
		if w.Code != 400 {
			t.Errorf("%.80s...: %d %.120s, want 400", b, w.Code, w.Body)
		}
		assertNoSQLLeak(t, b[:40], w)
	}
	if e.count(t) != 0 {
		t.Error("rejected bodies created rows")
	}
}

func TestWebhookToggleEvent_RefusesForbiddenURL(t *testing.T) {
	e := newWHEnv(t)
	for _, u := range []string{"http://169.254.169.254/", "file:///etc/passwd", "gopher://x/"} {
		w := e.do("POST", "/webhooks/toggle-event/task_start", `{"enabled":true,"url":"`+u+`"}`)
		if w.Code != 400 {
			t.Errorf("%s: %d %s", u, w.Code, w.Body)
		}
	}
	if e.count(t) != 0 {
		t.Error("forbidden toggle URL stored")
	}
}

func TestWebhookDelete_RemovesRow(t *testing.T) {
	e := newWHEnv(t)
	id := e.create(t, "http://example.com/h")
	if w := e.do("DELETE", fmt.Sprintf("/webhooks/%d", id), ""); w.Code != 204 {
		t.Fatalf("%d", w.Code)
	}
	if w := e.do("GET", fmt.Sprintf("/webhooks/%d", id), ""); w.Code != 404 {
		t.Errorf("after delete: %d", w.Code)
	}
}
