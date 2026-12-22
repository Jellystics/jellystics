package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Jellystics/Jellystics/internal/repository"
	"gorm.io/gorm"
)

// defaultKeepLogsForDays is the retention the settings page shows when none was
// saved.
const defaultKeepLogsForDays = 30

// PruneLogs deletes the jf_logging entries older than the KeepLogsForDays
// setting and returns how many. A value below 1 keeps everything.
func PruneLogs(ctx context.Context, repos *repository.Container, db *gorm.DB, now time.Time) (int64, error) {
	cfg, err := repos.Config.Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("load config: %w", err)
	}
	days := float64(defaultKeepLogsForDays)
	var settings struct {
		KeepLogsForDays *json.Number
	}
	if json.Unmarshal(cfg.Settings, &settings) == nil && settings.KeepLogsForDays != nil {
		if v, err := settings.KeepLogsForDays.Float64(); err == nil {
			days = v
		}
	}
	if days < 1 {
		return 0, nil
	}
	cutoff := now.UTC().AddDate(0, 0, -int(min(days, 36500))).Format("2006-01-02")
	// "TimeRun" is text, RFC 3339 with whatever offset wrote it (restored rows
	// may hold anything): compare the day only and never cast.
	res := db.WithContext(ctx).Exec(`DELETE FROM jf_logging
		WHERE "TimeRun" ~ '^\d{4}-\d{2}-\d{2}' AND left("TimeRun", 10) < ? COLLATE "C"`, cutoff)
	return res.RowsAffected, res.Error
}
