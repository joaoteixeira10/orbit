package config

import (
	"strings"
	"testing"
)

func TestLoadDevDefaults(t *testing.T) {
	t.Setenv("GIN_MODE", "debug")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("ORBIT_MASTER_KEY", "")
	t.Setenv("WEBAUTHN_RP_ID", "")
	t.Setenv("WEBAUTHN_RP_ORIGINS", "")

	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.JWTSecret == "" || c.MasterKey == "" {
		t.Fatal("dev mode should fall back to insecure default secrets")
	}
	if c.WebAuthnRPID != "localhost" {
		t.Fatalf("dev WebAuthnRPID = %q, want localhost", c.WebAuthnRPID)
	}
	if len(c.WebAuthnRPOrigins) == 0 {
		t.Fatal("dev WebAuthnRPOrigins should default to localhost origins")
	}
}

func TestLoadReleaseRequiresStrongSecrets(t *testing.T) {
	strong := strings.Repeat("a", minSecretLen)
	t.Setenv("GIN_MODE", "release")
	t.Setenv("ORBIT_MASTER_KEY", strong)

	t.Setenv("JWT_SECRET", "short")
	if _, err := Load(); err == nil {
		t.Fatal("release mode must reject a short JWT_SECRET")
	}

	t.Setenv("JWT_SECRET", strong)
	if _, err := Load(); err != nil {
		t.Fatalf("release mode should accept >=%d-char secrets: %v", minSecretLen, err)
	}

	t.Setenv("ORBIT_MASTER_KEY", "short")
	if _, err := Load(); err == nil {
		t.Fatal("release mode must reject a short ORBIT_MASTER_KEY")
	}
}

func TestLoadRejectsUnknownDriver(t *testing.T) {
	t.Setenv("GIN_MODE", "debug")
	t.Setenv("DB_DRIVER", "oracle")
	if _, err := Load(); err == nil {
		t.Fatal("an unsupported DB_DRIVER should error")
	}
}

// TODO 200: an unset GIN_MODE is release (the secrets are required); an
// unknown one stops the start.
func TestLoadDefaultsToRelease(t *testing.T) {
	t.Setenv("GIN_MODE", "")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("unset GIN_MODE must be release and need JWT_SECRET, got %v", err)
	}
	strong := strings.Repeat("a", minSecretLen)
	t.Setenv("JWT_SECRET", strong)
	t.Setenv("ORBIT_MASTER_KEY", strong)
	c, err := Load()
	if err != nil || c.GinMode != "release" || c.CookieSecure != "true" {
		t.Fatalf("release defaults: %+v %v", c, err)
	}
	t.Setenv("GIN_MODE", "prod")
	if _, err := Load(); err == nil {
		t.Fatal("an unknown GIN_MODE should error")
	}
}

func TestLoadCookiesCORSAndLogs(t *testing.T) {
	t.Setenv("GIN_MODE", "debug")
	c, err := Load()
	if err != nil || c.CookieSecure != "auto" {
		t.Fatalf("debug: COOKIE_SECURE should default to auto, got %q (%v)", c.CookieSecure, err)
	}
	if len(c.Warnings) == 0 {
		t.Fatal("the dev secrets in use should be said")
	}
	t.Setenv("COOKIE_SECURE", "maybe")
	if _, err := Load(); err == nil {
		t.Fatal("COOKIE_SECURE takes true, false or auto")
	}
	t.Setenv("COOKIE_SECURE", "")
	t.Setenv("CORS_ORIGINS", "http://localhost:5180/, https://*.example.org")
	if _, err := Load(); err == nil {
		t.Fatal("a wildcard origin should error")
	}
	t.Setenv("CORS_ORIGINS", "http://localhost:5180/, HTTPS://Orbit.example.org")
	if c, err = Load(); err != nil || strings.Join(c.CORSOrigins, " ") != "http://localhost:5180 https://orbit.example.org" {
		t.Fatalf("CORS_ORIGINS: %v %v", c.CORSOrigins, err)
	}
	t.Setenv("LOG_LEVEL", "loud")
	if _, err := Load(); err == nil {
		t.Fatal("an unknown LOG_LEVEL should error")
	}
	t.Setenv("LOG_LEVEL", "WARN")
	t.Setenv("LOG_FORMAT", "json")
	if c, err = Load(); err != nil || c.LogLevel != "warn" || c.LogFormat != "json" {
		t.Fatalf("log settings: %v", err)
	}
}

func TestLoadPasskeysFollowPublicURL(t *testing.T) {
	strong := strings.Repeat("a", minSecretLen)
	t.Setenv("GIN_MODE", "release")
	t.Setenv("JWT_SECRET", strong)
	t.Setenv("ORBIT_MASTER_KEY", strong)
	t.Setenv("WEBAUTHN_RP_ID", "")
	t.Setenv("WEBAUTHN_RP_ORIGINS", "")

	c, err := Load()
	if err != nil || c.WebAuthnRPID != "" {
		t.Fatalf("nothing set: passkeys off, got %q %v", c.WebAuthnRPID, err)
	}
	t.Setenv("PUBLIC_URL", "https://Orbit.example.org/")
	if c, err = Load(); err != nil || c.WebAuthnRPID != "orbit.example.org" || strings.Join(c.WebAuthnRPOrigins, " ") != "https://orbit.example.org" {
		t.Fatalf("from PUBLIC_URL: %q %v %v", c.WebAuthnRPID, c.WebAuthnRPOrigins, err)
	}
	// a plain-http address on the LAN still builds the calendar feeds; passkeys stay off
	t.Setenv("PUBLIC_URL", "http://192.168.1.20:8080")
	if c, err = Load(); err != nil || c.WebAuthnRPID != "" || c.PublicURL != "http://192.168.1.20:8080" {
		t.Fatalf("http PUBLIC_URL: %q %v", c.WebAuthnRPID, err)
	}
	t.Setenv("PUBLIC_URL", "https://orbit.example.org/app")
	if _, err := Load(); err == nil {
		t.Fatal("a PUBLIC_URL with a path should error")
	}
	t.Setenv("PUBLIC_URL", "")
	t.Setenv("WEBAUTHN_RP_ID", "example.org")
	t.Setenv("WEBAUTHN_RP_ORIGINS", "https://other.example.com")
	if _, err := Load(); err == nil {
		t.Fatal("an origin not on the RP ID should error")
	}
}

// TestMetricsToken: /metrics without a token warns; a short token is refused.
func TestMetricsToken(t *testing.T) {
	t.Setenv("GIN_MODE", "debug")
	t.Setenv("METRICS_ENABLED", "true")
	t.Setenv("METRICS_TOKEN", "")
	warned := func(c *Config) bool { return strings.Contains(strings.Join(c.Warnings, "\n"), MetricsWarning) }
	c, err := Load()
	if err != nil || !warned(c) {
		t.Fatalf("no token: %v", err)
	}
	t.Setenv("METRICS_TOKEN", "short")
	if _, err := Load(); err == nil {
		t.Fatal("a short METRICS_TOKEN should error")
	}
	t.Setenv("METRICS_TOKEN", strings.Repeat("m", 32))
	if c, err = Load(); err != nil || warned(c) || c.MetricsToken == "" {
		t.Fatalf("with a token: %v", err)
	}
}

// TestSyslogNote: the start says so when the audit copy crosses the network
// in clear; a socket or tls:// needs no note.
func TestSyslogNote(t *testing.T) {
	for addr, want := range map[string]string{
		"":                       "",
		"/dev/log":               "",
		"tls://logs.example.org": "",
		"TLS://logs.example.org": "",
		"tcp://logs.example.org": "TCP",
		"logs.example.org:514":   "UDP",
		"udp://logs.example.org": "UDP",
	} {
		got := SyslogNote(addr)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("SyslogNote(%q) = %q", addr, got)
		}
	}
}
