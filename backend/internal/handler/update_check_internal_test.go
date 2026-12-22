package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// A failed update check must not look like "up to date".
func TestCheckForUpdates_FailureIsDistinguishable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	status, answer := http.StatusOK, `[{"name":"v1.2.0"}]`
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	defer github.Close()
	oldURL, oldVersion := tagsURL, currentAppVersion
	defer func() { tagsURL, currentAppVersion = oldURL, oldVersion }()
	tagsURL, currentAppVersion = github.URL, "1.2.0"

	r := gin.New()
	r.GET("/u", (&ConfigApiHandler{}).CheckForUpdates)
	check := func(name string, failed bool) {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/u", nil))
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body)
		}
		if got["check_failed"] != failed || got["update_available"] != false || got["current_version"] != "1.2.0" {
			t.Errorf("%s: %v", name, got)
		}
	}
	check("up to date", false)
	status, answer = http.StatusForbidden, `{"message":"API rate limit exceeded"}`
	check("rate limited", true)
	status, answer = http.StatusOK, `[]`
	check("no tag", true)
	tagsURL = "http://127.0.0.1:1"
	check("unreachable", true)
}
