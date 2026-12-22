package auth

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/Jellystics/Jellystics/internal/config"
	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"
)

// revalidateEvery is how often a session's Jellyfin token is re-checked
// against Jellyfin (GET /Users/Me). A token revoked in Jellyfin (logout,
// device removed in the dashboard, user disabled or demoted) therefore ends
// the Jellystics session within this delay.
const revalidateEvery = 5 * time.Minute

const (
	// revalidateTimeout bounds the Jellyfin calls of one session check: every
	// request of that session waits for it.
	revalidateTimeout = 5 * time.Second
	// revalidateBackoff is how long a session that could not be checked is
	// served before Jellyfin is asked again.
	revalidateBackoff = time.Minute
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrNotAdmin           = errors.New("admin access required")
	ErrNotConfigured      = errors.New("jellyfin host not configured")
	ErrSessionExpired     = errors.New("session expired")
	// ErrAuthUnavailable means the session could not be checked (database
	// down): the request fails but the session is kept.
	ErrAuthUnavailable = errors.New("session store unavailable")
)

type Service struct {
	repos *repository.Container
	jf    *jellyfin.Client
	cfg   *config.Config
	now   func() time.Time

	// revalidate collapses the concurrent Jellyfin checks of one session: a
	// dashboard fires a dozen queries at once when the window expires.
	revalidate singleflight.Group

	mu sync.Mutex
	// retryAt holds, per session, when an inconclusive check may be retried.
	retryAt map[string]time.Time
}

func New(repos *repository.Container, jf *jellyfin.Client, cfg *config.Config) *Service {
	return &Service{repos: repos, jf: jf, cfg: cfg, now: time.Now}
}

// Claims are carried by the Jellystics JWT. SessionId points to an
// auth_sessions row holding the Jellyfin access token; the JWT itself has no
// expiry — the session lives exactly as long as the Jellyfin token.
type Claims struct {
	UserId    string `json:"userId"`
	UserName  string `json:"userName"`
	IsAdmin   bool   `json:"isAdmin"`
	SessionId string `json:"sid,omitempty"`
	jwt.RegisteredClaims
}

func (s *Service) jfClient(ctx context.Context) (*jellyfin.Client, error) {
	cfg, err := s.repos.Config.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if cfg.JFHost == nil || *cfg.JFHost == "" {
		return nil, ErrNotConfigured
	}
	return jellyfin.NewClient(*cfg.JFHost, ""), nil
}

// Login authenticates against Jellyfin on behalf of a browser (deviceId is a
// random id generated and persisted by that browser), stores the Jellyfin
// access token in a server-side session and returns a signed JWT.
func (s *Service) Login(ctx context.Context, username, password, deviceId, deviceName string) (string, error) {
	jf, err := s.jfClient(ctx)
	if err != nil {
		return "", err
	}
	if deviceId == "" {
		deviceId = uuid.NewString()
	}
	dev := jellyfin.DeviceInfo{DeviceId: "jellystics-" + deviceId, DeviceName: deviceName}
	if dev.DeviceName == "" {
		dev.DeviceName = "Jellystics"
	}

	res, err := jf.AuthenticateUserOnDevice(ctx, username, password, dev)
	if err != nil {
		if errors.Is(err, jellyfin.ErrUnauthorized) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("jellyfin auth: %w", err)
	}
	if !res.User.Policy.IsAdministrator {
		_ = jf.Logout(ctx, res.AccessToken, dev)
		return "", ErrNotAdmin
	}

	now := s.now()
	sess := &models.AuthSession{
		Id:              uuid.NewString(),
		UserId:          res.User.Id,
		UserName:        res.User.Name,
		JFToken:         res.AccessToken,
		DeviceId:        dev.DeviceId,
		DeviceName:      dev.DeviceName,
		CreatedAt:       now,
		LastValidatedAt: now,
		LastSeenAt:      now,
	}
	if err := s.repos.AuthSession.Create(ctx, sess); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	claims := Claims{
		UserId:           res.User.Id,
		UserName:         res.User.Name,
		IsAdmin:          true,
		SessionId:        sess.Id,
		RegisteredClaims: jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(now)},
	}
	return s.sign(claims)
}

func (s *Service) sign(claims Claims) (string, error) {
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}

// Logout revokes the Jellyfin token and deletes the session.
func (s *Service) Logout(ctx context.Context, claims *Claims) error {
	if claims == nil || claims.SessionId == "" || s.repos == nil || s.repos.AuthSession == nil {
		return nil
	}
	sess, err := s.repos.AuthSession.Get(ctx, claims.SessionId)
	if err != nil {
		return nil // already gone
	}
	if jf, err := s.jfClient(ctx); err == nil {
		dev := jellyfin.DeviceInfo{DeviceId: sess.DeviceId, DeviceName: sess.DeviceName}
		if err := jf.Logout(ctx, sess.JFToken, dev); err != nil {
			log.Printf("[auth] jellyfin logout failed (session removed anyway): %v", err)
		}
	}
	return s.repos.AuthSession.Delete(ctx, sess.Id)
}

// ValidateToken parses and verifies a JWT signature, returning its claims.
// It does not check the backing session; use Authenticate for requests.
func (s *Service) ValidateToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

// Authenticate validates a JWT and its backing session. The session's
// Jellyfin token is re-checked against Jellyfin every revalidateEvery; if
// Jellyfin revoked it (or the user is no longer admin) the session is deleted.
// If Jellyfin is merely unreachable the session is kept, so a Jellyfin restart
// does not log everybody out.
func (s *Service) Authenticate(ctx context.Context, tokenStr string) (*Claims, error) {
	claims, err := s.ValidateToken(tokenStr)
	if err != nil {
		return nil, err
	}
	if s.repos == nil || s.repos.AuthSession == nil {
		return claims, nil // no session store wired (unit tests)
	}
	if claims.SessionId == "" {
		return nil, ErrSessionExpired // legacy token from before Jellyfin-backed sessions
	}
	sess, err := s.repos.AuthSession.Get(ctx, claims.SessionId)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSessionExpired
	}
	if err != nil {
		// A database restart must not log everybody out.
		log.Printf("[auth] cannot load session: %v", err)
		return nil, ErrAuthUnavailable
	}

	if s.now().Sub(sess.LastSeenAt) > time.Minute {
		_ = s.repos.AuthSession.Touch(ctx, sess.Id, false, s.now())
	}
	name, err := s.revalidateIfStale(ctx, sess)
	if err != nil {
		return nil, err
	}
	if name != "" {
		claims.UserName = name
	}
	return claims, nil
}

// SessionActive reports whether the login session still exists and, once its
// validation window expired, still belongs to a Jellyfin administrator. It is
// for work done on behalf of a session without a request (push notifications),
// so it does not count as activity of that session. Like Authenticate, it keeps
// a session that Jellyfin cannot be asked about.
func (s *Service) SessionActive(ctx context.Context, sessionId string) bool {
	sess, err := s.repos.AuthSession.Get(ctx, sessionId)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[auth] cannot load session: %v", err)
		}
		return false
	}
	_, err = s.revalidateIfStale(ctx, sess)
	return err == nil
}

// backingOff reports whether the last check of the session was inconclusive
// less than revalidateBackoff ago.
func (s *Service) backingOff(sessionId string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	until, ok := s.retryAt[sessionId]
	if ok && !s.now().Before(until) {
		delete(s.retryAt, sessionId)
		return false
	}
	return ok
}

func (s *Service) backOff(sessionId string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.retryAt == nil {
		s.retryAt = map[string]time.Time{}
	}
	s.retryAt[sessionId] = s.now().Add(revalidateBackoff)
}

// revalidateIfStale re-checks sess against Jellyfin once its validation window
// expired. It returns the current user name when Jellyfin gave one.
func (s *Service) revalidateIfStale(ctx context.Context, sess *models.AuthSession) (string, error) {
	if s.now().Sub(sess.LastValidatedAt) < revalidateEvery || s.backingOff(sess.Id) {
		return "", nil
	}

	// Shared by every waiting request: one of them going away must not cancel
	// the check for the others.
	shared := context.WithoutCancel(ctx)
	v, err, _ := s.revalidate.Do(sess.Id, func() (any, error) {
		// singleflight only merges calls that overlap. A request that read the
		// session just before another one finished its check arrives here with
		// a stale copy: look again, so Jellyfin is not asked a second time.
		cur, gerr := s.repos.AuthSession.Get(shared, sess.Id)
		switch {
		case errors.Is(gerr, gorm.ErrRecordNotFound):
			return "", ErrSessionExpired
		case gerr == nil && s.now().Sub(cur.LastValidatedAt) < revalidateEvery, s.backingOff(sess.Id):
			return "", nil
		}
		return s.revalidateSession(shared, sess)
	})
	if err != nil {
		return "", err
	}
	name, _ := v.(string)
	return name, nil
}

// revalidateSession checks the session's Jellyfin token and returns the
// current user name ("" when Jellyfin could not be asked).
func (s *Service) revalidateSession(ctx context.Context, sess *models.AuthSession) (string, error) {
	jf, err := s.jfClient(ctx)
	if err != nil {
		return "", nil
	}
	dev := jellyfin.DeviceInfo{DeviceId: sess.DeviceId, DeviceName: sess.DeviceName}
	jctx, cancel := context.WithTimeout(ctx, revalidateTimeout)
	defer cancel()
	me, err := jf.GetMe(jctx, sess.JFToken, dev)
	switch {
	case errors.Is(err, jellyfin.ErrUnauthorized):
		_ = s.repos.AuthSession.Delete(ctx, sess.Id)
		return "", ErrSessionExpired
	case errors.Is(err, jellyfin.ErrForbidden):
		return "", s.checkForbidden(ctx, sess)
	case err != nil:
		log.Printf("[auth] cannot reach Jellyfin to revalidate session: %v", err)
		s.backOff(sess.Id)
		return "", nil
	case !me.Policy.IsAdministrator || !sameId(me.Id, sess.UserId):
		_ = s.repos.AuthSession.Delete(ctx, sess.Id)
		return "", ErrNotAdmin
	}
	_ = s.repos.AuthSession.Touch(ctx, sess.Id, true, s.now())
	return me.Name, nil
}

// checkForbidden handles a 403 from GET /Users/Me. Jellyfin answers it for a
// disabled user, but a reverse proxy or WAF in front of Jellyfin can too, so
// the user is looked up with the server API key: the session ends only when
// the user is gone, disabled or no longer admin. When that cannot be checked
// the session is kept and retried after revalidateBackoff.
func (s *Service) checkForbidden(ctx context.Context, sess *models.AuthSession) error {
	cfg, err := s.repos.Config.Get(ctx)
	if err != nil || cfg.JFHost == nil || cfg.JFApiKey == nil || *cfg.JFApiKey == "" {
		log.Printf("[auth] Jellyfin answered 403 to a session check, keeping the session (no API key to confirm)")
		s.backOff(sess.Id)
		return nil
	}
	jctx, cancel := context.WithTimeout(ctx, revalidateTimeout)
	defer cancel()
	users, err := jellyfin.NewClient(*cfg.JFHost, *cfg.JFApiKey).GetUsers(jctx)
	if err != nil {
		log.Printf("[auth] Jellyfin answered 403 to a session check, keeping the session: %v", err)
		s.backOff(sess.Id)
		return nil
	}
	for _, u := range users {
		if sameId(u.Id, sess.UserId) {
			if u.Policy.IsAdministrator && !u.Policy.IsDisabled {
				log.Printf("[auth] Jellyfin answered 403 to a session check but the user is an active admin, keeping the session")
				_ = s.repos.AuthSession.Touch(ctx, sess.Id, true, s.now())
				return nil
			}
			break
		}
	}
	_ = s.repos.AuthSession.Delete(ctx, sess.Id)
	return ErrNotAdmin
}

// sameId compares Jellyfin ids, which come with or without dashes.
func sameId(a, b string) bool {
	norm := func(s string) string { return strings.ToLower(strings.ReplaceAll(s, "-", "")) }
	return norm(a) == norm(b)
}

// GetConfig returns public auth configuration.
func (s *Service) GetConfig(ctx context.Context) (map[string]any, error) {
	cfg, err := s.repos.Config.Get(ctx)
	if err != nil {
		return nil, err
	}
	hasHost := cfg.JFHost != nil && *cfg.JFHost != ""
	return map[string]any{
		"requireLogin": cfg.RequireLogin,
		"hasHost":      hasHost,
	}, nil
}

// IsConfigured reports whether the initial setup (Jellyfin host) is done.
func (s *Service) IsConfigured(ctx context.Context) bool {
	if s.repos == nil {
		return true
	}
	cfg, err := s.repos.Config.Get(ctx)
	if err != nil {
		return true // fail closed: never open setup routes on a DB error
	}
	return cfg.JFHost != nil && *cfg.JFHost != ""
}

// SessionMaxIdle is how long an unused browser session is kept. Jellyfin
// tokens never expire, so this only cleans up abandoned browsers; its Jellyfin
// admin token is revoked when the session is pruned. It matches the session
// cookie lifetime (400 days, the maximum browsers allow).
const SessionMaxIdle = 400 * 24 * time.Hour

// PruneIdleSessions revokes and deletes sessions unused for SessionMaxIdle.
func (s *Service) PruneIdleSessions(ctx context.Context) (int, error) {
	idle, err := s.repos.AuthSession.ListIdle(ctx, s.now().Add(-SessionMaxIdle))
	if err != nil {
		return 0, err
	}
	jf, jfErr := s.jfClient(ctx)
	for _, sess := range idle {
		if jfErr == nil {
			dev := jellyfin.DeviceInfo{DeviceId: sess.DeviceId, DeviceName: sess.DeviceName}
			_ = jf.Logout(ctx, sess.JFToken, dev)
		}
		_ = s.repos.AuthSession.Delete(ctx, sess.Id)
	}
	return len(idle), nil
}
