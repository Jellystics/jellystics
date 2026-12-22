package handler

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
)

// legacyDateLayouts are the dated forms of ActivityDateInserted written by the
// Node.js backend (with an offset: an undated form cannot be converted here).
var legacyDateLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02T15:04:05.999999999Z0700",
	"2006-01-02 15:04:05.999999999Z0700",
}

// dateFromStopTime dates the plays of a Jellystat backup, and returns the ids of
// the rows it dated.
//
// The Node.js backend (Jellystat, and Jellystics before its Go rewrite) wrote
// the STOP time of a play in ActivityDateInserted, where the Go code expects the
// start. Its rows are told apart from Go ones by the missing "source" key;
// imported Playback Reporting rows carry the start time and are left alone.
func dateFromStopTime(raw json.RawMessage, rows []models.JFPlaybackActivity) []string {
	var keys []struct{ Source *json.RawMessage }
	if json.Unmarshal(raw, &keys) != nil || len(keys) != len(rows) {
		return nil
	}
	var dated []string
	for i := range rows {
		a := &rows[i]
		if keys[i].Source != nil || a.StartedAt != nil || a.Imported ||
			strings.HasPrefix(a.Id, "plugin-") || a.ActivityDateInserted == nil {
			continue
		}
		for _, layout := range legacyDateLayouts {
			stop, err := time.Parse(layout, *a.ActivityDateInserted)
			if err != nil {
				continue
			}
			var seconds int64
			if a.PlaybackDuration != nil && *a.PlaybackDuration > 0 {
				seconds = *a.PlaybackDuration
			}
			start := stop.Add(-time.Duration(seconds) * time.Second)
			a.StartedAt, a.EndedAt = &start, &stop
			dated = append(dated, a.Id)
			break
		}
	}
	return dated
}
