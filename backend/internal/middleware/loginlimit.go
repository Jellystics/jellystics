package middleware

import (
	"strings"
	"sync"
	"time"
)

// LoginLimiterConfig tunes a LoginLimiter.
type LoginLimiterConfig struct {
	Window     time.Duration // sliding window (default 5 min)
	PerPair    int           // failures per (IP, username) in the window (default 10)
	PerIP      int           // failures per IP over all usernames (default 50)
	PerUser    int           // failures per username over all IPs (default 50)
	MaxEntries int           // hard cap on tracked keys per table (default 100000)
}

// LoginLimiter throttles failed logins with in-memory sliding windows.
//
// Three independent counters are kept: (IP, username) stops one client from
// guessing one account; IP stops one client from spraying many accounts;
// username stops a botnet from guessing one account from many IPs.
//
// Trade-off: the per-username counter is global, so an attacker who sends
// PerUser wrong passwords for "alice" from anywhere can make alice's logins
// answer 429 until the window slides. It is deliberately much higher than the
// per-pair limit (a real user mistyping a few times is never near it) and
// bounded in time; it is the price of defending against distributed guessing
// without persistent state. A success clears the pair and username counters.
type LoginLimiter struct {
	cfg LoginLimiterConfig
	now func() time.Time

	mu        sync.Mutex
	pair      map[string][]time.Time
	ip        map[string][]time.Time
	user      map[string][]time.Time
	lastSweep time.Time
}

func NewLoginLimiter(cfg LoginLimiterConfig) *LoginLimiter {
	if cfg.Window <= 0 {
		cfg.Window = 5 * time.Minute
	}
	if cfg.PerPair <= 0 {
		cfg.PerPair = 10
	}
	if cfg.PerIP <= 0 {
		cfg.PerIP = 50
	}
	if cfg.PerUser <= 0 {
		cfg.PerUser = 50
	}
	if cfg.MaxEntries <= 0 {
		cfg.MaxEntries = 100000
	}
	return &LoginLimiter{
		cfg: cfg, now: time.Now,
		pair: map[string][]time.Time{}, ip: map[string][]time.Time{}, user: map[string][]time.Time{},
	}
}

func normUser(u string) string {
	u = strings.ToLower(strings.TrimSpace(u))
	if len(u) > 128 {
		u = u[:128]
	}
	return u
}

// prune drops timestamps older than the window and returns the live slice.
func (l *LoginLimiter) prune(m map[string][]time.Time, key string, now time.Time) []time.Time {
	ts := m[key]
	cut := now.Add(-l.cfg.Window)
	i := 0
	for i < len(ts) && !ts[i].After(cut) {
		i++
	}
	if i > 0 {
		ts = ts[i:]
		if len(ts) == 0 {
			delete(m, key)
			return nil
		}
		m[key] = ts
	}
	return ts
}

func (l *LoginLimiter) wait(m map[string][]time.Time, key string, limit int, now time.Time) time.Duration {
	ts := l.prune(m, key, now)
	if len(ts) < limit {
		return 0
	}
	// Blocked until the oldest failure that counts leaves the window.
	return ts[len(ts)-limit].Add(l.cfg.Window).Sub(now)
}

// Check returns 0 when a login attempt may proceed, else how long the caller
// must wait.
func (l *LoginLimiter) Check(ip, user string) time.Duration {
	user = normUser(user)
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	var w time.Duration
	for _, d := range []time.Duration{
		l.wait(l.pair, ip+"\x00"+user, l.cfg.PerPair, now),
		l.wait(l.ip, ip, l.cfg.PerIP, now),
		l.wait(l.user, user, l.cfg.PerUser, now),
	} {
		if d > w {
			w = d
		}
	}
	return w
}

func (l *LoginLimiter) add(m map[string][]time.Time, key string, limit int, now time.Time) {
	ts := l.prune(m, key, now)
	if ts == nil && len(m) >= l.cfg.MaxEntries {
		return // table full of live entries: do not grow (new keys fail open)
	}
	ts = append(ts, now)
	if len(ts) > limit { // never keep more than the threshold
		ts = ts[len(ts)-limit:]
	}
	m[key] = ts
}

// Fail records a failed (wrong credentials) attempt.
func (l *LoginLimiter) Fail(ip, user string) {
	user = normUser(user)
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	l.add(l.pair, ip+"\x00"+user, l.cfg.PerPair, now)
	l.add(l.ip, ip, l.cfg.PerIP, now)
	l.add(l.user, user, l.cfg.PerUser, now)
}

// Acquire atomically checks the limits and, when the attempt may proceed,
// records it as a tentative failure (returns 0). Recording before the slow
// upstream call is what stops a burst of parallel requests from all passing
// the check. The caller then calls Success or Release; wrong credentials
// need nothing more. A refused attempt is not recorded.
func (l *LoginLimiter) Acquire(ip, user string) time.Duration {
	user = normUser(user)
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	var w time.Duration
	for _, d := range []time.Duration{
		l.wait(l.pair, ip+"\x00"+user, l.cfg.PerPair, now),
		l.wait(l.ip, ip, l.cfg.PerIP, now),
		l.wait(l.user, user, l.cfg.PerUser, now),
	} {
		if d > w {
			w = d
		}
	}
	if w > 0 {
		return w
	}
	l.add(l.pair, ip+"\x00"+user, l.cfg.PerPair, now)
	l.add(l.ip, ip, l.cfg.PerIP, now)
	l.add(l.user, user, l.cfg.PerUser, now)
	return 0
}

func popLast(m map[string][]time.Time, key string) {
	if ts := m[key]; len(ts) > 1 {
		m[key] = ts[:len(ts)-1]
	} else {
		delete(m, key)
	}
}

// Release cancels the tentative record of an Acquire that did not turn out to
// be a failed guess (e.g. Jellyfin unreachable).
func (l *LoginLimiter) Release(ip, user string) {
	user = normUser(user)
	l.mu.Lock()
	defer l.mu.Unlock()
	popLast(l.pair, ip+"\x00"+user)
	popLast(l.ip, ip)
	popLast(l.user, user)
}

// Success clears the (IP, username) and username counters and cancels the
// tentative record on the per-IP counter; earlier failures of that IP stay,
// so one valid account does not wipe the record of a spraying client.
func (l *LoginLimiter) Success(ip, user string) {
	user = normUser(user)
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.pair, ip+"\x00"+user)
	delete(l.user, user)
	popLast(l.ip, ip)
}

// sweep purges expired entries, at most once per quarter window, so memory is
// bounded by the last window even for keys that are never seen again.
func (l *LoginLimiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < l.cfg.Window/4 {
		return
	}
	l.lastSweep = now
	for _, m := range []map[string][]time.Time{l.pair, l.ip, l.user} {
		for k := range m {
			l.prune(m, k, now)
		}
	}
}

// Size returns the number of tracked keys (tests, monitoring).
func (l *LoginLimiter) Size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.pair) + len(l.ip) + len(l.user)
}
