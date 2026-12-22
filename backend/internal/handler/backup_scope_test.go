package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/gin-gonic/gin"
)

// The "ExcludedTables" setting leaves tables out of new backups.
func TestBackup_ExcludedTables(t *testing.T) {
	e := rbNewEnv(t)
	if err := e.db.Exec(`UPDATE app_config SET settings = '{"ExcludedTables":["jf_playback_activity","jf_item_info"]}' WHERE "ID" = 1`).Error; err != nil {
		t.Fatal(err)
	}
	got := normalized(t, e.backup())
	for table, want := range map[string]bool{"jf_playback_activity": false, "jf_item_info": false, "jf_libraries": true, "jf_music_tracks": true} {
		if _, ok := got[table]; ok != want {
			t.Errorf("%s in the backup = %v, want %v", table, ok, want)
		}
	}
}

type restored struct {
	Id        string
	StartedAt time.Time
}

func (e *rbEnv) starts() []restored {
	var out []restored
	if err := e.db.Raw(`SELECT "Id" AS id, "StartedAt" AS started_at FROM jf_playback_activity ORDER BY 1`).Scan(&out).Error; err != nil {
		e.t.Fatal(err)
	}
	for i := range out {
		out[i].StartedAt = out[i].StartedAt.UTC()
	}
	return out
}

// A Jellystat backup dates a play at its stop; one the tracker also recorded is
// not restored twice, paused or not.
func TestRestore_JellystatDates(t *testing.T) {
	e := rbNewEnv(t)
	at := func(h, m int) time.Time { return time.Date(2026, 3, 1, h, m, 0, 0, time.UTC) }
	tracked := func(id, item string, start, end time.Time, seconds int64) {
		user, mt := "u1", "Movie"
		a := models.JFPlaybackActivity{Id: id, UserId: &user, ItemId: &item, MediaType: &mt, PlaybackDuration: &seconds,
			StartedAt: &start, EndedAt: &end, IsView: true, Source: "watchdog"}
		if err := e.db.Create(&a).Error; err != nil {
			t.Fatal(err)
		}
	}
	tracked("trk", "m1", at(10, 0), at(11, 0), 3600)
	tracked("trk-paused", "m2", at(14, 0), at(15, 30), 3600) // 30 min pause

	row := func(id, item, stop, extra string) string {
		return fmt.Sprintf(`{"Id":%q,"UserId":"u1","NowPlayingItemId":%q,"PlaybackDuration":"3600","ActivityDateInserted":%q%s}`, id, item, stop, extra)
	}
	e.writeFile("jellystat.json", `[{"jf_playback_activity":[`+
		row("same", "m1", "2026-03-01T11:00:00.000Z", "")+","+
		row("same-paused", "m2", "2026-03-01 15:30:00.000+00:00", "")+","+
		row("only-jellystat", "m3", "2026-03-01T20:00:00.000Z", "")+","+
		row("plugin-7", "m4", "2026-03-01T21:00:00.000Z", "")+","+
		row("imported", "m5", "2026-03-01T22:00:00.000Z", `,"imported":true`)+","+
		row("go-row", "m6", "2026-03-01T23:00:00.000Z", `,"Source":"watchdog"`)+
		`]}]`)
	if code, body := e.restore("jellystat.json"); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	e.waitIdle()

	want := []restored{
		{"go-row", at(23, 0)},
		{"imported", at(22, 0)},
		{"only-jellystat", at(19, 0)},
		{"plugin-7", at(21, 0)},
		{"trk", at(10, 0)},
		{"trk-paused", at(14, 0)},
	}
	if got := e.starts(); !reflect.DeepEqual(got, want) {
		t.Errorf("plays =\n%v\nwant\n%v", got, want)
	}
	var mt string
	e.db.Raw(`SELECT "MediaType" || '/' || "ItemId" || '/' || "IsView" FROM jf_playback_activity WHERE "Id" = 'only-jellystat'`).Scan(&mt)
	if mt != "Movie/m3/true" {
		t.Errorf("backfilled row = %q", mt)
	}
}

// A restore gives back what was saved, untracked users included.
func TestRestore_NotFilteredByExclusions(t *testing.T) {
	e := rbNewEnv(t)
	if err := e.db.Exec(`UPDATE app_config SET settings = '{"ExcludedUsers":["u1"]}' WHERE "ID" = 1`).Error; err != nil {
		t.Fatal(err)
	}
	e.writeFile("b.json", `{"source":"Jellystics","data":[{"jf_playback_activity":[{"Id":"p1","UserId":"u1","ItemId":"m1","Source":"watchdog"}]}]}`)
	if code, body := e.restore("b.json"); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	e.waitIdle()
	if n := e.count("jf_playback_activity"); n != 1 {
		t.Errorf("plays = %d, want 1", n)
	}
}

// Uploaded files are listed, downloaded, restored and deleted like backups.
func TestBackupFiles_Uploads(t *testing.T) {
	e := rbNewEnv(t)
	h := e.handler()
	do := func(method, target string, body *bytes.Buffer, contentType string) *httptest.ResponseRecorder {
		if body == nil {
			body = &bytes.Buffer{}
		}
		req := httptest.NewRequest(method, target, body)
		req.Header.Set("Content-Type", contentType)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	upload := func(name, content string) string {
		body := &bytes.Buffer{}
		mw := multipart.NewWriter(body)
		fw, _ := mw.CreateFormFile("file", name)
		_, _ = fw.Write([]byte(content))
		mw.Close()
		w := do(http.MethodPost, "/backup/upload", body, mw.FormDataContentType())
		var res struct{ FileName string }
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &res) != nil {
			t.Fatalf("upload %s: %d %s", name, w.Code, w.Body.String())
		}
		return res.FileName
	}
	names := func() []string {
		var files []struct{ Name string }
		if err := json.Unmarshal(do(http.MethodGet, "/backup/files", nil, "").Body.Bytes(), &files); err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, f := range files {
			out = append(out, f.Name)
		}
		return out
	}
	e.writeFile("mine.json", `{"source":"Jellystics","data":[{"jf_users":[{"Id":"kept","Name":"A"}]}]}`)
	uploaded := `{"source":"Jellystics","data":[{"jf_users":[{"Id":"new","Name":"B"}]}]}`

	// Same name as a backup, then as an upload: never overwritten.
	if got := upload("mine.json", uploaded); got != "mine (1).json" {
		t.Errorf("first upload = %q", got)
	}
	if got := upload("../../mine.json", uploaded); got != "mine (2).json" {
		t.Errorf("second upload = %q", got)
	}
	if got, want := names(), []string{"mine (1).json", "mine (2).json", "mine.json"}; !reflect.DeepEqual(got, want) {
		t.Errorf("list = %v, want %v", got, want)
	}

	path := "/backup/files/" + url.PathEscape("mine (1).json")
	if w := do(http.MethodGet, path, nil, ""); w.Code != http.StatusOK || w.Body.String() != uploaded {
		t.Errorf("download: %d %s", w.Code, w.Body.String())
	}
	if code, body := e.restore("mine (1).json"); code != http.StatusOK {
		t.Fatalf("restore: %d %s", code, body)
	}
	e.waitIdle()
	if _, err := e.repo.User.GetByID(context.Background(), "new"); err != nil {
		t.Errorf("uploaded file not restored: %v", err)
	}
	if w := do(http.MethodDelete, path, nil, ""); w.Code != http.StatusOK {
		t.Errorf("delete: %d %s", w.Code, w.Body.String())
	}
	if got, want := names(), []string{"mine (2).json", "mine.json"}; !reflect.DeepEqual(got, want) {
		t.Errorf("list after delete = %v, want %v", got, want)
	}

	// Nothing outside the two directories can be named.
	if err := os.WriteFile(filepath.Join("data", "secret.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"..%2Fsecret.json", "secret.json"} {
		for _, method := range []string{http.MethodGet, http.MethodDelete} {
			if w := do(method, "/backup/files/"+name, nil, ""); w.Code == http.StatusOK {
				t.Errorf("%s %s: status %d", method, name, w.Code)
			}
		}
	}
	if _, err := os.Stat(filepath.Join("data", "secret.json")); err != nil {
		t.Errorf("secret.json: %v", err)
	}
}

// handler serves the file routes of the backup handler.
func (e *rbEnv) handler() http.Handler {
	r := gin.New()
	r.GET("/backup/files", e.h.List)
	r.GET("/backup/files/:name", e.h.Download)
	r.DELETE("/backup/files/:name", e.h.Delete)
	r.POST("/backup/upload", e.h.Upload)
	return r
}
