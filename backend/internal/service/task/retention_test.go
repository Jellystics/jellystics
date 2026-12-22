package task

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
)

func TestPruneLogs(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	rows := map[string]any{
		"today":   "2026-06-30T08:00:00Z",
		"6days":   "2026-06-24T23:00:00+02:00",
		"10days":  "2026-06-20T08:00:00Z",
		"45days":  "2026-05-16 08:00:00+00",
		"garbage": "yesterday",
		"null":    nil,
	}
	for _, tc := range []struct {
		settings string
		gone     []string
	}{
		{`{}`, []string{"45days"}},
		{`{"KeepLogsForDays":7}`, []string{"10days", "45days"}},
		{`{"KeepLogsForDays":"7"}`, []string{"10days", "45days"}},
		{`{"KeepLogsForDays":0}`, nil},
		{`{"KeepLogsForDays":-9223372036854775808}`, nil},
		{`{"KeepLogsForDays":1e300}`, nil},
	} {
		db := testutil.NewDB(t)
		repos := repository.New(db)
		if err := db.Exec(`UPDATE app_config SET settings = ?`, tc.settings).Error; err != nil {
			t.Fatal(err)
		}
		for id, at := range rows {
			if err := db.Exec(`INSERT INTO jf_logging ("Id", "TimeRun") VALUES (?, ?)`, id, at).Error; err != nil {
				t.Fatal(err)
			}
		}
		n, err := PruneLogs(context.Background(), repos, db, now)
		if err != nil {
			t.Fatalf("%s: %v", tc.settings, err)
		}
		var left []string
		db.Raw(`SELECT "Id" FROM jf_logging`).Scan(&left)
		for id := range rows {
			if slices.Contains(tc.gone, id) == slices.Contains(left, id) {
				t.Errorf("%s: %s kept = %v", tc.settings, id, slices.Contains(left, id))
			}
		}
		if int(n) != len(tc.gone) {
			t.Errorf("%s: deleted %d, want %d", tc.settings, n, len(tc.gone))
		}
	}
}
