// Package config loads runtime configuration from environment variables.
//
// Values come from the environment (secrets through the secrets provider), so
// the same binary runs unchanged in dev and prod — see .env.example for the
// full list. Runtime policy that admins change lives in the settings table.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/secrets"
)

// minSecretLen is the minimum length enforced for JWT_SECRET and
// ORBIT_MASTER_KEY in release mode (32 bytes ≈ a 256-bit random secret).
const minSecretLen = 32

// Config is the fully-resolved runtime configuration.
type Config struct {
	// HTTP
	HTTPAddr string // listen address, e.g. ":8080"
	GinMode  string // GIN_MODE: release (the default) | debug | test

	// Logs (internal/logging): LogLevel is debug | info | warn | error
	// (empty: info in release, debug otherwise); LogFormat json | text
	// (empty: json in release, text otherwise).
	LogLevel  string // LOG_LEVEL
	LogFormat string // LOG_FORMAT

	// Notes and Warnings are what the configuration has to say at start
	// (a dev secret in use, CORS in release, passkeys off…); main logs them
	// once the logger exists.
	Notes    []string
	Warnings []string

	// Database
	DBDriver string // "sqlite" (default) | "postgres"
	DBURL    string // file path
	// BackupBeforeMigrate copies an SQLite database (<db>.before-<version>)
	// on the first start of a new version, before it's migrated
	// (BACKUP_BEFORE_MIGRATE, off by default: a big database makes start-up
	// wait and needs the room twice). Does nothing with PostgreSQL.
	BackupBeforeMigrate bool

	// Auth / crypto
	JWTSecret string // HMAC secret for signing JWTs
	MasterKey string // KEK used to seal secrets at rest (TOTP, OIDC client secret, calendar addresses; AES-256-GCM)

	// Bootstrap admin (first run only)
	AdminUser     string
	AdminPassword string

	// CORS (dev convenience; in prod the SPA is served same-origin)
	CORSOrigins []string

	// TrustedProxies is the CIDR allowlist of reverse proxies whose
	// X-Forwarded-For is trusted for client-IP resolution (rate limiting +
	// audit). Empty (the default) trusts NO proxy — ClientIP() is the socket
	// peer, so a spoofed XFF can't forge the client IP. Behind a proxy, set this
	// to the proxy's address/CIDR(s).
	TrustedProxies []string // TRUSTED_PROXIES (comma CIDR/IP list)

	// MaxBodyBytes caps the request body size (bytes) for all routes except the
	// backup restore (which keeps its own larger limit). Guards against
	// memory-exhaustion via oversized JSON/data-URL payloads.
	MaxBodyBytes int64 // MAX_BODY_BYTES

	// Uploads (images and files in pages, notes and tasks): their bytes are
	// kept once each, by SHA-256, in the database (the default), a directory
	// or an S3 bucket. UploadMaxBytes caps one file, UploadQuotaBytes all of
	// them (0 = no limit).
	UploadMaxBytes   int64  // UPLOAD_MAX_MB
	UploadQuotaBytes int64  // UPLOAD_QUOTA_MB
	UploadStore      string // UPLOAD_STORE: db | dir | s3
	UploadDir        string // UPLOAD_DIR (dir): default "files" next to the SQLite database, else /data/files
	UploadS3Bucket   string // UPLOAD_S3_BUCKET
	UploadS3Prefix   string // UPLOAD_S3_PREFIX
	UploadS3Endpoint string // UPLOAD_S3_ENDPOINT (host[:port]; empty = AWS)
	UploadS3Region   string // UPLOAD_S3_REGION
	UploadS3Insecure bool   // UPLOAD_S3_INSECURE: plain HTTP (a lab MinIO)
	UploadS3Access   string // UPLOAD_S3_ACCESS_KEY (secrets backend)
	UploadS3Secret   string // UPLOAD_S3_SECRET_KEY (secrets backend)
	// ImportMaxBytes caps a workspace export being imported (files included).
	ImportMaxBytes int64 // IMPORT_MAX_MB

	// WebAuthn / passkeys. RPID must be a registrable-domain suffix of every
	// origin's host (exactly the public hostname behind the TLS proxy in prod;
	// "localhost" in dev). Empty RPID disables passkeys (handlers return 501).
	WebAuthnRPID          string   // WEBAUTHN_RP_ID
	WebAuthnRPOrigins     []string // WEBAUTHN_RP_ORIGINS (comma list, full scheme+host)
	WebAuthnRPDisplayName string   // WEBAUTHN_RP_DISPLAY_NAME

	// Auth brute-force throttle (per client IP). Burst is the bucket size;
	// PerMinute is the steady refill rate.
	AuthRateBurst     int // AUTH_RATE_BURST
	AuthRatePerMinute int // AUTH_RATE_PER_MINUTE

	// Per-account brute-force lockout: after Threshold consecutive failed
	// password/2FA attempts the account is locked for Window. Threshold <= 0
	// disables the lockout (the per-IP throttle still applies). It's a temporary
	// timed lock (not permanent) to limit lockout-as-DoS.
	LoginLockoutThreshold int           // LOGIN_LOCKOUT_THRESHOLD
	LoginLockoutWindow    time.Duration // LOGIN_LOCKOUT_MINUTES

	// MetricsEnabled exposes a Prometheus /metrics endpoint when true.
	MetricsEnabled bool // METRICS_ENABLED
	// MetricsToken is what Prometheus must send to read it (a Bearer token).
	// Empty: no sign-in, so the proxy must keep it inside.
	MetricsToken string // METRICS_TOKEN (secrets backend)

	// SyslogAddr, when set, also forwards every audit entry as JSON to syslog:
	// a socket path like /dev/log, "host:514" or udp://… (UDP), tcp://host
	// (TCP, 514) or tls://host (TLS, 6514). See internal/audit/syslog.go.
	SyslogAddr string // SYSLOG_ADDR
	// With tls://: the CA the server's certificate must chain to (empty: the
	// system's), and a client certificate and key for a server that asks.
	SyslogCAFile   string // SYSLOG_CA_FILE
	SyslogCertFile string // SYSLOG_CERT_FILE
	SyslogKeyFile  string // SYSLOG_KEY_FILE

	// PublicURL is the address people use to reach Orbit (scheme + host, no
	// trailing slash). Used to build calendar-feed addresses; empty = taken
	// from the request.
	PublicURL string // PUBLIC_URL
	// GitServers are the git servers (Gitea / Forgejo base URLs) users may
	// connect even when they resolve to a private address — your own server
	// on the LAN. Any other server must be public (https, not private IPs).
	GitServers []string // GIT_SERVERS (comma list of base URLs)
	// AIServers are the model servers (an Ollama, an OpenAI-style server)
	// people may use as their own assistant's even on a private network;
	// any other must be public and use https.
	AIServers []string // AI_SERVERS (comma list of addresses)
	// AppServers are connected apps' servers people may add even on a
	// private network or over plain http (your own app on the LAN); any
	// other app must be public and use https.
	AppServers []string // APP_SERVERS (comma list of addresses)
	// DrawioURL is where the draw.io editor for Diagrams is loaded from:
	// draw.io's own (the default), or your own (the jgraph/drawio container).
	// An admin can change it in Settings.
	DrawioURL string // DRAWIO_URL
	// EmbedSites are the sites the Apps module may show in a frame (scheme +
	// host [+ port]), until the owner sets them in Owner settings.
	EmbedSites []string // EMBED_SITES (comma list)
	// ThemeShelfURL is the theme shelf Orbit fetches event themes from
	// (PROJECT-BLUEPRINT §9.6); empty = event themes off: nothing is asked
	// and nothing shows. ThemeShelfToken is its SHELF_TOKEN, if it has one.
	// The packs are kept in EventThemesDir (next to the uploads).
	ThemeShelfURL   string // THEME_SHELF_URL
	ThemeShelfToken string // THEME_SHELF_TOKEN
	EventThemesDir  string // EVENT_THEMES_DIR

	// Optional app-terminated HTTPS for the MAIN listener. When both are set the
	// app serves HTTPS on HTTPAddr itself (run with nothing in front, or encrypt
	// the proxy→app hop); otherwise it serves plain HTTP and TLS is terminated
	// upstream.
	TLSCertFile string // TLS_CERT_FILE
	TLSKeyFile  string // TLS_KEY_FILE

	// CookieSecure marks the sign-in cookies Secure: "true", "false", or
	// "auto" (when the request came over HTTPS, directly or with
	// X-Forwarded-Proto). Default: true in release or with TLS, else auto.
	CookieSecure string // COOKIE_SECURE

	// CookieDomain, when set, scopes the auth cookies to a parent domain (e.g.
	// "example.org") so they are shared across subdomains. Empty = host-only
	// (the default; correct for a single-host deployment).
	CookieDomain string // COOKIE_DOMAIN

	// RepoURL overrides the repository used for the About link + update check
	// (empty = the built-in default). UpdateCheck enables/disables the periodic
	// "newer release available?" check (default on).
	RepoURL     string // REPO_URL
	UpdateCheck bool   // UPDATE_CHECK
}

// Load reads configuration from the environment, applying defaults.
// It returns an error if a required secret is missing in release mode.
func Load() (*Config, error) {
	// Sensitive values resolve through the configured secrets backend (env by
	// default; file/Vault optional). Non-secret config stays in the environment.
	prov, err := secrets.New(os.Getenv("SECRETS_BACKEND"))
	if err != nil {
		return nil, err
	}
	jwtSecret, err := prov.Get("JWT_SECRET")
	if err != nil {
		return nil, err
	}
	masterKey, err := prov.Get("ORBIT_MASTER_KEY")
	if err != nil {
		return nil, err
	}
	dbURL, err := prov.Get("DB_URL")
	if err != nil {
		return nil, err
	}
	adminPassword, err := prov.Get("ADMIN_PASSWORD")
	if err != nil {
		return nil, err
	}
	if dbURL == "" {
		dbURL = "orbit.db"
	}
	s3Access, err := prov.Get("UPLOAD_S3_ACCESS_KEY")
	if err != nil {
		return nil, err
	}
	s3Secret, err := prov.Get("UPLOAD_S3_SECRET_KEY")
	if err != nil {
		return nil, err
	}
	shelfToken, err := prov.Get("THEME_SHELF_TOKEN")
	if err != nil {
		return nil, err
	}
	metricsToken, err := prov.Get("METRICS_TOKEN")
	if err != nil {
		return nil, err
	}
	c := &Config{
		HTTPAddr:            env("HTTP_ADDR", ":8080"),
		GinMode:             strings.ToLower(env("GIN_MODE", "release")),
		LogLevel:            strings.ToLower(env("LOG_LEVEL", "")),
		LogFormat:           strings.ToLower(env("LOG_FORMAT", "")),
		DBDriver:            env("DB_DRIVER", "sqlite"),
		DBURL:               dbURL,
		BackupBeforeMigrate: envBool("BACKUP_BEFORE_MIGRATE", false),
		JWTSecret:           jwtSecret,
		MasterKey:           masterKey,
		AdminUser:           env("ADMIN_USER", "admin"),
		AdminPassword:       adminPassword,
		TrustedProxies:      splitNonEmpty(env("TRUSTED_PROXIES", "")),
		GitServers:          splitNonEmpty(env("GIT_SERVERS", "")),
		AIServers:           splitNonEmpty(env("AI_SERVERS", "")),
		AppServers:          splitNonEmpty(env("APP_SERVERS", "")),
		DrawioURL:           env("DRAWIO_URL", "https://embed.diagrams.net"),
		EmbedSites:          splitNonEmpty(env("EMBED_SITES", "")),
		ThemeShelfURL:       strings.TrimRight(env("THEME_SHELF_URL", ""), "/"),
		ThemeShelfToken:     shelfToken,
		EventThemesDir:      env("EVENT_THEMES_DIR", ""),
		MaxBodyBytes:        int64(envInt("MAX_BODY_BYTES", 4<<20)), // 4 MiB
		UploadMaxBytes:      int64(envInt("UPLOAD_MAX_MB", 25)) << 20,
		UploadQuotaBytes:    int64(envInt("UPLOAD_QUOTA_MB", 2048)) << 20,
		ImportMaxBytes:      int64(envInt("IMPORT_MAX_MB", 512)) << 20,
		UploadStore:         env("UPLOAD_STORE", "db"),
		UploadDir:           env("UPLOAD_DIR", ""),
		UploadS3Bucket:      env("UPLOAD_S3_BUCKET", ""),
		UploadS3Prefix:      env("UPLOAD_S3_PREFIX", ""),
		UploadS3Endpoint:    env("UPLOAD_S3_ENDPOINT", ""),
		UploadS3Region:      env("UPLOAD_S3_REGION", ""),
		UploadS3Insecure:    envBool("UPLOAD_S3_INSECURE", false),
		UploadS3Access:      s3Access,
		UploadS3Secret:      s3Secret,

		WebAuthnRPID:          strings.ToLower(env("WEBAUTHN_RP_ID", "")),
		WebAuthnRPOrigins:     splitNonEmpty(env("WEBAUTHN_RP_ORIGINS", "")),
		WebAuthnRPDisplayName: env("WEBAUTHN_RP_DISPLAY_NAME", "Orbit"),

		AuthRateBurst:     envInt("AUTH_RATE_BURST", 8),
		AuthRatePerMinute: envInt("AUTH_RATE_PER_MINUTE", 12),

		LoginLockoutThreshold: envInt("LOGIN_LOCKOUT_THRESHOLD", 5),
		LoginLockoutWindow:    time.Duration(envInt("LOGIN_LOCKOUT_MINUTES", 15)) * time.Minute,

		MetricsEnabled: envBool("METRICS_ENABLED", false),
		MetricsToken:   strings.TrimSpace(metricsToken),
		SyslogAddr:     env("SYSLOG_ADDR", ""),
		SyslogCAFile:   env("SYSLOG_CA_FILE", ""),
		SyslogCertFile: env("SYSLOG_CERT_FILE", ""),
		SyslogKeyFile:  env("SYSLOG_KEY_FILE", ""),
		PublicURL:      strings.TrimRight(env("PUBLIC_URL", ""), "/"),

		TLSCertFile: env("TLS_CERT_FILE", ""),
		TLSKeyFile:  env("TLS_KEY_FILE", ""),

		CookieDomain: env("COOKIE_DOMAIN", ""),
		RepoURL:      env("REPO_URL", ""),
		UpdateCheck:  envBool("UPDATE_CHECK", true),
	}
	switch c.GinMode {
	case "release", "debug", "test":
	default:
		return nil, fmt.Errorf("unsupported GIN_MODE %q (release, debug or test)", c.GinMode)
	}
	release := c.GinMode == "release"
	if err := c.logSettings(); err != nil {
		return nil, err
	}
	if (c.TLSCertFile == "") != (c.TLSKeyFile == "") {
		return nil, errors.New("TLS_CERT_FILE and TLS_KEY_FILE go together: set both (HTTPS in the app) or neither")
	}

	// Cookies are Secure in release or with TLS; otherwise auto (Secure when
	// the request came over HTTPS).
	def := "auto"
	if release || c.TLSCertFile != "" {
		def = "true"
	}
	switch v := strings.ToLower(env("COOKIE_SECURE", def)); v {
	case "auto":
		c.CookieSecure = v
	default:
		b, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("COOKIE_SECURE %q: true, false or auto", v)
		}
		c.CookieSecure = strconv.FormatBool(b)
	}
	if c.CORSOrigins, err = corsOrigins(env("CORS_ORIGINS", "")); err != nil {
		return nil, err
	}
	if release && len(c.CORSOrigins) > 0 {
		c.Warnings = append(c.Warnings, "CORS_ORIGINS is set in release mode: it is meant for development (the page is served from the server's own origin)")
	}

	// SQLite (one file) or PostgreSQL (DB_URL a connection string); both are
	// tested (the API's tests also run on Postgres, ORBIT_TEST_POSTGRES).
	if c.DBDriver != "sqlite" && c.DBDriver != "postgres" {
		return nil, fmt.Errorf("unsupported DB_DRIVER %q (sqlite or postgres)", c.DBDriver)
	}
	switch c.UploadStore {
	case "db", "dir", "s3":
	default:
		return nil, fmt.Errorf("unsupported UPLOAD_STORE %q (db, dir or s3)", c.UploadStore)
	}
	if c.UploadDir == "" {
		c.UploadDir = "/data/files"
		if c.DBDriver == "sqlite" {
			c.UploadDir = filepath.Join(filepath.Dir(c.DBURL), "files")
		}
	}
	if c.EventThemesDir == "" {
		c.EventThemesDir = "/data/event-themes"
		if c.DBDriver == "sqlite" {
			c.EventThemesDir = filepath.Join(filepath.Dir(c.DBURL), "event-themes")
		}
	}
	if c.ThemeShelfURL != "" && !strings.HasPrefix(c.ThemeShelfURL, "http://") && !strings.HasPrefix(c.ThemeShelfURL, "https://") {
		return nil, fmt.Errorf("THEME_SHELF_URL must be an http or https address (the theme shelf), got %q", c.ThemeShelfURL)
	}

	// In release mode secrets must be supplied explicitly. In dev we fall back
	// to insecure constants so `make dev` works out of the box.
	if release {
		// Require strong secrets: a short JWT_SECRET makes HS256 tokens
		// forgeable, and a weak ORBIT_MASTER_KEY weakens every sealed secret.
		if len(c.JWTSecret) < minSecretLen {
			return nil, fmt.Errorf("JWT_SECRET must be at least %d characters in release mode (openssl rand -base64 48)", minSecretLen)
		}
		if len(c.MasterKey) < minSecretLen {
			return nil, fmt.Errorf("ORBIT_MASTER_KEY must be at least %d characters in release mode (openssl rand -base64 48)", minSecretLen)
		}
	} else {
		if c.JWTSecret == "" {
			c.JWTSecret = "dev-insecure-jwt-secret-change-me"
			c.Warnings = append(c.Warnings, "JWT_SECRET is not set: using an insecure dev value (GIN_MODE="+c.GinMode+" only)")
		}
		if c.MasterKey == "" {
			c.MasterKey = "dev-insecure-master-key-change-me-32b"
			c.Warnings = append(c.Warnings, "ORBIT_MASTER_KEY is not set: using an insecure dev value (GIN_MODE="+c.GinMode+" only)")
		}
	}
	if err := c.passkeys(); err != nil {
		return nil, err
	}
	if c.MetricsEnabled && c.MetricsToken == "" {
		c.Warnings = append(c.Warnings, MetricsWarning)
	}
	if n := SyslogNote(c.SyslogAddr); n != "" {
		c.Notes = append(c.Notes, n)
	}
	if c.MetricsToken != "" && len(c.MetricsToken) < minMetricsToken {
		return nil, fmt.Errorf("METRICS_TOKEN must be at least %d characters (openssl rand -hex 32)", minMetricsToken)
	}
	return c, nil
}

// SyslogNote is said at start when the audit copy crosses the network in
// clear: over UDP entries can also be lost on the way. Empty for a socket
// path or tls://.
func SyslogNote(addr string) string {
	a := strings.ToLower(strings.TrimSpace(addr))
	if a == "" || strings.HasPrefix(a, "/") || strings.HasPrefix(a, "tls://") {
		return ""
	}
	if strings.HasPrefix(a, "tcp://") {
		return "SYSLOG_ADDR: the audit copy goes over TCP in clear; tls:// encrypts it"
	}
	return "SYSLOG_ADDR: the audit copy goes over UDP, in clear and without a delivery guarantee; tls:// encrypts it and notices a lost connection"
}

// minMetricsToken: /metrics isn't rate-limited, so its token can't be a word.
const minMetricsToken = 24

// MetricsWarning is said at start when METRICS_ENABLED is on without a
// METRICS_TOKEN (TODO 196); .env.example and docs/CONFIGURATION.md say it too.
const MetricsWarning = "/metrics has no sign-in: set METRICS_TOKEN, or block it at your reverse proxy and let only Prometheus reach it (an internal network); docs/reverse-proxies.md"

// logSettings checks LOG_LEVEL and LOG_FORMAT.
func (c *Config) logSettings() error {
	switch c.LogLevel {
	case "", "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("LOG_LEVEL %q: debug, info, warn or error", c.LogLevel)
	}
	switch c.LogFormat {
	case "", "json", "text":
	default:
		return fmt.Errorf("LOG_FORMAT %q: json or text", c.LogFormat)
	}
	return nil
}

// devOrigins are where the dev stack is opened when nothing says otherwise.
var devOrigins = []string{"http://localhost:5173", "http://localhost:8080"}

// passkeys fills in the WebAuthn settings and checks them against each other.
// The RP ID and origins follow PUBLIC_URL unless set (when PUBLIC_URL is
// https, or http on localhost: browsers allow passkeys nowhere else); outside
// release mode they default to the dev stack (localhost). In release mode with
// none of them usable, passkeys are off (their routes answer 501) and the
// start says so. Settings given but inconsistent stop the start rather than
// leave passkeys no browser accepts. As NTE's.
func (c *Config) passkeys() error {
	pub := ""
	if c.PublicURL != "" {
		if err := plainOrigin(c.PublicURL); err != nil {
			return fmt.Errorf("PUBLIC_URL: %w", err)
		}
		if o, err := origin(c.PublicURL); err == nil {
			pub = o
		} else if c.WebAuthnRPID == "" && len(c.WebAuthnRPOrigins) == 0 {
			c.Notes = append(c.Notes, "passkeys don't follow PUBLIC_URL: "+err.Error())
		}
	}
	if pub != "" {
		if c.WebAuthnRPID == "" {
			c.WebAuthnRPID = hostOf(pub)
		}
		if len(c.WebAuthnRPOrigins) == 0 {
			c.WebAuthnRPOrigins = []string{pub}
		}
	}
	if c.WebAuthnRPID == "" && len(c.WebAuthnRPOrigins) == 0 {
		if c.GinMode == "release" {
			c.Notes = append(c.Notes, "passkeys are off: set PUBLIC_URL (the https address people open, like https://orbit.example.org) to turn them on")
			return nil
		}
		c.WebAuthnRPID = "localhost"
		c.WebAuthnRPOrigins = append([]string(nil), devOrigins...)
	}
	if c.WebAuthnRPID == "" || len(c.WebAuthnRPOrigins) == 0 {
		return errors.New("WEBAUTHN_RP_ID and WEBAUTHN_RP_ORIGINS go together; or set PUBLIC_URL, " +
			"the https address people open (like https://orbit.example.org), and both follow from it")
	}
	id := c.WebAuthnRPID
	if strings.ContainsAny(id, ":/") || net.ParseIP(id) != nil || strings.HasPrefix(id, ".") || strings.HasSuffix(id, ".") {
		return fmt.Errorf("WEBAUTHN_RP_ID %q: a domain name only (no scheme, port or IP address), like orbit.example.org", id)
	}
	for i, o := range c.WebAuthnRPOrigins {
		n, err := origin(o)
		if err != nil {
			return fmt.Errorf("WEBAUTHN_RP_ORIGINS: %w", err)
		}
		c.WebAuthnRPOrigins[i] = n
		if h := hostOf(n); h != id && !strings.HasSuffix(h, "."+id) {
			return fmt.Errorf("WEBAUTHN_RP_ORIGINS: %s is not on %s (WEBAUTHN_RP_ID); each origin's host must be it or under it", n, id)
		}
	}
	if pub != "" && hostOf(pub) == id && !slices.Contains(c.WebAuthnRPOrigins, pub) {
		return fmt.Errorf("WEBAUTHN_RP_ORIGINS must include PUBLIC_URL (%s)", pub)
	}
	return nil
}

// corsOrigins checks CORS_ORIGINS: full origins (scheme://host[:port]), no
// wildcard (the API takes credentials).
func corsOrigins(s string) ([]string, error) {
	var out []string
	for _, o := range splitNonEmpty(s) {
		u, err := url.Parse(strings.TrimRight(o, "/"))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" ||
			u.RawQuery != "" || u.User != nil || strings.Contains(u.Host, "*") {
			return nil, fmt.Errorf("CORS_ORIGINS: %q is not an origin (scheme://host[:port], like http://localhost:5173)", o)
		}
		out = append(out, strings.ToLower(u.Scheme+"://"+u.Host))
	}
	return out, nil
}

// plainOrigin checks that s is scheme://host[:port] (http or https) and
// nothing more: PUBLIC_URL is the site's root.
func plainOrigin(s string) error {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(s), "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" ||
		u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return fmt.Errorf("%q is not scheme://host[:port], like https://orbit.example.org", s)
	}
	return nil
}

// origin checks and normalises scheme://host[:port]: https, or http on
// localhost only (browsers allow passkeys nowhere else without TLS).
func origin(s string) (string, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(s), "/"))
	if err != nil || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return "", fmt.Errorf("%q is not scheme://host[:port], like https://orbit.example.org", s)
	}
	scheme, host := strings.ToLower(u.Scheme), strings.ToLower(u.Host)
	local := u.Hostname() == "localhost" || strings.HasSuffix(strings.ToLower(u.Hostname()), ".localhost")
	if scheme != "https" && (scheme != "http" || !local) {
		return "", fmt.Errorf("%q must use https (plain http works on localhost only)", s)
	}
	return scheme + "://" + host, nil
}

func hostOf(origin string) string {
	u, _ := url.Parse(origin)
	return strings.ToLower(u.Hostname())
}

// env is the variable's value, trimmed; blank means def.
func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// envInt is the variable as a whole number of 0 or more; anything else means def.
func envInt(key string, def int) int {
	if n, err := strconv.Atoi(env(key, "")); err == nil && n >= 0 {
		return n
	}
	return def
}

// envBool is the variable as true / false (1 / 0…); anything else means def.
func envBool(key string, def bool) bool {
	if b, err := strconv.ParseBool(env(key, "")); err == nil {
		return b
	}
	return def
}

func splitNonEmpty(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := parts[:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
