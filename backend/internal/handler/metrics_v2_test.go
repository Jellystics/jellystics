package handler_test

import (
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/prometheus/client_golang/prometheus"
)

func TestMetricsV2_TotalsAndBreakdowns(t *testing.T) {
	db := testutil.NewDB(t)
	seedRichStats(t, db)
	m := gatherMetrics(t, db)

	// seedRichStats: p1,p2,p3 (Inception), p4 (Pilot), p5 (Song) are all views.
	// Watch seconds: 600+600+300+1200+180 = 2880.
	if !hasSample(m["jellystics_views"], " 5") {
		t.Errorf("views = %v, want 5", m["jellystics_views"])
	}
	if !hasSample(m["jellystics_watch_seconds"], " 2880") {
		t.Errorf("watch_seconds = %v, want 2880", m["jellystics_watch_seconds"])
	}
	if !hasSample(m["jellystics_user_views"], "user=Alice 3") || !hasSample(m["jellystics_user_views"], "user=Bob 2") {
		t.Errorf("user_views = %v", m["jellystics_user_views"])
	}
	if !hasSample(m["jellystics_user_watch_seconds"], "user=Alice 2400") {
		t.Errorf("user_watch_seconds = %v", m["jellystics_user_watch_seconds"])
	}
	if !hasSample(m["jellystics_media_type_views"], "type=Series 1") {
		t.Errorf("media_type_views = %v", m["jellystics_media_type_views"])
	}
	if !hasSample(m["jellystics_play_method_views"], "method=Transcode 1") {
		t.Errorf("play_method_views = %v", m["jellystics_play_method_views"])
	}
	if !hasSample(m["jellystics_user_play_method_views"], "method=Transcode,user=Bob 1") {
		t.Errorf("user_play_method_views = %v", m["jellystics_user_play_method_views"])
	}
	if !hasSample(m["jellystics_library_views"], "library=Movies 3") {
		t.Errorf("library_views = %v", m["jellystics_library_views"])
	}
	// Health series are always present.
	for _, name := range []string{"jellystics_playback_rows", "jellystics_database_size_bytes",
		"jellystics_exporter_collect_seconds", "jellystics_exporter_cache_age_seconds"} {
		if len(m[name]) == 0 {
			t.Errorf("%s missing", name)
		}
	}
	if len(m["jellystics_exporter_query_errors"]) != len(handler.MetricSections()) {
		t.Errorf("query_errors = %v", m["jellystics_exporter_query_errors"])
	}
	for _, s := range m["jellystics_exporter_query_errors"] {
		if s[len(s)-2:] != " 0" {
			t.Errorf("a metrics query failed: %v", m["jellystics_exporter_query_errors"])
			break
		}
	}
}

func TestMetricsV2_QualityDimensions(t *testing.T) {
	db := testutil.NewDB(t)
	seedRichStats(t, db)
	if err := db.Exec(`UPDATE jf_playback_activity SET
		"IsRemote" = true, "HwAccel" = 'VAAPI', "VideoRange" = 'HDR10', "AudioLanguage" = 'fra',
		"SubtitleLanguage" = 'eng', "Bitrate" = 8000000, "PauseCount" = 2,
		"TranscodeReasons" = '["VideoCodecNotSupported","AudioCodecNotSupported"]'::jsonb
		WHERE "Id" = 'p3'`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`UPDATE jf_playback_activity SET "IsRemote" = false, "AudioLanguage" = 'eng'
		WHERE "Id" = 'p1'`).Error; err != nil {
		t.Fatal(err)
	}
	m := gatherMetrics(t, db)

	if !hasSample(m["jellystics_origin_views"], "origin=remote 1") || !hasSample(m["jellystics_origin_views"], "origin=local 1") {
		t.Errorf("origin_views = %v", m["jellystics_origin_views"])
	}
	if !hasSample(m["jellystics_hw_accel_views"], "hw_accel=vaapi 1") {
		t.Errorf("hw_accel_views = %v", m["jellystics_hw_accel_views"])
	}
	if !hasSample(m["jellystics_video_range_views"], "video_range=HDR10 1") {
		t.Errorf("video_range_views = %v", m["jellystics_video_range_views"])
	}
	if !hasSample(m["jellystics_audio_language_views"], "language=fra 1") {
		t.Errorf("audio_language_views = %v", m["jellystics_audio_language_views"])
	}
	if !hasSample(m["jellystics_transcode_reason_views"], "reason=VideoCodecNotSupported 1") ||
		!hasSample(m["jellystics_transcode_reason_views"], "reason=AudioCodecNotSupported 1") {
		t.Errorf("transcode_reason_views = %v", m["jellystics_transcode_reason_views"])
	}
	if !hasSample(m["jellystics_bitrate_avg_bps"], "play_method=Transcode 8e+06") {
		t.Errorf("bitrate_avg_bps = %v", m["jellystics_bitrate_avg_bps"])
	}
	if !hasSample(m["jellystics_pauses"], " 2") {
		t.Errorf("pauses = %v", m["jellystics_pauses"])
	}
}

func TestMetricsV2_CacheServesSnapshot(t *testing.T) {
	db := testutil.NewDB(t)
	seedRichStats(t, db)
	c := handler.NewMetricsCollector(repository.New(db), db)
	c.SetCacheTTL(time.Hour)
	reg := prometheus.NewRegistry()
	reg.MustRegister(c)

	value := func() float64 {
		mfs, err := reg.Gather()
		if err != nil {
			t.Fatal(err)
		}
		for _, mf := range mfs {
			if mf.GetName() == "jellystics_views" {
				return mf.GetMetric()[0].GetGauge().GetValue()
			}
		}
		t.Fatal("jellystics_views missing")
		return 0
	}
	if v := value(); v != 5 {
		t.Fatalf("views = %v, want 5", v)
	}
	if err := db.Exec(`DELETE FROM jf_playback_activity WHERE "Id" = 'p5'`).Error; err != nil {
		t.Fatal(err)
	}
	if v := value(); v != 5 {
		t.Errorf("views = %v after delete, want the cached 5", v)
	}
	c.SetCacheTTL(0) // expired: the next scrape recomputes
	if v := value(); v != 4 {
		t.Errorf("views = %v after cache expiry, want 4", v)
	}
}

func TestMetricsV2_FailedQueryIsCounted(t *testing.T) {
	db := testutil.NewDB(t)
	seedRichStats(t, db)
	if err := db.Exec(`ALTER TABLE jf_libraries RENAME TO jf_libraries_gone`).Error; err != nil {
		t.Fatal(err)
	}
	m := gatherMetrics(t, db)
	if !hasSample(m["jellystics_exporter_query_errors"], "section=library 1") {
		t.Errorf("query_errors = %v, want section=library 1", m["jellystics_exporter_query_errors"])
	}
	// The rest of the scrape still works.
	if !hasSample(m["jellystics_views"], " 5") {
		t.Errorf("views = %v, want 5 despite the failed section", m["jellystics_views"])
	}
}
