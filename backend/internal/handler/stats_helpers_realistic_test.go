package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/handler"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

// rlGet serves one GET through the v2 routes with panic recovery, so a panic
// shows up as a 500 instead of killing the test binary.
func rlGet(t *testing.T, db *gorm.DB, target string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.Recovery())
	handler.NewV2Handler(db).Register(&r.RouterGroup)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
	return w
}

func rlJSON(t *testing.T, db *gorm.DB, target string, out interface{}) {
	t.Helper()
	w := rlGet(t, db, target)
	if w.Code != http.StatusOK {
		t.Fatalf("%s: status %d, body %s", target, w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
		t.Fatalf("%s: decode: %v (%s)", target, err, w.Body.String())
	}
}

type rlTotals struct {
	WatchSeconds int64
	Views        int
	Clicks       int
	ActiveUsers  int
	Completion   *float64
}

type rlOverview struct {
	Bucket   string
	Totals   rlTotals
	Previous *rlTotals
	Daily    []struct {
		Date         string
		WatchSeconds int64
		Views        int
		Clicks       int
	}
	PreviousDaily []struct {
		Date         string
		WatchSeconds int64
		Views        int
	}
	TopUsers []struct {
		ID, Name     string
		WatchSeconds int64
		Views        int
	}
	ByMethod struct{ Direct, Stream, Transcode int }
	WeekHour [][]int
}

type rlUserRow struct {
	ID, Name     string
	WatchSeconds int64
	Views        int
}

type rlHistory struct {
	Rows []struct {
		ID        string
		StartedAt time.Time
		User      struct{ ID, Name string }
		Item      struct{ ID, Kind, Name string }
		MediaType string
		// Seconds actually watched.
		WatchSeconds int64
		Method       string
		IsView       bool
	}
	Total    int
	Page     int
	PageSize int
}

type rlLibRow struct {
	ID, Name string
	Items    int
	Totals   rlTotals
}

// rlParis loads Europe/Paris and skips the test when tzdata is missing.
func rlParis(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}
	return loc
}

// rlRow builds a fully tracked playback row.
func rlRow(id, user, userName, item, mt string, start time.Time, dur, runtime int64, method, client, device string) models.JFPlaybackActivity {
	pos := dur
	if pos > runtime {
		pos = runtime
	}
	r := trackedRow(id, user, item, mt, start, dur, runtime, &pos)
	r.UserName = sp(userName)
	r.PlayMethod, r.Client, r.DeviceName = sp(method), sp(client), sp(device)
	switch mt {
	case "Episode":
		r.EpisodeId = sp(item)
	}
	return r
}

func rlMust(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
}

func rlUTC(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
