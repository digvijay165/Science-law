package security

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"
)

// ErrBlockedAddress is returned when an outbound connection would reach a private or reserved address.
var ErrBlockedAddress = errors.New("outbound request blocked: destination is a private or reserved address")

// IsPublicIP reports whether ip is a globally routable unicast address.
// It blocks loopback, private (RFC 1918 / ULA), link-local (incl. cloud metadata 169.254.169.254),
// CGNAT, multicast, unspecified and documentation ranges.
func IsPublicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	for _, p := range blockedPrefixes {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

var blockedPrefixes = mustPrefixes(
	"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15",
	"198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "255.255.255.255/32",
	"64:ff9b::/96", "2001:db8::/32", "fc00::/7",
)

func mustPrefixes(ss ...string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(ss))
	for _, s := range ss {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}

// SafeClientOptions configures NewSafeHTTPClient.
type SafeClientOptions struct {
	Timeout time.Duration
	// AllowedHosts, if non-empty, restricts requests to these hostnames (exact, lower-case).
	AllowedHosts []string
	// AllowPrivate permits private addresses. Only for trusted, operator-configured endpoints such as a
	// local Ollama server — never for anything derived from user input.
	AllowPrivate bool
	MaxRedirects int
}

// NewSafeHTTPClient builds an http.Client that checks every resolved IP at connect time
// (so DNS rebinding cannot sneak past a pre-check), limits redirects, and enforces a host allowlist.
func NewSafeHTTPClient(opt SafeClientOptions) *http.Client {
	if opt.Timeout == 0 {
		opt.Timeout = 10 * time.Second
	}
	allowed := map[string]bool{}
	for _, h := range opt.AllowedHosts {
		allowed[strings.ToLower(h)] = true
	}
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(network, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip, err := netip.ParseAddr(host)
			if err != nil {
				return err
			}
			if !opt.AllowPrivate && !IsPublicIP(ip) {
				return ErrBlockedAddress
			}
			return nil
		},
	}
	transport := &http.Transport{
		Proxy:                 nil, // never route through an environment proxy implicitly
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: opt.Timeout,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
	}
	checkHost := func(req *http.Request) error {
		if req.URL.Scheme != "https" && req.URL.Scheme != "http" {
			return fmt.Errorf("scheme %q not allowed", req.URL.Scheme)
		}
		if len(allowed) > 0 && !allowed[strings.ToLower(req.URL.Hostname())] {
			return fmt.Errorf("host %q is not on the allowlist", req.URL.Hostname())
		}
		return nil
	}
	return &http.Client{
		Timeout:   opt.Timeout,
		Transport: &hostCheckTransport{next: transport, check: checkHost},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > opt.MaxRedirects {
				return errors.New("too many redirects")
			}
			return checkHost(req)
		},
	}
}

type hostCheckTransport struct {
	next  http.RoundTripper
	check func(*http.Request) error
}

func (t *hostCheckTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.check(req); err != nil {
		return nil, err
	}
	return t.next.RoundTrip(req)
}

// ResolvesToPublic does a pre-flight DNS check (informational; the dialer re-checks at connect time).
func ResolvesToPublic(ctx context.Context, host string) (bool, error) {
	if ip, err := netip.ParseAddr(host); err == nil {
		return IsPublicIP(ip), nil
	}
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return false, err
	}
	for _, a := range addrs {
		if !IsPublicIP(a) {
			return false, nil
		}
	}
	return len(addrs) > 0, nil
}
