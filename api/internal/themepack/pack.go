// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.

// Package themepack reads and checks event-theme packs: a folder holding a
// theme.json and the pictures and fonts it names (THEME-PACKS.md in the
// blueprint kit). The theme shelf serves the packs that pass; each app
// fetches them (Client), checks them again, and serves their files from its
// own address, so a browser never talks to the shelf.
//
// A pack is data only: colours, pictures, fonts, words and the choice of an
// effect the app already has. It never carries code or a stylesheet.
package themepack

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Limits of a pack.
const (
	Format        = 1            // the theme.json format this package reads
	Manifest      = "theme.json" // the pack's description, at its root
	MaxPackBytes  = 5 << 20      // theme.json and every file it names, together
	MaxManifest   = 64 << 10     // theme.json alone
	MaxFiles      = 40           // files a pack names
	MaxWindows    = 24           // date windows
	MaxWindowDays = 92           // one window's length, ends included
	MaxPictures   = 6            // falling pictures
	MaxPacks      = 50           // packs on a shelf
)

// The parts of a look an app can take. A pack's "apps" entry lists the ones
// an app takes; without one, an app its "for" names takes them all, and any
// other app its own default.
const (
	PartColors     = "colors"
	PartFont       = "font"
	PartBackground = "background"
	PartCrest      = "crest"
	PartWordmark   = "wordmark"
	PartTile       = "tile"
	PartParticles  = "particles"
	PartBanner     = "banner"
)

// None, as look.crest or look.wordmark, hides the app's own mark or name
// while the pack is on (left out, the app keeps its own).
const None = "none"

// AllParts are every part, in a fixed order.
var AllParts = []string{PartColors, PartFont, PartBackground, PartCrest, PartWordmark, PartTile, PartParticles, PartBanner}

// Window is a run of whole days, both ends included, as "2006-01-02". Each
// person's own time zone decides which day it is.
type Window struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Colors are the pack's colours, as #rgb, #rgba, #rrggbb or #rrggbbaa. Bg,
// Card, Text and Accent are required; an app works out the rest from them.
type Colors struct {
	Bg       string `json:"bg"`                 // the page
	Side     string `json:"side,omitempty"`     // the sidebar
	Card     string `json:"card"`               // cards, windows
	Field    string `json:"field,omitempty"`    // inputs, chips
	Text     string `json:"text"`               // body text
	Muted    string `json:"muted,omitempty"`    // secondary text
	Faint    string `json:"faint,omitempty"`    // hints, placeholders
	Accent   string `json:"accent"`             // buttons, links, the selection
	OnAccent string `json:"onAccent,omitempty"` // text on the accent
	Accent2  string `json:"accent2,omitempty"`  // second headings, highlights
	Accent3  string `json:"accent3,omitempty"`  // tags, small marks
	Late     string `json:"late,omitempty"`     // overdue, errors
}

// Particles are the falling (or rising) pictures, the effect the holiday
// themes have, drawn with the pack's own pictures.
type Particles struct {
	Kind     string     `json:"kind"`              // fall | rise
	Pictures []string   `json:"pictures"`          // 1–6 pictures, picked in turn
	Count    int        `json:"count,omitempty"`   // how many at once: 1–60 (24)
	Size     [2]int     `json:"size,omitempty"`    // px, smallest and largest: 4–96 (12, 28)
	Seconds  [2]float64 `json:"seconds,omitempty"` // to cross the screen: 2–60 (8, 16)
	Spin     bool       `json:"spin,omitempty"`    // they turn as they go
}

// Look is how the app looks while the pack is on: one look, for light and
// dark alike. Scheme says whether it's a dark or a light look, so the
// browser's own controls match it.
type Look struct {
	Scheme     string     `json:"scheme"`               // dark | light
	Colors     Colors     `json:"colors"`               // required
	Font       string     `json:"font,omitempty"`       // a WOFF2: headings and the wordmark
	Background string     `json:"background,omitempty"` // a picture behind the page
	Crest      string     `json:"crest,omitempty"`      // the mark and the tab icon (square); "none": no mark
	Wordmark   string     `json:"wordmark,omitempty"`   // a picture in place of the app's name; "none": no name
	Tile       string     `json:"tile,omitempty"`       // a picture behind the selected Today item
	Particles  *Particles `json:"particles,omitempty"`
}

// File is one file of a pack, as checked.
type File struct {
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	Type   string `json:"type"` // its media type
}

// Pack is a checked pack. ID is its folder's name; Files are theme.json and
// every file the look names (nothing else is served); Hash changes whenever
// any of them does, so it names this version of the pack.
type Pack struct {
	ID     string              `json:"id"`
	Name   string              `json:"name"`
	Days   []Window            `json:"days"`
	Banner map[string]string   `json:"banner,omitempty"` // language → line ("en", "pt")
	Look   Look                `json:"look"`
	For    []string            `json:"for,omitempty"`  // the apps it's for; empty: every app
	Apps   map[string][]string `json:"apps,omitempty"` // app → the parts it takes
	// Secret is the word that turns the pack on for one person (typed after
	// the apps' secret code); "" = none. Apps never send it to a page.
	Secret string          `json:"secret,omitempty"`
	Files  map[string]File `json:"files"`
	Hash   string          `json:"hash"`
}

// manifest is theme.json as written; unknown fields are refused, so a typo
// is reported instead of quietly ignored.
type manifest struct {
	Format int                 `json:"format"`
	Name   string              `json:"name"`
	Days   []Window            `json:"days"`
	Banner map[string]string   `json:"banner"`
	Look   Look                `json:"look"`
	For    []string            `json:"for"`
	Apps   map[string][]string `json:"apps"`
	Secret string              `json:"secret"`
}

// Problems is everything wrong with a pack, in words its author can act on.
type Problems []string

func (p Problems) Error() string { return strings.Join(p, "; ") }

// IsFor says whether the pack is for app: every app, unless its "for" names
// the ones it is for. An app never sees a pack that isn't for it.
func (p *Pack) IsFor(app string) bool {
	return len(p.For) == 0 || slices.Contains(p.For, app)
}

// Takes is the parts the app takes from the pack: the pack's own list for
// it; or every part when the pack is made for it (its "for" names the app);
// or else the app's default.
func (p *Pack) Takes(app string, defaults []string) []string {
	if parts, ok := p.Apps[app]; ok {
		return parts
	}
	if slices.Contains(p.For, app) {
		return AllParts
	}
	return defaults
}

// File names used inside a pack: plain relative paths, no "..", no hidden
// files, no backslashes.
var (
	reID   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)
	reFile = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*(/[A-Za-z0-9_-][A-Za-z0-9._-]*)*$`)
	reHex  = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	reLang = regexp.MustCompile(`^[a-z]{2}$`)
	reApp  = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,19}$`)
	// A secret word: typed on a keyboard after the code, so letters and
	// digits only.
	reSecret = regexp.MustCompile(`^[a-z0-9]{3,24}$`)
)

// NormalSecret is a typed word as packs write it (lower case, no spaces).
func NormalSecret(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// ValidID says whether s may name a pack (its folder).
func ValidID(s string) bool { return reID.MatchString(s) }

// Load reads and checks the pack in folder id of fsys. Give it an fs.FS that
// can't leave its folder (os.Root's FS); symbolic links are refused anyway.
// A pack with anything wrong comes back as Problems, all of them at once.
func Load(fsys fs.FS, id string) (*Pack, error) {
	if !ValidID(id) {
		return nil, Problems{fmt.Sprintf("%q: a pack's folder is named with a–z, 0–9 and -, at most 40", id)}
	}
	var bad Problems
	add := func(format string, a ...any) { bad = append(bad, fmt.Sprintf(format, a...)) }

	raw, err := readFile(fsys, id+"/"+Manifest, MaxManifest)
	if err != nil {
		return nil, Problems{err.Error()}
	}
	var m manifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, Problems{Manifest + ": " + jsonProblem(err)}
	}
	if dec.More() {
		return nil, Problems{Manifest + ": one JSON object only"}
	}

	if m.Format != Format {
		add("format: %d is not one this app reads (it reads %d)", m.Format, Format)
	}
	checkText(add, "name", m.Name, 60, true)
	if m.Secret != "" && !reSecret.MatchString(m.Secret) {
		add("secret: %q must be 3 to 24 lower-case letters or digits (a–z, 0–9)", m.Secret)
	}
	checkDays(add, m.Days, m.Secret != "")
	if len(m.Banner) > 10 {
		add("banner: at most 10 languages")
	}
	for lang, line := range m.Banner {
		if !reLang.MatchString(lang) {
			add("banner: %q is not a two-letter language (en, pt…)", lang)
		}
		checkText(add, "banner."+lang, line, 120, true)
	}
	if len(m.For) > 10 {
		add("for: at most 10 apps")
	}
	for i, app := range m.For {
		if !reApp.MatchString(app) {
			add("for: %q is not an app's name (orbit, nte…)", app)
		} else if slices.Contains(m.For[:i], app) {
			add("for: %q twice", app)
		}
	}
	if len(m.Apps) > 10 {
		add("apps: at most 10")
	}
	for app, parts := range m.Apps {
		if !reApp.MatchString(app) {
			add("apps: %q is not an app's name (orbit, nte…)", app)
		}
		for _, part := range parts {
			if !slices.Contains(AllParts, part) {
				add("apps.%s: %q is not a part (%s)", app, part, strings.Join(AllParts, ", "))
			}
		}
	}

	l := m.Look
	if l.Scheme != "dark" && l.Scheme != "light" {
		add(`look.scheme: "dark" or "light"`)
	}
	checkColors(add, l.Colors)

	// The files the look names, each with what it must be.
	type want struct{ field, path, kind string }
	var files []want
	if l.Font != "" {
		files = append(files, want{"look.font", l.Font, kindFont})
	}
	if l.Crest == None && l.Wordmark == None {
		add(`look.crest and look.wordmark can't both be "none": the app would show neither its mark nor its name`)
	}
	for field, p := range map[string]string{"look.background": l.Background, "look.crest": l.Crest, "look.wordmark": l.Wordmark, "look.tile": l.Tile} {
		named := p != "" && (p != None || field == "look.background" || field == "look.tile")
		if named {
			files = append(files, want{field, p, kindPicture})
		}
	}
	if pt := l.Particles; pt != nil {
		checkParticles(add, pt)
		for i, p := range pt.Pictures {
			files = append(files, want{fmt.Sprintf("look.particles.pictures[%d]", i), p, kindPicture})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].field < files[j].field })

	sum := sha256.Sum256(raw)
	out := map[string]File{Manifest: {Size: int64(len(raw)), SHA256: hex.EncodeToString(sum[:]), Type: "application/json"}}
	total := int64(len(raw))
	for _, f := range files {
		if !reFile.MatchString(f.path) || len(f.path) > 120 || f.path == Manifest {
			add("%s: %q must be a plain path inside the pack (letters, digits, . _ - /; no ..)", f.field, f.path)
			continue
		}
		if _, seen := out[f.path]; seen {
			continue // named twice: checked once
		}
		if len(out) > MaxFiles {
			add("at most %d files", MaxFiles)
			break
		}
		body, err := readFile(fsys, id+"/"+f.path, MaxPackBytes)
		if err != nil {
			add("%s: %v", f.field, err)
			continue
		}
		total += int64(len(body))
		mediaType, err := sniff(f.kind, f.path, body)
		if err != nil {
			add("%s: %v", f.field, err)
			continue
		}
		s := sha256.Sum256(body)
		out[f.path] = File{Size: int64(len(body)), SHA256: hex.EncodeToString(s[:]), Type: mediaType}
	}
	if total > MaxPackBytes {
		add("the pack is %.1f MB; at most %d MB", float64(total)/(1<<20), MaxPackBytes>>20)
	}
	if len(bad) > 0 {
		return nil, bad
	}
	if m.Days == nil {
		m.Days = []Window{} // a secret-only pack: no days, never null
	}
	return &Pack{ID: id, Name: strings.TrimSpace(m.Name), Days: m.Days, Banner: m.Banner, Look: l, For: m.For, Apps: m.Apps, Secret: m.Secret, Files: out, Hash: hashFiles(out)}, nil
}

// Broken is a pack that didn't pass, and why.
type Broken struct {
	ID       string   `json:"id"`
	Problems []string `json:"problems"`
}

// LoadAll reads every pack at the top of fsys (one folder each; names
// starting with "." or "_" are skipped). It returns the good ones by ID and
// the broken ones with their problems. Two packs an app would both see
// can't share a secret word: the later one (by folder) is refused.
func LoadAll(fsys fs.FS) ([]*Pack, []Broken, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, nil, err
	}
	var packs []*Pack
	var broken []Broken
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			continue
		}
		if len(packs)+len(broken) >= MaxPacks {
			broken = append(broken, Broken{ID: name, Problems: []string{fmt.Sprintf("at most %d packs on a shelf", MaxPacks)}})
			continue
		}
		p, err := Load(fsys, name)
		if err != nil {
			var pr Problems
			if !errors.As(err, &pr) {
				pr = Problems{err.Error()}
			}
			broken = append(broken, Broken{ID: name, Problems: pr})
			continue
		}
		if q := sameSecret(packs, p); q != nil {
			broken = append(broken, Broken{ID: name, Problems: []string{fmt.Sprintf("secret: %q is already %s's word, for the same app", p.Secret, q.ID)}})
			continue
		}
		packs = append(packs, p)
	}
	return packs, broken, nil
}

// sameSecret is a pack in packs with p's secret word that an app would see
// alongside p (they share an app, or one is for every app); nil if none.
func sameSecret(packs []*Pack, p *Pack) *Pack {
	if p.Secret == "" {
		return nil
	}
	for _, q := range packs {
		if q.Secret != p.Secret {
			continue
		}
		if len(p.For) == 0 || len(q.For) == 0 {
			return q
		}
		for _, app := range p.For {
			if slices.Contains(q.For, app) {
				return q
			}
		}
	}
	return nil
}

// BySecret is the pack in packs for app whose secret word is word (as
// typed: NormalSecret), or nil. The lowest folder wins if two share it.
func BySecret(packs []*Pack, app, word string) *Pack {
	word = NormalSecret(word)
	if !reSecret.MatchString(word) {
		return nil
	}
	var best *Pack
	for _, p := range packs {
		if p.Secret == word && p.IsFor(app) && (best == nil || p.ID < best.ID) {
			best = p
		}
	}
	return best
}

// Version names a set of packs: it changes when any pack is added, removed
// or changed.
func Version(packs []*Pack) string {
	ids := make([]string, 0, len(packs))
	for _, p := range packs {
		ids = append(ids, p.ID+"@"+p.Hash)
	}
	sort.Strings(ids)
	s := sha256.Sum256([]byte(strings.Join(ids, "\n")))
	return hex.EncodeToString(s[:8])
}

func hashFiles(files map[string]File) string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		_, _ = fmt.Fprintf(h, "%s\x00%s\n", n, files[n].SHA256)
	}
	return hex.EncodeToString(h.Sum(nil)[:8])
}

// readFile reads a regular file of at most max bytes (no links, no folders).
func readFile(fsys fs.FS, name string, max int64) ([]byte, error) {
	st, err := fs.Lstat(fsys, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s isn't in the pack", strings.SplitN(name, "/", 2)[1])
	}
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a plain file (not a link or a folder)", strings.SplitN(name, "/", 2)[1])
	}
	if st.Size() > max {
		return nil, fmt.Errorf("%s is %.1f MB; at most %.1f MB", strings.SplitN(name, "/", 2)[1], float64(st.Size())/(1<<20), float64(max)/(1<<20))
	}
	f, err := fsys.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	body, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > max {
		return nil, fmt.Errorf("%s is too big", strings.SplitN(name, "/", 2)[1])
	}
	return body, nil
}

func jsonProblem(err error) string {
	var se *json.SyntaxError
	var te *json.UnmarshalTypeError
	switch {
	case errors.As(err, &se):
		return fmt.Sprintf("not valid JSON near byte %d (%v)", se.Offset, se)
	case errors.As(err, &te):
		return fmt.Sprintf("%s should be a %s", te.Field, te.Type)
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return strings.TrimPrefix(err.Error(), "json: ") + " (a typo?)"
	}
	return err.Error()
}

func checkText(add func(string, ...any), field, s string, max int, required bool) {
	t := strings.TrimSpace(s)
	switch {
	case t == "" && required:
		add("%s: required", field)
	case !utf8.ValidString(s):
		add("%s: not valid UTF-8", field)
	case utf8.RuneCountInString(t) > max:
		add("%s: at most %d characters", field, max)
	case strings.IndexFunc(s, unicode.IsControl) >= 0:
		add("%s: no line breaks or control characters", field)
	}
}

const day = "2006-01-02"

// checkDays: at least one window, unless the pack has a secret word (then
// it may have none: it's only ever on for whoever types the word).
func checkDays(add func(string, ...any), days []Window, secret bool) {
	if len(days) == 0 && !secret {
		add("days: at least one window, e.g. [{\"from\": \"2026-12-18\", \"to\": \"2026-12-18\"}], or a secret word")
	}
	if len(days) > MaxWindows {
		add("days: at most %d windows", MaxWindows)
	}
	for i, w := range days {
		from, e1 := time.Parse(day, w.From)
		to, e2 := time.Parse(day, w.To)
		switch {
		case e1 != nil || e2 != nil:
			add("days[%d]: from and to are dates as 2026-12-18", i)
		case to.Before(from):
			add("days[%d]: ends before it starts", i)
		case int(to.Sub(from).Hours()/24)+1 > MaxWindowDays:
			add("days[%d]: at most %d days", i, MaxWindowDays)
		}
	}
}

func checkColors(add func(string, ...any), c Colors) {
	for _, f := range []struct {
		name, v  string
		required bool
	}{
		{"bg", c.Bg, true}, {"side", c.Side, false}, {"card", c.Card, true}, {"field", c.Field, false},
		{"text", c.Text, true}, {"muted", c.Muted, false}, {"faint", c.Faint, false},
		{"accent", c.Accent, true}, {"onAccent", c.OnAccent, false}, {"accent2", c.Accent2, false},
		{"accent3", c.Accent3, false}, {"late", c.Late, false},
	} {
		switch {
		case f.v == "" && f.required:
			add("look.colors.%s: required", f.name)
		case f.v != "" && !reHex.MatchString(f.v):
			add("look.colors.%s: %q must be a #hex colour (#rgb, #rrggbb or #rrggbbaa)", f.name, f.v)
		}
	}
}

func checkParticles(add func(string, ...any), p *Particles) {
	if p.Kind != "fall" && p.Kind != "rise" {
		add(`look.particles.kind: "fall" or "rise"`)
	}
	if len(p.Pictures) == 0 || len(p.Pictures) > MaxPictures {
		add("look.particles.pictures: 1 to %d pictures", MaxPictures)
	}
	if p.Count != 0 && (p.Count < 1 || p.Count > 60) {
		add("look.particles.count: 1 to 60")
	}
	if p.Size != [2]int{} && (p.Size[0] < 4 || p.Size[1] > 96 || p.Size[0] > p.Size[1]) {
		add("look.particles.size: [smallest, largest] in px, 4 to 96")
	}
	if p.Seconds != [2]float64{} && (p.Seconds[0] < 2 || p.Seconds[1] > 60 || p.Seconds[0] > p.Seconds[1]) {
		add("look.particles.seconds: [fastest, slowest], 2 to 60")
	}
}

// Defaults fills what a pack left out of its particles.
func (p Particles) Defaults() Particles {
	if p.Count == 0 {
		p.Count = 24
	}
	if p.Size == [2]int{} {
		p.Size = [2]int{12, 28}
	}
	if p.Seconds == [2]float64{} {
		p.Seconds = [2]float64{8, 16}
	}
	return p
}
