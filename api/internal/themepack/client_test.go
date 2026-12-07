// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.

package themepack

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

// fakeShelf serves packs the way the theme shelf does: an index (with an
// ETag) and each listed file under its pack's hash.
type fakeShelf struct {
	mu     sync.Mutex
	fs     fstest.MapFS
	down   bool
	tamper string // a file served with other bytes than listed
	hits   int
}

func (s *fakeShelf) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hits++
	if s.down {
		http.Error(w, "down", http.StatusServiceUnavailable)
		return
	}
	packs, broken, _ := LoadAll(s.fs)
	idx := Index{Format: Format, Version: Version(packs), Branch: "test", Commit: "abc1234", Updated: time.Now(), Packs: packs, Broken: broken}
	if r.URL.Path == IndexPath {
		if r.Header.Get("If-None-Match") == `"`+idx.Version+`"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"`+idx.Version+`"`)
		_ = json.NewEncoder(w).Encode(idx)
		return
	}
	rest, ok := strings.CutPrefix(r.URL.Path, FilesPath)
	parts := strings.SplitN(rest, "/", 3)
	if !ok || len(parts) != 3 {
		http.NotFound(w, r)
		return
	}
	for _, p := range packs {
		if p.ID == parts[0] && p.Hash == parts[1] {
			if _, listed := p.Files[parts[2]]; listed {
				b, _ := fs.ReadFile(s.fs, p.ID+"/"+parts[2])
				if parts[2] == s.tamper {
					b = append(b, '!')
				}
				_, _ = w.Write(b)
				return
			}
		}
	}
	http.NotFound(w, r)
}

func (s *fakeShelf) set(f func()) { s.mu.Lock(); f(); s.mu.Unlock() }

func TestClient(t *testing.T) {
	shelf := &fakeShelf{fs: goodFS(nil)}
	srv := httptest.NewServer(shelf)
	defer srv.Close()
	dir := t.TempDir()
	ctx := context.Background()

	var changes []string
	var logs []string
	c := NewClient(srv.URL, dir)
	c.OnChange = func(v string) { changes = append(changes, v) }
	c.Logf = func(f string, a ...any) { logs = append(logs, fmt.Sprintf(f, a...)) }

	// First time: the pack comes in, checked; open pages are told.
	if err := c.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	packs := c.Packs()
	if len(packs) != 1 || packs[0].ID != "doomsday" || len(changes) != 1 {
		t.Fatalf("packs %v, changes %v", packs, changes)
	}
	st := c.Status()
	if st.Branch != "test" || st.Commit != "abc1234" || st.LastOK.IsZero() || st.Error != "" {
		t.Errorf("status: %+v", st)
	}
	hash := packs[0].Hash

	// Its files are served from here: only the ones it names, typed and
	// sandboxed, cached for good.
	get := func(id, h, name string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c.ServeFile(w, httptest.NewRequest("GET", "/x", nil), id, h, name)
		return w
	}
	w := get("doomsday", hash, "logo.svg")
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") ||
		!strings.Contains(w.Header().Get("Cache-Control"), "immutable") || w.Body.String() != string(svgBytes) {
		t.Errorf("logo: %d %v", w.Code, w.Header())
	}
	for _, name := range []string{"notes.txt", "theme.json", "../kept.json", "nope.png"} {
		if w := get("doomsday", hash, name); w.Code != 404 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	if w := get("doomsday", "0000000000000000", "logo.svg"); w.Code != 404 {
		t.Errorf("another hash: %d", w.Code)
	}

	// Nothing changed: one small request, nothing downloaded, no change.
	shelf.set(func() { shelf.hits = 0 })
	if err := c.Sync(ctx); err != nil || shelf.hits != 1 || len(changes) != 1 {
		t.Errorf("unchanged: %v, hits %d, changes %d", err, shelf.hits, len(changes))
	}

	// The shelf goes down: the pack stays; one warning, not one per try.
	shelf.set(func() { shelf.down = true })
	_ = c.Sync(ctx)
	_ = c.Sync(ctx)
	if len(c.Packs()) != 1 || c.Status().Since.IsZero() || c.Status().Error == "" {
		t.Errorf("down: %v %+v", c.Packs(), c.Status())
	}
	if n := countPrefix(logs, "event themes: the shelf at"); n != 1 {
		t.Errorf("warnings while down: %d (%v)", n, logs)
	}
	shelf.set(func() { shelf.down = false })
	if err := c.Sync(ctx); err != nil || !c.Status().Since.IsZero() {
		t.Errorf("back: %v", err)
	}

	// A changed picture whose bytes don't match what the shelf lists: the
	// last good copy stays, and the owner sees why.
	shelf.set(func() {
		shelf.fs["doomsday/shard.png"] = &fstest.MapFile{Data: append(append([]byte{}, pngBytes...), 'x')}
		shelf.tamper = "shard.png"
	})
	_ = c.Sync(ctx)
	if p := c.Packs(); len(p) != 1 || p[0].Hash != hash {
		t.Errorf("tampered: kept %v", p)
	}
	if b := c.Status().Broken; len(b) != 1 || !strings.Contains(b[0].Problems[0], "shard.png") {
		t.Errorf("tampered: broken %+v", b)
	}
	// Once it's right, the new version comes in and the old one is gone.
	shelf.set(func() { shelf.tamper = "" })
	if err := c.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	if p := c.Packs(); len(p) != 1 || p[0].Hash == hash || len(c.Status().Broken) != 0 {
		t.Errorf("fixed: %v %+v", p, c.Status().Broken)
	}
	if w := get("doomsday", hash, "logo.svg"); w.Code != 404 {
		t.Errorf("the old version is still served")
	}
	newHash := c.Packs()[0].Hash

	// A restart: what was kept is there before the shelf is asked.
	again := NewClient(srv.URL, dir)
	again.init()
	again.loadKept()
	if p := again.Packs(); len(p) != 1 || p[0].Hash != newHash {
		t.Errorf("after a restart: %v", p)
	}

	// A pack taken off the shelf goes.
	shelf.set(func() {
		for k := range shelf.fs {
			if strings.HasPrefix(k, "doomsday/") {
				delete(shelf.fs, k)
			}
		}
	})
	if err := c.Sync(ctx); err != nil || len(c.Packs()) != 0 {
		t.Errorf("removed: %v %v", err, c.Packs())
	}
}

// A shelf that isn't one, or lies, never gets a pack in.
func TestClientRefuses(t *testing.T) {
	ctx := context.Background()
	for what, h := range map[string]http.HandlerFunc{
		"another format": func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"format":9,"packs":[]}`))
		},
		"not json": func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`<html>`)) },
	} {
		srv := httptest.NewServer(h)
		c := NewClient(srv.URL, t.TempDir())
		if err := c.Sync(ctx); err == nil {
			t.Errorf("%s: no error", what)
		}
		srv.Close()
	}

	// An index naming a file outside the pack.
	good, _ := Load(goodFS(nil), "doomsday")
	evil := *good
	evil.Files = map[string]File{"theme.json": good.Files["theme.json"], "../../kept.json": {Size: 2}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(Index{Format: Format, Version: "x", Packs: []*Pack{&evil}})
	}))
	defer srv.Close()
	c := NewClient(srv.URL, t.TempDir())
	if err := c.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	if len(c.Packs()) != 0 || len(c.Status().Broken) != 1 {
		t.Errorf("an odd file name: %v %+v", c.Packs(), c.Status())
	}
}

func countPrefix(lines []string, p string) int {
	n := 0
	for _, l := range lines {
		if strings.HasPrefix(l, p) && strings.Contains(l, "isn't answering") {
			n++
		}
	}
	return n
}

// TestClientOnlyItsApp: an app downloads and keeps only the packs that are
// for it; another app's pack kept from before is dropped at the next sync.
func TestClientOnlyItsApp(t *testing.T) {
	packs := goodFS(nil)
	packs["elsewhere/theme.json"] = &fstest.MapFile{Data: []byte(`{"format":1,"name":"Elsewhere","days":[{"from":"2026-12-18","to":"2026-12-18"}],
		"for":["nte"],"look":{"scheme":"dark","colors":{"bg":"#000","card":"#111","text":"#fff","accent":"#f80"},"crest":"logo.svg"}}`)}
	packs["elsewhere/logo.svg"] = &fstest.MapFile{Data: svgBytes}
	srv := httptest.NewServer(&fakeShelf{fs: packs})
	defer srv.Close()
	dir := t.TempDir()
	ctx := context.Background()
	stored := func() []string {
		entries, _ := os.ReadDir(filepath.Join(dir, "packs"))
		var names []string
		for _, e := range entries {
			names = append(names, strings.SplitN(e.Name(), ".", 2)[0])
		}
		return names
	}

	// Without an app (as before): both are kept.
	all := NewClient(srv.URL, dir)
	if err := all.Sync(ctx); err != nil || len(all.Packs()) != 2 {
		t.Fatalf("every pack: %v %v", err, all.Packs())
	}

	// Orbit: what it kept of NTE's isn't loaded, and is gone after a sync.
	orbit := NewClient(srv.URL, dir)
	orbit.App = "orbit"
	orbit.loadKept()
	if ps := orbit.Packs(); len(ps) != 1 || ps[0].ID != "doomsday" {
		t.Errorf("kept, orbit's only: %v", ps)
	}
	if err := orbit.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	if ps, names := orbit.Packs(), stored(); len(ps) != 1 || ps[0].ID != "doomsday" || len(names) != 1 || names[0] != "doomsday" {
		t.Errorf("orbit: packs %v, stored %v", ps, names)
	}

	// NTE, on its own: both are for it.
	nte := NewClient(srv.URL, t.TempDir())
	nte.App = "nte"
	if err := nte.Sync(ctx); err != nil || len(nte.Packs()) != 2 {
		t.Errorf("nte: %v %v", err, nte.Packs())
	}
}
