package main

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// assetsDir holds the build files whose name carries a content hash.
const assetsDir = "assets/"

var compressible = map[string]string{
	".html": "text/html; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".mjs":  "text/javascript; charset=utf-8",
	".css":  "text/css; charset=utf-8",
	".json": "application/json",
	".svg":  "image/svg+xml",
	".txt":  "text/plain; charset=utf-8",
	".map":  "application/json",

	".webmanifest": "application/manifest+json",
}

// spaHandler serves the embedded frontend and falls back to index.html for
// client-side routing. Hashed build assets are cached for a year; everything
// else (index.html, sw.js, locales) is revalidated. Text files are gzipped for
// the clients that accept it.
func spaHandler(staticFS fs.FS) gin.HandlerFunc {
	var zipped sync.Map // name → []byte; the embedded files never change
	gzipped := func(name string) []byte {
		if v, ok := zipped.Load(name); ok {
			return v.([]byte)
		}
		data, err := fs.ReadFile(staticFS, name)
		if err != nil {
			return nil
		}
		var buf bytes.Buffer
		w, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		_, _ = w.Write(data)
		_ = w.Close()
		v, _ := zipped.LoadOrStore(name, buf.Bytes())
		return v.([]byte)
	}

	return func(c *gin.Context) {
		name := strings.TrimPrefix(path.Clean("/"+c.Request.URL.Path), "/")
		st, err := fs.Stat(staticFS, name)
		if err != nil || st.IsDir() {
			// A missing chunk (old tab after an update) must fail, not get HTML.
			if strings.HasPrefix(name, assetsDir) {
				c.String(http.StatusNotFound, "not found")
				return
			}
			name = "index.html"
			if _, err := fs.Stat(staticFS, name); err != nil {
				c.String(http.StatusNotFound, "not found")
				return
			}
		}
		h := c.Writer.Header()
		if strings.HasPrefix(name, assetsDir) {
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		contentType, ok := compressible[path.Ext(name)]
		if ok {
			h.Add("Vary", "Accept-Encoding")
		}
		if ok && acceptsGzip(c.Request) && c.Request.Header.Get("Range") == "" &&
			(c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead) {
			if body := gzipped(name); body != nil {
				h.Set("Content-Type", contentType)
				h.Set("Content-Encoding", "gzip")
				h.Set("Content-Length", strconv.Itoa(len(body)))
				c.Status(http.StatusOK)
				if c.Request.Method == http.MethodGet {
					_, _ = c.Writer.Write(body)
				}
				return
			}
		}
		// NoRoute presets 404; ServeContent only sets the status for partials.
		c.Status(http.StatusOK)
		if name == "index.html" {
			// ServeFileFS redirects any URL ending in /index.html.
			c.Request.URL.Path = "/"
		}
		http.ServeFileFS(c.Writer, c.Request, staticFS, name)
	}
}

// acceptsGzip reports whether Accept-Encoding names gzip with a non-zero weight.
func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		coding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(coding), "gzip") {
			q, found := strings.CutPrefix(strings.TrimSpace(params), "q=")
			if !found {
				return true
			}
			weight, err := strconv.ParseFloat(q, 64)
			return err == nil && weight > 0
		}
	}
	return false
}
