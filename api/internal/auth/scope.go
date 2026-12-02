package auth

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
)

// The workspaces an API token can be limited to (PORTING 49), each to read
// or to read and change, and the person's own things (Today, Quick Notes, My
// files, Quick Draw, focus, connected apps…) under ScopePersonal. A token
// not limited this way (its scope_workspaces empty) reaches all of them, as
// before; a limited one only those it lists. The api package enforces it
// (wsAccess, the personal items' checks, token_scope.go); instance
// privileges are a separate limit (rbac.Narrow).
const (
	ScopePersonal = "me" // workspace ids are UUIDs: no clash
	ScopeRead     = "read"
	ScopeWrite    = "write"
)

// EncodeScope stores a limit ("{}" when it lists none).
func EncodeScope(m map[string]string) string {
	if m == nil {
		m = map[string]string{}
	}
	b, _ := json.Marshal(m)
	return string(b)
}

// DecodeScope reads a stored limit: nil when the token isn't limited.
func DecodeScope(s string) map[string]string {
	if s == "" {
		return nil
	}
	m := map[string]string{}
	_ = json.Unmarshal([]byte(s), &m)
	return m
}

const ctxScope = "auth.token_scope"

// TokenScope is the request's limit: nil for a signed-in session and for a
// token that reaches everything of the person's.
func TokenScope(c *gin.Context) map[string]string {
	v, _ := c.Get(ctxScope)
	m, _ := v.(map[string]string)
	return m
}

// InScope reports whether the request may read a workspace (or, with
// ScopePersonal, the person's own things); write: change it. A read-only
// token changes nothing.
func InScope(c *gin.Context, key string, write bool) bool {
	if write && Effective(c).ReadOnly {
		return false
	}
	m := TokenScope(c)
	if m == nil {
		return true
	}
	l, ok := m[key]
	return ok && (!write || l == ScopeWrite)
}
