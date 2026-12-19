package webhook

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ErrBlockedTarget is returned (wrapped) when a webhook URL or the address it
// resolves to is not allowed. RFC1918 and loopback addresses are deliberately
// allowed (LAN services such as Home Assistant or ntfy are legitimate
// targets); link-local and cloud-metadata addresses are not.
var ErrBlockedTarget = errors.New("webhook target not allowed")

// ErrInvalidURL is returned (wrapped) for URLs that are malformed or use an
// unsupported scheme.
var ErrInvalidURL = errors.New("invalid webhook url")

const (
	// MaxURLLength bounds the stored URL.
	MaxURLLength = 2048
	// MaxResponseSnippet is how many bytes of the target's answer are kept.
	MaxResponseSnippet = 256
	maxRedirects       = 5
)

// SendTimeout bounds one outgoing request (dial, TLS, headers and body).
var SendTimeout = 10 * time.Second

var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("169.254.0.0/16"), // IPv4 link-local, incl. 169.254.169.254
	netip.MustParsePrefix("fe80::/10"),      // IPv6 link-local
	netip.MustParsePrefix("fd00:ec2::254/128"),
	netip.MustParsePrefix("100.100.100.200/32"), // Alibaba Cloud metadata
}

var blockedHostnames = map[string]bool{
	"metadata.google.internal": true,
	"metadata.goog":            true,
	"instance-data":            true,
	"metadata":                 true,
}

// IsBlockedIP reports whether ip is link-local or a cloud metadata address.
// IPv4-mapped IPv6 addresses are unmapped first.
func IsBlockedIP(ip netip.Addr) bool {
	ip = ip.Unmap().WithZone("")
	if !ip.IsValid() {
		return true
	}
	for _, p := range blockedPrefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}

// parseLegacyIPv4 parses the inet_aton forms a libc resolver would accept
// (decimal, hex, octal, and 1-4 dotted parts), e.g. 2852039166, 0xa9fea9fe,
// 0251.0376.0251.0376, 169.254.43518.
func parseLegacyIPv4(host string) (netip.Addr, bool) {
	if host == "" {
		return netip.Addr{}, false
	}
	parts := strings.Split(host, ".")
	if len(parts) > 4 {
		return netip.Addr{}, false
	}
	vals := make([]uint64, len(parts))
	for i, p := range parts {
		if p == "" {
			return netip.Addr{}, false
		}
		base := 10
		s := p
		switch {
		case len(p) > 2 && (p[:2] == "0x" || p[:2] == "0X"):
			base, s = 16, p[2:]
		case len(p) > 1 && p[0] == '0':
			base, s = 8, p[1:]
		}
		v, err := strconv.ParseUint(s, base, 64)
		if err != nil {
			return netip.Addr{}, false
		}
		vals[i] = v
	}
	var n uint64
	last := len(vals) - 1
	for i := 0; i < last; i++ {
		if vals[i] > 255 {
			return netip.Addr{}, false
		}
		n |= vals[i] << (8 * uint(3-i))
	}
	if vals[last] >= uint64(1)<<(8*uint(4-last)) {
		return netip.Addr{}, false
	}
	n |= vals[last]
	return netip.AddrFrom4([4]byte{byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)}), true
}

func checkHost(host string) error {
	h := strings.TrimSuffix(strings.ToLower(host), ".")
	if h == "" {
		return fmt.Errorf("%w: missing host", ErrInvalidURL)
	}
	if blockedHostnames[h] {
		return fmt.Errorf("%w: %s", ErrBlockedTarget, host)
	}
	if ip, err := netip.ParseAddr(h); err == nil {
		if IsBlockedIP(ip) {
			return fmt.Errorf("%w: %s", ErrBlockedTarget, host)
		}
		return nil
	}
	if ip, ok := parseLegacyIPv4(h); ok && IsBlockedIP(ip) {
		return fmt.Errorf("%w: %s", ErrBlockedTarget, host)
	}
	return nil
}

// ValidateURL checks the syntax, scheme and literal host of a webhook URL.
// It does not resolve DNS; see Service.CheckURL and the dialer guard.
func ValidateURL(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, fmt.Errorf("%w: url is required", ErrInvalidURL)
	}
	if len(raw) > MaxURLLength {
		return nil, fmt.Errorf("%w: url too long", ErrInvalidURL)
	}
	if strings.ContainsAny(raw, "\x00\r\n\t ") {
		return nil, fmt.Errorf("%w: illegal characters", ErrInvalidURL)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: malformed", ErrInvalidURL)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	default:
		return nil, fmt.Errorf("%w: scheme must be http or https", ErrInvalidURL)
	}
	if u.User != nil {
		return nil, fmt.Errorf("%w: credentials in url are not allowed", ErrInvalidURL)
	}
	if u.Hostname() == "" {
		return nil, fmt.Errorf("%w: missing host", ErrInvalidURL)
	}
	if p := u.Port(); p != "" {
		if n, err := strconv.Atoi(p); err != nil || n < 1 || n > 65535 {
			return nil, fmt.Errorf("%w: bad port", ErrInvalidURL)
		}
	}
	if err := checkHost(u.Hostname()); err != nil {
		return nil, err
	}
	return u, nil
}

// Resolver is the DNS lookup used by the safe client (injectable for tests).
type Resolver interface {
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

// SetResolver replaces the resolver used for creation-time and dial-time
// checks. nil restores the system resolver.
func (s *Service) SetResolver(r Resolver) {
	if r == nil {
		r = net.DefaultResolver
	}
	s.resolver = r
}

// CheckURL validates the URL and rejects hosts that currently resolve to a
// blocked address. Resolution failures are not an error here (the host may be
// resolvable only later); the dial-time guard still applies.
func (s *Service) CheckURL(ctx context.Context, raw string) error {
	u, err := ValidateURL(raw)
	if err != nil {
		return err
	}
	host := u.Hostname()
	if _, err := netip.ParseAddr(host); err == nil {
		return nil
	}
	if _, ok := parseLegacyIPv4(host); ok {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	addrs, err := s.resolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil
	}
	for _, a := range addrs {
		if IsBlockedIP(a) {
			return fmt.Errorf("%w: %s resolves to a blocked address", ErrBlockedTarget, host)
		}
	}
	return nil
}

// newClient builds an HTTP client whose every connection (including those
// made for redirects) is checked against the resolved IP at connect time, so
// DNS rebinding cannot slip a blocked address past the creation-time check.
func (s *Service) newClient() *http.Client {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		// Last line of defence: runs on the final socket address.
		Control: func(network, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return fmt.Errorf("%w: %v", ErrBlockedTarget, err)
			}
			ip, err := netip.ParseAddr(host)
			if err != nil || IsBlockedIP(ip) {
				return fmt.Errorf("%w: %s", ErrBlockedTarget, host)
			}
			return nil
		},
	}
	tr := &http.Transport{
		Proxy:                 nil, // never route through an environment proxy
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: SendTimeout,
		DisableKeepAlives:     true,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			var ips []netip.Addr
			if ip, err := netip.ParseAddr(host); err == nil {
				ips = []netip.Addr{ip}
			} else if ip, ok := parseLegacyIPv4(host); ok {
				ips = []netip.Addr{ip}
			} else {
				ips, err = s.resolver.LookupNetIP(ctx, "ip", host)
				if err != nil {
					return nil, err
				}
			}
			if len(ips) == 0 {
				return nil, fmt.Errorf("no address for %s", host)
			}
			for _, ip := range ips {
				if IsBlockedIP(ip) {
					return nil, fmt.Errorf("%w: %s resolves to %s", ErrBlockedTarget, host, ip)
				}
			}
			var lastErr error
			for _, ip := range ips {
				c, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return c, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}
	return &http.Client{
		Timeout:   SendTimeout,
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errors.New("too many redirects")
			}
			_, err := ValidateURL(req.URL.String())
			return err
		},
	}
}

// Result describes the answer of a webhook target.
type Result struct {
	Status  int
	Snippet string // truncated body, safe to relay
}

// Send performs one request to a webhook target through the SSRF-safe
// client. A non-nil Result is returned whenever the target answered, even
// with an error status; the error is non-nil for status >= 400.
func (s *Service) Send(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader) (*Result, error) {
	if _, err := ValidateURL(rawURL); err != nil {
		return nil, err
	}
	if method == "" {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, fmt.Errorf("%w: bad request", ErrInvalidURL)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		if k == "" || strings.ContainsAny(k, "\r\n\x00 ") || strings.ContainsAny(v, "\r\n\x00") {
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := s.newClient().Do(req)
	if err != nil {
		return nil, sanitizeErr(err)
	}
	defer resp.Body.Close()
	snip, _ := io.ReadAll(io.LimitReader(resp.Body, MaxResponseSnippet))
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	res := &Result{Status: resp.StatusCode, Snippet: strings.ToValidUTF8(string(snip), "")}
	if resp.StatusCode >= 400 {
		return res, fmt.Errorf("target answered HTTP %d", resp.StatusCode)
	}
	return res, nil
}

// sanitizeErr unwraps *url.Error so the message does not echo the full URL
// (which may embed secrets in its path or query, e.g. Discord tokens).
func sanitizeErr(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		if errors.Is(ue.Err, ErrBlockedTarget) || errors.Is(ue.Err, ErrInvalidURL) {
			return ue.Err
		}
		if ue.Timeout() {
			return errors.New("request timed out")
		}
		return ue.Err
	}
	return err
}
