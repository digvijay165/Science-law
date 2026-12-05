package security

import (
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestPasswordHashRoundTrip(t *testing.T) {
	h, err := HashPassword("correct horse 42")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$") {
		t.Fatalf("expected argon2id PHC string, got %q", h)
	}
	if ok, err := VerifyPassword("correct horse 42", h); err != nil || !ok {
		t.Fatalf("right password rejected: %v", err)
	}
	if ok, _ := VerifyPassword("wrong horse 42", h); ok {
		t.Fatal("wrong password accepted")
	}
	h2, _ := HashPassword("correct horse 42")
	if h == h2 {
		t.Fatal("hashes must use a random salt")
	}
}

func TestPasswordStrength(t *testing.T) {
	for pw, want := range map[string]bool{"short1": false, "onlyletterslong": false, "1234567890": false, "letters1234": true} {
		if got := ValidatePasswordStrength(pw) == nil; got != want {
			t.Errorf("%q: got %v want %v", pw, got, want)
		}
	}
}

func TestAccessToken(t *testing.T) {
	secret := []byte(strings.Repeat("s", 32))
	tok, _, err := IssueAccessToken(secret, "u1", "admin", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	c, err := ParseAccessToken(secret, tok)
	if err != nil || c.Subject != "u1" || c.Role != "admin" {
		t.Fatalf("parse: %+v %v", c, err)
	}
	if _, err := ParseAccessToken([]byte(strings.Repeat("x", 32)), tok); err == nil {
		t.Fatal("token signed with another secret accepted")
	}
	old, _, _ := IssueAccessToken(secret, "u1", "user", -time.Minute)
	if _, err := ParseAccessToken(secret, old); err == nil {
		t.Fatal("expired token accepted")
	}
	// alg=none must be refused
	parts := strings.Split(tok, ".")
	if _, err := ParseAccessToken(secret, "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0."+parts[1]+"."); err == nil {
		t.Fatal("alg none accepted")
	}
}

func TestRefreshTokenHash(t *testing.T) {
	tok, hash, err := NewRefreshToken()
	if err != nil || len(tok) < 32 {
		t.Fatalf("token: %q %v", tok, err)
	}
	if HashToken(tok) != hash || hash == tok {
		t.Fatal("hash must be deterministic and differ from the token")
	}
}

func TestIsPublicIP(t *testing.T) {
	cases := map[string]bool{
		"8.8.8.8": true, "164.100.1.1": true, "2606:4700::1111": true,
		"127.0.0.1": false, "10.1.2.3": false, "192.168.1.1": false, "172.16.0.1": false,
		"169.254.169.254": false, "0.0.0.0": false, "100.64.0.1": false, "::1": false,
		"fd00::1": false, "fe80::1": false, "::ffff:127.0.0.1": false, "224.0.0.1": false,
	}
	for s, want := range cases {
		if got := IsPublicIP(netip.MustParseAddr(s)); got != want {
			t.Errorf("%s: got %v want %v", s, got, want)
		}
	}
}

func TestSafeClientBlocksLoopback(t *testing.T) {
	cl := NewSafeHTTPClient(SafeClientOptions{Timeout: 2 * time.Second})
	if _, err := cl.Get("http://127.0.0.1:1/"); err == nil {
		t.Fatal("request to loopback was not blocked")
	}
	cl = NewSafeHTTPClient(SafeClientOptions{Timeout: 2 * time.Second, AllowedHosts: []string{"example.org"}})
	if _, err := cl.Get("http://example.com/"); err == nil || !strings.Contains(err.Error(), "allow") {
		t.Fatalf("host outside allowlist not refused: %v", err)
	}
}
