package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// TestTokenWorkspaces (PORTING 49): a token limited to some workspaces
// reaches only those — reading or changing as each says — and the person's
// own things only if it lists them; their account, other tokens and new
// workspaces never. A token not limited this way reaches everything (as
// before).
func TestTokenWorkspaces(t *testing.T) {
	r, _, alice, _ := plannerSetup(t)
	home := createWS(t, r, alice, `{"name":"Home","kind":"personal","modules":["home","pages","tasks","notes"]}`)
	work := createWS(t, r, alice, `{"name":"Work","kind":"work","modules":["home","pages","tasks","notes"]}`)
	other := createWS(t, r, alice, `{"name":"Other","kind":"personal","modules":["home","pages","tasks"]}`)
	var page, wpage, note struct {
		ID string `json:"id"`
	}
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+home.ID+"/pages", `{"title":"Groceries"}`, alice), &page)
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+work.ID+"/pages", `{"title":"Plan"}`, alice), &wpage)
	decode(t, authdo(r, "POST", "/api/v1/me/notes", `{"title":"Private"}`, alice), &note)

	mint := func(body string) string {
		t.Helper()
		w := authdo(r, "POST", "/api/v1/me/api-tokens", body, alice)
		expect(t, w, http.StatusCreated, "a token")
		var out struct {
			Token string `json:"token"`
		}
		decode(t, w, &out)
		return out.Token
	}
	tok := mint(`{"name":"home and work","limit_workspaces":true,"workspaces":{"` + home.ID + `":"write","` + work.ID + `":"read"}}`)
	steps := []struct {
		method, path, body string
		code               int
		what               string
	}{
		{"GET", "/api/v1/auth/me", "", 200, "who it is"},
		{"GET", "/api/v1/workspaces/" + home.ID + "/pages", "", 200, "Home's pages"},
		{"POST", "/api/v1/workspaces/" + home.ID + "/pages", `{"title":"New"}`, 201, "a page in Home"},
		{"PUT", "/api/v1/pages/" + page.ID, `{"title":"Shopping"}`, 200, "changing Home's page"},
		{"GET", "/api/v1/pages/" + wpage.ID, "", 200, "Work's page"},
		{"PUT", "/api/v1/pages/" + wpage.ID, `{"title":"Nope"}`, 403, "changing Work's page"},
		{"POST", "/api/v1/workspaces/" + work.ID + "/tasks", `{"title":"Nope"}`, 403, "a task in Work"},
		{"GET", "/api/v1/workspaces/" + other.ID + "/pages", "", 404, "Other's pages"},
		{"GET", "/api/v1/workspaces/" + other.ID, "", 404, "Other"},
		{"PUT", "/api/v1/notes/" + note.ID, `{"title":"x"}`, 404, "a personal note (Quick Notes)"},
		{"GET", "/api/v1/me/notes", "", 403, "Quick Notes"},
		{"GET", "/api/v1/home", "", 403, "Today"},
		{"GET", "/api/v1/me/files", "", 403, "My files"},
		{"GET", "/api/v1/me/apps", "", 403, "connected apps"},
		{"POST", "/api/v1/workspaces", `{"name":"New","kind":"personal","modules":["home"]}`, 403, "a new workspace"},
		{"GET", "/api/v1/me/api-tokens", "", 403, "the tokens"},
		{"GET", "/api/v1/me/sessions", "", 403, "signed-in devices"},
		{"GET", "/api/v1/me/channels", "", 403, "notification channels"},
		{"GET", "/api/v1/me/git", "", 403, "forge sign-ins"},
		{"PUT", "/api/v1/me/password", `{"current_password":"alicepassword","new_password":"alicepassword2"}`, 403, "the password"},
		{"POST", "/api/v1/me/otp/setup", "", 403, "two-factor"},
		{"GET", "/api/v1/assistant/chats", "", 403, "the assistant"},
	}
	for _, s := range steps {
		if w := authdo(r, s.method, s.path, s.body, tok); w.Code != s.code {
			t.Errorf("%s (%s %s): %d, want %d %s", s.what, s.method, s.path, w.Code, s.code, w.Body.String())
		}
	}

	// the workspace list and search show only what it reaches
	var list []wsResp
	decode(t, authdo(r, "GET", "/api/v1/workspaces", "", tok), &list)
	if len(list) != 2 {
		t.Errorf("its workspaces: %+v", list)
	}
	for _, ws := range list {
		if ws.ID == other.ID {
			t.Errorf("Other is listed")
		}
	}
	if b := authdo(r, "GET", "/api/v1/search?q=Private", "", tok).Body.String(); strings.Contains(b, note.ID) {
		t.Errorf("search finds the personal note: %s", b)
	}
	// a page it only reads says it can't be edited
	var pg struct {
		CanEdit bool `json:"can_edit"`
	}
	decode(t, authdo(r, "GET", "/api/v1/pages/"+wpage.ID, "", tok), &pg)
	if pg.CanEdit {
		t.Errorf("a page it only reads: can_edit")
	}

	// with its own things: Quick Notes and Today, to read
	me := mint(`{"name":"me","limit_workspaces":true,"workspaces":{"me":"read"}}`)
	expect(t, authdo(r, "GET", "/api/v1/me/notes", "", me), 200, "Quick Notes with me")
	expect(t, authdo(r, "GET", "/api/v1/home?today=2026-12-02&from=2026-12-02T00:00:00Z&to=2026-12-09T00:00:00Z", "", me), 200, "Today with me")
	expect(t, authdo(r, "POST", "/api/v1/me/notes", `{"title":"x"}`, me), 403, "a note with me to read")
	expect(t, authdo(r, "PUT", "/api/v1/notes/"+note.ID, `{"title":"x"}`, me), 403, "changing the note with me to read")
	expect(t, authdo(r, "GET", "/api/v1/workspaces/"+home.ID+"/pages", "", me), 404, "Home with me only")
	if b := authdo(r, "GET", "/api/v1/search?q=Private", "", me).Body.String(); !strings.Contains(b, note.ID) {
		t.Errorf("search with me misses the personal note: %s", b)
	}

	// nonsense, and someone else's workspace, are refused
	expect(t, authdo(r, "POST", "/api/v1/me/api-tokens", `{"name":"x","workspaces":{"`+home.ID+`":"own"}}`, alice), 400, "an unknown level")
	expect(t, authdo(r, "POST", "/api/v1/me/api-tokens", `{"name":"x","workspaces":{"nope":"read"}}`, alice), 400, "not a workspace of hers")

	// the list says what each reaches
	var toks []struct {
		Name       string            `json:"name"`
		Workspaces map[string]string `json:"workspaces"`
		Limited    bool              `json:"workspaces_limited"`
	}
	_ = json.Unmarshal(authdo(r, "GET", "/api/v1/me/api-tokens", "", alice).Body.Bytes(), &toks)
	for _, x := range toks {
		if x.Name == "home and work" && (!x.Limited || x.Workspaces[home.ID] != "write" || x.Workspaces[work.ID] != "read") {
			t.Errorf("in the list: %+v", x)
		}
	}

	// not limited: everything, as before
	all := mint(`{"name":"all"}`)
	expect(t, authdo(r, "GET", "/api/v1/workspaces/"+other.ID+"/pages", "", all), 200, "Other, not limited")
	expect(t, authdo(r, "GET", "/api/v1/me/notes", "", all), 200, "Quick Notes, not limited")
}

// TestRouteScopes: every route under /me, /auth and /assistant is placed
// on purpose — one not listed is out of a limited token's reach.
func TestRouteScopes(t *testing.T) {
	r, _ := newTestRouterDB(t, false)
	for _, rt := range r.Routes() {
		p := strings.TrimPrefix(rt.Path, "/api/v1")
		personal := p == "/me" || strings.HasPrefix(p, "/me/") || strings.HasPrefix(p, "/auth/") || strings.HasPrefix(p, "/assistant")
		if s := routeScope(rt.Method, p); personal && s == "" {
			t.Errorf("%s %s is personal but left to the workspaces' checks", rt.Method, rt.Path)
		}
	}
	for path, want := range map[string]string{"/me/password": scopeNone, "/me/api-tokens/:id": scopeNone, "/me/git/:id/repos": scopeNone,
		"/auth/step-up/webauthn/begin": scopeNone, "/me/notes": scopePersonal, "/me/apps/:id/card": scopePersonal,
		"/pages/:id": "", "/workspaces/:ws/tasks": "", "/oauth/authorize": scopeNone} {
		if got := routeScope("GET", path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
	if routeScope("POST", "/workspaces") != scopeNone || routeScope("GET", "/workspaces") != "" {
		t.Errorf("/workspaces: listing is checked inside, making one is refused")
	}
}
