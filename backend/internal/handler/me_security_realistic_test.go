package handler_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

var meEndpoints = []string{"profile", "overview", "top", "history", "types", "habits", "devices", "scatter"}

func (e *meEnv) rawGet(target string, headers http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	for k, vs := range headers {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w
}

// A user can never read another user's statistics, whatever parameter name,
// casing, repetition or encoding the caller invents to pick the target.
func TestRealistic_Security_MeCannotSelectAnotherUser(t *testing.T) {
	e := newMeEnv(t)
	names := []string{
		"userId", "userid", "USERID", "UserId", "user", "User", "users", "Users", "id", "ID", "uid", "user_id", "userIds", "user_ids",
		"userId[]", "users[]", "filter[userId]", "u", "owner", "as", "impersonate", "X-Jellystics-User", "jellystics_user", "user.id", "userId ", " userId",
	}
	for _, ep := range meEndpoints {
		for _, n := range names {
			for _, qs := range []string{
				url.QueryEscape(n) + "=u2",
				url.QueryEscape(n) + "=u2&" + url.QueryEscape(n) + "=u1",
				url.QueryEscape(n) + "=u1&" + url.QueryEscape(n) + "=u2",
				url.QueryEscape(n) + "=u1,u2",
				url.QueryEscape(n) + "=%25",
				url.QueryEscape(n) + "=u2%00",
				url.QueryEscape(n) + "=U2",
			} {
				w := e.get(t, "/api/me/"+ep+"?"+qs, "u1")
				if w.Code >= 500 {
					t.Errorf("%s?%s: status %d", ep, qs, w.Code)
				}
				for _, m := range append(append([]string{}, bobMarkers...), ipMarkers...) {
					if strings.Contains(w.Body.String(), m) {
						t.Errorf("%s?%s leaked %q: %.200s", ep, qs, m, w.Body.String())
					}
				}
			}
		}
	}
}

func TestRealistic_Security_MeUserHeaderIsStrict(t *testing.T) {
	e := newMeEnv(t)
	for _, u := range []string{
		"u1' OR '1'='1", "u1'--", "' UNION SELECT 1--", "%", "u%", "u_", "_1", "U1", "u2 OR 1=1", "u1,u2", "u1;u2", "*", ".*", "u1 u2",
		strings.Repeat("u", 100000), "../u2", "u1/../u2", "{\"id\":\"u2\"}", "[\"u2\"]", "null", "ffffffff-ffff-ffff-ffff-ffffffffffff",
	} {
		for _, ep := range meEndpoints {
			req := httptest.NewRequest(http.MethodGet, "/api/me/"+ep, nil)
			req.Header.Set("X-Jellystics-Secret", e.secret)
			req.Header["X-Jellystics-User"] = []string{u}
			w := httptest.NewRecorder()
			e.r.ServeHTTP(w, req)
			if w.Code == 200 {
				t.Errorf("%s with user header %.30q: status 200 %.100s", ep, u, w.Body.String())
			}
			if w.Code >= 500 {
				t.Errorf("%s with user header %.30q: status %d", ep, u, w.Code)
			}
		}
	}
	// Whitespace around the real id is tolerated, but the answer is Alice's.
	w := e.get(t, "/api/me/profile", " u1 ")
	if w.Code == 200 && strings.Contains(w.Body.String(), "Bob") {
		t.Errorf("padded user id returned Bob: %s", w.Body)
	}
}

func TestRealistic_Security_MeSecretIsRequiredAndExact(t *testing.T) {
	e := newMeEnv(t)
	sec := e.secret
	bad := map[string]http.Header{
		"no secret":        {"X-Jellystics-User": {"u1"}},
		"empty secret":     {"X-Jellystics-Secret": {""}, "X-Jellystics-User": {"u1"}},
		"space secret":     {"X-Jellystics-Secret": {" "}, "X-Jellystics-User": {"u1"}},
		"prefix":           {"X-Jellystics-Secret": {sec[:32]}, "X-Jellystics-User": {"u1"}},
		"longer":           {"X-Jellystics-Secret": {sec + "0"}, "X-Jellystics-User": {"u1"}},
		"upper":            {"X-Jellystics-Secret": {strings.ToUpper(sec)}, "X-Jellystics-User": {"u1"}},
		"quoted":           {"X-Jellystics-Secret": {`"` + sec + `"`}, "X-Jellystics-User": {"u1"}},
		"bearer":           {"Authorization": {"Bearer " + sec}, "X-Jellystics-User": {"u1"}},
		"basic":            {"Authorization": {"Basic " + sec}, "X-Jellystics-User": {"u1"}},
		"wrong header":     {"X-Jellystics-Token": {sec}, "X-Jellystics-User": {"u1"}},
		"cookie":           {"Cookie": {"X-Jellystics-Secret=" + sec}, "X-Jellystics-User": {"u1"}},
		"sqli":             {"X-Jellystics-Secret": {"' OR '1'='1"}, "X-Jellystics-User": {"u1"}},
		"wrong then right": {"X-Jellystics-Secret": {"wrong", sec}, "X-Jellystics-User": {"u1"}},
	}
	for _, ep := range append([]string{"health"}, meEndpoints...) {
		for n, h := range bad {
			w := e.rawGet("/api/me/"+ep, h)
			if w.Code == 200 {
				t.Errorf("/api/me/%s %s: accepted (200)", ep, n)
			}
			if w.Code >= 500 {
				t.Errorf("/api/me/%s %s: status %d", ep, n, w.Code)
			}
		}
		// Secret in the URL does not count.
		if w := e.rawGet("/api/me/"+ep+"?secret="+sec+"&X-Jellystics-Secret="+sec+"&userId=u1", http.Header{"X-Jellystics-User": {"u1"}}); w.Code == 200 {
			t.Errorf("/api/me/%s: secret accepted from the query string", ep)
		}
	}
	// The secret never appears in any answer, including errors.
	for _, p := range []string{"/api/me/health", "/api/me/profile", "/api/me/history"} {
		for _, u := range []string{"u1", "nobody", ""} {
			if w := e.get(t, p, u); strings.Contains(w.Body.String(), sec) {
				t.Errorf("%s leaks the shared secret", p)
			}
		}
	}
}

func TestRealistic_Security_MeIsReadOnlyAndSQLSafe(t *testing.T) {
	e := newMeEnv(t)
	for _, m := range []string{"POST", "PUT", "DELETE", "PATCH"} {
		for _, ep := range append([]string{"health"}, meEndpoints...) {
			req := httptest.NewRequest(m, "/api/me/"+ep, strings.NewReader(`{"userId":"u2"}`))
			req.Header.Set("X-Jellystics-Secret", e.secret)
			req.Header.Set("X-Jellystics-User", "u1")
			w := httptest.NewRecorder()
			e.r.ServeHTTP(w, req)
			if w.Code == 200 {
				t.Errorf("%s /api/me/%s accepted", m, ep)
			}
		}
	}
	for _, p := range []string{"'", `' OR '1'='1`, `"; DROP TABLE jf_users; --`, "%25", "%00", "9999999999999999999999", "-1", "1e999", "NaN"} {
		q := url.QueryEscape(p)
		for _, ep := range meEndpoints {
			target := "/api/me/" + ep + "?from=" + q + "&to=" + q + "&period=" + q + "&limit=" + q + "&offset=" + q + "&page=" + q + "&libraryId=" + q + "&type=" + q + "&sort=" + q + "&q=" + q
			w := e.get(t, target, "u1")
			if w.Code >= 500 && !strings.Contains(p, "%00") {
				t.Errorf("%s with %q: status %d %.100s", ep, p, w.Code, w.Body)
			}
			for _, m := range bobMarkers {
				if strings.Contains(w.Body.String(), m) {
					t.Errorf("%s with %q leaked %q", ep, p, m)
				}
			}
		}
	}
	var n int64
	e.db.Raw(`SELECT count(*) FROM jf_users`).Scan(&n)
	if n == 0 {
		t.Fatal("jf_users emptied by a /api/me request")
	}
}
