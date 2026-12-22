package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Jellystics/Jellystics/internal/assets"
	"github.com/Jellystics/Jellystics/internal/config"
	"github.com/Jellystics/Jellystics/internal/database"
	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"github.com/Jellystics/Jellystics/internal/migrations"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/router"
	"github.com/Jellystics/Jellystics/internal/service"
	authsvc "github.com/Jellystics/Jellystics/internal/service/auth"
	geosvc "github.com/Jellystics/Jellystics/internal/service/geo"
	"github.com/Jellystics/Jellystics/internal/service/pluginsync"
	pushsvc "github.com/Jellystics/Jellystics/internal/service/push"
	"github.com/Jellystics/Jellystics/internal/service/scheduler"
	statssvc "github.com/Jellystics/Jellystics/internal/service/stats"
	syncsvc "github.com/Jellystics/Jellystics/internal/service/sync"
	tasksvc "github.com/Jellystics/Jellystics/internal/service/task"
	webhooksvc "github.com/Jellystics/Jellystics/internal/service/webhook"
	"github.com/Jellystics/Jellystics/internal/statsql"
	"github.com/Jellystics/Jellystics/internal/ws"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.Connect(cfg.DBUrl)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	if err := database.Migrate(db, migrations.SQL, "sql"); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	hub := ws.NewHub()
	jfClient := jellyfin.NewClient(cfg.JFHost, cfg.JFApiKey)
	repos := repository.New(db)
	if tz, _ := statsql.Timezone(); tz == "UTC" {
		log.Printf("TZ is not set: days, hours and plugin import dates are computed in UTC (set TZ, e.g. TZ=Europe/Paris)")
	}
	// JF_HOST / JF_API_KEY: initial Jellyfin config when none is stored yet
	// (a config saved from the UI is never overwritten).
	if host, key, err := repository.SeedJellyfinConfig(context.Background(), repos.Config, cfg.JFHost, cfg.JFApiKey); err != nil {
		log.Printf("warning: could not apply JF_HOST / JF_API_KEY: %v", err)
	} else if host || key {
		log.Printf("Jellyfin config initialised from the environment (JF_HOST: %t, JF_API_KEY: %t)", host, key)
	}
	if err := repos.Playback.BackfillTracking(context.Background()); err != nil {
		log.Printf("backfill tracking columns: %v", err)
	}

	// Seed METRICS_API_KEY into app_config if provided (required for headless mode).
	if cfg.MetricsAPIKey != "" {
		if appCfg, err := repos.Config.Get(context.Background()); err == nil {
			var keys []map[string]string
			if len(appCfg.ApiKeys) > 0 {
				_ = json.Unmarshal(appCfg.ApiKeys, &keys)
			}
			exists := false
			for _, k := range keys {
				if k["key"] == cfg.MetricsAPIKey {
					exists = true
					break
				}
			}
			if !exists {
				keys = append(keys, map[string]string{"key": cfg.MetricsAPIKey, "name": "metrics"})
				if raw, err := json.Marshal(keys); err == nil {
					appCfg.ApiKeys = raw
					if err := repos.Config.Save(context.Background(), appCfg); err != nil {
						log.Printf("warning: could not seed METRICS_API_KEY: %v", err)
					} else {
						log.Println("METRICS_API_KEY seeded into app_config")
					}
				}
			}
		}
	}

	syncSvc := syncsvc.New(repos, jfClient, hub)
	taskSvc := tasksvc.New(repos, hub)

	webhookSvc := webhooksvc.New(repos)
	pluginSvc := pluginsync.New(repos)
	pluginSvc.OnDataChanged = handler.ResetStatsCaches
	pluginSvc.PublicURL, pluginSvc.Port = cfg.PublicURL, cfg.Port
	pushSvc := pushsvc.New(repos)
	syncSvc.SetNotifier(pushSvc)
	authSvc := authsvc.New(repos, jfClient, cfg)
	// A revoked or demoted admin stops receiving notifications.
	pushSvc.SetSessionCheck(authSvc.SessionActive)
	svcs := &service.Container{
		Push:       pushSvc,
		Auth:       authSvc,
		Sync:       syncSvc,
		Stats:      statssvc.New(repos),
		Task:       taskSvc,
		Webhook:    webhookSvc,
		PluginSync: pluginSvc,
	}

	taskSvc.SetFireFunc(func(ctx context.Context, eventType string, data map[string]any) {
		webhookSvc.Fire(ctx, eventType, data)
	})

	// IP geolocation cache (no-op when GeoLite credentials are not set).
	geoSvc := geosvc.New(db, geosvc.NewGeoLiteFromEnv())
	runGeo := func(ctx context.Context) {
		if n, err := geoSvc.Run(ctx); err != nil {
			log.Printf("[geo] run failed: %v", err)
		} else if n > 0 {
			log.Printf("[geo] geolocated %d IP(s)", n)
		}
	}

	// Cron scheduler: dispatches tasks based on cron expressions stored in app_config.
	dispatch := func(ctx context.Context, name string) error {
		return taskSvc.Run(ctx, name, func(ctx context.Context) error {
			switch name {
			case "Full Jellyfin Sync":
				err := syncSvc.FullSync(ctx)
				runGeo(ctx) // after sync
				return err
			case "Recently Added Sync":
				return syncSvc.SyncRecentlyAdded(ctx)
			case "Backup":
				return handler.RunBackupTask(ctx, repos)
			case "Jellyfin Playback Reporting Plugin Sync":
				return syncSvc.SyncPlaybackPlugin(ctx)
			}
			return nil
		})
	}
	runner := scheduler.NewRunner(taskSvc, dispatch)
	sched := scheduler.New(repos, runner)
	// Jellystics plugin sync: every 30 s, enabled by default, no-op without the plugin.
	sched.AddBackground(pluginsync.TaskName, pluginsync.CronSpec, pluginSvc.Tick)
	sched.Start(context.Background())

	// Daily: revoke and delete browser sessions unused for 400 days, and delete
	// the task logs older than the retention setting.
	go func() {
		for {
			if n, err := svcs.Auth.PruneIdleSessions(context.Background()); err != nil {
				log.Printf("prune idle sessions: %v", err)
			} else if n > 0 {
				log.Printf("pruned %d idle login session(s)", n)
			}
			if n, err := tasksvc.PruneLogs(context.Background(), repos, db, time.Now()); err != nil {
				log.Printf("prune logs: %v", err)
			} else if n > 0 {
				log.Printf("deleted %d log entries past their retention", n)
			}
			time.Sleep(24 * time.Hour)
		}
	}()

	// Daily: fill the IP geolocation cache (first run shortly after startup).
	go func() {
		time.Sleep(2 * time.Minute)
		for {
			runGeo(context.Background())
			time.Sleep(24 * time.Hour)
		}
	}()

	ctx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	// Every PollInterval: broadcast live sessions, update watchdog, promote finished
	// sessions to jf_playback_activity (ActivityMonitor equivalent).
	tracker := make(chan struct{})
	go func() {
		defer close(tracker)
		ticker := time.NewTicker(syncsvc.PollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// Not ctx: a tick in progress is finished, not cut.
				syncSvc.SessionTick(context.Background())
			}
		}
	}()

	r := router.New(svcs, repos, hub, db, cfg, sched)

	// Serve embedded SPA (production) — disabled when DISABLE_DASHBOARD=true
	if !cfg.DisableDashboard {
		webFS, err := fs.Sub(assets.Web, "web")
		if err == nil {
			// « Mes statistiques » app (proxied by the plugin under /Jellystics/Me/).
			r.GET("/me/*path", handler.MeStatic(webFS))
			r.NoRoute(spaHandler(webFS))
		}
	} else {
		log.Println("Dashboard disabled (DISABLE_DASHBOARD=true) — running as metrics exporter only")
	}

	addr := fmt.Sprintf(":%s", cfg.Port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("server: %v", err)
	}
	log.Printf("Jellystics listening on %s", addr)
	err = serve(ctx, newServer(addr, r.Handler()), listener, shutdownGrace,
		func(stop context.Context) { waitFor(stop, sched.Stop().Done()) },
		taskSvc.Shutdown,
		func(stop context.Context) { waitFor(stop, tracker) },
	)
	if err != nil {
		log.Fatalf("server: %v", err)
	}
}
