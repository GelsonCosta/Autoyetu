package netguard

import (
	"net"
	"net/http"
	"net/url"
	"testing"
)

func TestIsPrivateOrMetadataIP(t *testing.T) {
	cases := map[string]bool{
		"127.0.0.1":    true,
		"10.0.0.5":     true,
		"192.168.1.10": true,
		"172.16.4.4":   true,
		"169.254.169.254": true,
		"0.0.0.0":      true,
		"::1":          true,
		"8.8.8.8":      false,
		"1.1.1.1":      false,
	}

	for raw, want := range cases {
		if got := IsPrivateOrMetadataIP(net.ParseIP(raw)); got != want {
			t.Errorf("IsPrivateOrMetadataIP(%s) = %v, esperava %v", raw, got, want)
		}
	}

	if IsPrivateOrMetadataIP(nil) {
		t.Error("um IP nulo não pode ser classificado como privado")
	}
}

func TestIsBlockedHost(t *testing.T) {
	blocked := []string{
		"localhost",
		"LOCALHOST",
		"127.0.0.1",
		"169.254.169.254",
		"metadata.google.internal",
		"db.internal",
		"printer.local",
		"10.1.2.3",
		"",
	}
	for _, host := range blocked {
		if !IsBlockedHost(host) {
			t.Errorf("esperava %q bloqueado", host)
		}
	}

	allowed := []string{"example.com", "api.slack.com", "docs.stripe.com", "8.8.8.8", "sub.domain.org"}
	for _, host := range allowed {
		if IsBlockedHost(host) {
			t.Errorf("esperava %q permitido", host)
		}
	}
}

func TestSecureDialerRefusesInternalAddresses(t *testing.T) {
	dialer := SecureDialer(false)
	if dialer.Control == nil {
		t.Fatal("o dialer tem de instalar um control hook")
	}

	cases := map[string]bool{
		"127.0.0.1:80":          true,
		"169.254.169.254:80":    true,
		"10.0.0.1:443":          true,
		"[::1]:8080":            true,
		"93.184.216.34:443":     false,
	}

	for address, mustBlock := range cases {
		err := dialer.Control("tcp", address, nil)
		if mustBlock && err == nil {
			t.Errorf("esperava bloqueio para %s", address)
		}
		if !mustBlock && err != nil {
			t.Errorf("não esperava bloqueio para %s: %v", address, err)
		}
	}
}

func TestSecureDialerAllowsPrivateWhenAsked(t *testing.T) {
	dialer := SecureDialer(true)
	if err := dialer.Control("tcp", "10.0.0.1:5432", nil); err != nil {
		t.Errorf("com allowPrivate não devia bloquear: %v", err)
	}
}

func TestCheckRedirectTarget(t *testing.T) {
	target := func(raw string) *http.Request {
		parsed, _ := url.Parse(raw)
		return &http.Request{URL: parsed}
	}

	if err := CheckRedirectTarget(target("https://api.slack.com/docs")); err != nil {
		t.Errorf("um destino público não pode ser bloqueado: %v", err)
	}
	if err := CheckRedirectTarget(target("http://169.254.169.254/latest/meta-data")); err == nil {
		t.Error("um redirect para o endpoint de metadata tem de ser bloqueado")
	}
	if err := CheckRedirectTarget(target("http://localhost:8080/admin")); err == nil {
		t.Error("um redirect para localhost tem de ser bloqueado")
	}
}
