// Package netguard centralises the SSRF protection for every feature that fetches a URL chosen by
// a user or by a model.
//
// Two points have to be guarded, because either one alone is enough to reach an internal service:
// the address actually dialled, and the address a redirect points at. Guarding the dial is what
// closes DNS rebinding — the control hook sees the resolved address, not the name that was typed.
package netguard

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// dialTimeout bounds how long a guarded connection may take to establish.
const dialTimeout = 15 * time.Second

// blockedHosts are names that must never be reached, whatever they resolve to. The metadata
// endpoints hand out cloud credentials, and "localhost" is kept by name as well as by address so the
// refusal happens before a connection is even attempted.
var blockedHosts = []string{
	"169.254.169.254",
	"metadata.google.internal",
	"localhost",
	"localhost.localdomain",
}

// IsPrivateOrMetadataIP reports whether an address is loopback, private, link-local or unspecified.
func IsPrivateOrMetadataIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified()
}

// IsBlockedHost reports whether a hostname (or a literal address) must not be reached.
func IsBlockedHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return true
	}
	for _, blocked := range blockedHosts {
		if host == blocked {
			return true
		}
	}
	if strings.HasSuffix(host, ".internal") || strings.HasSuffix(host, ".local") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return IsPrivateOrMetadataIP(ip)
	}
	return false
}

// SecureDialer returns a dialer that refuses internal addresses unless allowPrivate is set.
//
// The public flag exists because some deployments legitimately call services on their own network;
// it defaults to false everywhere it is used for a user-supplied URL.
func SecureDialer(allowPrivate bool) *net.Dialer {
	return &net.Dialer{
		Timeout:   dialTimeout,
		KeepAlive: 30 * time.Second,
		Control: func(network, address string, c syscall.RawConn) error {
			if allowPrivate {
				return nil
			}
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				host = address
			}
			if IsBlockedHost(host) {
				return fmt.Errorf("SSRF guard: connection to private or metadata address blocked (%s)", host)
			}
			return nil
		},
	}
}

// ValidateURL parses a URL that came from a user or a model and rejects anything the guard cannot
// protect: a non-HTTP scheme (file, gopher), embedded credentials, or a host that is itself internal.
//
// This is the check to run before the URL leaves our process — a service that fetches on our behalf
// (a headless browser) dials it with its own resolver, where our dialer cannot reach.
func ValidateURL(raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("URL vazio")
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("URL inválido: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("apenas URLs http/https são permitidas, recebido '%s'", parsed.Scheme)
	}
	if parsed.User != nil {
		return nil, fmt.Errorf("URLs com credenciais embutidas não são permitidas")
	}
	if parsed.Hostname() == "" {
		return nil, fmt.Errorf("URL sem host")
	}
	if IsBlockedHost(parsed.Hostname()) {
		return nil, fmt.Errorf("destino interno bloqueado (%s)", parsed.Hostname())
	}
	return parsed, nil
}

// CheckTarget resolves a hostname and rejects it when any answer points inside.
//
// It closes the case a name-based check cannot: a public-looking name that resolves to 127.0.0.1 or
// to a private range. Resolution happens before the request, so a host that changes its answer in
// between is still a (narrow) window — which is why the dialer, not this, is the primary guard.
func CheckTarget(ctx context.Context, host string) error {
	if IsBlockedHost(host) {
		return fmt.Errorf("destino interno bloqueado (%s)", host)
	}
	if net.ParseIP(host) != nil {
		// Already checked by IsBlockedHost.
		return nil
	}

	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return fmt.Errorf("não foi possível resolver '%s': %w", host, err)
	}
	if len(addresses) == 0 {
		return fmt.Errorf("'%s' não resolve para nenhum endereço", host)
	}
	for _, address := range addresses {
		if IsPrivateOrMetadataIP(address.IP) {
			return fmt.Errorf("'%s' resolve para um endereço interno (%s)", host, address.IP)
		}
	}
	return nil
}

// CheckRedirectTarget reports whether the target of a redirect may be followed.
//
// A public URL that redirects to 169.254.169.254 or to an internal host would otherwise walk
// straight past the dialer's guard.
func CheckRedirectTarget(req *http.Request) error {
	if req == nil || req.URL == nil {
		return nil
	}
	if IsBlockedHost(req.URL.Hostname()) {
		return fmt.Errorf("SSRF guard: redirect to private or metadata address blocked (%s)", req.URL.Hostname())
	}
	return nil
}
