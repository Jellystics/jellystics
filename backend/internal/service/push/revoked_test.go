package push

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/config"
	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service/auth"
	"github.com/Jellystics/Jellystics/internal/testutil"
)

type countingSender struct{ endpoints []string }

func (s *countingSender) Send(_ context.Context, sub models.PushSubscription, _ []byte, _ *models.PushKeys) (int, error) {
	s.endpoints = append(s.endpoints, sub.Endpoint)
	return http.StatusCreated, nil
}

// A session whose Jellyfin token was revoked gets no notification, even though
// it never made a request again.
func TestDeliver_SkipsRevokedSessions(t *testing.T) {
	db := testutil.NewDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	jf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" || !containsToken(r, "good") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"Id":"admin","Name":"a","Policy":{"IsAdministrator":true}}`))
	}))
	t.Cleanup(jf.Close)
	cfg, err := repos.Config.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.JFHost = &jf.URL
	if err := repos.Config.Save(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	old := time.Now().AddDate(0, -6, 0).Truncate(time.Second)
	sender := &countingSender{}
	svc := newService(repos.Push, sender)
	svc.SetSessionCheck(auth.New(repos, nil, &config.Config{JWTSecret: "s"}).SessionActive)
	for _, token := range []string{"good", "revoked"} {
		if err := repos.AuthSession.Create(ctx, &models.AuthSession{Id: token, UserId: "admin", UserName: "a",
			JFToken: token, DeviceId: token, DeviceName: "d", CreatedAt: old, LastValidatedAt: old, LastSeenAt: old}); err != nil {
			t.Fatal(err)
		}
		in := SubscriptionInput{Endpoint: "https://push.example/" + token}
		in.Keys.P256dh, in.Keys.Auth = "a", "b"
		if err := svc.Subscribe(ctx, token, "admin", in); err != nil {
			t.Fatal(err)
		}
	}

	svc.deliver(ctx, []Event{{Started: true, PlayId: "1", UserId: "someone", UserName: "Alice", Name: "Movie", MediaType: "Movie"}})

	if len(sender.endpoints) != 1 || sender.endpoints[0] != "https://push.example/good" {
		t.Errorf("notified %v, want only the valid session", sender.endpoints)
	}
	subs, err := repos.Push.List(ctx)
	if err != nil || len(subs) != 1 {
		t.Errorf("subscriptions left = %v (%v), want the revoked one gone", subs, err)
	}
}

func containsToken(r *http.Request, token string) bool {
	return strings.Contains(r.Header.Get("Authorization"), `Token="`+token+`"`)
}
