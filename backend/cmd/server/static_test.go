package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

func TestSPAHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	js := strings.Repeat("console.log(1);", 100)
	files := fstest.MapFS{
		"index.html":        {Data: []byte("<!doctype html><title>app</title>")},
		"sw.js":             {Data: []byte("self.addEventListener('push', () => {})")},
		"logo.png":          {Data: []byte("\x89PNG\r\n\x1a\n")},
		"assets/app-a1b.js": {Data: []byte(js)},
	}
	r := gin.New()
	r.NoRoute(spaHandler(files))
	get := func(method, path, accept string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if accept != "" {
			req.Header.Set("Accept-Encoding", accept)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	body := func(w *httptest.ResponseRecorder) string {
		if w.Header().Get("Content-Encoding") != "gzip" {
			return w.Body.String()
		}
		zr, err := gzip.NewReader(w.Body)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(zr)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	const immutable = "public, max-age=31536000, immutable"

	for _, accept := range []string{"gzip, deflate, br", ""} {
		w := get("GET", "/assets/app-a1b.js", accept)
		if w.Code != 200 || w.Header().Get("Cache-Control") != immutable ||
			(w.Header().Get("Content-Encoding") == "gzip") != (accept != "") ||
			!strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") ||
			w.Header().Get("Vary") != "Accept-Encoding" || body(w) != js {
			t.Errorf("asset (Accept-Encoding %q): %d %v", accept, w.Code, w.Header())
		}
	}
	if w := get("GET", "/assets/app-a1b.js", "gzip;q=0"); w.Header().Get("Content-Encoding") != "" {
		t.Error("gzip;q=0 must not be compressed")
	}
	for _, p := range []string{"/", "/history", "/index.html", "/sw.js"} {
		w := get("GET", p, "gzip")
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" || w.Header().Get("Content-Encoding") != "gzip" {
			t.Errorf("GET %s: %d %v", p, w.Code, w.Header())
		}
		if got := body(w); !strings.Contains(got, "<title>app</title>") && !strings.Contains(got, "addEventListener") {
			t.Errorf("GET %s: body %q", p, got)
		}
		if w := get("GET", p, ""); w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" || w.Body.Len() == 0 {
			t.Errorf("GET %s without gzip: %d %v", p, w.Code, w.Header())
		}
	}
	// a chunk of a previous build must not be answered with index.html
	if w := get("GET", "/assets/gone-123.js", "gzip"); w.Code != 404 || w.Header().Get("Cache-Control") != "" {
		t.Errorf("missing asset: %d %v", w.Code, w.Header())
	}
	if w := get("GET", "/logo.png", "gzip"); w.Code != 200 || w.Header().Get("Content-Encoding") != "" {
		t.Errorf("png: %d %v", w.Code, w.Header())
	}
	if w := get("HEAD", "/assets/app-a1b.js", "gzip"); w.Code != http.StatusOK || w.Body.Len() != 0 {
		t.Errorf("HEAD: %d, %d bytes", w.Code, w.Body.Len())
	}
}
