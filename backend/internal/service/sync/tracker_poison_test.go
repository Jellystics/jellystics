package sync

import (
	"strings"
	"testing"

	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/ws"
)

// ---------------------------------------------------------------------------
// duplicated sessions in one /Sessions answer

// A triple listing behaves exactly like a single one: one watchdog row, one
// play, the time counted once.
func TestDuplicateSessions_TripleListingCountsOnce(t *testing.T) {
	d := newDriver(t)
	s := func(pos int64) jellyfin.SessionInfo { return movieAt("s1", "film", pos, false) }
	d.tick(0, s(0), s(0), s(0))
	for i := 1; i <= 12; i++ {
		d.tick(5, s(int64(i)*5000), s(int64(i)*5000), s(int64(i)*5000))
	}
	var rows int64
	d.db.Raw(`SELECT count(*) FROM jf_activity_watchdog`).Scan(&rows)
	if rows != 1 {
		t.Fatalf("watchdog rows = %d, want 1", rows)
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 1 {
		t.Fatalf("plays = %d, want 1", len(plays))
	}
	checkInvariants(t, plays)
	near(t, "watched", *plays[0].PlaybackDuration, 60, 4)
}

// Defined behaviour with different contents: the FIRST listing of a session
// Id is the one tracked, whatever the later ones say (a duplicated Id is a
// Jellyfin glitch, not a second player).
func TestDuplicateSessions_FirstListingWins(t *testing.T) {
	d := newDriver(t)
	for i := 0; i <= 6; i++ {
		d.tick(map[bool]float64{true: 0, false: 5}[i == 0],
			movieAt("s1", "film-A", int64(i)*5000, false),
			movieAt("s1", "film-B", int64(i)*5000+3_000_000, true))
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 1 || plays[0].ItemId == nil || *plays[0].ItemId != "film-A" {
		t.Fatalf("plays = %+v, want a single play of film-A", plays)
	}
	near(t, "watched", *plays[0].PlaybackDuration, 30, 4)
	if n := len(d.playsOf("film-B")); n != 0 {
		t.Errorf("the shadowed listing produced %d plays", n)
	}
}

// Duplicated session of an untracked / idle shape never breaks the other
// sessions of the same tick.
func TestDuplicateSessions_OtherSessionsUnaffected(t *testing.T) {
	d := newDriver(t)
	idle := jellyfin.SessionInfo{Id: "idle", UserId: "u"}
	for i := 0; i <= 6; i++ {
		el := 5.0
		if i == 0 {
			el = 0
		}
		d.tick(el,
			idle, idle,
			movieAt("s1", "a", int64(i)*5000, false), movieAt("s1", "a", int64(i)*5000, false),
			movieAt("s2", "b", int64(i)*5000, false),
			movieAt("s2", "b", int64(i)*5000, false), idle)
	}
	d.tick(5)
	if n := len(d.plays()); n != 2 {
		t.Fatalf("plays = %d, want 2", n)
	}
	checkInvariants(t, d.plays())
}

// A tick that follows a duplicated one keeps working (no stuck state): the
// failure mode of the bug was an error repeated on every tick.
func TestDuplicateSessions_RecoversOnNextTick(t *testing.T) {
	d := newDriver(t)
	s := func(pos int64) jellyfin.SessionInfo { return movieAt("s1", "film", pos, false) }
	d.tick(0, s(0))
	d.tick(5, s(5000), s(5000))
	d.tick(5, s(10000))
	d.tick(5, s(15000), s(15000), s(15000))
	wd := d.watchdog("s1")
	near(t, "watched ms", wd.WatchedMs, 15000, 2000)
}

// Replaying the same duplicated answer twice does not double count.
func TestDuplicateSessions_ReplayedPollDoesNotDoubleCount(t *testing.T) {
	d := newDriver(t)
	s := func(pos int64) jellyfin.SessionInfo { return movieAt("s1", "film", pos, false) }
	d.tick(0, s(0))
	d.tick(5, s(5000), s(5000))
	before := d.watchdog("s1").WatchedMs
	d.tick(0, s(5000), s(5000)) // same poll again, no time elapsed
	after := d.watchdog("s1").WatchedMs
	if after != before {
		t.Fatalf("watched %d -> %d on a replayed poll", before, after)
	}
}

// ---------------------------------------------------------------------------
// NUL bytes and broken UTF-8 in a session

func nastySession(id, item string) jellyfin.SessionInfo {
	s := movieAt(id, item, 0, false)
	s.UserName = "al\x00ice"
	s.Client = "Jelly\x00fin Web"
	s.DeviceName = "Living\x00Room \xff TV"
	s.DeviceId = "dev\x00-1"
	s.ApplicationVersion = "10.\x009"
	s.NowPlayingItem.Name = "Bad\x00Name"
	s.NowPlayingItem.Type = "Movie"
	s.NowPlayingItem.MediaStreams = []jellyfin.MediaStream{
		{Type: "Video", Index: 0, Codec: "h\x00264"},
		{Type: "Audio", Index: 1, Codec: "ac3", Language: sp("fr\x00a"), IsDefault: true},
		{Type: "Subtitle", Index: 2, Codec: "srt", Language: sp("en\xffg")},
	}
	ai, si := 1, 2
	s.PlayState.AudioStreamIndex, s.PlayState.SubtitleStreamIndex = &ai, &si
	s.TranscodingInfo = &jellyfin.TranscodingInfo{TranscodeReasons: []string{"Audio\x00CodecNotSupported", "Container\xffNotSupported"}}
	s.RemoteEndPoint = sp("10.0.0.\x001")
	return s
}

func nastyDriver(t *testing.T) *driver {
	d := newDriver(t)
	for i := 0; i <= 8; i++ {
		el := 5.0
		if i == 0 {
			el = 0
		}
		s := nastySession("s1", "film-nul")
		p := int64(i) * 5000 * ticksPerMs
		s.PlayState.PositionTicks = &p
		good := movieAt("s2", "film-ok", int64(i)*5000, false)
		d.tick(el, s, good)
	}
	d.tick(5)
	return d
}

// NUL in every text field of the session (user, client, device, version,
// name, stream languages, transcode reasons, endpoint): the play is recorded,
// cleaned, and the healthy neighbour is unaffected.
func TestNulInSession_PlayRecordedCleaned(t *testing.T) {
	d := nastyDriver(t)
	plays := d.plays()
	if len(plays) != 2 {
		t.Fatalf("plays = %d, want 2", len(plays))
	}
	checkInvariants(t, plays)
	var nasty = d.playsOf("film-nul")
	if len(nasty) != 1 {
		t.Fatalf("film-nul plays = %d", len(nasty))
	}
	p := nasty[0]
	near(t, "watched", *p.PlaybackDuration, 40, 4)
	get := func(f *string) string {
		if f == nil {
			return "<nil>"
		}
		return *f
	}
	checks := map[string][2]string{
		"UserName":           {get(p.UserName), "alice"},
		"Client":             {get(p.Client), "Jellyfin Web"},
		"DeviceName":         {get(p.DeviceName), "LivingRoom � TV"},
		"DeviceId":           {get(p.DeviceId), "dev-1"},
		"ApplicationVersion": {get(p.ApplicationVersion), "10.9"},
		"NowPlayingItemName": {get(p.NowPlayingItemName), "BadName"},
		"AudioLanguage":      {get(p.AudioLanguage), "fra"},
		"SubtitleLanguage":   {get(p.SubtitleLanguage), "en�g"},
		"RemoteEndPoint":     {get(p.RemoteEndPoint), "10.0.0.1"},
	}
	for f, c := range checks {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", f, c[0], c[1])
		}
	}
	if !strings.Contains(string(p.TranscodeReasons), "AudioCodecNotSupported") ||
		strings.Contains(string(p.TranscodeReasons), `\u0000`) {
		t.Errorf("TranscodeReasons = %s", p.TranscodeReasons)
	}
	if n := d.db.Exec(`SELECT 1 FROM jf_playback_activity WHERE position(chr(0) IN coalesce("NowPlayingItemName",'')) > 0`).RowsAffected; n != 0 {
		t.Errorf("%d rows with NUL", n)
	}
}

// While the NUL session is live the watchdog row is stored cleaned and keeps
// accumulating (the previous behaviour: every tick failed and nothing was
// tracked).
func TestNulInSession_WatchdogKeepsTracking(t *testing.T) {
	d := newDriver(t)
	for i := 0; i <= 4; i++ {
		el := 5.0
		if i == 0 {
			el = 0
		}
		s := nastySession("s-nul", "film-nul")
		p := int64(i) * 5000 * ticksPerMs
		s.PlayState.PositionTicks = &p
		d.tick(el, s)
	}
	wd := d.watchdog("s-nul")
	near(t, "watched ms", wd.WatchedMs, 20000, 2500)
	if wd.UserName == nil || *wd.UserName != "alice" {
		t.Errorf("watchdog user = %v", wd.UserName)
	}
}

// A session id carrying a NUL (tracker keys, plugin lookups) neither fails
// nor loses the play.
func TestNulInSession_IdsWithNul(t *testing.T) {
	d := newDriver(t)
	for i := 0; i <= 6; i++ {
		el := 5.0
		if i == 0 {
			el = 0
		}
		s := movieAt("sess\x00ion", "it\x00em", int64(i)*5000, false)
		s.UserId = "us\x00er-9"
		d.tick(el, s)
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 1 {
		t.Fatalf("plays = %d, want 1", len(plays))
	}
	if plays[0].ItemId == nil || *plays[0].ItemId != "item" || plays[0].UserId == nil || *plays[0].UserId != "user-9" {
		t.Errorf("ids = %v %v", plays[0].ItemId, plays[0].UserId)
	}
}

// Duplicated AND poisoned session in the same answer, next to a healthy one.
func TestNulInSession_DuplicatePlusPoisonInSameTick(t *testing.T) {
	d := newDriver(t)
	for i := 0; i <= 6; i++ {
		el := 5.0
		if i == 0 {
			el = 0
		}
		bad := nastySession("s-bad", "film-nul")
		p := int64(i) * 5000 * ticksPerMs
		bad.PlayState.PositionTicks = &p
		d.tick(el, bad, movieAt("s-ok", "film-ok", int64(i)*5000, false), bad, movieAt("s-ok", "film-ok", int64(i)*5000, false))
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 2 {
		t.Fatalf("plays = %d, want 2", len(plays))
	}
	checkInvariants(t, plays)
	for _, p := range plays {
		near(t, *p.ItemId, *p.PlaybackDuration, 30, 4)
	}
}

// Unicode that is valid but odd (emoji, RTL, combining marks, a 4-byte rune)
// is kept untouched.
func TestNulInSession_ValidUnicodeUntouched(t *testing.T) {
	d := newDriver(t)
	const name = "Amélie 🎬 日本語 עברית é"
	for i := 0; i <= 6; i++ {
		el := 5.0
		if i == 0 {
			el = 0
		}
		s := movieAt("s1", "film", int64(i)*5000, false)
		s.NowPlayingItem.Name = name
		d.tick(el, s)
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 1 || plays[0].NowPlayingItemName == nil || *plays[0].NowPlayingItemName != name {
		t.Fatalf("plays = %+v", plays)
	}
}

// Crash recovery: a tracker restarted in the middle of a play whose watchdog
// row was written cleaned resumes it (no loss, no duplicate).
func TestNulInSession_RestartMidPlayResumes(t *testing.T) {
	d := newDriver(t)
	for i := 0; i <= 3; i++ {
		el := 5.0
		if i == 0 {
			el = 0
		}
		s := nastySession("s1", "film-nul")
		p := int64(i) * 5000 * ticksPerMs
		s.PlayState.PositionTicks = &p
		d.tick(el, s)
	}
	// "Restart": a brand new service on the same database and Jellyfin.
	svc2 := New(repository.New(d.db), jellyfin.NewClient(d.mock.server.URL, ""), ws.NewHub())
	d.svc = svc2
	for i := 4; i <= 8; i++ {
		s := nastySession("s1", "film-nul")
		p := int64(i) * 5000 * ticksPerMs
		s.PlayState.PositionTicks = &p
		d.tick(5, s)
	}
	d.tick(5)
	plays := d.plays()
	if len(plays) != 1 {
		t.Fatalf("plays = %d, want 1 (resumed, not duplicated)", len(plays))
	}
	near(t, "watched", *plays[0].PlaybackDuration, 40, 5)
}
