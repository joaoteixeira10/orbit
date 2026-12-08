// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.

package themepack

import (
	"net/url"
	"time"
)

// What the shelf serves: its index, and each pack's files under the pack's
// hash (a new hash for every change, so a file's address never changes
// what it holds and can be cached for good).
const (
	IndexPath = "/v1/index.json"
	FilesPath = "/v1/packs/" // + <id>/<hash>/<file>
)

// Index is the shelf's list of packs: the good ones, and the broken ones
// with why (the owner's card shows both).
type Index struct {
	Format  int       `json:"format"`
	Version string    `json:"version"`          // Version(Packs)
	Branch  string    `json:"branch,omitempty"` // the themes repo's branch it follows
	Commit  string    `json:"commit,omitempty"` // and the commit it's on
	Updated time.Time `json:"updated"`
	Packs   []*Pack   `json:"packs"`
	Broken  []Broken  `json:"broken,omitempty"`
}

// FileURL is a pack file's path under base: base/<id>/<hash>/<file>.
func FileURL(base, id, hash, name string) string {
	return base + url.PathEscape(id) + "/" + url.PathEscape(hash) + "/" + (&url.URL{Path: name}).EscapedPath()
}

// PagePack is a pack as an app's page gets it: only the parts that app
// takes, its files as addresses on the app. web/src/lib/eventThemes.ts has
// the same shape.
type PagePack struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Hash       string            `json:"hash"`
	Days       []Window          `json:"days"`
	Scheme     string            `json:"scheme"`
	For        []string          `json:"for,omitempty"` // made for these apps (one of them is this one); empty: every app
	Banner     map[string]string `json:"banner,omitempty"`
	Colors     *Colors           `json:"colors,omitempty"`
	Font       string            `json:"font,omitempty"`
	Background string            `json:"background,omitempty"`
	Crest      string            `json:"crest,omitempty"`
	NoCrest    bool              `json:"noCrest,omitempty"` // look.crest "none": hide the app's mark
	Wordmark   string            `json:"wordmark,omitempty"`
	NoWordmark bool              `json:"noWordmark,omitempty"` // look.wordmark "none": hide the app's name
	Tile       string            `json:"tile,omitempty"`
	Particles  *PageParticles    `json:"particles,omitempty"`
}

// PageParticles are the particles with their defaults filled in and their
// pictures as addresses.
type PageParticles struct {
	Kind     string     `json:"kind"`
	Pictures []string   `json:"pictures"`
	Count    int        `json:"count"`
	Size     [2]int     `json:"size"`
	Seconds  [2]float64 `json:"seconds"`
	Spin     bool       `json:"spin"`
}

// ForPage makes the page's copy of p for app, which takes defaults unless
// the pack says otherwise (its apps entry, or its for naming the app); files are addressed under base (as FileURL).
func ForPage(p *Pack, app string, defaults []string, base string) PagePack {
	takes := map[string]bool{}
	for _, part := range p.Takes(app, defaults) {
		takes[part] = true
	}
	file := func(name string) string {
		if name == "" {
			return ""
		}
		return FileURL(base, p.ID, p.Hash, name)
	}
	out := PagePack{ID: p.ID, Name: p.Name, Hash: p.Hash, Days: p.Days, Scheme: p.Look.Scheme, For: p.For}
	if takes[PartBanner] {
		out.Banner = p.Banner
	}
	if takes[PartColors] {
		c := p.Look.Colors
		out.Colors = &c
	}
	if takes[PartFont] {
		out.Font = file(p.Look.Font)
	}
	if takes[PartBackground] {
		out.Background = file(p.Look.Background)
	}
	if takes[PartCrest] {
		if p.Look.Crest == None {
			out.NoCrest = true
		} else {
			out.Crest = file(p.Look.Crest)
		}
	}
	if takes[PartWordmark] {
		if p.Look.Wordmark == None {
			out.NoWordmark = true
		} else {
			out.Wordmark = file(p.Look.Wordmark)
		}
	}
	if takes[PartTile] {
		out.Tile = file(p.Look.Tile)
	}
	if pt := p.Look.Particles; takes[PartParticles] && pt != nil {
		d := pt.Defaults()
		pics := make([]string, 0, len(d.Pictures))
		for _, n := range d.Pictures {
			pics = append(pics, file(n))
		}
		out.Particles = &PageParticles{Kind: d.Kind, Pictures: pics, Count: d.Count, Size: d.Size, Seconds: d.Seconds, Spin: d.Spin}
	}
	return out
}
