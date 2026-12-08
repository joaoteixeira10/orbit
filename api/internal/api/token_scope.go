package api

import (
	"net/http"
	"strings"

	"github.com/joaoteixeira10/orbit/api/internal/auth"

	"github.com/gin-gonic/gin"
)

// What each route is, for an API token limited to some workspaces (PORTING
// 49; auth.TokenScope). Workspace content is checked where it is reached
// (wsAccess, and personalOK for the person's own things), so only the
// routes that aren't — the person's own pages, their account — are placed
// here. Reading is GET/HEAD, anything else changes it.
const (
	scopeOpen     = "open"     // any token: who you are, what's switched on, lookups
	scopeNone     = "none"     // never through a limited token: sign-in, security, other tokens, new workspaces…
	scopePersonal = "personal" // the person's own things: the token must list "me"
	// "" (not listed, and not under /me, /auth or /assistant): checked
	// where the workspace is reached, or the instance privileges decide.
)

var routeScopes = map[string]string{
	"/auth/me":                scopeOpen,
	"/auth/events/ticket":     scopeOpen,
	"/features":               scopeOpen,
	"/about":                  scopeOpen,
	"/catalog":                scopeOpen,
	"/users/lookup":           scopeOpen,
	"/group-names":            scopeOpen,
	"/holidays/countries":     scopeOpen,
	"/embed-sites":            scopeOpen,
	"/event-themes":           scopeOpen,
	"/notifications/channels": scopeOpen,
	"/docs":                   scopeOpen,
	"/docs/:slug":             scopeOpen,

	"/home":                        scopePersonal, // Today
	"/calendar":                    scopePersonal, // every workspace's at once, and your own
	"/me/profile":                  scopePersonal,
	"/me/prefs":                    scopePersonal,
	"/me/workspace-order":          scopePersonal,
	"/me/favorites":                scopePersonal,
	"/me/page-changes":             scopePersonal,
	"/me/notifications":            scopePersonal,
	"/me/notifications/read":       scopePersonal,
	"/me/notifications/:id/snooze": scopePersonal,
	"/me/notes":                    scopePersonal,
	"/me/notes/order":              scopePersonal,
	"/me/lock":                     scopePersonal,
	"/me/files":                    scopePersonal,
	"/me/files/usage":              scopePersonal,
	"/me/files/move":               scopePersonal,
	"/me/folders":                  scopePersonal,
	"/me/drawings":                 scopePersonal,
	"/me/focus":                    scopePersonal,
	"/me/focus/stop":               scopePersonal,
	"/me/blocks":                   scopePersonal,
	"/me/blocks/:id":               scopePersonal,
	"/me/feeds":                    scopePersonal,
	"/me/feeds/:id":                scopePersonal,
	"/me/apps":                     scopePersonal,
	"/me/apps/:id":                 scopePersonal,
	"/me/apps/:id/card":            scopePersonal,
	"/me/apps/:id/incoming":        scopePersonal,
	"/workspaces/import":           scopeNone,
	"/invites/:token/accept":       scopeNone,
	"/oauth/authorize":             scopeNone, // would mint a token
	"/oauth/clients/:id":           scopeNone,
}

// routeScope places a route (its pattern, without /api/v1).
func routeScope(method, path string) string {
	if path == "/workspaces" && method != http.MethodGet {
		return scopeNone // a new workspace isn't one it lists
	}
	if s, ok := routeScopes[path]; ok {
		return s
	}
	// The rest of /me and /auth (sign-in, security, other tokens, where
	// notifications go, forge sign-ins) and the assistant: never.
	for _, p := range []string{"/me", "/auth", "/assistant"} {
		if path == p || strings.HasPrefix(path, p+"/") {
			return scopeNone
		}
	}
	return ""
}

// tokenScope refuses what a token limited to some workspaces may not reach
// outside them. Sessions and unlimited tokens pass untouched.
func tokenScope() gin.HandlerFunc {
	return func(c *gin.Context) {
		if auth.TokenScope(c) == nil {
			c.Next()
			return
		}
		write := c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead
		ok := true
		switch routeScope(c.Request.Method, strings.TrimPrefix(c.FullPath(), "/api/v1")) {
		case scopeNone:
			ok = false
		case scopePersonal:
			ok = auth.InScope(c, auth.ScopePersonal, write)
		}
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "this API token can't reach that"})
			return
		}
		c.Next()
	}
}
