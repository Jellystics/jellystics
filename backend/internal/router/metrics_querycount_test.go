package router

import (
	"fmt"
	"testing"

	"github.com/Jellystics/Jellystics/internal/testutil"
	"gorm.io/gorm"
)

// seedScaled bulk-creates `rows` playback rows spread over `users` users,
// `clients` clients, `libs` libraries and 3 media types, all in the last days,
// with quality columns, so every exporter family has something to count.
func seedScaled(t *testing.T, db *gorm.DB, rows, users, clients, libs int) {
	t.Helper()
	mustExec(t, db, fmt.Sprintf(`INSERT INTO jf_users ("Id","Name") SELECT 'SU'||g, 'User '||g FROM generate_series(1,%d) g`, users))
	mustExec(t, db, fmt.Sprintf(`INSERT INTO jf_libraries ("Id","Name","CollectionType") SELECT 'SL'||g, 'Library '||g, 'movies' FROM generate_series(1,%d) g`, libs))
	mustExec(t, db, fmt.Sprintf(`INSERT INTO jf_library_items ("Id","Name","Type","ParentId","RunTimeTicks","Genres")
		SELECT 'SM'||g, 'Movie '||g, 'Movie', 'SL'||(1 + g %% %d), 36000000000, '["Drama"]'::jsonb FROM generate_series(1,50) g`, libs))
	mustExec(t, db, fmt.Sprintf(`INSERT INTO jf_playback_activity ("Id","UserId","UserName","Client","DeviceName","NowPlayingItemId","NowPlayingItemName",
		"PlaybackDuration","PlayMethod","ActivityDateInserted",source,"ItemId","MediaType","RunTimeTicks","StartedAt","EndedAt","IsView","HwAccel","AudioLanguage","IsRemote","Bitrate")
		SELECT 'SP'||g, 'SU'||(1 + g %% %d), 'User', 'Client '||(g %% %d), 'Dev', 'SM'||(1 + g %% 50), 'n',
		       60 + g %% 3000, (ARRAY['DirectPlay','DirectStream','Transcode'])[1 + g %% 3], to_char(now(), 'YYYY-MM-DD HH24:MI:SS"+00:00"'),
		       (ARRAY['watchdog','plugin','import'])[1 + g %% 3], 'SM'||(1 + g %% 50), (ARRAY['Movie','Episode','Audio'])[1 + g %% 3], 36000000000,
		       now() - (g || ' minutes')::interval, now() - (g || ' minutes')::interval + interval '1 hour', true,
		       (ARRAY['vaapi','nvenc'])[1 + g %% 2], (ARRAY['en','fr','de'])[1 + g %% 3], g %% 2 = 0, 1000000 + g
		FROM generate_series(1,%d) g`, users, clients, rows))
}

// The number of SQL statements of /api/v2/overview and of a scrape is a
// property of the code, not of the data: 3 users / 2 clients / 1 library and 30
// rows must cost exactly as many statements as 40 users / 8 clients / 3
// libraries and 3 000 rows. (The scrape alone is also covered by
// TestRealistic_Metrics_QueryCountIndependentOfData.)
func TestRealistic_QueryCountIndependentOfData(t *testing.T) {
	counts := func(rows, users, clients, libs int) (scrape, overview int) {
		db := testutil.NewDB(t)
		seedScaled(t, db, rows, users, clients, libs)
		env := newExporterEnv(t, db, 0)
		env.rec.Reset()
		if code, body, _ := env.scrape(); code != 200 {
			t.Fatalf("scrape: %d %.200s", code, body)
		}
		scrape = env.rec.Count()
		env.rec.Reset()
		if w := env.v2Raw("/api/v2/overview?" + allTime() + "&compare=1"); w.Code != 200 {
			t.Fatalf("overview: %d %.200s", w.Code, w.Body.String())
		}
		overview = env.rec.Count()
		return
	}
	s1, o1 := counts(30, 3, 2, 1)
	s2, o2 := counts(3000, 40, 8, 3)
	t.Logf("scrape: %d statements for 30 rows, %d for 3000 rows; overview+compare: %d, %d", s1, s2, o1, o2)
	if s1 != s2 {
		t.Errorf("a scrape runs %d statements on a tiny database and %d on a bigger one: the number of queries depends on the data", s1, s2)
	}
	if o1 != o2 {
		t.Errorf("/api/v2/overview runs %d statements on a tiny database and %d on a bigger one", o1, o2)
	}
	// One snapshot (+ its settings), one rollup and ~35 aggregates; the 31
	// per-query rebuilds were the shape this test guards against.
	if s2 > 60 {
		t.Errorf("a scrape runs %d statements, expected at most 60", s2)
	}
}
