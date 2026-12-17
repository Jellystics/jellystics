package sync

import (
	"context"
	gosync "sync"
	"testing"
)

// TestRefreshClient_ConcurrentWithTick runs the session ticker alongside other
// operations that refresh and use the Jellyfin client; run with -race.
func TestRefreshClient_ConcurrentWithTick(t *testing.T) {
	mock := newMockJF(t)
	svc, _ := newTestService(t, mock)
	ctx := context.Background()

	var wg gosync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			svc.SessionTick(ctx)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			if err := svc.refreshClient(ctx); err != nil {
				t.Errorf("refreshClient: %v", err)
				return
			}
			if _, err := svc.client().GetUsers(ctx); err != nil {
				t.Errorf("GetUsers: %v", err)
				return
			}
		}
	}()
	wg.Wait()
}

// TestRefreshClient_RebuildsOnlyOnChange verifies the client is reused while
// the configured host is unchanged and rebuilt when it changes.
func TestRefreshClient_RebuildsOnlyOnChange(t *testing.T) {
	mock := newMockJF(t)
	svc, db := newTestService(t, mock)
	ctx := context.Background()

	if err := svc.refreshClient(ctx); err != nil {
		t.Fatalf("refreshClient: %v", err)
	}
	first := svc.client()
	if err := svc.refreshClient(ctx); err != nil {
		t.Fatalf("refreshClient: %v", err)
	}
	if svc.client() != first {
		t.Fatal("client rebuilt although the config did not change")
	}

	if err := db.Exec(`UPDATE app_config SET "JF_HOST" = ? WHERE "ID" = 1`, mock.server.URL+"/").Error; err != nil {
		t.Fatalf("update JF_HOST: %v", err)
	}
	if err := svc.refreshClient(ctx); err != nil {
		t.Fatalf("refreshClient: %v", err)
	}
	if svc.client() == first {
		t.Fatal("client not rebuilt after the host changed")
	}
}
