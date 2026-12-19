package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

// rlPaginatedRoutes are the routes that read page / pageSize.
var rlPaginatedRoutes = []string{
	"/api/v2/history", "/api/v2/history.csv", "/api/v2/libraries/lib-f", "/api/v2/libraries/lib-t",
}

// Every page / pageSize value, on every paginated route and on every static
// route (which must ignore or validate them the same way): 200 or a JSON 400,
// never 5xx.
func TestRealistic_Pagination_ParamTableNeverFails(t *testing.T) {
	db := seedHand(t)
	const (
		maxI  = "9223372036854775807"
		minI  = "-9223372036854775808"
		two63 = "9223372036854775808"
	)
	pageCases := map[string]int{
		"": 200, "1": 200, "2": 200, "200": 200, "201": 200, "1000000": 200,
		"0": 400, "-1": 400, minI: 400, two63: 400, "1e3": 400, "0x10": 400, "٣": 400,
		" 1": 400, "1 ": 400, "1.5": 400, "abc": 400, "NaN": 400, "--1": 400,
		maxI: 400, "4611686018427387904": 400, "1000000001": 400,
	}
	sizeCases := map[string]int{
		"": 200, "1": 200, "25": 200, "200": 200, "201": 200, "999999": 200, maxI: 200,
		"0": 400, "-1": 400, minI: 400, two63: 400, "1e3": 400, "0x10": 400, "٣": 400,
		" 1": 400, "1.5": 400, "abc": 400,
	}
	check := func(route, q string, want int) {
		t.Helper()
		w := rlGet(t, db, route+"?from=2024-01-01&to=2024-02-01&"+q)
		if w.Code >= 500 {
			t.Errorf("GET %s?%s: status %d %.150s", route, q, w.Code, w.Body.String())
			return
		}
		if w.Code != want {
			t.Errorf("GET %s?%s: status %d, want %d (%.150s)", route, q, w.Code, want, w.Body.String())
		}
		if w.Code == http.StatusBadRequest {
			var e struct{ Error string }
			if json.Unmarshal(w.Body.Bytes(), &e) != nil || e.Error == "" {
				t.Errorf("GET %s?%s: 400 without JSON error: %s", route, q, w.Body.String())
			}
		}
	}
	for _, route := range rlPaginatedRoutes {
		for v, want := range pageCases {
			check(route, "page="+url.QueryEscape(v), want)
		}
		for v, want := range sizeCases {
			check(route, "pageSize="+url.QueryEscape(v), want)
		}
	}
	// A huge page combined with any page size must not overflow either.
	for _, route := range rlPaginatedRoutes {
		for _, q := range []string{
			"page=" + maxI + "&pageSize=200", "page=" + maxI + "&pageSize=" + maxI,
			"page=4611686018427387904&pageSize=2", "page=46116860184273879&pageSize=200",
			"page=5000002&pageSize=200", "page=1000000002&pageSize=1",
		} {
			check(route, q, 400)
		}
	}
	// Every other route tolerates the same garbage without a 5xx.
	for _, route := range rlStaticRoutes {
		for _, q := range []string{"page=" + maxI, "page=" + minI, "page=0&pageSize=0", "pageSize=" + maxI, "page=1e3", "page=%D9%A3", "page=1&page=2"} {
			if w := rlGet(t, db, route+"?"+q); w.Code >= 500 {
				t.Errorf("GET %s?%s: status %d %.150s", route, q, w.Code, w.Body.String())
			}
		}
	}
}

func TestRealistic_Pagination_RepeatedParamsFirstWins(t *testing.T) {
	db := seedHand(t)
	var a, b rlHistory
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01&pageSize=2&page=1&page=2", &a)
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01&pageSize=2&page=1", &b)
	if a.Page != 1 || len(a.Rows) != 2 || a.Rows[0].ID != b.Rows[0].ID {
		t.Errorf("repeated page: page=%d rows=%d, want the first value (page 1)", a.Page, len(a.Rows))
	}
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01&pageSize=1&pageSize=200", &a)
	if a.PageSize != 1 || len(a.Rows) != 1 {
		t.Errorf("repeated pageSize: %d / %d rows, want 1 / 1", a.PageSize, len(a.Rows))
	}
}

func TestRealistic_Pagination_PageSizeMaxRespected(t *testing.T) {
	db := seedHand(t)
	rows := make([]string, 0, 260)
	for i := 0; i < 260; i++ {
		rows = append(rows, fmt.Sprintf(`('bulk%03d','a','Alice','m1','m1','Movie',true,100,'2024-01-15 10:00:00+00'::timestamptz + (%d || ' minutes')::interval)`, i, i))
	}
	rlMust(t, db.Exec(`INSERT INTO jf_playback_activity ("Id","UserId","UserName","NowPlayingItemId","ItemId","MediaType","IsView","PlaybackDuration","StartedAt") VALUES `+strings.Join(rows, ",")).Error)
	var h rlHistory
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01&pageSize=201", &h)
	if h.PageSize != 200 || len(h.Rows) != 200 || h.Total != 267 {
		t.Errorf("pageSize=201: pageSize=%d rows=%d total=%d, want 200 / 200 / 267", h.PageSize, len(h.Rows), h.Total)
	}
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01&pageSize=9223372036854775807&page=2", &h)
	if h.PageSize != 200 || len(h.Rows) != 67 {
		t.Errorf("page 2 of 200: rows=%d pageSize=%d, want 67 / 200", len(h.Rows), h.PageSize)
	}
}

// Walking every page returns every row exactly once; pages past the end are
// empty arrays (never null); total never changes.
func TestRealistic_Pagination_WalkAndPastTheEnd(t *testing.T) {
	db := seedHand(t)
	seen := map[string]bool{}
	var total int
	for p := 1; p <= 4; p++ {
		var h rlHistory
		rlJSON(t, db, fmt.Sprintf("/api/v2/history?from=2024-01-01&to=2024-02-02&pageSize=3&page=%d", p), &h)
		if h.Page != p || h.PageSize != 3 {
			t.Errorf("page %d: echoed page=%d pageSize=%d", p, h.Page, h.PageSize)
		}
		if p == 1 {
			total = h.Total
		}
		if h.Total != total || total != 8 {
			t.Errorf("page %d: total=%d, want a stable 8", p, h.Total)
		}
		want := 3
		if p == 3 {
			want = 2
		}
		if p == 4 {
			want = 0
		}
		if len(h.Rows) != want || h.Rows == nil {
			t.Errorf("page %d: %d rows (nil=%v), want %d", p, len(h.Rows), h.Rows == nil, want)
		}
		for _, r := range h.Rows {
			if seen[r.ID] {
				t.Errorf("row %s returned on two pages", r.ID)
			}
			seen[r.ID] = true
		}
	}
	if len(seen) != 8 {
		t.Errorf("walk saw %d distinct rows, want 8", len(seen))
	}
	for _, target := range []string{
		"/api/v2/history?from=2024-01-01&to=2024-02-02&page=999999",
		"/api/v2/history?from=2024-01-01&to=2024-02-02&page=1000000&pageSize=1000",
	} {
		w := rlGet(t, db, target)
		if w.Code != http.StatusOK {
			t.Errorf("%s: %d", target, w.Code)
			continue
		}
		if !strings.Contains(w.Body.String(), `"rows":[]`) {
			t.Errorf("%s: rows must be [] past the end: %.200s", target, w.Body.String())
		}
	}
	// Library detail: past the end the list is [] with the real total.
	for _, lib := range []string{"lib-f", "lib-t", "lib-e"} {
		var raw map[string]json.RawMessage
		rlJSON(t, db, "/api/v2/libraries/"+lib+"?from=2024-01-01&to=2024-02-01&page=9999&pageSize=5", &raw)
		var items struct {
			Rows  json.RawMessage
			Total int
		}
		if err := json.Unmarshal(raw["items"], &items); err != nil {
			t.Fatalf("%s: items: %v (%s)", lib, err, raw["items"])
		}
		if string(items.Rows) != "[]" {
			t.Errorf("%s past the end: rows=%s, want []", lib, items.Rows)
		}
		var first struct{ Items struct{ Total int } }
		rlJSON(t, db, "/api/v2/libraries/"+lib+"?from=2024-01-01&to=2024-02-01", &first)
		if items.Total != first.Items.Total {
			t.Errorf("%s: total %d past the end, %d on page 1", lib, items.Total, first.Items.Total)
		}
	}
}

// ---------------------------------------------------------------------------
// Corrupt counters
// ---------------------------------------------------------------------------

type rlSnapshot struct {
	Overview rlTotals
	Users    map[string]rlUserRow
	LibWatch map[string]int64
	LibViews map[string]int
	Daily    map[string]int64
	Hist     int64
}

func rlTakeSnapshot(t *testing.T, db *gorm.DB) rlSnapshot {
	t.Helper()
	s := rlSnapshot{Users: map[string]rlUserRow{}, LibWatch: map[string]int64{}, LibViews: map[string]int{}, Daily: map[string]int64{}}
	var o rlOverview
	rlJSON(t, db, "/api/v2/overview?from=2024-01-01&to=2024-02-01", &o)
	s.Overview = o.Totals
	for _, d := range o.Daily {
		s.Daily[d.Date] = d.WatchSeconds
	}
	var us []rlUserRow
	rlJSON(t, db, "/api/v2/users?from=2024-01-01&to=2024-02-01", &us)
	for _, u := range us {
		s.Users[u.ID] = u
	}
	var ls []rlLibRow
	rlJSON(t, db, "/api/v2/libraries?from=2024-01-01&to=2024-02-01", &ls)
	for _, l := range ls {
		s.LibWatch[l.ID], s.LibViews[l.ID] = l.Totals.WatchSeconds, l.Totals.Views
	}
	var h rlHistory
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01&pageSize=200", &h)
	for _, r := range h.Rows {
		s.Hist += r.WatchSeconds
	}
	return s
}

// rlNegativeScan walks a JSON document and reports any negative number stored
// under a key that holds a duration / count.
func rlNegativeScan(path string, v interface{}, out *[]string) {
	switch x := v.(type) {
	case map[string]interface{}:
		for k, e := range x {
			rlNegativeScan(path+"."+k, e, out)
		}
	case []interface{}:
		for i, e := range x {
			rlNegativeScan(fmt.Sprintf("%s[%d]", path, i), e, out)
		}
	case float64:
		lp := strings.ToLower(path)
		for _, k := range []string{"seconds", "minutes", "views", "clicks", "total", "count", "watch", "paused", "skipped", "seek", "hours"} {
			if x < 0 && strings.Contains(lp, k) {
				*out = append(*out, fmt.Sprintf("%s=%v", path, x))
				return
			}
		}
	}
}

func rlAddCorruptRows(t *testing.T, db *gorm.DB) int {
	t.Helper()
	rows := []struct {
		id, user, name, item string
		start                string
		dur                  int64
	}{
		{"neg1", "a", "Alice", "m1", "2024-01-10T12:00:00Z", -5},
		{"neg2", "b", "Bob", "m2", "2024-01-11T12:00:00Z", -3600},
		{"neg3", "a", "Alice", "m1", "2024-01-12T12:00:00Z", -9223372036854775807},
	}
	for _, r := range rows {
		row := rlRow(r.id, r.user, r.name, r.item, "Movie", rlUTC(t, r.start), r.dur, 6000, "DirectPlay", "Web", "Chrome")
		d := r.dur
		row.PlaybackDuration, row.IsView = &d, false
		neg := int64(-77)
		row.PausedSeconds, row.PositionTicksStart, row.PositionTicksEnd = &neg, &neg, &neg
		rlMust(t, db.Create(&row).Error)
	}
	rlMust(t, db.Exec(`UPDATE jf_playback_activity SET "SeekCount" = -4, "SkippedSeconds" = -90 WHERE "Id" LIKE 'neg%'`).Error)
	// A healthy row with a negative pause counter only: its duration still counts.
	row := rlRow("negpause", "b", "Bob", "m1", "Movie", rlUTC(t, "2024-01-13T12:00:00Z"), 600, 6000, "DirectPlay", "Web", "Chrome")
	np := int64(-30)
	row.PausedSeconds = &np
	rlMust(t, db.Create(&row).Error)
	return len(rows) + 1
}

// Corrupt rows mixed with sane data: totals, per user, per library, per day and
// the history rows equal the sane sums; views are untouched; clicks count the
// corrupt attempts; no route ever returns a negative duration.
func TestRealistic_NegativeCounters_MixedWithSaneData(t *testing.T) {
	db := seedHand(t)
	before := rlTakeSnapshot(t, db)
	n := rlAddCorruptRows(t, db)
	after := rlTakeSnapshot(t, db)

	// negpause adds 600 s and one view; the 3 negative-duration rows add nothing.
	wantW, wantV := before.Overview.WatchSeconds+600, before.Overview.Views+1
	if after.Overview.WatchSeconds != wantW || after.Overview.Views != wantV || after.Overview.Clicks != before.Overview.Clicks+n {
		t.Errorf("overview %+v -> %+v, want watch %d views %d clicks %d", before.Overview, after.Overview, wantW, wantV, before.Overview.Clicks+n)
	}
	if after.Users["a"].WatchSeconds != before.Users["a"].WatchSeconds || after.Users["a"].Views != before.Users["a"].Views {
		t.Errorf("Alice changed: %+v -> %+v", before.Users["a"], after.Users["a"])
	}
	if after.Users["b"].WatchSeconds != before.Users["b"].WatchSeconds+600 {
		t.Errorf("Bob: %+v -> %+v, want +600 s", before.Users["b"], after.Users["b"])
	}
	var userSum, libSum int64
	for _, u := range after.Users {
		userSum += u.WatchSeconds
	}
	for _, w := range after.LibWatch {
		libSum += w
	}
	if userSum != after.Overview.WatchSeconds || libSum != after.Overview.WatchSeconds || after.Hist != after.Overview.WatchSeconds {
		t.Errorf("sums disagree: overview %d users %d libraries %d history %d", after.Overview.WatchSeconds, userSum, libSum, after.Hist)
	}
	if after.LibWatch["lib-f"] != before.LibWatch["lib-f"]+600 || after.LibViews["lib-f"] != before.LibViews["lib-f"]+1 {
		t.Errorf("Films: %d/%d -> %d/%d", before.LibWatch["lib-f"], before.LibViews["lib-f"], after.LibWatch["lib-f"], after.LibViews["lib-f"])
	}
	for d, w := range after.Daily {
		wantD := before.Daily[d]
		if d == "2024-01-13" {
			wantD += 600
		}
		if w != wantD || w < 0 {
			t.Errorf("daily %s = %d, want %d", d, w, wantD)
		}
	}
	var h rlHistory
	rlJSON(t, db, "/api/v2/history?from=2024-01-01&to=2024-02-01&pageSize=200", &h)
	for _, r := range h.Rows {
		if r.WatchSeconds < 0 {
			t.Errorf("history row %s watchSeconds=%d", r.ID, r.WatchSeconds)
		}
		if strings.HasPrefix(r.ID, "neg") && r.ID != "negpause" && (r.WatchSeconds != 0 || r.IsView) {
			t.Errorf("corrupt row %s = %+v, want 0 s and not a view", r.ID, r)
		}
	}

	// No negative duration / count anywhere, on any static or entity route.
	var targets []string
	for _, r := range rlStaticRoutes {
		targets = append(targets, r+"?from=2024-01-01&to=2024-02-01")
	}
	for _, r := range rlIDRoutes {
		for _, id := range []string{"m1", "m2", "a", "b", "lib-f", "lib-t", "e1", "s1"} {
			targets = append(targets, strings.ReplaceAll(r, "{id}", id)+"?from=2024-01-01&to=2024-02-01")
		}
	}
	targets = append(targets, "/api/v2/recap/a/2024-01", "/api/v2/recap/b/2024", "/api/v2/recap/a/2024")
	for _, target := range targets {
		w := rlGet(t, db, target)
		if w.Code >= 500 {
			t.Errorf("GET %s: status %d %.150s", target, w.Code, w.Body.String())
			continue
		}
		if w.Code != http.StatusOK || strings.Contains(target, ".csv") {
			continue
		}
		var doc interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &doc); err != nil {
			t.Errorf("GET %s: %v", target, err)
			continue
		}
		var neg []string
		rlNegativeScan("", doc, &neg)
		if len(neg) > 0 {
			t.Errorf("GET %s: negative values %v", target, neg)
		}
	}
	csv := rlGet(t, db, "/api/v2/history.csv?from=2024-01-01&to=2024-02-01")
	if csv.Code != 200 || strings.Contains(csv.Body.String(), ",-") {
		t.Errorf("history.csv: status %d, contains a negative field", csv.Code)
	}
}

// A play whose duration exceeds 24 h is kept as recorded (bounding durations
// is the tracker's job; the read side only guarantees non-negative values):
// totals include it everywhere and agree.
func TestRealistic_HugeDuration_IsKeptAndConsistent(t *testing.T) {
	db := seedHand(t)
	before := rlTakeSnapshot(t, db)
	const huge = int64(3 * 24 * 3600) // 3 days for one play
	row := rlRow("huge", "a", "Alice", "m1", "Movie", rlUTC(t, "2024-01-20T10:00:00Z"), huge, 6000, "DirectPlay", "Web", "Chrome")
	rlMust(t, db.Create(&row).Error)
	after := rlTakeSnapshot(t, db)
	if after.Overview.WatchSeconds != before.Overview.WatchSeconds+huge || after.Users["a"].WatchSeconds != before.Users["a"].WatchSeconds+huge {
		t.Errorf("overview %d users %d, want +%d", after.Overview.WatchSeconds, after.Users["a"].WatchSeconds, huge)
	}
	if after.Hist != after.Overview.WatchSeconds || after.LibWatch["lib-f"] != before.LibWatch["lib-f"]+huge {
		t.Errorf("history %d / Films %d disagree with overview %d", after.Hist, after.LibWatch["lib-f"], after.Overview.WatchSeconds)
	}
	if after.Daily["2024-01-20"] != before.Daily["2024-01-20"]+huge {
		t.Errorf("daily 2024-01-20 = %d", after.Daily["2024-01-20"])
	}
	// An absurd value must not turn the sums into an error.
	row2 := rlRow("huge2", "b", "Bob", "m2", "Movie", rlUTC(t, "2024-01-21T10:00:00Z"), 9_000_000_000_000, 6000, "DirectPlay", "Web", "Chrome")
	rlMust(t, db.Create(&row2).Error)
	for _, r := range []string{"/api/v2/overview", "/api/v2/users", "/api/v2/history", "/api/v2/libraries", "/api/v2/insights/sessions"} {
		if w := rlGet(t, db, r+"?from=2024-01-01&to=2024-02-01"); w.Code != 200 {
			t.Errorf("GET %s with an absurd duration: %d %.150s", r, w.Code, w.Body.String())
		}
	}
}

// StartedAt in the future or before 1970 never breaks a route and never
// changes the totals of a normal period.
func TestRealistic_OddStartedAt_DoesNotBreakAnything(t *testing.T) {
	db := seedHand(t)
	before := rlTakeSnapshot(t, db)
	for i, ts := range []string{"2999-12-31T23:59:59Z", "1960-06-15T12:00:00Z", "1969-12-31T23:59:59Z", "0001-01-02T00:00:00Z"} {
		at, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			t.Fatal(err)
		}
		row := rlRow(fmt.Sprintf("odd%d", i), "a", "Alice", "m1", "Movie", at, 1000, 6000, "DirectPlay", "Web", "Chrome")
		rlMust(t, db.Create(&row).Error)
	}
	if after := rlTakeSnapshot(t, db); after.Overview.WatchSeconds != before.Overview.WatchSeconds || after.Overview.Views != before.Overview.Views || after.Overview.Clicks != before.Overview.Clicks || after.Hist != before.Hist {
		t.Errorf("odd timestamps changed January: %+v -> %+v", before.Overview, after.Overview)
	}
	for _, r := range rlStaticRoutes {
		for _, q := range []string{"", "?from=1970-01-01&to=2100-01-01", "?from=1900-01-01&to=2100-01-01&compare=1"} {
			if w := rlGet(t, db, r+q); w.Code >= 500 {
				t.Errorf("GET %s%s: status %d %.150s", r, q, w.Code, w.Body.String())
			}
		}
	}
	// The future row stays out of the default (last 30 days) period.
	var o rlOverview
	rlJSON(t, db, "/api/v2/overview", &o)
	if o.Totals.Clicks != 0 || o.Totals.WatchSeconds != 0 {
		t.Errorf("default period holds future/ancient rows: %+v", o.Totals)
	}
}
