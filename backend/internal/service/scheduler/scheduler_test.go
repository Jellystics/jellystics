package scheduler

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service/task"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/Jellystics/Jellystics/internal/ws"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// seedSettings writes the given JSON into app_config.settings (row ID=1, which
// the migration seeds). settingsJSON must be a valid JSON object string.
func seedSettings(t *testing.T, db *gorm.DB, settingsJSON string) {
	t.Helper()
	if err := db.Exec(`UPDATE app_config SET settings = ?::jsonb WHERE "ID" = 1`, settingsJSON).Error; err != nil {
		t.Fatalf("seed settings: %v", err)
	}
}

func newScheduler(t *testing.T) (*Scheduler, *gorm.DB) {
	db := testutil.NewDB(t)
	return New(repository.New(db), nil), db
}

func TestLoadTaskSettings(t *testing.T) {
	tests := []struct {
		name         string
		settingsJSON string
		want         map[string]string
	}{
		{
			// Fresh install: the full sync is scheduled with its default cron.
			name:         "empty settings object",
			settingsJSON: `{}`,
			want:         map[string]string{"Full Jellyfin Sync": defaultFullSyncCron},
		},
		{
			// Settings present but no Tasks key -> the full sync still runs.
			name:         "settings without Tasks key",
			settingsJSON: `{"other":"value"}`,
			want:         map[string]string{"Full Jellyfin Sync": defaultFullSyncCron},
		},
		{
			// Tasks present but empty -> Full Sync added with its default cron.
			name:         "empty Tasks map defaults Full Sync",
			settingsJSON: `{"Tasks":{}}`,
			want: map[string]string{
				"Full Jellyfin Sync": defaultFullSyncCron,
			},
		},
		{
			// Full Sync with a custom cronExpression overrides the default.
			name:         "Full Sync override cron",
			settingsJSON: `{"Tasks":{"Full Jellyfin Sync":{"cronExpression":"30 2 * * *"}}}`,
			want: map[string]string{
				"Full Jellyfin Sync": "30 2 * * *",
			},
		},
		{
			// Empty cronExpression falls back to default for Full Sync.
			name:         "Full Sync empty cron falls back to default",
			settingsJSON: `{"Tasks":{"Full Jellyfin Sync":{"cronExpression":""}}}`,
			want: map[string]string{
				"Full Jellyfin Sync": defaultFullSyncCron,
			},
		},
		{
			// Optional task enabled with no cron -> uses its default cron.
			name:         "optional enabled uses default cron",
			settingsJSON: `{"Tasks":{"Recently Added Sync":{"enabled":true}}}`,
			want: map[string]string{
				"Full Jellyfin Sync":  defaultFullSyncCron,
				"Recently Added Sync": optionalDefaultCron["Recently Added Sync"],
			},
		},
		{
			// Optional task enabled with custom cron -> uses configured cron.
			name:         "optional enabled with custom cron",
			settingsJSON: `{"Tasks":{"Backup":{"enabled":true,"cronExpression":"15 5 * * *"}}}`,
			want: map[string]string{
				"Full Jellyfin Sync": defaultFullSyncCron,
				"Backup":             "15 5 * * *",
			},
		},
		{
			// Optional task present but disabled -> excluded.
			name:         "optional disabled excluded",
			settingsJSON: `{"Tasks":{"Backup":{"enabled":false,"cronExpression":"15 5 * * *"}}}`,
			want: map[string]string{
				"Full Jellyfin Sync": defaultFullSyncCron,
			},
		},
		{
			// All optional tasks enabled alongside a Full Sync override.
			name: "all optionals enabled",
			settingsJSON: `{"Tasks":{
				"Full Jellyfin Sync":{"cronExpression":"0 1 * * *"},
				"Recently Added Sync":{"enabled":true},
				"Backup":{"enabled":true,"cronExpression":"15 5 * * *"},
				"Jellyfin Playback Reporting Plugin Sync":{"enabled":true}
			}}`,
			want: map[string]string{
				"Full Jellyfin Sync":                      "0 1 * * *",
				"Recently Added Sync":                     optionalDefaultCron["Recently Added Sync"],
				"Backup":                                  "15 5 * * *",
				"Jellyfin Playback Reporting Plugin Sync": optionalDefaultCron["Jellyfin Playback Reporting Plugin Sync"],
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, db := newScheduler(t)
			seedSettings(t, db, tc.settingsJSON)

			got, err := s.loadTaskSettings(context.Background())
			if err != nil {
				t.Fatalf("loadTaskSettings: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("result size = %d (%v), want %d (%v)", len(got), got, len(tc.want), tc.want)
			}
			for name, wantExpr := range tc.want {
				if got[name] != wantExpr {
					t.Errorf("task %q cron = %q, want %q", name, got[name], wantExpr)
				}
			}
		})
	}
}

// TestLoadTaskSettings_EmptySettingsColumn covers the len(cfg.Settings)==0 path.
// Config.Get reads ID=1; we set settings to an empty JSONB value: only the
// full sync is scheduled.
func TestLoadTaskSettings_NullSettingsBranch(t *testing.T) {
	s, db := newScheduler(t)
	// Persist an AppConfig with an explicitly empty settings body via Save so we
	// exercise the repo round-trip the same way production does.
	cfg := &models.AppConfig{ID: 1, Settings: datatypes.JSON([]byte(`{}`)), ApiKeys: datatypes.JSON([]byte(`[]`))}
	if err := repository.New(db).Config.Save(context.Background(), cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}
	got, err := s.loadTaskSettings(context.Background())
	if err != nil {
		t.Fatalf("loadTaskSettings: %v", err)
	}
	if len(got) != 1 || got[fullSyncTask] != defaultFullSyncCron {
		t.Errorf("empty settings -> result = %v, want the default full sync", got)
	}
}

// TestRunByName_Delegates proves NewRunner.RunByName forwards to the dispatch
// func and returns its result verbatim.
func TestRunByName_Delegates(t *testing.T) {
	taskSvc := task.New(repository.New(testutil.NewDB(t)), ws.NewHub())

	var gotName string
	wantErr := errors.New("dispatch failed")
	runner := NewRunner(taskSvc, func(ctx context.Context, name string) error {
		gotName = name
		return wantErr
	})

	err := runner.RunByName(context.Background(), "Full Jellyfin Sync")
	if !errors.Is(err, wantErr) {
		t.Errorf("RunByName error = %v, want %v", err, wantErr)
	}
	if gotName != "Full Jellyfin Sync" {
		t.Errorf("dispatch received name %q, want %q", gotName, "Full Jellyfin Sync")
	}

	// Success path returns nil.
	okRunner := NewRunner(taskSvc, func(ctx context.Context, name string) error { return nil })
	if err := okRunner.RunByName(context.Background(), "Backup"); err != nil {
		t.Errorf("RunByName success error = %v, want nil", err)
	}
}

func TestBackgroundJobs_EnabledByDefault(t *testing.T) {
	s, db := newScheduler(t)
	s.AddBackground("Jellystics Plugin Sync", "@every 30s", func(context.Context) {})
	ctx := context.Background()
	defer s.stop()

	seedSettings(t, db, `{}`)
	s.Start(ctx)
	if n := len(s.c.Entries()); n != 2 {
		t.Fatalf("entries = %d, want Full Sync and the background job", n)
	}

	seedSettings(t, db, `{"Tasks":{"Jellystics Plugin Sync":{"enabled":false}}}`)
	s.Reload(ctx)
	if n := len(s.c.Entries()); n != 1 { // Full Sync only
		t.Fatalf("entries = %d, want Full Sync only", n)
	}
	if !s.backgroundDisabled(ctx, "Jellystics Plugin Sync") {
		t.Fatal("explicit enabled=false must disable the job")
	}
}

// TestReload_Concurrent reloads from several goroutines (as concurrent
// settings saves do); run with -race. Exactly one cron instance must remain.
func TestReload_Concurrent(t *testing.T) {
	s, db := newScheduler(t)
	s.AddBackground("Jellystics Plugin Sync", "@every 30s", func(context.Context) {})
	seedSettings(t, db, `{"Tasks":{}}`)
	ctx := context.Background()
	s.Start(ctx)
	defer func() {
		s.mu.Lock()
		s.stop()
		s.mu.Unlock()
	}()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Reload(ctx)
		}()
	}
	wg.Wait()

	s.mu.Lock()
	n := len(s.c.Entries())
	s.mu.Unlock()
	if n != 2 { // Full Sync + background job
		t.Fatalf("entries = %d, want 2", n)
	}
}

// TestBackgroundJob_PanicIsRecovered verifies a panicking job neither crashes
// the process nor stops being scheduled.
func TestBackgroundJob_PanicIsRecovered(t *testing.T) {
	s, db := newScheduler(t)
	var runs atomic.Int32
	s.AddBackground("Panicky", "@every 1s", func(context.Context) {
		runs.Add(1)
		panic("boom")
	})
	seedSettings(t, db, `{}`)
	s.Start(context.Background())
	defer func() {
		s.mu.Lock()
		s.stop()
		s.mu.Unlock()
	}()

	deadline := time.Now().Add(5 * time.Second)
	for runs.Load() < 2 {
		if time.Now().After(deadline) {
			t.Fatalf("runs = %d, want the job to keep running after a panic", runs.Load())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// An unusable stored expression falls back to the default instead of silently
// turning the task off.
func TestStart_InvalidCronFallsBackToDefault(t *testing.T) {
	s, db := newScheduler(t)
	seedSettings(t, db, `{"Tasks":{"Full Jellyfin Sync":{"cronExpression":"99 99 * * *"},"Backup":{"enabled":true,"cronExpression":"TZ=UTC"}}}`)
	s.Start(context.Background())
	defer s.Stop()
	if n := len(s.c.Entries()); n != 2 {
		t.Fatalf("entries = %d, want both tasks on their default", n)
	}
}

func TestStop_PreventsALaterReload(t *testing.T) {
	s, db := newScheduler(t)
	seedSettings(t, db, `{}`)
	s.Start(context.Background())
	<-s.Stop().Done()
	before := s.c
	s.Reload(context.Background())
	if s.c != before {
		t.Error("Reload after Stop restarted the scheduler")
	}
}
