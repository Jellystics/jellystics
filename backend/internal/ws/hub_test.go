package ws

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// TestNewHub verifies NewHub returns a usable, initialized hub.
func TestNewHub(t *testing.T) {
	h := NewHub()
	if h == nil {
		t.Fatal("NewHub() returned nil")
	}
	if h.clients == nil {
		t.Error("clients map not initialized")
	}
	if h.sessions == nil {
		t.Error("sessions map not initialized")
	}
}

// TestPollingHandshake verifies the EIO4 open packet: a GET with
// transport=polling and no sid returns a "0{...}" packet containing sid,
// upgrades, and ping settings.
func TestPollingHandshake(t *testing.T) {
	h := NewHub()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/?transport=polling", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.HasPrefix(body, "0{") {
		t.Fatalf("expected open packet starting with %q, got %q", "0{", body)
	}

	var open struct {
		SID          string   `json:"sid"`
		Upgrades     []string `json:"upgrades"`
		PingInterval int      `json:"pingInterval"`
		PingTimeout  int      `json:"pingTimeout"`
		MaxPayload   int      `json:"maxPayload"`
	}
	if err := json.Unmarshal([]byte(body[1:]), &open); err != nil {
		t.Fatalf("failed to parse handshake JSON: %v (body=%q)", err, body)
	}
	if open.SID == "" {
		t.Error("handshake missing sid")
	}
	if len(open.Upgrades) != 1 || open.Upgrades[0] != "websocket" {
		t.Errorf("expected upgrades [websocket], got %v", open.Upgrades)
	}
	if open.PingInterval <= 0 {
		t.Errorf("expected positive pingInterval, got %d", open.PingInterval)
	}
	if open.PingTimeout <= 0 {
		t.Errorf("expected positive pingTimeout, got %d", open.PingTimeout)
	}

	// Handshake must register the session server-side.
	if h.getSession(open.SID) == nil {
		t.Error("handshake did not create a server-side session")
	}
}

// pollHandshake performs the initial polling handshake and returns the sid.
func pollHandshake(t *testing.T, h *Hub) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/?transport=polling", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	body := rec.Body.String()
	if !strings.HasPrefix(body, "0{") {
		t.Fatalf("bad handshake: %q", body)
	}
	var open struct {
		SID string `json:"sid"`
	}
	if err := json.Unmarshal([]byte(body[1:]), &open); err != nil {
		t.Fatalf("parse handshake: %v", err)
	}
	return open.SID
}

// TestPollingPostQueuesNamespaceAck verifies POST with a valid sid queues a
// namespace ack carrying a sid (returning "ok"), and a subsequent GET drains it.
func TestPollingPostQueuesNamespaceAck(t *testing.T) {
	h := NewHub()
	sid := pollHandshake(t, h)

	// POST the namespace connect packet.
	postReq := httptest.NewRequest(http.MethodPost, "/socket.io/?transport=polling&sid="+sid, strings.NewReader("40"))
	postRec := httptest.NewRecorder()
	h.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusOK {
		t.Fatalf("POST: expected 200, got %d", postRec.Code)
	}
	if got := postRec.Body.String(); got != "ok" {
		t.Fatalf("POST: expected %q, got %q", "ok", got)
	}

	// GET should now drain the pending ack, which carries a sid.
	getReq := httptest.NewRequest(http.MethodGet, "/socket.io/?transport=polling&sid="+sid, nil)
	getRec := httptest.NewRecorder()
	h.ServeHTTP(getRec, getReq)
	if got := getRec.Body.String(); ackSIDOf(got) == "" {
		t.Fatalf("GET after POST: expected a namespace ack with a sid, got %q", got)
	}
}

// TestPollingGetUnknownSidReturnsClose verifies GET with an unknown sid
// returns "1" (EIO close).
func TestPollingGetUnknownSidReturnsClose(t *testing.T) {
	h := NewHub()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/?transport=polling&sid=does-not-exist", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Body.String(); got != "1" {
		t.Fatalf("GET unknown sid: expected %q (EIO close), got %q", "1", got)
	}
}

// TestPollingGetNoPendingReturnsNoop verifies GET on a valid sid with nothing
// queued returns "6" (EIO noop).
func TestPollingGetNoPendingReturnsNoop(t *testing.T) {
	h := NewHub()
	sid := pollHandshake(t, h)

	req := httptest.NewRequest(http.MethodGet, "/socket.io/?transport=polling&sid="+sid, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Body.String(); got != "6" {
		t.Fatalf("GET no pending: expected %q (EIO noop), got %q", "6", got)
	}
}

// pollGet drains pending packets for sid using a fresh recorder.
func pollGet(t *testing.T, h *Hub, sid string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/?transport=polling&sid="+sid, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Body.String()
}

// TestPollingMultiplePacketsJoinedByRecordSeparator verifies multiple pending
// packets are joined by the \x1e record separator on drain.
func TestPollingMultiplePacketsJoinedByRecordSeparator(t *testing.T) {
	h := NewHub()
	sid := pollHandshake(t, h)

	// Two POSTs queue two acks.
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/socket.io/?transport=polling&sid="+sid, strings.NewReader("40"))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
	}

	got := pollGet(t, h, sid)
	parts := strings.Split(got, "\x1e")
	if len(parts) != 2 || ackSIDOf(parts[0]) == "" || parts[0] != parts[1] {
		t.Fatalf("expected two acks joined by the record separator, got %q", got)
	}

	// After draining, a further GET yields noop.
	if got := pollGet(t, h, sid); got != "6" {
		t.Fatalf("expected %q after drain, got %q", "6", got)
	}
}

// TestMissingTransportReturns400 verifies a request without a transport param
// returns HTTP 400.
func TestMissingTransportReturns400(t *testing.T) {
	h := NewHub()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing transport: expected 400, got %d", rec.Code)
	}
}

// TestInvalidTransportReturns400 verifies an unknown transport returns 400.
func TestInvalidTransportReturns400(t *testing.T) {
	h := NewHub()
	req := httptest.NewRequest(http.MethodGet, "/socket.io/?transport=carrierpigeon", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid transport: expected 400, got %d", rec.Code)
	}
}

// TestEmitWithZeroClientsIsNoop verifies Emit with no connected clients does
// not panic and is a safe no-op.
func TestEmitWithZeroClientsIsNoop(t *testing.T) {
	h := NewHub()
	// Must not panic.
	h.Emit("TestEvent", map[string]string{"hello": "world"})
}

// TestWebSocketUpgradeAndEmit connects a real WS client, performs the EIO4
// upgrade handshake, and verifies Emit delivers a 42[...] event frame.
func TestWebSocketUpgradeAndEmit(t *testing.T) {
	h := NewHub()
	srv := httptest.NewServer(http.HandlerFunc(h.ServeHTTP))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/?transport=websocket"
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("websocket dial failed: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "test done")

	// EIO4 upgrade handshake: client sends "2probe".
	if err := conn.Write(ctx, websocket.MessageText, []byte("2probe")); err != nil {
		t.Fatalf("write 2probe: %v", err)
	}
	// Server replies "3probe".
	_, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read after 2probe: %v", err)
	}
	if string(data) != "3probe" {
		t.Fatalf("expected %q, got %q", "3probe", string(data))
	}
	// Client sends "5" (upgrade complete).
	if err := conn.Write(ctx, websocket.MessageText, []byte("5")); err != nil {
		t.Fatalf("write 5: %v", err)
	}
	// Server sends namespace ack "40{"sid":...}".
	_, data, err = conn.Read(ctx)
	if err != nil {
		t.Fatalf("read namespace ack: %v", err)
	}
	if !strings.HasPrefix(string(data), "40{") {
		t.Fatalf("expected namespace ack starting with %q, got %q", "40{", string(data))
	}
	var ack struct {
		SID string `json:"sid"`
	}
	if err := json.Unmarshal(data[2:], &ack); err != nil {
		t.Fatalf("parse namespace ack: %v (data=%q)", err, string(data))
	}
	if ack.SID == "" {
		t.Error("namespace ack missing sid")
	}

	// The client should now be registered. Poll briefly since registration
	// happens after the ack write returns.
	if !waitForClients(h, 1, 2*time.Second) {
		t.Fatal("client was not registered after handshake")
	}

	// Emit an event; the client should receive a 42["TestEvent",<json>] frame.
	payload := map[string]any{"count": 42, "name": "jelly"}
	h.Emit("TestEvent", payload)

	_, evt, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read emitted event: %v", err)
	}
	got := string(evt)
	const prefix = `42["TestEvent",`
	if !strings.HasPrefix(got, prefix) {
		t.Fatalf("expected event frame starting with %q, got %q", prefix, got)
	}
	// The trailing part before the closing "]" must be valid JSON matching payload.
	inner := strings.TrimSuffix(strings.TrimPrefix(got, `42["TestEvent",`), "]")
	var decoded map[string]any
	if err := json.Unmarshal([]byte(inner), &decoded); err != nil {
		t.Fatalf("emitted payload not valid JSON: %v (inner=%q)", err, inner)
	}
	if decoded["name"] != "jelly" {
		t.Errorf("expected name=jelly, got %v", decoded["name"])
	}
	if decoded["count"].(float64) != 42 {
		t.Errorf("expected count=42, got %v", decoded["count"])
	}
}

// waitForClients polls until the hub has exactly n clients or the timeout hits.
func waitForClients(h *Hub, n int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		h.mu.RLock()
		count := len(h.clients)
		h.mu.RUnlock()
		if count == n {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

func TestPolling_ConnectRejectedWithoutValidToken(t *testing.T) {
	h := NewHub()
	h.SetAuthorizer(func(tok string) bool { return tok == "good" })

	hs := httptest.NewRecorder()
	h.ServeHTTP(hs, httptest.NewRequest("GET", "/socket.io/?EIO=4&transport=polling", nil))
	body := hs.Body.String()
	i := strings.Index(body, `"sid":"`)
	sid := body[i+7 : i+7+36]

	for tok, want := range map[string]string{"bad": "44", "good": "40"} {
		post := httptest.NewRequest("POST", "/socket.io/?EIO=4&transport=polling&sid="+sid, strings.NewReader(`40{"token":"`+tok+`"}`))
		h.ServeHTTP(httptest.NewRecorder(), post)
		get := httptest.NewRecorder()
		h.ServeHTTP(get, httptest.NewRequest("GET", "/socket.io/?EIO=4&transport=polling&sid="+sid, nil))
		if !strings.HasPrefix(get.Body.String(), want) {
			t.Errorf("token %q: got %q, want prefix %q", tok, get.Body.String(), want)
		}
	}
}

func TestStillAuthorized_RevalidatesAfterInterval(t *testing.T) {
	h := NewHub()
	valid := true
	h.SetAuthorizer(func(tok string) bool { return valid && tok == "t" })
	c := &wsClient{token: "t", authedAt: time.Now()}

	valid = false // session revoked
	if !h.stillAuthorized(c) {
		t.Fatal("re-validation must be rate-limited")
	}
	c.authedAt = time.Now().Add(-reauthEvery - time.Second)
	if h.stillAuthorized(c) {
		t.Fatal("revoked session must be rejected once the interval elapsed")
	}
}

// dialUpgraded connects a WS client to srv and completes the EIO4 upgrade
// handshake (2probe / 3probe / 5 / namespace ack).
func dialUpgraded(t *testing.T, ctx context.Context, srv *httptest.Server) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/?transport=websocket"
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("websocket dial failed: %v", err)
	}
	if err := conn.Write(ctx, websocket.MessageText, []byte("2probe")); err != nil {
		t.Fatalf("write 2probe: %v", err)
	}
	if _, data, err := conn.Read(ctx); err != nil || string(data) != "3probe" {
		t.Fatalf("read 3probe: %q %v", data, err)
	}
	if err := conn.Write(ctx, websocket.MessageText, []byte("5")); err != nil {
		t.Fatalf("write 5: %v", err)
	}
	if _, data, err := conn.Read(ctx); err != nil || !strings.HasPrefix(string(data), "40{") {
		t.Fatalf("read namespace ack: %q %v", data, err)
	}
	return conn
}

// TestEmitDoesNotBlockOnStalledClient connects a client that never reads:
// once the socket buffers fill, writes stall. Emit must give up after the
// write timeout and drop the client instead of blocking its caller.
func TestEmitDoesNotBlockOnStalledClient(t *testing.T) {
	h := NewHub()
	h.writeTimeout = 200 * time.Millisecond
	srv := httptest.NewServer(http.HandlerFunc(h.ServeHTTP))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn := dialUpgraded(t, ctx, srv)
	defer conn.CloseNow()
	if !waitForClients(h, 1, 2*time.Second) {
		t.Fatal("client was not registered after handshake")
	}

	big := strings.Repeat("x", 1<<20)
	for i := 0; i < 200; i++ {
		done := make(chan struct{})
		go func() {
			h.Emit("Big", big)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Emit blocked on a client that never reads")
		}
		h.mu.RLock()
		n := len(h.clients)
		h.mu.RUnlock()
		if n == 0 {
			return // stalled client was dropped
		}
	}
	t.Fatal("stalled client was never dropped")
}

// TestSilentClientIsDropped verifies a client that never answers pings (or
// sends anything) is removed after the read timeout.
func TestSilentClientIsDropped(t *testing.T) {
	h := NewHub()
	h.readTimeout = 200 * time.Millisecond
	srv := httptest.NewServer(http.HandlerFunc(h.ServeHTTP))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn := dialUpgraded(t, ctx, srv)
	defer conn.CloseNow()
	if !waitForClients(h, 1, 2*time.Second) {
		t.Fatal("client was not registered after handshake")
	}
	if !waitForClients(h, 0, 3*time.Second) {
		t.Fatal("silent client was not dropped after the read timeout")
	}
}

// TestWebSocketHandshakeTimesOut verifies a peer that opens a WS but never
// sends the "2probe" is disconnected after the handshake timeout.
func TestWebSocketHandshakeTimesOut(t *testing.T) {
	h := NewHub()
	h.handshakeTimeout = 200 * time.Millisecond
	srv := httptest.NewServer(http.HandlerFunc(h.ServeHTTP))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/?transport=websocket"
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("websocket dial failed: %v", err)
	}
	defer conn.CloseNow()

	if _, _, err := conn.Read(ctx); err == nil {
		t.Fatal("expected the server to close an idle handshake")
	}
	if ctx.Err() != nil {
		t.Fatal("server did not close the idle handshake before the test deadline")
	}
}

// TestPurgeSessions verifies unauthenticated polling sessions are evicted
// quickly while authenticated ones live until the full TTL.
func TestPurgeSessions(t *testing.T) {
	h := NewHub()
	now := time.Now()
	h.sessionMu.Lock()
	h.sessions = map[string]*pollSession{
		"fresh":        {createdAt: now},
		"unauthed-old": {createdAt: now.Add(-unauthedSessionTTL - time.Second)},
		"authed-old":   {createdAt: now.Add(-unauthedSessionTTL - time.Second), authed: true},
		"expired":      {createdAt: now.Add(-sessionTTL - time.Second), authed: true},
	}
	h.sessionMu.Unlock()
	h.purgeSessions(now)
	for sid, want := range map[string]bool{"fresh": true, "unauthed-old": false, "authed-old": true, "expired": false} {
		if got := h.getSession(sid) != nil; got != want {
			t.Errorf("session %q kept=%v, want %v", sid, got, want)
		}
	}
}

// ackSIDOf returns the sid of a `40{"sid":...}` packet, "" otherwise.
func ackSIDOf(packet string) string {
	var ack struct {
		SID string `json:"sid"`
	}
	if !strings.HasPrefix(packet, "40") || json.Unmarshal([]byte(packet[2:]), &ack) != nil {
		return ""
	}
	return ack.SID
}

// A client that sends the headers of a connect POST and never the body must not
// hold a lock the cleanup loop (and through it every handshake) waits for.
func TestStalledConnectPostDoesNotBlockTheHub(t *testing.T) {
	h := NewHub()
	h.SetAuthorizer(func(string) bool { return true })
	sid := pollHandshake(t, h)

	pr, pw := io.Pipe()
	posted := make(chan struct{})
	go func() {
		defer close(posted)
		h.ServeHTTP(httptest.NewRecorder(),
			httptest.NewRequest(http.MethodPost, "/socket.io/?transport=polling&sid="+sid, pr))
	}()
	// Write returns once the handler has consumed the byte: it is now reading.
	if _, err := pw.Write([]byte("4")); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		h.purgeSessions(time.Now().Add(unauthedSessionTTL + time.Second))
		pollHandshake(t, h)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("a stalled POST body blocks the cleanup loop and new handshakes")
	}
	_ = pw.Close()
	<-posted
}

// The namespace is acked once per connection: by the WebSocket when the polling
// phase did not deliver the ack, not again when it did.
func TestUpgradeAcksNamespaceOnce(t *testing.T) {
	for _, drained := range []bool{false, true} {
		h := NewHub()
		h.SetAuthorizer(func(string) bool { return true })
		srv := httptest.NewServer(http.HandlerFunc(h.ServeHTTP))
		sid := pollHandshake(t, h)
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost,
			"/socket.io/?transport=polling&sid="+sid, strings.NewReader(`40{"token":"t"}`)))
		if drained && ackSIDOf(pollGet(t, h, sid)) == "" {
			t.Fatal("polling ack without sid")
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/?transport=websocket&sid="+sid, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{"2probe", "5"} {
			if err := conn.Write(ctx, websocket.MessageText, []byte(p)); err != nil {
				t.Fatal(err)
			}
			if p == "2probe" {
				if _, _, err := conn.Read(ctx); err != nil {
					t.Fatal(err)
				}
			}
		}
		if !waitForClients(h, 1, 2*time.Second) {
			t.Fatal("client not registered")
		}
		h.Emit("Ping", 1)
		_, first, err := conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if isAck := ackSIDOf(string(first)) != ""; isAck == drained {
			t.Errorf("ack drained while polling = %v, first WebSocket packet = %q", drained, first)
		}
		conn.CloseNow()
		cancel()
		srv.Close()
	}
}
