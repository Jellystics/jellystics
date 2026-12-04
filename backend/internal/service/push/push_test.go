package push

import (
	"context"
	"encoding/json"
	"errors"
	gosync "sync"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
)

func p[T any](v T) *T { return &v }

func TestFormat_StartMovieFr(t *testing.T) {
	m := format(Event{Started: true, PlayId: "a1", UserName: "Alice", MediaType: "Movie", Name: "Inception", Year: p(2010), Device: "Salon TV"}, "fr")
	if m.Title != "▶️ Alice regarde" || m.Body != "Inception (2010) · Salon TV" || m.Tag != "play-a1" || m.URL != "/live" {
		t.Fatalf("got %+v", m)
	}
}

func TestFormat_StartEpisodeEn(t *testing.T) {
	m := format(Event{Started: true, PlayId: "a1", UserName: "Bob", MediaType: "Episode", Name: "The Injury", SeriesName: p("The Office"), Season: p(2), Episode: p(5), Device: "iPhone"}, "en")
	if m.Title != "▶️ Bob is watching" || m.Body != "The Office · S02E05 – The Injury · iPhone" {
		t.Fatalf("got %+v", m)
	}
}

func TestFormat_StopFrWithPercent(t *testing.T) {
	m := format(Event{PlayId: "a1", UserName: "Alice", MediaType: "Movie", Name: "Inception", Device: "Salon TV",
		WatchedMs: (72*60 + 10) * 1000, PositionTicks: p(int64(85 * 10_000_000)), RunTimeTicks: p(int64(100 * 10_000_000))}, "fr")
	if m.Title != "⏹️ Alice a arrêté" || m.Body != "Inception · 1 h 12 regardés (85 %) · Salon TV" {
		t.Fatalf("got %+v", m)
	}
}

func TestFormat_StopEsShortNoRuntime(t *testing.T) {
	m := format(Event{PlayId: "a1", UserName: "Ana", MediaType: "Episode", Name: "Pilot", SeriesName: p("Lost"), WatchedMs: 10_000}, "es")
	if m.Title != "⏹️ Ana ha parado" || m.Body != "Lost – Pilot · < 1 min vistos" {
		t.Fatalf("got %+v", m)
	}
}

func TestFormat_UnknownLangFallsBackToEnglish(t *testing.T) {
	m := format(Event{PlayId: "x", UserName: "Z", MediaType: "Movie", Name: "M", WatchedMs: 12 * 60_000}, "de")
	if m.Title != "⏹️ Z stopped" || m.Body != "M · 12 min watched" {
		t.Fatalf("got %+v", m)
	}
}

// --- delivery -----------------------------------------------------------------

type fakeRepo struct {
	subs    []models.PushSubscription
	deleted []string
}

func (f *fakeRepo) GetOrCreateKeys(context.Context, func() (string, string, error)) (*models.PushKeys, error) {
	return &models.PushKeys{Id: 1, PublicKey: "pub", PrivateKey: "priv"}, nil
}
func (f *fakeRepo) UpsertSubscription(context.Context, *models.PushSubscription) error { return nil }
func (f *fakeRepo) DeleteByEndpoint(_ context.Context, e string) error {
	f.deleted = append(f.deleted, e)
	return nil
}
func (f *fakeRepo) DeleteBySessionEndpoint(context.Context, string, string) error { return nil }
func (f *fakeRepo) ListBySession(_ context.Context, sid string) ([]models.PushSubscription, error) {
	var out []models.PushSubscription
	for _, s := range f.subs {
		if s.AuthSessionId == sid {
			out = append(out, s)
		}
	}
	return out, nil
}
func (f *fakeRepo) List(context.Context) ([]models.PushSubscription, error) { return f.subs, nil }

type sent struct {
	endpoint string
	msg      Message
}

type fakeSender struct {
	mu     gosync.Mutex
	sent   []sent
	status map[string]int
}

func (f *fakeSender) Send(_ context.Context, sub models.PushSubscription, payload []byte, _ *models.PushKeys) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var m Message
	if err := json.Unmarshal(payload, &m); err != nil {
		return 0, err
	}
	f.sent = append(f.sent, sent{sub.Endpoint, m})
	if st, ok := f.status[sub.Endpoint]; ok {
		if st == 0 {
			return 0, errors.New("network down")
		}
		return st, nil
	}
	return 201, nil
}

func TestDeliver_SkipsViewerOwnSubscriptions(t *testing.T) {
	repo := &fakeRepo{subs: []models.PushSubscription{
		{Endpoint: "https://push/alice", UserId: "alice", Lang: "fr"},
		{Endpoint: "https://push/bob", UserId: "bob", Lang: "en"},
	}}
	snd := &fakeSender{}
	s := newService(repo, snd)
	s.deliver(context.Background(), []Event{{Started: true, PlayId: "1", UserId: "alice", UserName: "Alice", MediaType: "Movie", Name: "M"}})
	if len(snd.sent) != 1 || snd.sent[0].endpoint != "https://push/bob" || snd.sent[0].msg.Title != "▶️ Alice is watching" {
		t.Fatalf("sent = %+v", snd.sent)
	}
}

func TestDeliver_PurgesGoneSubscriptions(t *testing.T) {
	repo := &fakeRepo{subs: []models.PushSubscription{
		{Endpoint: "https://push/gone", UserId: "a"},
		{Endpoint: "https://push/notfound", UserId: "b"},
		{Endpoint: "https://push/err", UserId: "c"},
		{Endpoint: "https://push/ok", UserId: "d"},
	}}
	snd := &fakeSender{status: map[string]int{"https://push/gone": 410, "https://push/notfound": 404, "https://push/err": 0}}
	s := newService(repo, snd)
	s.deliver(context.Background(), []Event{{Started: true, PlayId: "1", UserId: "z", UserName: "Z", MediaType: "Movie", Name: "M"}})
	if len(snd.sent) != 4 {
		t.Fatalf("sent %d, want 4", len(snd.sent))
	}
	if len(repo.deleted) != 2 || repo.deleted[0] != "https://push/gone" || repo.deleted[1] != "https://push/notfound" {
		t.Fatalf("deleted = %v", repo.deleted)
	}
}

func TestDeliver_GoneSubscriptionNotRetriedForNextEvent(t *testing.T) {
	repo := &fakeRepo{subs: []models.PushSubscription{{Endpoint: "https://push/gone", UserId: "a"}}}
	snd := &fakeSender{status: map[string]int{"https://push/gone": 410}}
	s := newService(repo, snd)
	s.deliver(context.Background(), []Event{
		{PlayId: "1", UserId: "z", UserName: "Z", MediaType: "Movie", Name: "M"},
		{Started: true, PlayId: "2", UserId: "z", UserName: "Z", MediaType: "Movie", Name: "N"},
	})
	if len(snd.sent) != 1 || len(repo.deleted) != 1 {
		t.Fatalf("sent=%d deleted=%v", len(snd.sent), repo.deleted)
	}
}

func TestTest_SendsOnlyToCallerSession(t *testing.T) {
	repo := &fakeRepo{subs: []models.PushSubscription{
		{Endpoint: "https://push/mine", AuthSessionId: "s1", Lang: "fr"},
		{Endpoint: "https://push/other", AuthSessionId: "s2"},
	}}
	snd := &fakeSender{}
	s := newService(repo, snd)
	n, err := s.Test(context.Background(), "s1")
	if err != nil || n != 1 || len(snd.sent) != 1 || snd.sent[0].endpoint != "https://push/mine" || snd.sent[0].msg.Title != "Jellystics" {
		t.Fatalf("n=%d err=%v sent=%+v", n, err, snd.sent)
	}
}
