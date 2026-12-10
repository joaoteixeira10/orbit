package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const ctxRequestID = "request_id"

// requestID assigns each request a correlation id (honouring an inbound
// X-Request-Id), exposes it on the response, and stashes it in the context for
// the logger and handlers.
func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-Id")
		if id == "" {
			b := make([]byte, 8)
			_, _ = rand.Read(b)
			id = hex.EncodeToString(b)
		}
		c.Set(ctxRequestID, id)
		c.Writer.Header().Set("X-Request-Id", id)
		c.Next()
	}
}

// logPath is a request path as logged: a calendar feed's address is its
// secret (/ical/<token>.ics), and so is an invite link's
// (/api/v1/invites/<token>[/accept|/signup], /join/<token>), so only their
// prefixes are kept.
func logPath(p string) string {
	if strings.HasPrefix(p, "/ical/") {
		return "/ical/…"
	}
	for _, pre := range []string{"/api/v1/invites/", "/join/"} {
		if strings.HasPrefix(p, pre) {
			rest := p[len(pre):]
			if i := strings.IndexByte(rest, '/'); i >= 0 {
				return pre + "…" + rest[i:]
			}
			return pre + "…"
		}
	}
	return p
}

// requestLogger logs each request with method, path, status, latency, and the
// correlation id. Runs after requestID().
func requestLogger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("http",
			zap.String("method", c.Request.Method),
			zap.String("path", logPath(c.Request.URL.Path)),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("ip", c.ClientIP()),
			zap.String("request_id", c.GetString(ctxRequestID)),
		)
	}
}

// permissionsPolicy switches off the browser features the app never uses,
// for the page and anything it frames (TODO 202). Passkeys, the clipboard
// (copy buttons) and fullscreen keep the browser's defaults. The same in
// Orbit and NTE.
const permissionsPolicy = "camera=(), microphone=(), geolocation=(), payment=(), usb=(), " +
	"serial=(), hid=(), midi=(), display-capture=(), browsing-topics=()"

// securityHeaders sets baseline hardening headers on every response (HSTS
// only when the app serves TLS itself; behind a proxy, set it there). The
// page's CSP is tuned for the
// embedded Vite SPA (external module scripts, data: images for QR codes and
// branding logos, same-origin /api XHR).
// extraConnectSrc, when non-nil, returns an extra origin to allow in the CSP
// connect-src (Orbit passes nil: same-origin only); extraFrameSrc one to allow
// in frame-src (Orbit's draw.io editor and the Apps module's sites).
func securityHeaders(extraConnectSrc, extraFrameSrc func() string) gin.HandlerFunc {
	build := func() string {
		connect := "'self'"
		if extraConnectSrc != nil {
			if o := extraConnectSrc(); o != "" {
				connect += " " + o
			}
		}
		frame := "'self'"
		if extraFrameSrc != nil {
			if o := extraFrameSrc(); o != "" {
				frame += " " + o
			}
		}
		// img-src allows https images: pages are Markdown and may show them.
		return "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
			// blob: images: a drawing's pictures (Excalidraw draws them from blob URLs).
			"img-src 'self' data: blob: https:; font-src 'self' data:; connect-src " + connect + "; " +
			// The SPA builds its branded web manifest as a blob: URL.
			"manifest-src 'self' blob:; " +
			"frame-src " + frame + "; object-src 'none'; base-uri 'self'; frame-ancestors 'none'"
	}
	// API answers get a strict policy and are never stored (a handler that
	// serves a file sets its own Cache-Control and CSP after this). As NTE's.
	const strict = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data:; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; " +
		"form-action 'self'; frame-ancestors 'none'"
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Permissions-Policy", permissionsPolicy)
		// CORP: no other site may pull the API's answers in as a picture,
		// script or the like (a cross-origin fetch is CORS's business, not
		// this); the page and its files only from the same site. A published
		// site's files are for anyone (siteUpload).
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			h.Set("Content-Security-Policy", strict)
			h.Set("Cache-Control", "no-store")
			h.Set("Cross-Origin-Resource-Policy", "same-origin")
		} else {
			h.Set("Content-Security-Policy", build())
			h.Set("Cross-Origin-Resource-Policy", "same-site")
		}
		// Serving TLS itself (TLS_CERT_FILE): browsers keep to https. Behind a
		// proxy that terminates TLS, set it there.
		if c.Request.TLS != nil {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		c.Next()
	}
}

// limitBody caps each request body at max bytes (via http.MaxBytesReader) so an
// oversized JSON / data-URL payload can't exhaust memory. exempt returns true
// for paths that legitimately need a larger body (backup restore keeps its own
// io.LimitReader). A handler reading past the cap gets a clear error and the
// connection is closed by the reader.
func limitBody(max int64, exempt func(path string) bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if max > 0 && c.Request.Body != nil && (exempt == nil || !exempt(c.Request.URL.Path)) {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		}
		c.Next()
	}
}

// ipRateLimiter is a small in-memory per-IP token bucket used as defence-in-depth
// brute-force protection on the authentication endpoints (the upstream proxy can
// add coarser limits). burst is the bucket size; refill is tokens-per-second.
type ipRateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*rlBucket
	burst   float64
	refill  float64
	lastGC  time.Time
}

type rlBucket struct {
	tokens float64
	last   time.Time
}

func newIPRateLimiter(burst, refillPerSec float64) *ipRateLimiter {
	return &ipRateLimiter{buckets: map[string]*rlBucket{}, burst: burst, refill: refillPerSec, lastGC: time.Now()}
}

// allow reports whether the IP may proceed, consuming a token if so.
func (l *ipRateLimiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.lastGC) > 10*time.Minute {
		for k, b := range l.buckets {
			if now.Sub(b.last) > 10*time.Minute {
				delete(l.buckets, k)
			}
		}
		l.lastGC = now
	}
	b := l.buckets[ip]
	if b == nil {
		b = &rlBucket{tokens: l.burst, last: now}
		l.buckets[ip] = b
	}
	b.tokens += now.Sub(b.last).Seconds() * l.refill
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// middleware throttles by client IP, returning 429 when the bucket is empty.
func (l *ipRateLimiter) middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.allow(c.ClientIP(), time.Now()) {
			c.Header("Retry-After", "30")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many attempts; please slow down"})
			return
		}
		c.Next()
	}
}
