package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
)

const pingInterval = 25 * time.Second

const (
	// defaultWriteTimeout bounds every write to a client so a peer whose
	// connection silently died cannot block Emit (and the tracker calling it).
	defaultWriteTimeout = 5 * time.Second
	// defaultReadTimeout drops a client that sent nothing (not even a pong
	// to our pings) for this long.
	defaultReadTimeout = pingInterval + 20*time.Second
	// defaultHandshakeTimeout bounds the WS upgrade exchange, which runs
	// before any auth check.
	defaultHandshakeTimeout = 10 * time.Second

	// Polling sessions that never authenticated are evicted after
	// unauthedSessionTTL, the others after sessionTTL.
	unauthedSessionTTL = 30 * time.Second
	sessionTTL         = 10 * time.Minute
	cleanupInterval    = 15 * time.Second
)

// Hub is a minimal Socket.IO v4 / Engine.IO v4 server.
// It supports the EIO4 polling handshake + WebSocket upgrade and
// lets callers broadcast Socket.IO events to all connected WS clients.
type Hub struct {
	mu      sync.RWMutex
	clients map[*wsClient]struct{}

	sessionMu sync.Mutex
	sessions  map[string]*pollSession

	// authorize validates the token sent in the Socket.IO namespace connect
	// packet. nil means every client is accepted (tests).
	authorize func(token string) bool

	// Overridable in tests.
	writeTimeout, readTimeout, handshakeTimeout time.Duration
}

type wsClient struct {
	conn         *websocket.Conn
	ctx          context.Context
	cancel       context.CancelFunc
	writeTimeout time.Duration

	// token is re-validated every reauthEvery so a logged-out or revoked
	// session stops receiving live data.
	token    string
	authMu   sync.Mutex
	authedAt time.Time
}

const reauthEvery = 5 * time.Minute

// pollSession holds state for a client during the polling phase.
type pollSession struct {
	createdAt time.Time
	mu        sync.Mutex
	pending   []string
	authed    bool
	token     string
	// ackSID is the Socket.IO sid of the namespace ack; acked and ackSent tell
	// whether that ack was queued and then drained by a polling GET.
	ackSID         string
	acked, ackSent bool
}

func NewHub() *Hub {
	h := &Hub{
		clients:      make(map[*wsClient]struct{}),
		sessions:     make(map[string]*pollSession),
		writeTimeout: defaultWriteTimeout,
		readTimeout:  defaultReadTimeout,

		handshakeTimeout: defaultHandshakeTimeout,
	}
	go h.cleanupLoop()
	return h
}

// Emit sends a Socket.IO event to all connected WebSocket clients.
func (h *Hub) Emit(event string, data any) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return
	}
	// Socket.IO v4 event packet: 42["EventName",data]
	packet := fmt.Sprintf(`42[%q,%s]`, event, encoded)
	raw := []byte(packet)

	h.mu.RLock()
	clients := make([]*wsClient, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.RUnlock()

	for _, c := range clients {
		if !h.stillAuthorized(c) {
			_ = c.write([]byte(`44{"message":"unauthorized"}`))
			h.removeClient(c)
			continue
		}
		if err := c.write(raw); err != nil {
			log.Printf("[ws] Emit %s write error (removing client): %v", event, err)
			h.removeClient(c)
		}
	}
}

// write sends one text frame, giving up after writeTimeout.
func (c *wsClient) write(p []byte) error {
	ctx, cancel := context.WithTimeout(c.ctx, c.writeTimeout)
	defer cancel()
	return c.conn.Write(ctx, websocket.MessageText, p)
}

// ServeHTTP handles all /socket.io/ requests (polling + WS upgrade).
// Mount this with: r.Any("/socket.io/*path", gin.WrapH(hub))
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	transport := r.URL.Query().Get("transport")
	sid := r.URL.Query().Get("sid")

	switch transport {
	case "polling":
		h.handlePolling(w, r, sid)
	case "websocket":
		h.handleWebSocket(w, r, sid)
	default:
		w.WriteHeader(http.StatusBadRequest)
	}
}

// handlePolling serves the EIO4 HTTP long-polling transport.
func (h *Hub) handlePolling(w http.ResponseWriter, r *http.Request, sid string) {
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")

	if r.Method == http.MethodGet && sid == "" {
		// Initial handshake - create session
		newSid := uuid.New().String()
		h.sessionMu.Lock()
		h.sessions[newSid] = &pollSession{
			createdAt: time.Now(),
			pending:   []string{},
		}
		h.sessionMu.Unlock()

		handshake := fmt.Sprintf(
			`0{"sid":%q,"upgrades":["websocket"],"pingInterval":25000,"pingTimeout":5000,"maxPayload":1000000}`,
			newSid,
		)
		fmt.Fprint(w, handshake)
		return
	}

	sess := h.getSession(sid)

	switch r.Method {
	case http.MethodPost:
		// Client sends namespace connect packet (e.g. "40" or "40{"token":"..."}").
		// Queue the namespace connect ack back, or a connect error if the
		// token is rejected.
		if sess != nil {
			// Read the body and check the token BEFORE taking sess.mu: the body
			// arrives at the client's pace and the check may ask the database
			// or Jellyfin, while the cleanup loop takes sess.mu with sessionMu
			// held, which would block every handshake.
			ok, tok := h.checkConnectPacket(r)
			sess.mu.Lock()
			if ok {
				sess.authed = true
				sess.token = tok
				sess.acked = true
				// A bare "40" makes a v3+ client report a protocol mismatch:
				// the ack must carry a sid.
				sess.pending = append(sess.pending, nsAck(sess.sidLocked()))
			} else {
				sess.pending = append(sess.pending, `44{"message":"unauthorized"}`)
			}
			sess.mu.Unlock()
		}
		fmt.Fprint(w, "ok")

	case http.MethodGet:
		if sess == nil {
			// Unknown or expired session
			fmt.Fprint(w, "1") // EIO close
			return
		}
		sess.mu.Lock()
		pending := sess.pending
		sess.pending = nil
		if sess.acked {
			sess.ackSent = true
		}
		sess.mu.Unlock()

		if len(pending) > 0 {
			// EIO4 multiple packets are separated by \x1e (record separator)
			fmt.Fprint(w, strings.Join(pending, "\x1e"))
		} else {
			fmt.Fprint(w, "6") // EIO noop
		}
	}
}

// handleWebSocket handles the EIO4 WebSocket upgrade.
func (h *Hub) handleWebSocket(w http.ResponseWriter, r *http.Request, sid string) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}

	// IMPORTANT: use Background, NOT r.Context().
	// r.Context() is cancelled when the gin handler returns, which would
	// immediately kill the WS connection.
	ctx, cancel := context.WithCancel(context.Background())
	// The handshake runs before any auth: bound it so an idle peer cannot
	// hold the connection open.
	hctx, hcancel := context.WithTimeout(ctx, h.handshakeTimeout)
	defer hcancel()

	// EIO4 upgrade handshake:
	//   client → "2probe"
	//   server → "3probe"
	//   client → "5" (upgrade complete)
	_, data, err := conn.Read(hctx)
	if err != nil || string(data) != "2probe" {
		cancel()
		conn.CloseNow()
		return
	}
	if err := conn.Write(hctx, websocket.MessageText, []byte("3probe")); err != nil {
		cancel()
		conn.CloseNow()
		return
	}
	_, data, err = conn.Read(hctx)
	if err != nil || string(data) != "5" {
		cancel()
		conn.CloseNow()
		return
	}

	// The token was presented during the polling phase (namespace connect).
	var token, ackSID string
	ackSent := false
	ps := h.getSession(sid)
	if ps != nil {
		ps.mu.Lock()
		token, ackSID, ackSent = ps.token, ps.sidLocked(), ps.ackSent
		ps.mu.Unlock()
	}
	if h.authorize != nil && (ps == nil || !ps.isAuthed()) {
		_ = conn.Write(hctx, websocket.MessageText, []byte(`44{"message":"unauthorized"}`))
		cancel()
		conn.Close(websocket.StatusPolicyViolation, "unauthorized")
		return
	}
	if ackSID == "" {
		ackSID = uuid.New().String()
	}

	// Remove the polling session now that WS took over
	if sid != "" {
		h.sessionMu.Lock()
		delete(h.sessions, sid)
		h.sessionMu.Unlock()
	}

	// Socket.IO v4 namespace ack, unless the client already got it while
	// polling (a second one would fire its "connect" event twice).
	if !ackSent {
		if err := conn.Write(hctx, websocket.MessageText, []byte(nsAck(ackSID))); err != nil {
			cancel()
			conn.CloseNow()
			return
		}
	}

	c := &wsClient{conn: conn, ctx: ctx, cancel: cancel, writeTimeout: h.writeTimeout, token: token, authedAt: time.Now()}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	total := len(h.clients)
	h.mu.Unlock()
	log.Printf("[ws] client connected (total=%d)", total)

	// Read loop – keeps connection alive and detects disconnects
	go func() {
		defer h.removeClient(c)
		for {
			rctx, rcancel := context.WithTimeout(ctx, h.readTimeout)
			_, msg, err := conn.Read(rctx)
			rcancel()
			if err != nil {
				return
			}
			s := string(msg)
			if s != "3" { // ignore pong packets
				log.Printf("[ws] recv: %q", s)
			}
		}
	}()

	// Ping loop – send EIO ping every 25 s
	go func() {
		ticker := time.NewTicker(pingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := c.write([]byte("2")); err != nil {
					h.removeClient(c)
					return
				}
			}
		}
	}()
}

func (h *Hub) removeClient(c *wsClient) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		c.cancel()
		c.conn.CloseNow()
		log.Printf("[ws] client disconnected (total=%d)", len(h.clients))
	}
	h.mu.Unlock()
}

func (h *Hub) getSession(sid string) *pollSession {
	h.sessionMu.Lock()
	defer h.sessionMu.Unlock()
	return h.sessions[sid]
}

// cleanupLoop removes stale polling sessions periodically.
func (h *Hub) cleanupLoop() {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for range ticker.C {
		h.purgeSessions(time.Now())
	}
}

// purgeSessions drops polling sessions that never authenticated within
// unauthedSessionTTL, and every session older than sessionTTL.
func (h *Hub) purgeSessions(now time.Time) {
	h.sessionMu.Lock()
	defer h.sessionMu.Unlock()
	for sid, sess := range h.sessions {
		age := now.Sub(sess.createdAt)
		if age > sessionTTL || (age > unauthedSessionTTL && !sess.isAuthed()) {
			delete(h.sessions, sid)
		}
	}
}

// SetAuthorizer installs the token validator used for Socket.IO connections.
func (h *Hub) SetAuthorizer(fn func(token string) bool) { h.authorize = fn }

// nsAck is the Socket.IO namespace connect acknowledgement.
func nsAck(sid string) string { return fmt.Sprintf(`40{"sid":%q}`, sid) }

// sidLocked returns the session's Socket.IO sid; s.mu must be held.
func (s *pollSession) sidLocked() string {
	if s.ackSID == "" {
		s.ackSID = uuid.New().String()
	}
	return s.ackSID
}

func (s *pollSession) isAuthed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.authed
}

// checkConnectPacket parses a Socket.IO namespace connect packet
// (`40{"token":"..."}`, possibly batched with \x1e) from a polling POST body
// and validates its token.
func (h *Hub) checkConnectPacket(r *http.Request) (bool, string) {
	if h.authorize == nil {
		return true, ""
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		return false, ""
	}
	for _, pkt := range strings.Split(string(body), "\x1e") {
		if !strings.HasPrefix(pkt, "40") {
			continue
		}
		var payload struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(pkt, "40")), &payload); err != nil || payload.Token == "" {
			return false, ""
		}
		return h.authorize(payload.Token), payload.Token
	}
	return false, ""
}

// stillAuthorized re-validates a client's token every reauthEvery.
func (h *Hub) stillAuthorized(c *wsClient) bool {
	if h.authorize == nil {
		return true
	}
	c.authMu.Lock()
	defer c.authMu.Unlock()
	if time.Since(c.authedAt) < reauthEvery {
		return true
	}
	if !h.authorize(c.token) {
		return false
	}
	c.authedAt = time.Now()
	return true
}
