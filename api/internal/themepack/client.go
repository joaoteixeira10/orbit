// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.

package themepack

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Client keeps an app's copy of the shelf's packs. It asks the shelf for
// its index every Every (backing off to 15 minutes while it doesn't
// answer), downloads only packs it doesn't have, checks every file against
// the index and every pack again with Load, and keeps them in Dir (on the
// app's data volume) — so a shelf that's down, or a broken pack, leaves the
// last good copy in place, also across restarts.
//
// Without a URL the app never starts one: no requests, nothing on screen.
type Client struct {
	URL      string               // the shelf, e.g. http://themes:8080
	App      string               // this app ("orbit"): packs whose "for" leaves it out aren't downloaded or kept; empty: every pack
	Token    string               // optional: sent as a bearer token
	Dir      string               // where the packs are kept
	Every    time.Duration        // how often to ask (2 minutes)
	HTTP     *http.Client         // 30 s timeout by default
	Logf     func(string, ...any) // a warning when the shelf stops answering, a line when it's back
	OnChange func(version string) // the packs changed: tell open pages

	syncMu sync.Mutex // one sync at a time
	mu     sync.RWMutex
	packs  []*Pack
	status Status
	etag   string
	wake   chan struct{}
}

// Status is what the owner's card shows about the shelf.
type Status struct {
	Shelf   string    `json:"shelf"`
	Version string    `json:"version,omitempty"` // of the packs kept
	Branch  string    `json:"branch,omitempty"`
	Commit  string    `json:"commit,omitempty"`
	LastTry time.Time `json:"last_try,omitzero"`
	LastOK  time.Time `json:"last_ok,omitzero"`
	Since   time.Time `json:"failing_since,omitzero"` // not answering since
	Error   string    `json:"error,omitempty"`
	Broken  []Broken  `json:"broken,omitempty"` // the shelf's, and any that failed here
}

const (
	maxIndex   = 1 << 20
	maxBackoff = 15 * time.Minute
	keptFile   = "kept.json"
)

var reHash = regexp.MustCompile(`^[0-9a-f]{16}$`)

// NewClient makes a client for the shelf at url keeping packs in dir.
func NewClient(url, dir string) *Client {
	return &Client{URL: strings.TrimRight(url, "/"), Dir: dir, Every: 2 * time.Minute}
}

// Start loads what was kept, then keeps it current until ctx ends.
func (c *Client) Start(ctx context.Context) {
	c.init()
	c.loadKept()
	go func() {
		failures := 0
		for {
			wait := c.Every
			if err := c.Sync(ctx); err != nil {
				failures++
				wait = min(c.Every<<min(failures, 4), maxBackoff)
			} else {
				failures = 0
			}
			select {
			case <-ctx.Done():
				return
			case <-c.wake:
			case <-time.After(wait):
			}
		}
	}()
}

// Wake asks the running loop to sync now (the owner's "Check now" can also
// call Sync directly to wait for the answer).
func (c *Client) Wake() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// Packs are the packs kept, by ID.
func (c *Client) Packs() []*Pack {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]*Pack(nil), c.packs...)
}

// Status is the shelf's state, for the owner.
func (c *Client) Status() Status {
	c.mu.RLock()
	defer c.mu.RUnlock()
	s := c.status
	s.Shelf = c.URL
	s.Broken = append([]Broken(nil), s.Broken...)
	return s
}

func (c *Client) init() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.wake == nil {
		c.wake = make(chan struct{}, 1)
	}
	if c.HTTP == nil {
		c.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	if c.Every <= 0 {
		c.Every = 2 * time.Minute
	}
	if c.Logf == nil {
		c.Logf = func(string, ...any) {}
	}
}

type kept struct {
	Version string            `json:"version"`
	Branch  string            `json:"branch,omitempty"`
	Commit  string            `json:"commit,omitempty"`
	Packs   map[string]string `json:"packs"` // id → hash
}

// loadKept reads the packs a previous run kept, checking each again.
func (c *Client) loadKept() {
	raw, err := os.ReadFile(filepath.Join(c.Dir, keptFile))
	if err != nil {
		return
	}
	var k kept
	if json.Unmarshal(raw, &k) != nil {
		return
	}
	var packs []*Pack
	for id, hash := range k.Packs {
		if p, err := c.loadStored(id, hash); err == nil && (c.App == "" || p.IsFor(c.App)) {
			packs = append(packs, p)
		}
	}
	sortPacks(packs)
	c.mu.Lock()
	c.packs = packs
	c.status.Version, c.status.Branch, c.status.Commit = Version(packs), k.Branch, k.Commit
	c.mu.Unlock()
}

// packDir is where one version of a pack is kept: packs/<id>.<hash>/<id>/….
func (c *Client) packDir(id, hash string) string {
	return filepath.Join(c.Dir, "packs", id+"."+hash)
}

func (c *Client) loadStored(id, hash string) (*Pack, error) {
	if !ValidID(id) || !reHash.MatchString(hash) {
		return nil, errors.New("not a pack")
	}
	root, err := os.OpenRoot(c.packDir(id, hash))
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	p, err := Load(root.FS(), id)
	if err != nil {
		return nil, err
	}
	if p.Hash != hash {
		return nil, errors.New("changed since it was kept")
	}
	return p, nil
}

// Sync asks the shelf once and brings the kept packs up to date.
func (c *Client) Sync(ctx context.Context) error {
	c.init()
	c.syncMu.Lock()
	defer c.syncMu.Unlock()

	now := time.Now()
	idx, notModified, err := c.fetchIndex(ctx)
	c.mu.Lock()
	c.status.LastTry = now
	c.mu.Unlock()
	if err != nil {
		c.mu.Lock()
		first := c.status.Since.IsZero()
		if first {
			c.status.Since = now
		}
		c.status.Error = err.Error()
		c.mu.Unlock()
		if first {
			c.Logf("event themes: the shelf at %s isn't answering (%v); keeping the packs already here", c.URL, err)
		}
		return err
	}
	c.mu.Lock()
	back := !c.status.Since.IsZero()
	c.status.Since, c.status.Error, c.status.LastOK = time.Time{}, "", now
	c.mu.Unlock()
	if back {
		c.Logf("event themes: the shelf at %s answers again", c.URL)
	}
	if notModified {
		return nil
	}

	old := map[string]*Pack{}
	for _, p := range c.Packs() {
		old[p.ID] = p
	}
	var packs []*Pack
	broken := append([]Broken(nil), idx.Broken...)
	for _, want := range idx.Packs {
		if want == nil || !ValidID(want.ID) || !reHash.MatchString(want.Hash) {
			continue
		}
		if c.App != "" && !want.IsFor(c.App) {
			continue // another app's pack: never downloaded, and pruned if it was kept
		}
		if p := old[want.ID]; p != nil && p.Hash == want.Hash {
			packs = append(packs, p)
			continue
		}
		p, err := c.download(ctx, want)
		if err != nil {
			broken = append(broken, Broken{ID: want.ID, Problems: problemsOf(err)})
			if p := old[want.ID]; p != nil {
				packs = append(packs, p) // keep the last good one
			}
			continue
		}
		packs = append(packs, p)
	}
	sortPacks(packs)
	version := Version(packs)

	k := kept{Version: version, Branch: idx.Branch, Commit: idx.Commit, Packs: map[string]string{}}
	for _, p := range packs {
		k.Packs[p.ID] = p.Hash
	}
	if err := c.writeKept(k); err != nil {
		c.Logf("event themes: can't keep the packs in %s: %v", c.Dir, err)
	}
	c.prune(k)

	c.mu.Lock()
	changed := c.status.Version != version
	c.packs = packs
	c.status.Version, c.status.Branch, c.status.Commit, c.status.Broken = version, idx.Branch, idx.Commit, broken
	if len(broken) == 0 {
		c.etag = idx.Version // only skip the next index when everything came through
	}
	c.mu.Unlock()
	if changed {
		c.Logf("event themes: %d pack(s) from the shelf (version %s)", len(packs), version)
		if c.OnChange != nil {
			c.OnChange(version)
		}
	}
	return nil
}

func (c *Client) get(ctx context.Context, p string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+p, nil)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	return req, nil
}

func (c *Client) fetchIndex(ctx context.Context) (*Index, bool, error) {
	req, err := c.get(ctx, IndexPath)
	if err != nil {
		return nil, false, err
	}
	c.mu.RLock()
	if c.etag != "" {
		req.Header.Set("If-None-Match", `"`+c.etag+`"`)
	}
	c.mu.RUnlock()
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusNotModified {
		return nil, true, nil
	}
	if res.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("the shelf answered %s", res.Status)
	}
	var idx Index
	if err := json.NewDecoder(io.LimitReader(res.Body, maxIndex)).Decode(&idx); err != nil {
		return nil, false, fmt.Errorf("the shelf's index isn't readable: %w", err)
	}
	if idx.Format != Format {
		return nil, false, fmt.Errorf("the shelf speaks format %d; this app reads %d", idx.Format, Format)
	}
	if len(idx.Packs) > MaxPacks {
		idx.Packs = idx.Packs[:MaxPacks]
	}
	return &idx, false, nil
}

// download fetches one pack into a fresh folder, checks every file against
// the index and then the whole pack with Load, and only then moves it in.
func (c *Client) download(ctx context.Context, want *Pack) (*Pack, error) {
	if len(want.Files) == 0 || len(want.Files) > MaxFiles+1 {
		return nil, errors.New("the shelf listed no files, or too many")
	}
	if _, ok := want.Files[Manifest]; !ok {
		return nil, errors.New("the shelf listed no theme.json")
	}
	if err := os.MkdirAll(filepath.Join(c.Dir, "packs"), 0o700); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(filepath.Join(c.Dir, "packs"), ".incoming-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	var total int64
	for name, f := range want.Files {
		if name != Manifest && !reFile.MatchString(name) {
			return nil, fmt.Errorf("the shelf listed an odd file name %q", name)
		}
		total += f.Size
		if f.Size < 0 || total > MaxPackBytes {
			return nil, errors.New("the pack is too big")
		}
		if err := c.fetchFile(ctx, want, name, f, filepath.Join(tmp, want.ID, filepath.FromSlash(name))); err != nil {
			return nil, err
		}
	}
	root, err := os.OpenRoot(tmp)
	if err != nil {
		return nil, err
	}
	p, err := Load(root.FS(), want.ID)
	_ = root.Close()
	if err != nil {
		return nil, err
	}
	if p.Hash != want.Hash {
		return nil, errors.New("the pack isn't the one the shelf listed")
	}
	final := c.packDir(p.ID, p.Hash)
	if _, err := os.Stat(final); err == nil {
		// Already here (kept by an earlier run).
		if stored, err := c.loadStored(p.ID, p.Hash); err == nil {
			return stored, nil
		}
		_ = os.RemoveAll(final)
	}
	if err := os.Rename(tmp, final); err != nil {
		return nil, err
	}
	return p, nil
}

func (c *Client) fetchFile(ctx context.Context, want *Pack, name string, f File, dest string) error {
	req, err := c.get(ctx, FileURL(FilesPath, want.ID, want.Hash, name))
	if err != nil {
		return err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: the shelf answered %s", name, res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, f.Size+1))
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	sum := sha256.Sum256(body)
	if int64(len(body)) != f.Size || hex.EncodeToString(sum[:]) != f.SHA256 {
		return fmt.Errorf("%s isn't the file the shelf listed", name)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return err
	}
	return os.WriteFile(dest, body, 0o600)
}

func (c *Client) writeKept(k kept) error {
	raw, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(c.Dir, keptFile+".tmp")
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(c.Dir, keptFile))
}

// prune removes kept versions no longer listed.
func (c *Client) prune(k kept) {
	keep := map[string]bool{}
	for id, h := range k.Packs {
		keep[id+"."+h] = true
	}
	entries, err := os.ReadDir(filepath.Join(c.Dir, "packs"))
	if err != nil {
		return
	}
	for _, e := range entries {
		if !keep[e.Name()] {
			_ = os.RemoveAll(filepath.Join(c.Dir, "packs", e.Name()))
		}
	}
}

// ServeFile answers a page's request for one of a kept pack's files: only
// files the pack names, with their checked media type, cached for good (the
// address has the pack's hash in it) and sandboxed (an SVG opened on its own
// runs nothing).
func (c *Client) ServeFile(w http.ResponseWriter, r *http.Request, id, hash, name string) {
	var p *Pack
	for _, k := range c.Packs() {
		if k.ID == id && k.Hash == hash {
			p = k
			break
		}
	}
	f, ok := File{}, false
	if p != nil {
		f, ok = p.Files[name]
	}
	if !ok || name == Manifest {
		http.NotFound(w, r)
		return
	}
	root, err := os.OpenRoot(c.packDir(id, hash))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = root.Close() }()
	file, err := root.Open(path.Join(id, name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = file.Close() }()
	h := w.Header()
	h.Set("Content-Type", f.Type)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	http.ServeContent(w, r, "", time.Time{}, file)
}

func sortPacks(ps []*Pack) {
	sort.Slice(ps, func(i, j int) bool { return ps[i].ID < ps[j].ID })
}

func problemsOf(err error) []string {
	var pr Problems
	if errors.As(err, &pr) {
		return pr
	}
	return []string{err.Error()}
}
