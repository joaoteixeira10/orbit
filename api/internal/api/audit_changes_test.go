package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAuditChanges(t *testing.T) {
	name, on, logo := "Orbit", true, "data:image/png;base64,AAAA"
	got := changes(struct {
		Name     *string  `json:"name"`
		On       *bool    `json:"on"`
		Logo     *string  `json:"logo"`
		Password string   `json:"smtp_password"`
		Hook     string   `json:"webhook"`
		Roles    []string `json:"roles"`
		Unsent   *string  `json:"unsent"`
	}{&name, &on, &logo, "hunter2", "https://x/y", []string{"a", "b"}, nil})
	want := map[string]any{"name": "Orbit", "on": true, "logo": changedMark, "smtp_password": changedMark, "webhook": changedMark, "roles": "a, b"}
	if len(got) != len(want) {
		t.Fatalf("changes: got %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("changes[%q] = %v, want %v", k, got[k], v)
		}
	}

	type cfg struct {
		A map[string]string `json:"a"`
		B int               `json:"b"`
	}
	s := changedSections(cfg{A: map[string]string{"url": "secret-1"}, B: 1}, cfg{A: map[string]string{"url": "secret-2"}, B: 1})
	if len(s) != 1 || s["a"] != changedMark {
		t.Errorf("changedSections: got %v, want only a: …", s)
	}
}

// The audit list's "Show" filter (prefix=) and the changed fields of a save.
func TestAuditPrefixAndChanged(t *testing.T) {
	r := newTestRouter(t)
	owner := loginTok(t, r, "admin", "adminpass")
	if w := authdo(r, "PUT", "/api/v1/security/config", `{"otp_enforced":false}`, owner); w.Code != 200 {
		t.Fatalf("security/config: %d %s", w.Code, w.Body.String())
	}
	list := func(qs string) []map[string]any {
		var out struct {
			Items []map[string]any `json:"items"`
		}
		w := authdo(r, "GET", "/api/v1/audit?"+qs, "", owner)
		if w.Code != 200 {
			t.Fatalf("audit?%s: %d", qs, w.Code)
		}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return out.Items
	}
	sec := list("prefix=security.,role.")
	if len(sec) == 0 {
		t.Fatal("prefix=security.: nothing")
	}
	for _, e := range sec {
		if a := e["action"].(string); !strings.HasPrefix(a, "security.") && !strings.HasPrefix(a, "role.") {
			t.Errorf("prefix=security.,role. let %q through", a)
		}
	}
	if !strings.Contains(sec[0]["detail"].(string), `"otp_enforced":false`) {
		t.Errorf("security save detail: %v, want the changed field", sec[0]["detail"])
	}
	for _, e := range list("prefix=auth.") {
		if a := e["action"].(string); !strings.HasPrefix(a, "auth.") {
			t.Errorf("prefix=auth. let %q through", a)
		}
	}
	if n := len(list("prefix=%25")); n != 0 {
		t.Errorf("prefix=%%: %d entries, want none (%% is stripped)", n)
	}
}
