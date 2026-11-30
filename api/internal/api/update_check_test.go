package api

import (
	"net/http"
	"testing"

	"github.com/joaoteixeira10/orbit/api/internal/models"
	"github.com/joaoteixeira10/orbit/api/internal/version"
)

// TestUpdateCheck: the owner (and whoever holds system.updates) sees whether
// an update is out and chooses how often Orbit checks; a member sees the
// version only, and can neither check nor choose.
func TestUpdateCheck(t *testing.T) {
	r, db := newTestRouterDB(t, false)
	owner := loginTok(t, r, "admin", "adminpass")
	createUserVia(t, r, owner, `{"username":"mia","password":"miapassword1","role_ids":[]}`)
	member := loginTok(t, r, "mia", "miapassword1")

	var about struct {
		Version         string `json:"version"`
		CanCheck        bool   `json:"can_check_updates"`
		Hours           int    `json:"update_check_hours"`
		UpdateAvailable bool   `json:"update_available"`
	}
	decode(t, authdo(r, "GET", "/api/v1/about", "", member), &about)
	if about.Version == "" || about.CanCheck || about.Hours != 0 {
		t.Fatalf("a member's about: %+v", about)
	}
	for _, c := range []struct{ method, path, body string }{
		{"POST", "/api/v1/about/check-updates", ""},
		{"PUT", "/api/v1/about/update-check", `{"hours":24}`},
	} {
		if w := authdo(r, c.method, c.path, c.body, member); w.Code != http.StatusForbidden {
			t.Errorf("a member %s %s: %d", c.method, c.path, w.Code)
		}
	}

	decode(t, authdo(r, "GET", "/api/v1/about", "", owner), &about)
	if !about.CanCheck || about.Hours != version.DefaultUpdateCheckHours {
		t.Fatalf("the owner's about: %+v", about)
	}
	if w := authdo(r, "PUT", "/api/v1/about/update-check", `{"hours":5}`, owner); w.Code != http.StatusBadRequest {
		t.Errorf("5 hours isn't a choice: %d", w.Code)
	}
	w := authdo(r, "PUT", "/api/v1/about/update-check", `{"hours":24}`, owner)
	if w.Code != http.StatusOK {
		t.Fatalf("set: %d %s", w.Code, w.Body.String())
	}
	decode(t, authdo(r, "GET", "/api/v1/about", "", owner), &about)
	if about.Hours != 24 {
		t.Errorf("kept: %+v", about)
	}

	// An admin (not the owner): sees the status and the choice, may not change it.
	var adminRole models.Role
	db.First(&adminRole, "name = ? AND builtin = ?", string(models.RoleAdmin), true)
	createUserVia(t, r, owner, `{"username":"ada","password":"adapassword12","role_ids":["`+adminRole.ID+`"]}`)
	admin := loginTok(t, r, "ada", "adapassword12")
	var adm struct {
		CanCheck bool `json:"can_check_updates"`
		CanSet   bool `json:"can_set_update_check"`
		Hours    int  `json:"update_check_hours"`
	}
	decode(t, authdo(r, "GET", "/api/v1/about", "", admin), &adm)
	if !adm.CanCheck || adm.CanSet || adm.Hours != 24 {
		t.Fatalf("an admin's about: %+v", adm)
	}
	if w := authdo(r, "PUT", "/api/v1/about/update-check", `{"hours":1}`, admin); w.Code != http.StatusForbidden {
		t.Errorf("an admin set how often: %d", w.Code)
	}
}

func TestUpdateCheckHours(t *testing.T) {
	for in, want := range map[string]int{"": 6, "24": 24, "168": 168, "5": 6, "x": 6} {
		if got := version.UpdateCheckHours(in); got != want {
			t.Errorf("%q: %d, want %d", in, got, want)
		}
	}
}
