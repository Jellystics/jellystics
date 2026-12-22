package middleware

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func bodyServer(t *testing.T, timeout time.Duration) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(LimitBody(16, timeout, "/upload"))
	echo := func(c *gin.Context) {
		b, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.String(http.StatusOK, "%d", len(b))
	}
	r.POST("/json", echo)
	r.POST("/upload", AllowSlowUpload(), echo)
	r.POST("/long", func(c *gin.Context) {
		select {
		case <-c.Request.Context().Done():
			c.String(http.StatusInternalServerError, "cancelled")
		case <-time.After(3 * timeout):
			c.String(http.StatusOK, "done")
		}
	})
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func post(t *testing.T, srv *httptest.Server, path string, body io.Reader) (int, string) {
	t.Helper()
	res, err := http.Post(srv.URL+path, "application/json", body)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestLimitBody(t *testing.T) {
	srv := bodyServer(t, 200*time.Millisecond)
	big := strings.Repeat("x", 64)
	if code, b := post(t, srv, "/json", strings.NewReader("small")); code != 200 || b != "5" {
		t.Errorf("small body: %d %s", code, b)
	}
	if code, _ := post(t, srv, "/json", strings.NewReader(big)); code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized body: %d, want 413", code)
	}
	// chunked: no Content-Length to go by
	if code, _ := post(t, srv, "/json", io.MultiReader(strings.NewReader(big))); code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized chunked body: %d, want 413", code)
	}
	if code, b := post(t, srv, "/upload", strings.NewReader(big)); code != 200 || b != "64" {
		t.Errorf("upload: %d %s, want the whole body", code, b)
	}
	// the body deadline does not cancel a handler that runs longer
	for _, body := range []io.Reader{strings.NewReader("{}"), io.MultiReader(strings.NewReader("{}"))} {
		if code, b := post(t, srv, "/long", body); code != 200 || b != "done" {
			t.Errorf("long handler: %d %s", code, b)
		}
	}
}

func TestLimitBody_DropsAStalledBodyButNotASlowUpload(t *testing.T) {
	srv := bodyServer(t, 200*time.Millisecond)

	stalled, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer stalled.Close()
	fmt.Fprint(stalled, "POST /json HTTP/1.1\r\nHost: x\r\nContent-Length: 10\r\n\r\n")
	_ = stalled.SetReadDeadline(time.Now().Add(3 * time.Second))
	answer := make([]byte, 64)
	n, err := stalled.Read(answer)
	if err != nil || !strings.Contains(string(answer[:n]), " 400 ") {
		t.Errorf("stalled body: %q %v, want a prompt 400", answer[:n], err)
	}

	pr, pw := io.Pipe()
	go func() {
		for range 3 {
			time.Sleep(200 * time.Millisecond)
			_, _ = pw.Write([]byte("abc"))
		}
		_ = pw.Close()
	}()
	if code, b := post(t, srv, "/upload", pr); code != 200 || b != "9" {
		t.Errorf("slow upload: %d %s", code, b)
	}
}
