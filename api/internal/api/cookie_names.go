package api

import "github.com/gin-gonic/gin"

// securePrefix: a browser keeps a cookie named __Secure-… only when it was
// set with Secure from an HTTPS page, so one planted over plain HTTP (or by
// a sibling subdomain without Secure) can't pass for it. __Host- would also
// pin the host, but it needs Path=/ and no Domain: the refresh and sign-in
// cookies are path-scoped, and COOKIE_DOMAIN may share them across
// subdomains. Over plain HTTP (dev) cookies keep their plain names.
const securePrefix = "__Secure-"

// setCookie sets a cookie under its __Secure- name when secure, the plain
// name otherwise. Over HTTPS a plain one the browser still sends from before
// the switch is expired at the same time. SameSite is the caller's
// (c.SetSameSite, before the call).
func (h *Handlers) setCookie(c *gin.Context, name, value string, maxAge int, path string, secure, httpOnly bool) {
	domain := h.cfg.CookieDomain // "" = host-only
	if !secure {
		c.SetCookie(name, value, maxAge, path, domain, false, httpOnly)
		return
	}
	c.SetCookie(securePrefix+name, value, maxAge, path, domain, true, httpOnly)
	if _, err := c.Cookie(name); err == nil {
		c.SetCookie(name, "", -1, path, domain, true, httpOnly)
	}
}

// cookie reads a short-lived cookie (a sign-in's binding, an OAuth nonce)
// under the name setCookie gave it: no fallback, a sign-in started before
// the switch simply starts again.
func cookie(c *gin.Context, name string, secure bool) string {
	if secure {
		name = securePrefix + name
	}
	v, _ := c.Cookie(name)
	return v
}

// sessionCookie reads a session cookie (refresh, CSRF): the __Secure- one
// when there, else the plain one, so sessions from before the switch carry
// on; the next refresh moves them over. The plain fallback goes once those
// sessions have aged out (TODO.md).
func sessionCookie(c *gin.Context, name string) string {
	if v, err := c.Cookie(securePrefix + name); err == nil && v != "" {
		return v
	}
	v, _ := c.Cookie(name)
	return v
}
