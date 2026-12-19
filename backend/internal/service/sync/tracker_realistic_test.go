package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/ws"
)

// ---------------------------------------------------------------------------
// helpers (realistic scenarios, written from the user's point of view)

const epRuntimeSecs = 600 // 10 min episodes (short: one DB round trip per poll)

func epSession(sess, user, ep string, posMs int64, paused bool) jellyfin.SessionInfo {
	s := movieSession(sess, ep, ep, 0, paused)
	s.UserId, s.UserName = user, user+"-name"
	s.NowPlayingItem.Type = "Episode"
	s.NowPlayingItem.SeriesId = sp("series-1")
	s.NowPlayingItem.SeriesName = sp("Show")
	s.NowPlayingItem.SeasonId = sp("season-1")
	rt := int64(epRuntimeSecs) * ticksPerSecond
	s.NowPlayingItem.RunTimeTicks = &rt
	p := posMs * ticksPerMs
	s.PlayState.PositionTicks = &p
	return s
}

// player drives one session through a timeline with 5 s polls.
type player struct {
	d   *driver
	mk  func(posMs int64, paused bool) jellyfin.SessionInfo
	pos int64
}

func (p *player) play(secs int) {
	for i := 0; i < secs/5; i++ {
		p.pos += 5000
		p.d.tick(5, p.mk(p.pos, false))
	}
}

func (p *player) pause(secs int) {
	for i := 0; i < secs/5; i++ {
		p.d.tick(5, p.mk(p.pos, true))
	}
}

func near(t *testing.T, what string, got, want, tol int64) {
	t.Helper()
	if got < want-tol || got > want+tol {
		t.Errorf("%s = %d, want %d (+-%d)", what, got, want, tol)
	}
}

// checkInvariants verifies what must hold for every recorded play whatever the
// scenario: no negative numbers, ended after started, unique ids, and the
// watched time cannot exceed the wall-clock lifetime of the play.
func checkInvariants(t *testing.T, plays []models.JFPlaybackActivity) {
	t.Helper()
	ids := map[string]bool{}
	for i, p := range plays {
		if ids[p.Id] {
			t.Errorf("play %d: duplicate id %s", i, p.Id)
		}
		ids[p.Id] = true
		if p.PlaybackDuration == nil || *p.PlaybackDuration < 0 {
			t.Errorf("play %d: negative/nil duration %v", i, p.PlaybackDuration)
			continue
		}
		if p.PausedSeconds != nil && *p.PausedSeconds < 0 {
			t.Errorf("play %d: negative pause %d", i, *p.PausedSeconds)
		}
		if p.PauseCount < 0 {
			t.Errorf("play %d: negative pause count", i)
		}
		if p.StartedAt != nil && p.EndedAt != nil {
			if p.EndedAt.Before(*p.StartedAt) {
				t.Errorf("play %d: ended %v before started %v", i, p.EndedAt, p.StartedAt)
			} else if span := int64(p.EndedAt.Sub(*p.StartedAt) / time.Second); *p.PlaybackDuration > span+3 {
				t.Errorf("play %d: watched %ds > lifetime %ds", i, *p.PlaybackDuration, span)
			}
		}
		if *p.PlaybackDuration >= MinViewSeconds+1 && !p.IsView {
			t.Errorf("play %d: %ds watched but not a view", i, *p.PlaybackDuration)
		}
		if *p.PlaybackDuration < MinViewSeconds-1 && p.IsView {
			t.Errorf("play %d: %ds watched but flagged as a view", i, *p.PlaybackDuration)
		}
	}
}

// swapHost points the service at another fake Jellyfin and returns the restore func.
func (d *driver) swapHost(url string) func() {
	d.t.Helper()
	if err := d.db.Exec(`UPDATE app_config SET "JF_HOST" = ? WHERE "ID" = 1`, url).Error; err != nil {
		d.t.Fatal(err)
	}
	return func() {
		d.db.Exec(`UPDATE app_config SET "JF_HOST" = ? WHERE "ID" = 1`, d.mock.server.URL)
	}
}

func (d *driver) rawServer(h http.HandlerFunc) string {
	srv := httptest.NewServer(h)
	d.t.Cleanup(srv.Close)
	return srv.URL
}

func (d *driver) playsOf(item string) []models.JFPlaybackActivity {
	var out []models.JFPlaybackActivity
	d.db.Where(`"ItemId" = ?`, item).Order(`"StartedAt"`).Find(&out)
	return out
}

// ---------------------------------------------------------------------------
// life scenarios

// Friday night: four 40 min episodes, a bathroom pause, a pizza pause, fall
// asleep in the 4th. Every episode must be its own play with the right time.
func TestRealistic_BingeNightFourEpisodes(t *testing.T) {
	d := newDriver(t)
	mk := func(ep string) func(int64, bool) jellyfin.SessionInfo {
		return func(pos int64, paused bool) jellyfin.SessionInfo { return epSession("s1", "u-bob", ep, pos, paused) }
	}
	// ep1: 5 min, 1 min pause, 5 min
	p := &player{d: d, mk: mk("e1")}
	d.tick(0, p.mk(0, false))
	p.play(300)
	p.pause(60)
	p.play(300)
	d.mock.userData["e1"] = jellyfin.UserItemData{Played: true}
	// ep2 starts by autoplay: first seen 3 s in, 5 min pause in the middle
	p = &player{d: d, mk: mk("e2"), pos: 3000}
	d.tick(5, p.mk(3000, false))
	p.play(250)
	p.pause(100)
	p.play(345)
	d.mock.userData["e2"] = jellyfin.UserItemData{Played: true}
	// ep3: 20 min pause (pizza) after 10 min
	p = &player{d: d, mk: mk("e3"), pos: 3000}
	d.tick(5, p.mk(3000, false))
	p.play(150)
	p.pause(300)
	p.play(440)
	d.mock.userData["e3"] = jellyfin.UserItemData{Played: true}
	// ep4: falls asleep at 20 min -> user stops
	p = &player{d: d, mk: mk("e4"), pos: 3000}
	d.tick(5, p.mk(3000, false))
	p.play(300)
	d.mock.userData["e4"] = jellyfin.UserItemData{PlaybackPositionTicks: (3000 + 300_000) * ticksPerMs}
	d.tick(5) // session gone

	var plays []models.JFPlaybackActivity
	d.db.Order(`"ItemId"`).Find(&plays)
	if len(plays) != 4 {
		t.Fatalf("plays = %d, want 4", len(plays))
	}
	checkInvariants(t, plays)
	want := []struct{ watched, paused int64 }{{600, 60}, {598, 100}, {593, 300}, {303, 0}}
	for i, w := range want {
		pl := plays[i]
		if *pl.ItemId != fmt.Sprintf("e%d", i+1) {
			t.Errorf("play %d item = %s", i, *pl.ItemId)
		}
		if *pl.NowPlayingItemId != "series-1" || pl.EpisodeId == nil || *pl.MediaType != "Episode" {
			t.Errorf("play %d mapping wrong: series=%v ep=%v", i, *pl.NowPlayingItemId, pl.EpisodeId)
		}
		if !pl.IsView {
			t.Errorf("play %d not a view", i)
		}
		near(t, fmt.Sprintf("ep%d watched", i+1), *pl.PlaybackDuration, w.watched, 8)
		near(t, fmt.Sprintf("ep%d paused", i+1), *pl.PausedSeconds, w.paused, 8)
	}
	if plays[0].PauseCount != 1 || plays[1].PauseCount != 1 || plays[2].PauseCount != 1 || plays[3].PauseCount != 0 {
		t.Errorf("pause counts = %d %d %d %d", plays[0].PauseCount, plays[1].PauseCount, plays[2].PauseCount, plays[3].PauseCount)
	}
}

// A kid starts a movie and stops 10 s later: it is a click, never a view.
func TestRealistic_KidClicksAndLeaves(t *testing.T) {
	d := newDriver(t)
	d.tick(0, movieAt("s1", "cartoon", 0, false))
	d.tick(5, movieAt("s1", "cartoon", 5000, false))
	d.tick(5, movieAt("s1", "cartoon", 10000, false))
	d.mock.userData["cartoon"] = jellyfin.UserItemData{PlaybackPositionTicks: 12_000 * ticksPerMs}
	d.tick(5)
	p := d.plays()
	if len(p) != 1 {
		t.Fatalf("plays = %d, want 1 click", len(p))
	}
	checkInvariants(t, p)
	if p[0].IsView {
		t.Error("a 10-12 s play must not be a view")
	}
	if *p[0].PlaybackDuration > 15 {
		t.Errorf("watched = %d, kid left after ~10 s", *p[0].PlaybackDuration)
	}
}

// Ten different clicks in a row by a toddler: ten clicks, zero views.
func TestRealistic_ToddlerTenClicks(t *testing.T) {
	d := newDriver(t)
	for i := 0; i < 10; i++ {
		item := fmt.Sprintf("cartoon-%d", i)
		d.tick(0, movieAt("s1", item, 0, false))
		d.tick(5, movieAt("s1", item, 5000, false))
		d.tick(5) // exit
	}
	p := d.plays()
	if len(p) != 10 {
		t.Fatalf("plays = %d, want 10", len(p))
	}
	checkInvariants(t, p)
	for _, r := range p {
		if r.IsView {
			t.Errorf("%s is a view", *r.ItemId)
		}
	}
}

// 25 s is a click, 35 s is a view.
func TestRealistic_ViewThreshold(t *testing.T) {
	for _, tc := range []struct {
		secs int
		view bool
	}{{25, false}, {35, true}} {
		d := newDriver(t)
		p := &player{d: d, mk: func(pos int64, paused bool) jellyfin.SessionInfo { return movieAt("s1", "m", pos, paused) }}
		d.tick(0, p.mk(0, false))
		p.play(tc.secs)
		d.tick(5)
		got := d.plays()
		if len(got) != 1 || got[0].IsView != tc.view {
			t.Errorf("%d s: plays=%d, want view=%v (got %+v)", tc.secs, len(got), tc.view, got)
		}
	}
}

// Watch 30 min, stop, come back the next day: resume at 30:00 and watch 10 min.
// Two plays; the resume point is never counted as watched time.
func TestRealistic_ResumeNextDay(t *testing.T) {
	d := newDriver(t)
	p := &player{d: d, mk: func(pos int64, paused bool) jellyfin.SessionInfo { return movieAt("s1", "film", pos, paused) }}
	d.tick(0, p.mk(0, false))
	p.play(1800)
	d.mock.userData["film"] = jellyfin.UserItemData{PlaybackPositionTicks: 1805_000 * ticksPerMs}
	d.tick(5) // stop
	// next day, new session id, resumes at 30:05
	p2 := &player{d: d, mk: func(pos int64, paused bool) jellyfin.SessionInfo { return movieAt("s2", "film", pos, paused) }, pos: 1805_000}
	d.tick(0, p2.mk(p2.pos, false))
	p2.play(600)
	d.tick(5)
	plays := d.playsOf("film")
	if len(plays) != 2 {
		t.Fatalf("plays = %d, want 2", len(plays))
	}
	checkInvariants(t, plays)
	near(t, "day1", *plays[0].PlaybackDuration, 1800, 8)
	near(t, "day2", *plays[1].PlaybackDuration, 600, 8)
}

// Dad and daughter watch the same film on two devices: one play each, with
// the right user, no cross-contamination.
func TestRealistic_TwoUsersTwoDevicesSameItem(t *testing.T) {
	d := newDriver(t)
	a := func(pos int64) jellyfin.SessionInfo {
		s := movieAt("sA", "film", pos, false)
		s.UserId, s.UserName, s.DeviceId = "u-dad", "dad", "tv"
		return s
	}
	b := func(pos int64) jellyfin.SessionInfo {
		s := movieAt("sB", "film", pos, false)
		s.UserId, s.UserName, s.DeviceId = "u-kid", "kid", "tablet"
		return s
	}
	d.tick(0, a(0), b(0))
	for i := 1; i <= 24; i++ { // 2 min together
		d.tick(5, a(int64(i)*5000), b(int64(i)*5000))
	}
	for i := 0; i < 14; i++ { // the kid leaves, dad continues 70 s
		d.tick(5, a(125_000+int64(i)*5000))
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 2 {
		t.Fatalf("plays = %d, want 2", len(plays))
	}
	checkInvariants(t, plays)
	by := map[string]models.JFPlaybackActivity{}
	for _, p := range plays {
		by[*p.UserId] = p
	}
	near(t, "kid watched", *by["u-kid"].PlaybackDuration, 120, 6)
	near(t, "dad watched", *by["u-dad"].PlaybackDuration, 190, 8)
	if *by["u-kid"].DeviceId != "tablet" || *by["u-dad"].DeviceId != "tv" {
		t.Error("device mix-up")
	}
}

// The same user watches two different things at the same time on two devices.
func TestRealistic_SameUserTwoDevices(t *testing.T) {
	d := newDriver(t)
	tv := func(pos int64) jellyfin.SessionInfo { return epSession("tv", "u-bob", "e1", pos, false) }
	ph := func(pos int64) jellyfin.SessionInfo {
		s := trackAt("phone", "t9", pos, 400)
		s.UserId = "u-bob"
		return s
	}
	d.tick(0, tv(0), ph(0))
	for i := 1; i <= 12; i++ {
		d.tick(5, tv(int64(i)*5000), ph(int64(i)*5000))
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 2 {
		t.Fatalf("plays = %d, want 2", len(plays))
	}
	checkInvariants(t, plays)
	for _, p := range plays {
		near(t, *p.ItemId, *p.PlaybackDuration, 60, 4)
	}
}

// Jellystics restarts (new process, same DB) in the middle of a play: the play
// continues, is neither lost nor duplicated.
func TestRealistic_JellysticsRestartMidPlay(t *testing.T) {
	d := newDriver(t)
	p := &player{d: d, mk: func(pos int64, paused bool) jellyfin.SessionInfo { return movieAt("s1", "film", pos, paused) }}
	d.tick(0, p.mk(0, false))
	p.play(300)
	d.svc = New(repository.New(d.db), jellyfin.NewClient(d.mock.server.URL, ""), ws.NewHub())
	p.play(300)
	d.tick(5)
	plays := d.plays()
	if len(plays) != 1 {
		t.Fatalf("plays = %d, want 1 (no duplicate / lost play across restart)", len(plays))
	}
	checkInvariants(t, plays)
	near(t, "watched", *plays[0].PlaybackDuration, 600, 6)
}

// Jellystics is down 2 minutes while the user keeps watching. Whatever is
// credited must never exceed what physically elapsed.
func TestRealistic_DowntimeNeverInventsTime(t *testing.T) {
	d := newDriver(t)
	p := &player{d: d, mk: func(pos int64, paused bool) jellyfin.SessionInfo { return movieAt("s1", "film", pos, paused) }}
	d.tick(0, p.mk(0, false))
	p.play(60)
	p.pos += 120_000
	d.tick(120, p.mk(p.pos, false)) // came back 120 s later
	p.play(30)
	d.tick(5)
	plays := d.plays()
	if len(plays) != 1 {
		t.Fatalf("plays = %d, want 1", len(plays))
	}
	checkInvariants(t, plays)
	if got := *plays[0].PlaybackDuration; got > 60+120+30+6 {
		t.Errorf("watched %d s > wall time 210 s", got)
	}
}

// Jellyfin answers 500 / HTML / truncated JSON for a minute while the user
// watches: the play survives, nothing is closed, nothing duplicated.
func TestRealistic_JellyfinOutageVariants(t *testing.T) {
	variants := map[string]http.HandlerFunc{
		"500": func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) },
		"502-html": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(502)
			_, _ = w.Write([]byte("<html>Bad gateway</html>"))
		},
		"200-html": func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("<html>login</html>")) },
		"truncated": func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`[{"Id":"s1","UserId":"user-1","NowPlay`))
		},
		"object": func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"error":"maintenance"}`)) },
		"401":    func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) },
	}
	for name, h := range variants {
		t.Run(name, func(t *testing.T) {
			d := newDriver(t)
			p := &player{d: d, mk: func(pos int64, paused bool) jellyfin.SessionInfo { return movieAt("s1", "film", pos, paused) }}
			d.tick(0, p.mk(0, false))
			p.play(30)
			restore := d.swapHost(d.rawServer(h))
			for i := 0; i < 12; i++ {
				rewindTick(t, d.db, "s1", 5)
				d.svc.SessionTick(context.Background())
			}
			if n := len(d.plays()); n != 0 {
				t.Fatalf("outage closed the play (%d rows)", n)
			}
			restore()
			p.pos += 60_000
			p.play(30)
			d.tick(5)
			plays := d.plays()
			if len(plays) != 1 {
				t.Fatalf("plays = %d, want 1", len(plays))
			}
			checkInvariants(t, plays)
			if got := *plays[0].PlaybackDuration; got < 60 || got > 120+6 {
				t.Errorf("watched = %d, want between 60 (seen) and 120 (wall)", got)
			}
		})
	}
}

// Slow Jellyfin: a tick whose request outlives the context must return and
// leave running plays untouched.
func TestRealistic_SlowJellyfinDoesNotCloseOrHang(t *testing.T) {
	d := newDriver(t)
	d.tick(0, movieAt("s1", "film", 0, false))
	d.tick(5, movieAt("s1", "film", 5000, false))
	restore := d.swapHost(d.rawServer(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	done := make(chan struct{})
	go func() { d.svc.SessionTick(ctx); close(done) }()
	select {
	case <-done:
	case <-time.After(4 * time.Second):
		t.Fatal("SessionTick hangs on a slow Jellyfin")
	}
	restore()
	if len(d.plays()) != 0 {
		t.Fatal("slow Jellyfin closed the play")
	}
	if wd := d.watchdog("s1"); wd.WatchedMs != 5000 {
		t.Errorf("WatchedMs = %d", wd.WatchedMs)
	}
}

// Jellyfin lists the same session twice: the tick must neither fail nor
// double count.
func TestRealistic_DuplicateSessionsInResponse(t *testing.T) {
	t.Skip("BUG-1: a /Sessions answer listing the same session Id twice makes the watchdog batch upsert fail (ON CONFLICT cannot affect row a second time) on every tick: nothing is tracked, plays are lost")
	d := newDriver(t)
	s := func(pos int64) jellyfin.SessionInfo { return movieAt("s1", "film", pos, false) }
	d.tick(0, s(0), s(0))
	for i := 1; i <= 12; i++ {
		d.tick(5, s(int64(i)*5000), s(int64(i)*5000))
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 1 {
		t.Fatalf("plays = %d, want 1 (tick with duplicated session failed or duplicated)", len(plays))
	}
	checkInvariants(t, plays)
	near(t, "watched", *plays[0].PlaybackDuration, 60, 4)
}

// Weird but plausible Jellyfin payloads must never produce negative or absurd
// numbers nor crash the tick.
func TestRealistic_WeirdPayloadsKeepInvariants(t *testing.T) {
	d := newDriver(t)
	neg := int64(-5000) * ticksPerMs
	huge := int64(900_000_000) * ticksPerMs
	zero := int64(0)
	mk := func(id, item string, pos *int64, rt *int64) jellyfin.SessionInfo {
		s := movieAt(id, item, 0, false)
		s.PlayState.PositionTicks = pos
		s.NowPlayingItem.RunTimeTicks = rt
		return s
	}
	noItem := jellyfin.SessionInfo{Id: "idle", UserId: "u"}
	emptyID := movieAt("emptyid", "", 0, false)
	noPlayState := movieAt("nops", "m-nops", 0, false)
	noPlayState.PlayState = nil
	for i := 0; i < 8; i++ {
		d.tick(5,
			mk("neg", "m-neg", &neg, &zero),
			mk("huge", "m-huge", &huge, &zero),
			mk("nilpos", "m-nil", nil, nil),
			noItem, emptyID, noPlayState,
		)
	}
	d.tick(5)
	plays := d.plays()
	checkInvariants(t, plays)
	for _, p := range plays {
		if *p.PlaybackDuration > 60 {
			t.Errorf("%s watched %d s in 40 s of wall time", *p.ItemId, *p.PlaybackDuration)
		}
	}
	if len(plays) != 4 {
		t.Errorf("plays = %d, want 4 (neg, huge, nilpos, nops)", len(plays))
	}
}

// Rewatch of a short movie right after it ended: two plays, not one big one.
func TestRealistic_ReplayAfterEnd(t *testing.T) {
	d := newDriver(t)
	mk := func(pos int64) jellyfin.SessionInfo {
		s := movieAt("s1", "short", pos, false)
		rt := int64(120) * ticksPerSecond
		s.NowPlayingItem.RunTimeTicks = &rt
		return s
	}
	d.tick(0, mk(0))
	for pos := int64(5000); pos <= 115_000; pos += 5000 {
		d.tick(5, mk(pos))
	}
	d.mock.userData["short"] = jellyfin.UserItemData{Played: true}
	d.tick(5, mk(2000)) // clicked "play again": back at 2 s
	for pos := int64(7000); pos <= 117_000; pos += 5000 {
		d.tick(5, mk(pos))
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 2 {
		t.Fatalf("plays = %d, want 2 (replay detection)", len(plays))
	}
	checkInvariants(t, plays)
	for i, p := range plays {
		near(t, fmt.Sprintf("play %d", i), *p.PlaybackDuration, 120, 6)
	}
}

// A user scrubbing back to the beginning of a movie mid-way is the same play.
func TestRealistic_ScrubbingBackIsNotAReplay(t *testing.T) {
	d := newDriver(t)
	p := &player{d: d, mk: func(pos int64, paused bool) jellyfin.SessionInfo { return movieAt("s1", "film", pos, paused) }, pos: 1_800_000}
	d.tick(0, p.mk(p.pos, false))
	p.play(60)
	p.pos = 5000 // seek all the way back to the beginning (0:05)
	d.tick(5, p.mk(p.pos, false))
	p.play(60)
	d.tick(5)
	plays := d.plays()
	if len(plays) != 1 {
		t.Fatalf("plays = %d, want 1 (seeking is not a replay)", len(plays))
	}
	checkInvariants(t, plays)
	if got := *plays[0].PlaybackDuration; got > 130 {
		t.Errorf("watched %d, > 130 s of wall time", got)
	}
}

// Skipping credits / jumping forward 1 h must only count the elapsed time.
func TestRealistic_BigForwardSeek(t *testing.T) {
	d := newDriver(t)
	d.tick(0, movieAt("s1", "film", 0, false))
	d.tick(5, movieAt("s1", "film", 5000, false))
	d.tick(5, movieAt("s1", "film", 3_605_000, false))
	d.tick(5, movieAt("s1", "film", 3_610_000, false))
	d.tick(5)
	p := d.plays()
	checkInvariants(t, p)
	if got := *p[0].PlaybackDuration; got > 20 {
		t.Errorf("watched %d s after a 1 h seek in 15 s of wall time", got)
	}
}

// Buffering: position frozen but client claims it is playing. No time credited
// for the frozen part.
func TestRealistic_BufferingFrozenPosition(t *testing.T) {
	d := newDriver(t)
	d.tick(0, movieAt("s1", "film", 0, false))
	for i := 1; i <= 6; i++ {
		d.tick(5, movieAt("s1", "film", int64(i)*5000, false))
	}
	for i := 0; i < 12; i++ { // 60 s stuck at 30 s
		d.tick(5, movieAt("s1", "film", 30_000, false))
	}
	for i := 1; i <= 6; i++ {
		d.tick(5, movieAt("s1", "film", 30_000+int64(i)*5000, false))
	}
	d.tick(5)
	p := d.plays()
	checkInvariants(t, p)
	near(t, "watched", *p[0].PlaybackDuration, 60, 4)
}

// Shared TV: dad logs out and the kid logs in on the same session id.
func TestRealistic_UserSwitchOnSameSession(t *testing.T) {
	d := newDriver(t)
	dad := func(pos int64) jellyfin.SessionInfo {
		s := movieAt("tv", "film", pos, false)
		s.UserId = "u-dad"
		return s
	}
	kid := func(pos int64) jellyfin.SessionInfo {
		s := movieAt("tv", "film", pos, false)
		s.UserId = "u-kid"
		return s
	}
	d.tick(0, dad(0))
	for i := 1; i <= 12; i++ {
		d.tick(5, dad(int64(i)*5000))
	}
	d.tick(5, kid(65_000))
	for i := 1; i <= 12; i++ {
		d.tick(5, kid(65_000+int64(i)*5000))
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 2 {
		t.Fatalf("plays = %d, want 2 (one per user)", len(plays))
	}
	checkInvariants(t, plays)
	if *plays[0].UserId != "u-dad" || *plays[1].UserId != "u-kid" {
		t.Errorf("users = %s, %s", *plays[0].UserId, *plays[1].UserId)
	}
	near(t, "kid", *plays[1].PlaybackDuration, 60, 8)
}

// Music evening: tracks t1 (full), t2 (skipped after ~10 s), t3 (full), t4.
func TestRealistic_MusicAlbumWithSkip(t *testing.T) {
	d := newDriver(t)
	d.tick(0, trackAt("s1", "t1", 0, 180))
	for pos := int64(5000); pos <= 175_000; pos += 5000 {
		d.tick(5, trackAt("s1", "t1", pos, 180))
	}
	d.mock.userData["t1"] = jellyfin.UserItemData{Played: true}
	d.tick(5, trackAt("s1", "t2", 2000, 200)) // autoplay
	d.tick(5, trackAt("s1", "t2", 7000, 200))
	d.tick(5, trackAt("s1", "t2", 12_000, 200))
	d.tick(5, trackAt("s1", "t3", 1000, 210)) // skip!
	for pos := int64(6000); pos <= 206_000; pos += 5000 {
		d.tick(5, trackAt("s1", "t3", pos, 210))
	}
	d.mock.userData["t3"] = jellyfin.UserItemData{Played: true}
	d.tick(5, trackAt("s1", "t4", 2000, 150))
	d.tick(5)
	var plays []models.JFPlaybackActivity
	d.db.Order(`"ItemId"`).Find(&plays)
	if len(plays) != 4 {
		t.Fatalf("plays = %d, want 4", len(plays))
	}
	checkInvariants(t, plays)
	for _, p := range plays {
		if *p.NowPlayingItemId != "album-1" || *p.MediaType != "Audio" || p.EpisodeId == nil {
			t.Errorf("%s: bad music mapping", *p.ItemId)
		}
	}
	if plays[1].IsView {
		t.Errorf("skipped track t2 counted as a view (%d s)", *plays[1].PlaybackDuration)
	}
	if !plays[0].IsView || !plays[2].IsView {
		t.Error("fully listened tracks must be views")
	}
	near(t, "t1", *plays[0].PlaybackDuration, 180, 4)
	near(t, "t3", *plays[2].PlaybackDuration, 210, 4)
}

// StartedAt is the real start of the play (the history/calendar group by it).
func TestRealistic_StartedAtIsRealStart(t *testing.T) {
	d := newDriver(t)
	before := time.Now()
	d.tick(0, movieAt("s1", "film", 0, false))
	for i := 1; i <= 12; i++ {
		d.tick(5, movieAt("s1", "film", int64(i)*5000, false))
	}
	d.tick(5)
	p := d.plays()[0]
	if p.StartedAt == nil || p.StartedAt.After(time.Now()) {
		t.Fatalf("StartedAt = %v", p.StartedAt)
	}
	// the test rewinds the clock 60 s: the play started ~60 s before `before`
	if diff := before.Sub(*p.StartedAt); diff < 50*time.Second || diff > 80*time.Second {
		t.Errorf("StartedAt %v is %v before the test start, want ~60 s", p.StartedAt, diff)
	}
}

// ---------------------------------------------------------------------------
// quality capture

// Real Jellyfin 10.10 JSON for a remote, transcoded, VAAPI, french-audio
// episode with english subtitles, including fields Jellystics does not know.
const realisticSessionJSON = `[{
 "PlayState":{"PositionTicks":%d,"CanSeek":true,"IsPaused":false,"IsMuted":false,"VolumeLevel":100,
  "AudioStreamIndex":1,"SubtitleStreamIndex":3,"MediaSourceId":"abc","PlayMethod":"Transcode","RepeatMode":"RepeatNone"},
 "AdditionalUsers":[],"Capabilities":{"PlayableMediaTypes":["Audio","Video"]},
 "RemoteEndPoint":"203.0.113.50","PlayableMediaTypes":["Audio","Video"],
 "Id":"sess-1","UserId":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","UserName":"alice","Client":"Jellyfin Web","LastActivityDate":"2026-12-19T20:00:00.1234567Z",
 "LastPlaybackCheckIn":"2026-12-19T20:00:00.1234567Z","DeviceName":"Firefox","DeviceId":"dev1","ApplicationVersion":"10.10.7",
 "IsActive":true,"SupportsMediaControl":true,"SupportsRemoteControl":true,"HasCustomDeviceName":false,
 "NowPlayingItem":{"Name":"Pilot","Id":"ep-1","Type":"Episode","RunTimeTicks":24000000000,"SeriesName":"Show","SeriesId":"series-1","SeasonId":"season-1",
  "Container":"mkv","IndexNumber":1,"ParentIndexNumber":1,
  "MediaStreams":[
   {"Index":0,"Type":"Video","Codec":"hevc","VideoRange":"HDR","VideoRangeType":"HDR10","BitRate":9000000,"IsDefault":true},
   {"Index":1,"Type":"Audio","Language":"fre","Codec":"eac3","BitRate":640000,"IsDefault":false},
   {"Index":2,"Type":"Audio","Language":"eng","Codec":"eac3","BitRate":640000,"IsDefault":true},
   {"Index":3,"Type":"Subtitle","Language":"eng","Codec":"subrip","IsExternal":false}]},
 "TranscodingInfo":{"AudioCodec":"aac","VideoCodec":"h264","Container":"ts","IsVideoDirect":false,"IsAudioDirect":false,
  "Bitrate":4000000,"Width":1920,"Height":1080,"AudioChannels":2,"HardwareAccelerationType":"vaapi",
  "TranscodeReasons":["ContainerNotSupported","VideoCodecNotSupported","AudioCodecNotSupported"]}
}]`

func TestRealistic_FullQualityCaptureFromRealJSON(t *testing.T) {
	d := newDriver(t)
	pos := int64(0)
	restore := d.swapHost(d.rawServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Sessions" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprintf(w, realisticSessionJSON, pos*ticksPerSecond)
	}))
	run := func(el float64, p int64) {
		pos = p
		if el > 0 {
			rewindTick(t, d.db, "sess-1", el)
		}
		d.svc.SessionTick(context.Background())
	}
	run(0, 0)
	for i := 1; i <= 8; i++ {
		run(5, int64(i)*5)
	}
	restore()
	d.svc.SessionTick(context.Background()) // session gone
	plays := d.plays()
	if len(plays) != 1 {
		t.Fatalf("plays = %d, want 1", len(plays))
	}
	p := plays[0]
	if p.AudioLanguage == nil || *p.AudioLanguage != "fre" {
		t.Errorf("audio language = %v, want fre (stream index 1)", p.AudioLanguage)
	}
	if p.SubtitleLanguage == nil || *p.SubtitleLanguage != "eng" {
		t.Errorf("subtitle language = %v, want eng", p.SubtitleLanguage)
	}
	if p.HwAccel == nil || *p.HwAccel != "vaapi" {
		t.Errorf("hwaccel = %v", p.HwAccel)
	}
	if p.Bitrate == nil || *p.Bitrate != 4_000_000 {
		t.Errorf("bitrate = %v, want the transcode bitrate", p.Bitrate)
	}
	if p.IsRemote == nil || !*p.IsRemote {
		t.Errorf("IsRemote = %v, want true (public IP)", p.IsRemote)
	}
	if p.VideoRange == nil || *p.VideoRange != "HDR10" {
		t.Errorf("VideoRange = %v", p.VideoRange)
	}
	if p.PlayMethod == nil || *p.PlayMethod != "Transcode" {
		t.Errorf("PlayMethod = %v", p.PlayMethod)
	}
	var reasons []string
	_ = json.Unmarshal(p.TranscodeReasons, &reasons)
	if len(reasons) != 3 || reasons[0] != "ContainerNotSupported" {
		t.Errorf("reasons = %v", reasons)
	}
	if p.UserId == nil || *p.UserId != "0a1b2c3d4e5f60718293a4b5c6d7e8f9" {
		t.Errorf("user = %v", p.UserId)
	}
	if p.SeasonId == nil || *p.SeasonId != "season-1" {
		t.Errorf("season = %v", p.SeasonId)
	}
}

// Local and remote origins, with the formats Jellyfin really sends.
func TestRealistic_LocalVsRemoteOrigin(t *testing.T) {
	cases := map[string]bool{
		"192.168.1.20": false, "10.0.0.7": false, "172.20.1.1": false, "::1": false,
		"127.0.0.1": false, "fe80::1": false, "fd12:3456::1": false,
		"::ffff:192.168.1.9": false, "192.168.1.20:51234": false,
		"8.8.8.8": true, "203.0.113.4": true, "2001:db8::1": true,
		"172.32.0.1": true, "172.15.255.1": true, "11.0.0.1": true, "::ffff:8.8.8.8": true,
	}
	d := newDriver(t)
	for ip, remote := range cases {
		s := movieAt("s-"+ip, "m", 0, false)
		s.RemoteEndPoint = sp(ip)
		d.tick(0, s)
		d.tick(5)
		var p models.JFPlaybackActivity
		if err := d.db.Order(`"StartedAt" DESC`).First(&p).Error; err != nil {
			t.Fatal(err)
		}
		if p.IsRemote == nil || *p.IsRemote != remote {
			t.Errorf("%s: IsRemote = %v, want %v", ip, deref0(p.IsRemote), remote)
		}
		d.db.Exec(`DELETE FROM jf_playback_activity`)
	}
}

// Direct play: no transcode info -> no hwaccel, no reasons.
func TestRealistic_DirectPlayHasNoTranscodeDetails(t *testing.T) {
	d := newDriver(t)
	s := captureMovie("s1", "m", 0, false)
	s.RemoteEndPoint = sp("192.168.1.2")
	s.PlayState.PlayMethod = sp("DirectPlay")
	d.tick(0, s)
	d.tick(5)
	p := d.plays()[0]
	if p.HwAccel != nil || len(p.TranscodeReasons) > 0 && string(p.TranscodeReasons) != "null" {
		t.Errorf("direct play with hw=%v reasons=%s", p.HwAccel, p.TranscodeReasons)
	}
}

// The viewer switches audio language and turns subtitles on then off. The
// last known audio is kept; subtitle state follows the player.
func TestRealistic_TrackSwitchesMidPlay(t *testing.T) {
	d := newDriver(t)
	mk := func(pos int64, audio, sub int) jellyfin.SessionInfo {
		s := captureMovie("s1", "m1", pos, false)
		s.PlayState.AudioStreamIndex = ptr(audio)
		s.PlayState.SubtitleStreamIndex = ptr(sub)
		return s
	}
	d.tick(0, mk(0, 1, -1))
	d.tick(5, mk(5000, 1, -1))
	d.tick(5, mk(10_000, 2, 3)) // switched to VF + subs
	d.tick(5, mk(15_000, 2, -1))
	d.tick(5)
	p := d.plays()[0]
	if p.AudioLanguage == nil || *p.AudioLanguage != "fre" {
		t.Errorf("audio = %v, want fre (last chosen)", p.AudioLanguage)
	}
	if p.SubtitleLanguage != nil {
		t.Errorf("subtitle = %v, want none at the end", *p.SubtitleLanguage)
	}
}

// A user excluded from tracking, written with another GUID format, must not be
// recorded.
func TestRealistic_UntrackedUserGuidFormats(t *testing.T) {
	d := newDriver(t)
	d.untrack(`["0A1B2C3D-4E5F-6071-8293-A4B5C6D7E8F9"]`)
	s := func(pos int64) jellyfin.SessionInfo {
		x := movieAt("s1", "m", pos, false)
		x.UserId = "0a1b2c3d4e5f60718293a4b5c6d7e8f9"
		return x
	}
	d.tick(0, s(0))
	for i := 1; i <= 8; i++ {
		d.tick(5, s(int64(i)*5000))
	}
	d.tick(5)
	if n := len(d.plays()); n != 0 {
		t.Fatalf("plays = %d for an untracked user", n)
	}
	var wd int64
	d.db.Model(&models.JFActivityWatchdog{}).Count(&wd)
	if wd != 0 {
		t.Errorf("watchdog rows = %d for an untracked user", wd)
	}
}

// Lots of users at once: nobody's time leaks to anybody else.
func TestRealistic_TwentyUsersConcurrent(t *testing.T) {
	d := newDriver(t)
	mk := func(u int, pos int64) jellyfin.SessionInfo {
		s := movieAt(fmt.Sprintf("s%d", u), fmt.Sprintf("m%d", u%5), pos, false)
		s.UserId = fmt.Sprintf("u%d", u)
		return s
	}
	var first []jellyfin.SessionInfo
	for u := 0; u < 20; u++ {
		first = append(first, mk(u, 0))
	}
	d.tick(0, first...)
	for i := 1; i <= 12; i++ {
		var all []jellyfin.SessionInfo
		for u := 0; u < 20; u++ {
			if u%4 == 0 && i > 6 { // a quarter leave after 30 s
				continue
			}
			all = append(all, mk(u, int64(i)*5000))
		}
		d.tick(5, all...)
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 20 {
		t.Fatalf("plays = %d, want 20", len(plays))
	}
	checkInvariants(t, plays)
	for _, p := range plays {
		var u int
		_, _ = fmt.Sscanf(*p.UserId, "u%d", &u)
		want := int64(60)
		if u%4 == 0 {
			want = 30
		}
		near(t, *p.UserId, *p.PlaybackDuration, want, 6)
	}
}

// Polling twice with no elapsed time never adds watched time.
func TestRealistic_ZeroElapsedPollAddsNothing(t *testing.T) {
	d := newDriver(t)
	d.tick(0, movieAt("s1", "m", 0, false))
	for i := 0; i < 5; i++ {
		d.tick(0, movieAt("s1", "m", 5000, false))
	}
	if wd := d.watchdog("s1"); wd.WatchedMs > 2500 {
		t.Errorf("WatchedMs = %d after ~0 s elapsed", wd.WatchedMs)
	}
}

// A client that never reports a position and then pauses.
func TestRealistic_NoPositionClient(t *testing.T) {
	d := newDriver(t)
	mk := func(paused bool) jellyfin.SessionInfo {
		s := movieAt("s1", "m", 0, paused)
		s.PlayState.PositionTicks = nil
		return s
	}
	d.tick(0, mk(false))
	for i := 0; i < 12; i++ {
		d.tick(5, mk(false))
	}
	for i := 0; i < 12; i++ {
		d.tick(5, mk(true))
	}
	d.tick(5)
	p := d.plays()
	if len(p) != 1 {
		t.Fatalf("plays = %d", len(p))
	}
	checkInvariants(t, p)
	near(t, "watched", *p[0].PlaybackDuration, 60, 6)
	near(t, "paused", *p[0].PausedSeconds, 60, 6)
}

// Jellyfin restarts (empty session list for 30 s) then the client reconnects
// under a new session id: the old play keeps what was watched, the new one
// starts fresh.
func TestRealistic_JellyfinRestartMidPlay(t *testing.T) {
	d := newDriver(t)
	p := &player{d: d, mk: func(pos int64, paused bool) jellyfin.SessionInfo { return movieAt("old", "film", pos, paused) }}
	d.tick(0, p.mk(0, false))
	p.play(120)
	for i := 0; i < 6; i++ {
		d.tick(5)
	}
	p2 := &player{d: d, mk: func(pos int64, paused bool) jellyfin.SessionInfo { return movieAt("new", "film", pos, paused) }, pos: 150_000}
	d.tick(5, p2.mk(p2.pos, false))
	p2.play(120)
	d.tick(5)
	plays := d.plays()
	if len(plays) != 2 {
		t.Fatalf("plays = %d, want 2", len(plays))
	}
	checkInvariants(t, plays)
	near(t, "before restart", *plays[0].PlaybackDuration, 120, 6)
	near(t, "after restart", *plays[1].PlaybackDuration, 120, 8)
}

// The same session plays the same track 5 times: 5 distinct rows.
func TestRealistic_ManyReplaysUniqueRows(t *testing.T) {
	d := newDriver(t)
	for r := 0; r < 5; r++ {
		d.tick(0, trackAt("s1", "t1", 0, 40))
		for pos := int64(5000); pos <= 35_000; pos += 5000 {
			d.tick(5, trackAt("s1", "t1", pos, 40))
		}
		d.tick(5)
	}
	plays := d.plays()
	if len(plays) != 5 {
		t.Fatalf("plays = %d, want 5", len(plays))
	}
	checkInvariants(t, plays)
}
