package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/gin-gonic/gin"
)

// backupHandler runs in a temp working directory (the handler uses the
// relative ./data/backups) and writes the given backup files into it.
func backupHandler(t *testing.T, files map[string]string) (*handler.BackupHandler, *repository.Container, *gin.Engine) {
	t.Helper()
	t.Chdir(t.TempDir())
	repos := repository.New(testutil.NewDB(t))
	h := handler.NewBackupHandler(repos, nil, nil)
	for name, body := range files {
		if err := os.WriteFile(filepath.Join("data", "backups", name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gin.SetMode(gin.TestMode)
	return h, repos, gin.New()
}

// restoreLogResult returns the Result of the single "Import JSON Backup" entry.
func restoreLogResult(t *testing.T, repos *repository.Container) string {
	t.Helper()
	logs, err := repos.Log.List(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	var found []models.JFLogging
	for _, l := range logs {
		if l.Name != nil && *l.Name == "Import JSON Backup" {
			found = append(found, l)
		}
	}
	if len(found) != 1 || found[0].Result == nil {
		t.Fatalf("Import JSON Backup log entries = %+v, want exactly one", found)
	}
	return *found[0].Result
}

// TestBackupRestore_ErrorFinishesLogEntry verifies every restore failure marks
// the jf_logging entry failed instead of leaving it "running" forever.
func TestBackupRestore_ErrorFinishesLogEntry(t *testing.T) {
	cases := map[string]struct {
		body string
		want int
	}{
		"bad envelope data": {`{"source":"Jellystics","data":"nope"}`, http.StatusBadRequest},
		"bad format":        {`{"foo":1}`, http.StatusBadRequest},
		"bad table rows":    {`{"source":"Jellystics","data":[{"jf_users":"nope"}]}`, http.StatusInternalServerError},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h, repos, r := backupHandler(t, map[string]string{"b.json": tc.body})
			r.GET("/backup/restore/:filename", h.Restore)
			if w := do(t, r, "/backup/restore/b.json"); w.Code != tc.want {
				t.Fatalf("status = %d, want %d; body %s", w.Code, tc.want, w.Body.String())
			}
			if got := restoreLogResult(t, repos); got != "failed" {
				t.Errorf("log Result = %q, want failed", got)
			}
		})
	}
}

// TestBackupRestore_SurvivesClientDisconnect verifies a restore whose request
// context is already cancelled (browser gone) still runs to completion.
func TestBackupRestore_SurvivesClientDisconnect(t *testing.T) {
	h, repos, r := backupHandler(t, map[string]string{
		"b.json": `{"source":"Jellystics","data":[{"jf_users":[{"Id":"u1","Name":"Alice"}]}]}`,
	})
	r.GET("/backup/restore/:filename", h.Restore)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/backup/restore/b.json", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", w.Code, w.Body.String())
	}
	if u, err := repos.User.GetByID(context.Background(), "u1"); err != nil || u.Name == nil || *u.Name != "Alice" {
		t.Errorf("restored user = %+v, %v", u, err)
	}
	// The post-restore goroutine finishes the log entry.
	deadline := time.Now().Add(30 * time.Second)
	for restoreLogResult(t, repos) != "success" {
		if time.Now().After(deadline) {
			t.Fatalf("log Result = %q, want success", restoreLogResult(t, repos))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestBackupList_IgnoresTempFiles verifies an in-progress (or abandoned)
// backup_*.json.tmp is not listed.
func TestBackupList_IgnoresTempFiles(t *testing.T) {
	h, _, r := backupHandler(t, map[string]string{
		"backup_a.json":     `{}`,
		"backup_b.json.tmp": `{"trunc`,
	})
	r.GET("/backup/files", h.List)
	w := do(t, r, "/backup/files")
	var files []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &files); err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name != "backup_a.json" {
		t.Errorf("files = %+v, want only backup_a.json", files)
	}
}
