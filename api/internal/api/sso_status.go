package api

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/models"
)

// How each sign-in provider did last — its last sign-in, its last failure
// (and why) — and when the identity provider last used SCIM. For the owner's
// SSO tab; nothing secret is kept.

const (
	settingSSOStatus  = "sso_status"
	settingSCIMStatus = "scim_status"
)

// ssoLast is a provider's (or SCIM's) last success and last failure.
type ssoLast struct {
	OKAt   *time.Time `json:"ok_at,omitempty"`
	FailAt *time.Time `json:"fail_at,omitempty"`
	Error  string     `json:"error,omitempty"` // the last failure's reason
}

var ssoStatusMu sync.Mutex

func (h *Handlers) readJSONSetting(key string, v any) {
	var row models.Setting
	if h.db.Where(&models.Setting{Key: key}).First(&row).Error == nil {
		_ = json.Unmarshal([]byte(row.Value), v)
	}
}

func (h *Handlers) writeJSONSetting(key string, v any) {
	b, _ := json.Marshal(v)
	_ = h.saveSetting(key, string(b))
}

// ssoStatuses: each provider's last results, by its id.
func (h *Handlers) ssoStatuses() map[string]ssoLast {
	ssoStatusMu.Lock()
	defer ssoStatusMu.Unlock()
	m := map[string]ssoLast{}
	h.readJSONSetting(settingSSOStatus, &m)
	return m
}

// ssoRecord notes a sign-in through a provider: why it failed, or (why ""),
// that it went through.
func (h *Handlers) ssoRecord(provider, why string) {
	if provider == "" {
		return
	}
	ssoStatusMu.Lock()
	defer ssoStatusMu.Unlock()
	m := map[string]ssoLast{}
	h.readJSONSetting(settingSSOStatus, &m)
	last, now := m[provider], time.Now().UTC()
	if why == "" {
		last.OKAt = &now
	} else {
		last.FailAt, last.Error = &now, clip(why, 300)
	}
	m[provider] = last
	h.writeJSONSetting(settingSSOStatus, m)
}

// ssoForget drops a removed provider's results.
func (h *Handlers) ssoForget(provider string) {
	ssoStatusMu.Lock()
	defer ssoStatusMu.Unlock()
	m := map[string]ssoLast{}
	h.readJSONSetting(settingSSOStatus, &m)
	if _, ok := m[provider]; ok {
		delete(m, provider)
		h.writeJSONSetting(settingSSOStatus, m)
	}
}

// scimStatus: when the identity provider last used SCIM, and its last
// refused request.
func (h *Handlers) scimStatus() ssoLast {
	ssoStatusMu.Lock()
	defer ssoStatusMu.Unlock()
	var s ssoLast
	h.readJSONSetting(settingSCIMStatus, &s)
	return s
}

// scimRecord notes a SCIM request: refused (why), or let in — at most once a
// minute, as a sync sends many.
func (h *Handlers) scimRecord(why string) {
	ssoStatusMu.Lock()
	defer ssoStatusMu.Unlock()
	var s ssoLast
	h.readJSONSetting(settingSCIMStatus, &s)
	now := time.Now().UTC()
	if why == "" {
		if s.OKAt != nil && now.Sub(*s.OKAt) < time.Minute {
			return
		}
		s.OKAt = &now
	} else {
		s.FailAt, s.Error = &now, clip(why, 300)
	}
	h.writeJSONSetting(settingSCIMStatus, s)
}
