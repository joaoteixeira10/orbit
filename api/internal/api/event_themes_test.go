package api

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"go.uber.org/zap"

	"github.com/joaoteixeira10/orbit/api/internal/themepack"
)

// A shelf in a test: one pack, served the way the theme shelf serves it.
func testShelf(t *testing.T) *httptest.Server {
	t.Helper()
	return testShelfWith(t, nil)
}

// testShelfWith: the test shelf with more packs.
func testShelfWith(t *testing.T, more fstest.MapFS) *httptest.Server {
	t.Helper()
	packs := fstest.MapFS{
		"premiere/theme.json": {Data: []byte(`{"format":1,"name":"Premiere","days":[{"from":"2026-12-18","to":"2026-12-18"}],
			"banner":{"en":"Out today"},"look":{"scheme":"dark","colors":{"bg":"#000","card":"#111","text":"#fff","accent":"#7a3cff"},
			"crest":"logo.svg","particles":{"kind":"fall","pictures":["logo.svg"]}}}`)},
		"premiere/logo.svg": {Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><rect width="1" height="1"/></svg>`)},
		// Another app's pack on the same day: never seen here.
		"elsewhere/theme.json": {Data: []byte(`{"format":1,"name":"Elsewhere","days":[{"from":"2026-12-18","to":"2026-12-18"}],
			"for":["nte"],"look":{"scheme":"dark","colors":{"bg":"#000","card":"#111","text":"#fff","accent":"#f80"}}}`)},
	}
	for name, f := range more {
		packs[name] = f
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		list, broken, _ := themepack.LoadAll(packs)
		if r.URL.Path == themepack.IndexPath {
			_ = json.NewEncoder(w).Encode(themepack.Index{Format: themepack.Format, Version: themepack.Version(list), Packs: list, Broken: broken})
			return
		}
		parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, themepack.FilesPath), "/", 3)
		if len(parts) == 3 {
			if b, err := fs.ReadFile(packs, parts[0]+"/"+parts[2]); err == nil {
				_, _ = w.Write(b)
				return
			}
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestEventThemesOff: without a shelf there's nothing — no packs, no
// files, the owner's card says it's off.
func TestEventThemesOff(t *testing.T) {
	testEventThemes = nil
	r, _, owner, alice, _ := plannerSetupDB(t)
	var out struct {
		Enabled bool              `json:"enabled"`
		Packs   []json.RawMessage `json:"packs"`
	}
	decode(t, authdo(r, "GET", "/api/v1/event-themes", "", alice), &out)
	if out.Enabled || out.Packs == nil || len(out.Packs) != 0 {
		t.Errorf("off: %+v", out)
	}
	decode(t, authdo(r, "GET", "/api/v1/owner/event-themes", "", owner), &out)
	if out.Enabled {
		t.Errorf("owner: on")
	}
	expect(t, authdo(r, "GET", "/api/v1/event-themes/files/premiere/0123456789abcdef/logo.svg", "", ""), http.StatusNotFound, "a file")
}

// TestEventThemes: the shelf's packs reach every signed-in person, cut for
// Orbit; their files are served from Orbit (typed, sandboxed, no sign-in
// needed: the tab icon); the owner sees the shelf and can ask it now; each
// person turns event themes off for themselves; only the owner previews.
func TestEventThemes(t *testing.T) {
	shelf := testShelf(t)
	changed := 0
	testEventThemes = NewEventThemes(shelf.URL, "", t.TempDir(), zap.NewNop(), func() { changed++ })
	t.Cleanup(func() { testEventThemes = nil })
	r, _, owner, alice, _ := plannerSetupDB(t)

	// Nothing fetched yet: none.
	var out struct {
		Enabled bool                 `json:"enabled"`
		Packs   []themepack.PagePack `json:"packs"`
	}
	decode(t, authdo(r, "GET", "/api/v1/event-themes", "", alice), &out)
	if !out.Enabled || len(out.Packs) != 0 {
		t.Errorf("before: %+v", out)
	}
	// The owner asks now.
	var own struct {
		Enabled  bool              `json:"enabled"`
		Status   themepack.Status  `json:"status"`
		Packs    []ownerEventTheme `json:"packs"`
		Overlaps []themepack.Run   `json:"overlaps"`
	}
	expect(t, authdo(r, "POST", "/api/v1/owner/event-themes/check", "", alice), http.StatusForbidden, "check, not the owner")
	w := authdo(r, "POST", "/api/v1/owner/event-themes/check", "", owner)
	expect(t, w, http.StatusOK, "check")
	decode(t, w, &own)
	if !own.Enabled || own.Status.Shelf != shelf.URL || own.Status.LastOK.IsZero() || len(own.Packs) != 1 || own.Packs[0].Name != "Premiere" || changed != 1 {
		t.Errorf("owner: %+v (changed %d)", own, changed)
	}
	// NTE's pack on the same day isn't Orbit's: no overlap.
	if own.Overlaps == nil || len(own.Overlaps) != 0 {
		t.Errorf("overlaps: %+v", own.Overlaps)
	}
	expect(t, authdo(r, "GET", "/api/v1/owner/event-themes", "", alice), http.StatusForbidden, "the card, not the owner")

	decode(t, authdo(r, "GET", "/api/v1/event-themes", "", alice), &out)
	if len(out.Packs) != 1 {
		t.Fatalf("packs: %+v", out)
	}
	p := out.Packs[0]
	if p.Colors == nil || p.Banner["en"] != "Out today" || p.Particles == nil || !strings.HasPrefix(p.Crest, "/api/v1/event-themes/files/premiere/"+p.Hash+"/") {
		t.Errorf("orbit's cut: %+v", p)
	}
	f := authdo(r, "GET", p.Crest, "", "")
	if f.Code != 200 || f.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(f.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("the crest: %d %v", f.Code, f.Header())
	}
	expect(t, authdo(r, "GET", "/api/v1/event-themes/files/premiere/"+p.Hash+"/theme.json", "", ""), http.StatusNotFound, "theme.json")

	// Each person: on or off; only the owner previews.
	expect(t, authdo(r, "PUT", "/api/v1/me/prefs", `{"event_themes":"off"}`, alice), http.StatusOK, "off")
	expect(t, authdo(r, "PUT", "/api/v1/me/prefs", `{"event_themes":"no"}`, alice), http.StatusBadRequest, "no")
	expect(t, authdo(r, "PUT", "/api/v1/me/prefs", `{"event_theme_preview":"premiere"}`, alice), http.StatusForbidden, "preview, not the owner")
	expect(t, authdo(r, "PUT", "/api/v1/me/prefs", `{"event_theme_preview":"Premiere!"}`, owner), http.StatusBadRequest, "a bad id")
	expect(t, authdo(r, "PUT", "/api/v1/me/prefs", `{"event_theme_preview":"premiere"}`, owner), http.StatusOK, "preview")
	var prefs struct {
		EventThemes string `json:"event_themes"`
		Preview     string `json:"event_theme_preview"`
	}
	decode(t, authdo(r, "GET", "/api/v1/me/prefs", "", alice), &prefs)
	if prefs.EventThemes != "off" {
		t.Errorf("alice: %+v", prefs)
	}
	decode(t, authdo(r, "GET", "/api/v1/me/prefs", "", owner), &prefs)
	if prefs.Preview != "premiere" {
		t.Errorf("owner: %+v", prefs)
	}
}

// TestEventThemeSecretAndEveryone: a pack with a secret word and no days is
// hidden from the list until someone types its word (a few tries a minute;
// the word never reaches a page); it stays theirs until they clear it; the
// owner can turn words off, and turn any pack on for everyone, until a day.
func TestEventThemeSecretAndEveryone(t *testing.T) {
	secretPack := func(forApp string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(`{"format":1,"name":"Moonlit","secret":"frieren","for":["` + forApp + `"],
			"look":{"scheme":"dark","colors":{"bg":"#0b1226","card":"#142040","text":"#ebecf6","accent":"#b9a7ff"}}}`)}
	}
	shelf := testShelfWith(t, fstest.MapFS{"moon/theme.json": secretPack("orbit"), "moon-nte/theme.json": secretPack("nte")})
	testEventThemes = NewEventThemes(shelf.URL, "", t.TempDir(), zap.NewNop(), func() {})
	t.Cleanup(func() { testEventThemes = nil })
	secretTries = &tryLimiter{max: 6, per: time.Minute, seen: map[string][]time.Time{}}
	r, _, owner, alice, _ := plannerSetupDB(t)
	expect(t, authdo(r, "POST", "/api/v1/owner/event-themes/check", "", owner), http.StatusOK, "check")

	type list struct {
		Packs    []themepack.PagePack `json:"packs"`
		Everyone *eventEveryone       `json:"everyone"`
		Secrets  bool                 `json:"secrets"`
	}
	ids := func(l list) string {
		var out []string
		for _, p := range l.Packs {
			out = append(out, p.ID)
		}
		return strings.Join(out, ",")
	}
	var l list
	decode(t, authdo(r, "GET", "/api/v1/event-themes", "", alice), &l)
	if ids(l) != "premiere" || !l.Secrets || l.Everyone != nil {
		t.Errorf("alice before: %s %+v", ids(l), l)
	}
	decode(t, authdo(r, "GET", "/api/v1/event-themes", "", owner), &l)
	if ids(l) != "moon,premiere" {
		t.Errorf("the owner gets every pack (to preview): %s", ids(l))
	}
	var own struct {
		Packs []ownerEventTheme `json:"packs"`
	}
	w := authdo(r, "GET", "/api/v1/owner/event-themes", "", owner)
	decode(t, w, &own)
	if len(own.Packs) != 2 || !own.Packs[0].Secret || strings.Contains(w.Body.String(), "frieren") {
		t.Errorf("owner card: %+v (the word must never be sent)", own.Packs)
	}

	// The word: wrong, then right (as typed).
	expect(t, authdo(r, "POST", "/api/v1/event-themes/secret", `{"word":"himmel"}`, alice), http.StatusNotFound, "a wrong word")
	w = authdo(r, "POST", "/api/v1/event-themes/secret", `{"word":"FRIEREN"}`, alice)
	expect(t, w, http.StatusOK, "the word")
	var got struct {
		Pack themepack.PagePack `json:"pack"`
	}
	decode(t, w, &got)
	if got.Pack.ID != "moon" || got.Pack.Colors == nil || strings.Contains(w.Body.String(), "frieren") {
		t.Errorf("unlocked: %s", w.Body.String())
	}
	var prefs struct {
		Secret string `json:"event_theme_secret"`
	}
	decode(t, authdo(r, "GET", "/api/v1/me/prefs", "", alice), &prefs)
	decode(t, authdo(r, "GET", "/api/v1/event-themes", "", alice), &l)
	if prefs.Secret != "moon" || ids(l) != "moon,premiere" {
		t.Errorf("alice after: %q %s", prefs.Secret, ids(l))
	}
	// Set only by the word; cleared in prefs.
	expect(t, authdo(r, "PUT", "/api/v1/me/prefs", `{"event_theme_secret":"premiere"}`, alice), http.StatusBadRequest, "set by hand")

	// The owner turns words off: no word works, the pack drops from the list.
	expect(t, authdo(r, "PUT", "/api/v1/owner/event-themes/secrets", `{"allow":false}`, alice), http.StatusForbidden, "not the owner")
	expect(t, authdo(r, "PUT", "/api/v1/owner/event-themes/secrets", `{"allow":false}`, owner), http.StatusOK, "words off")
	expect(t, authdo(r, "POST", "/api/v1/event-themes/secret", `{"word":"frieren"}`, alice), http.StatusForbidden, "words are off")
	decode(t, authdo(r, "GET", "/api/v1/event-themes", "", alice), &l)
	if ids(l) != "premiere" || l.Secrets {
		t.Errorf("words off: %s %+v", ids(l), l)
	}
	expect(t, authdo(r, "PUT", "/api/v1/owner/event-themes/secrets", `{"allow":true}`, owner), http.StatusOK, "words on")
	expect(t, authdo(r, "PUT", "/api/v1/me/prefs", `{"event_theme_secret":""}`, alice), http.StatusOK, "cleared")
	decode(t, authdo(r, "GET", "/api/v1/event-themes", "", alice), &l)
	if ids(l) != "premiere" {
		t.Errorf("cleared: %s", ids(l))
	}

	// A few tries a minute: two so far (words off didn't count), four more make six; then 429.
	for i := 0; i < 4; i++ {
		authdo(r, "POST", "/api/v1/event-themes/secret", `{"word":"nope`+string(rune('a'+i))+`"}`, alice)
	}
	expect(t, authdo(r, "POST", "/api/v1/event-themes/secret", `{"word":"frieren"}`, alice), http.StatusTooManyRequests, "too many tries")

	// The owner's pick: any pack of Orbit's, for everyone, until a day.
	expect(t, authdo(r, "PUT", "/api/v1/owner/event-themes/everyone", `{"id":"moon"}`, alice), http.StatusForbidden, "not the owner")
	expect(t, authdo(r, "PUT", "/api/v1/owner/event-themes/everyone", `{"id":"moon-nte"}`, owner), http.StatusBadRequest, "NTE's pack")
	expect(t, authdo(r, "PUT", "/api/v1/owner/event-themes/everyone", `{"id":"moon","until":"soon"}`, owner), http.StatusBadRequest, "a bad day")
	expect(t, authdo(r, "PUT", "/api/v1/owner/event-themes/everyone", `{"id":"moon","until":"2999-01-01"}`, owner), http.StatusOK, "on for everyone")
	decode(t, authdo(r, "GET", "/api/v1/event-themes", "", alice), &l)
	if ids(l) != "moon,premiere" || l.Everyone == nil || l.Everyone.ID != "moon" || l.Everyone.Until != "2999-01-01" {
		t.Errorf("everyone: %s %+v", ids(l), l.Everyone)
	}
	expect(t, authdo(r, "PUT", "/api/v1/owner/event-themes/everyone", `{"id":"moon","until":"2000-01-01"}`, owner), http.StatusOK, "ended")
	decode(t, authdo(r, "GET", "/api/v1/event-themes", "", alice), &l)
	if l.Everyone != nil || ids(l) != "premiere" {
		t.Errorf("a pick whose last day is over: %s %+v", ids(l), l.Everyone)
	}
	expect(t, authdo(r, "PUT", "/api/v1/owner/event-themes/everyone", `{"id":""}`, owner), http.StatusOK, "stopped")
}
