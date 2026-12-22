// Package push sends Web Push notifications (VAPID) to the admins who enabled
// them in the installed Jellystics PWA: a movie or an episode started or
// stopped playing.
package push

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	webpush "github.com/SherClockHolmes/webpush-go"
)

const (
	sendTimeout = 15 * time.Second
	// ttl: a playback notification delivered later than this is useless.
	ttl = 10 * 60
	// subscriber is the VAPID "sub" contact (Apple requires a mailto: or https URL).
	subscriber = "https://github.com/Jellystics/Jellystics"
)

// Event is one playback start or stop observed by the tracker.
type Event struct {
	Started       bool
	PlayId        string // stable for the whole play: the stop replaces the start
	UserId        string
	UserName      string
	MediaType     string // Movie | Episode
	Name          string // movie or episode title
	SeriesName    *string
	Season        *int
	Episode       *int
	Year          *int
	WatchedMs     int64  // stop only
	PositionTicks *int64 // stop only: last position
	RunTimeTicks  *int64
}

// Message is the JSON payload read by the service worker (public/sw.js).
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Tag   string `json:"tag"`
	URL   string `json:"url"`
}

// Sender delivers one encrypted push; it returns the push service HTTP status.
type Sender interface {
	Send(ctx context.Context, sub models.PushSubscription, payload []byte, keys *models.PushKeys) (int, error)
}

type webpushSender struct{}

func (webpushSender) Send(ctx context.Context, sub models.PushSubscription, payload []byte, keys *models.PushKeys) (int, error) {
	res, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		Subscriber:      subscriber,
		VAPIDPublicKey:  keys.PublicKey,
		VAPIDPrivateKey: keys.PrivateKey,
		TTL:             ttl,
		Urgency:         webpush.UrgencyHigh,
	})
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	return res.StatusCode, nil
}

type Service struct {
	repo   repository.PushRepository
	sender Sender
	// sessionActive reports whether a login session is still allowed to be
	// notified; nil means every stored subscription is.
	sessionActive func(ctx context.Context, sessionId string) bool
}

// SetSessionCheck installs the check run before notifying a session: a
// subscription must not outlive the admin rights it was created with.
func (s *Service) SetSessionCheck(fn func(ctx context.Context, sessionId string) bool) {
	s.sessionActive = fn
}

// activeOnly drops the subscriptions whose login session is over.
func (s *Service) activeOnly(ctx context.Context, subs []models.PushSubscription) []models.PushSubscription {
	if s.sessionActive == nil {
		return subs
	}
	active := map[string]bool{}
	out := make([]models.PushSubscription, 0, len(subs))
	for _, sub := range subs {
		ok, seen := active[sub.AuthSessionId]
		if !seen {
			ok = s.sessionActive(ctx, sub.AuthSessionId)
			active[sub.AuthSessionId] = ok
		}
		if ok {
			out = append(out, sub)
		}
	}
	return out
}

func New(repos *repository.Container) *Service {
	return newService(repos.Push, webpushSender{})
}

func newService(repo repository.PushRepository, sender Sender) *Service {
	return &Service{repo: repo, sender: sender}
}

func (s *Service) keys(ctx context.Context) (*models.PushKeys, error) {
	return s.repo.GetOrCreateKeys(ctx, func() (string, string, error) {
		priv, pub, err := webpush.GenerateVAPIDKeys()
		return pub, priv, err
	})
}

// PublicKey returns the VAPID application server key (generated on first use).
func (s *Service) PublicKey(ctx context.Context) (string, error) {
	k, err := s.keys(ctx)
	if err != nil {
		return "", err
	}
	return k.PublicKey, nil
}

// SubscriptionInput is the browser PushSubscription plus the UI language.
type SubscriptionInput struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Lang string `json:"lang"`
}

var ErrInvalidSubscription = errors.New("invalid push subscription")

func (s *Service) Subscribe(ctx context.Context, sessionId, userId string, in SubscriptionInput) error {
	if sessionId == "" || !strings.HasPrefix(in.Endpoint, "https://") || in.Keys.P256dh == "" || in.Keys.Auth == "" {
		return ErrInvalidSubscription
	}
	return s.repo.UpsertSubscription(ctx, &models.PushSubscription{
		AuthSessionId: sessionId,
		UserId:        userId,
		Endpoint:      in.Endpoint,
		P256dh:        in.Keys.P256dh,
		Auth:          in.Keys.Auth,
		Lang:          normLang(in.Lang),
	})
}

func (s *Service) Unsubscribe(ctx context.Context, sessionId, endpoint string) error {
	return s.repo.DeleteBySessionEndpoint(ctx, sessionId, endpoint)
}

// Test sends a test notification to the caller's own devices; it returns how
// many were delivered.
func (s *Service) Test(ctx context.Context, sessionId string) (int, error) {
	subs, err := s.repo.ListBySession(ctx, sessionId)
	if err != nil {
		return 0, err
	}
	keys, err := s.keys(ctx)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, sub := range subs {
		m := Message{Title: "Jellystics", Body: tr(sub.Lang).test, Tag: "test", URL: "/settings/notifications"}
		if s.send(ctx, sub, m, keys) == sendOK {
			n++
		}
	}
	return n, nil
}

// NotifyPlayback sends the events in the background: it never blocks the tracker.
func (s *Service) NotifyPlayback(events []Event) {
	if len(events) == 0 {
		return
	}
	go s.deliver(context.Background(), events)
}

func (s *Service) deliver(ctx context.Context, events []Event) {
	subs, err := s.repo.List(ctx)
	if err != nil {
		log.Printf("[push] cannot list subscriptions: %v", err)
		return
	}
	subs = s.activeOnly(ctx, subs)
	if len(subs) == 0 {
		return
	}
	keys, err := s.keys(ctx)
	if err != nil {
		log.Printf("[push] cannot load VAPID keys: %v", err)
		return
	}
	gone := map[string]bool{}
	for _, ev := range events {
		for _, sub := range subs {
			if gone[sub.Endpoint] || sub.UserId == ev.UserId {
				continue // never notify an admin about their own playback
			}
			if res := s.send(ctx, sub, format(ev, sub.Lang), keys); res == sendGone {
				gone[sub.Endpoint] = true
			}
		}
	}
}

type sendResult int

const (
	sendOK sendResult = iota
	sendFailed
	sendGone // subscription expired and deleted
)

// send delivers one message; on 404/410 the subscription is deleted.
func (s *Service) send(ctx context.Context, sub models.PushSubscription, m Message, keys *models.PushKeys) sendResult {
	payload, err := json.Marshal(m)
	if err != nil {
		return sendFailed
	}
	cctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	status, err := s.sender.Send(cctx, sub, payload, keys)
	switch {
	case err != nil:
		log.Printf("[push] send failed: %v", err)
		return sendFailed
	case status == http.StatusNotFound || status == http.StatusGone:
		if err := s.repo.DeleteByEndpoint(ctx, sub.Endpoint); err != nil {
			log.Printf("[push] cannot delete expired subscription: %v", err)
		}
		return sendGone
	case status >= 300:
		log.Printf("[push] push service answered %d", status)
		return sendFailed
	}
	return sendOK
}

// ─── Text ─────────────────────────────────────────────────────────────────────

type texts struct {
	watching, stopped, test string
	hour                    func(h, m int64) string
	minutes                 func(m int64) string
	lessThanMinute          string
	percent                 func(p int64) string
}

var langs = map[string]texts{
	"fr": {
		watching: "%s regarde", stopped: "%s a arrêté",
		test:           "Les notifications de lecture sont activées sur cet appareil.",
		hour:           func(h, m int64) string { return fmt.Sprintf("%d h %02d", h, m) },
		minutes:        func(m int64) string { return fmt.Sprintf("%d min", m) },
		lessThanMinute: "< 1 min",
		percent:        func(p int64) string { return fmt.Sprintf("(%d %%)", p) },
	},
	"en": {
		watching: "%s is watching", stopped: "%s stopped",
		test:           "Playback notifications are enabled on this device.",
		hour:           func(h, m int64) string { return fmt.Sprintf("%dh %02dm", h, m) },
		minutes:        func(m int64) string { return fmt.Sprintf("%d min", m) },
		lessThanMinute: "< 1 min",
		percent:        func(p int64) string { return fmt.Sprintf("(%d%%)", p) },
	},
	"es": {
		watching: "%s está viendo", stopped: "%s ha parado",
		test:           "Las notificaciones de reproducción están activadas en este dispositivo.",
		hour:           func(h, m int64) string { return fmt.Sprintf("%d h %02d", h, m) },
		minutes:        func(m int64) string { return fmt.Sprintf("%d min", m) },
		lessThanMinute: "< 1 min",
		percent:        func(p int64) string { return fmt.Sprintf("(%d %%)", p) },
	},
}

func normLang(l string) string {
	l = strings.ToLower(l)
	if i := strings.IndexAny(l, "-_"); i > 0 {
		l = l[:i]
	}
	if _, ok := langs[l]; ok {
		return l
	}
	return "en"
}

func tr(lang string) texts { return langs[normLang(lang)] }

func (t texts) duration(ms int64) string {
	mins := ms / 60_000
	switch {
	case mins < 1:
		return t.lessThanMinute
	case mins < 60:
		return t.minutes(mins)
	default:
		return t.hour(mins/60, mins%60)
	}
}

// label is the media name: « Movie (2010) » or « Series · S02E05 – Episode ».
func label(ev Event) string {
	if ev.MediaType == "Episode" && ev.SeriesName != nil && *ev.SeriesName != "" {
		if ev.Season != nil && ev.Episode != nil {
			return fmt.Sprintf("%s · S%02dE%02d – %s", *ev.SeriesName, *ev.Season, *ev.Episode, ev.Name)
		}
		return *ev.SeriesName + " – " + ev.Name
	}
	if ev.Year != nil && *ev.Year > 0 {
		return fmt.Sprintf("%s (%d)", ev.Name, *ev.Year)
	}
	return ev.Name
}

func format(ev Event, lang string) Message {
	t := tr(lang)
	parts := []string{label(ev)}
	title := fmt.Sprintf(t.watching, ev.UserName)
	if !ev.Started {
		title = fmt.Sprintf(t.stopped, ev.UserName)
		w := t.duration(ev.WatchedMs)
		if ev.PositionTicks != nil && ev.RunTimeTicks != nil && *ev.RunTimeTicks > 0 {
			pct := *ev.PositionTicks * 100 / *ev.RunTimeTicks
			if pct > 100 {
				pct = 100
			}
			w += " " + t.percent(pct)
		}
		parts = append(parts, w)
	}
	return Message{Title: title, Body: strings.Join(parts, " · "), Tag: "play-" + ev.PlayId, URL: "/live"}
}
