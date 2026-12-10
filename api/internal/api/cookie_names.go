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
// name otherwise. Over HTTPS a plain one the browser still sends (from before
// the switch, or planted) is expired at the same time. SameSite is the caller's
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

// cookie reads a cookie under the name setCookie gave it: __Secure-… over
// HTTPS, the plain name otherwise. No fallback to the plain name over HTTPS
// (TODO 209): a cookie planted over plain HTTP or by a sibling subdomain is
// never read, and a session from before the switch signs in again.
func cookie(c *gin.Context, name string, secure bool) string {
	if secure {
		name = securePrefix + name
	}
	v, _ := c.Cookie(name)
	return v
}
