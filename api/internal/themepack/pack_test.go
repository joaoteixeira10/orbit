// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.

package themepack

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

var (
	pngBytes   = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR-a-tiny-picture")
	jpegBytes  = []byte{0xFF, 0xD8, 0xFF, 0xE0, 'j', 'f', 'i', 'f'}
	webpBytes  = []byte("RIFF\x10\x00\x00\x00WEBPVP8 tiny")
	woff2Bytes = []byte("wOF2\x00\x01\x00\x00a-font")
	svgBytes   = []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 10 10"><defs><linearGradient id="g"><stop offset="0" stop-color="#fff"/></linearGradient></defs><style>.a{fill:url(#g)}</style><use xlink:href="#r"/><rect id="r" class="a" width="10" height="10" fill="url(#g)"/></svg>`)
)

// manifestJSON is a good theme.json; tests change it through edit.
func manifestJSON(edit func(m map[string]any)) []byte {
	m := map[string]any{
		"format": 1,
		"name":   "Avengers: Doomsday",
		"days":   []any{map[string]any{"from": "2026-12-18", "to": "2026-12-19"}},
		"banner": map[string]any{"en": "Doomsday is out today", "pt": "Doomsday estreia hoje"},
		"look": map[string]any{
			"scheme":     "dark",
			"colors":     map[string]any{"bg": "#0b0b10", "card": "#15151d", "text": "#f2f2f5", "accent": "#7a3cff", "onAccent": "#fff"},
			"font":       "fonts/title.woff2",
			"background": "background.webp",
			"crest":      "logo.svg",
			"wordmark":   "logo.svg",
			"tile":       "tile.jpg",
			"particles":  map[string]any{"kind": "fall", "pictures": []any{"shard.png", "logo.svg"}, "count": 30},
		},
		"apps": map[string]any{"nte": []any{"crest", "banner"}},
	}
	if edit != nil {
		edit(m)
	}
	b, _ := json.Marshal(m)
	return b
}

func look(m map[string]any) map[string]any { return m["look"].(map[string]any) }

func goodFS(edit func(m map[string]any)) fstest.MapFS {
	return fstest.MapFS{
		"doomsday/theme.json":        {Data: manifestJSON(edit)},
		"doomsday/fonts/title.woff2": {Data: woff2Bytes},
		"doomsday/background.webp":   {Data: webpBytes},
		"doomsday/logo.svg":          {Data: svgBytes},
		"doomsday/tile.jpg":          {Data: jpegBytes},
		"doomsday/shard.png":         {Data: pngBytes},
		"doomsday/notes.txt":         {Data: []byte("not named: never served")},
	}
}

func TestLoadGood(t *testing.T) {
	p, err := Load(goodFS(nil), "doomsday")
	if err != nil {
		t.Fatalf("a good pack: %v", err)
	}
	if p.ID != "doomsday" || p.Name != "Avengers: Doomsday" || len(p.Hash) != 16 {
		t.Errorf("pack: %+v", p)
	}
	if len(p.Files) != 6 { // theme.json + 5 named; notes.txt isn't
		t.Errorf("files: %v", p.Files)
	}
	for name, want := range map[string]string{"theme.json": "application/json", "fonts/title.woff2": "font/woff2", "background.webp": "image/webp", "logo.svg": "image/svg+xml", "tile.jpg": "image/jpeg", "shard.png": "image/png"} {
		if p.Files[name].Type != want {
			t.Errorf("%s: %q, want %q", name, p.Files[name].Type, want)
		}
	}
	if got := p.Takes("nte", AllParts); strings.Join(got, ",") != "crest,banner" {
		t.Errorf("nte takes %v", got)
	}
	if got := p.Takes("orbit", AllParts); len(got) != len(AllParts) {
		t.Errorf("orbit takes %v", got)
	}

	// The hash names the version: the same files, the same hash; one byte
	// changed in any file, another.
	again, _ := Load(goodFS(nil), "doomsday")
	if again.Hash != p.Hash {
		t.Errorf("hash not stable")
	}
	changed := goodFS(nil)
	changed["doomsday/shard.png"] = &fstest.MapFile{Data: append(append([]byte{}, pngBytes...), 'x')}
	if c, _ := Load(changed, "doomsday"); c == nil || c.Hash == p.Hash {
		t.Errorf("hash didn't change with a picture")
	}
	// A file the pack doesn't name changes nothing.
	other := goodFS(nil)
	other["doomsday/notes.txt"] = &fstest.MapFile{Data: []byte("else")}
	if o, _ := Load(other, "doomsday"); o == nil || o.Hash != p.Hash {
		t.Errorf("hash changed with an unnamed file")
	}
}

func TestLoadProblems(t *testing.T) {
	cases := []struct {
		what string
		fs   func() fstest.MapFS
		want string
	}{
		{"a typo", func() fstest.MapFS { return goodFS(func(m map[string]any) { m["colour"] = 1 }) }, `unknown field "colour"`},
		{"another format", func() fstest.MapFS { return goodFS(func(m map[string]any) { m["format"] = 2 }) }, "format: 2"},
		{"no name", func() fstest.MapFS { return goodFS(func(m map[string]any) { m["name"] = "  " }) }, "name: required"},
		{"no days", func() fstest.MapFS { return goodFS(func(m map[string]any) { delete(m, "days") }) }, "days: at least one"},
		{"backwards", func() fstest.MapFS {
			return goodFS(func(m map[string]any) { m["days"] = []any{map[string]any{"from": "2026-12-19", "to": "2026-12-18"}} })
		}, "ends before it starts"},
		{"too long", func() fstest.MapFS {
			return goodFS(func(m map[string]any) { m["days"] = []any{map[string]any{"from": "2026-01-01", "to": "2026-12-31"}} })
		}, "at most 92 days"},
		{"not a date", func() fstest.MapFS {
			return goodFS(func(m map[string]any) { m["days"] = []any{map[string]any{"from": "18/12/2026", "to": "2026-12-19"}} })
		}, "dates as 2026-12-18"},
		{"a word for a colour", func() fstest.MapFS {
			return goodFS(func(m map[string]any) { look(m)["colors"].(map[string]any)["accent"] = "purple" })
		}, "look.colors.accent"},
		{"css in a colour", func() fstest.MapFS {
			return goodFS(func(m map[string]any) { look(m)["colors"].(map[string]any)["bg"] = "#000;background:url(x)" })
		}, "look.colors.bg"},
		{"no text colour", func() fstest.MapFS {
			return goodFS(func(m map[string]any) { delete(look(m)["colors"].(map[string]any), "text") })
		}, "look.colors.text: required"},
		{"dim", func() fstest.MapFS { return goodFS(func(m map[string]any) { look(m)["scheme"] = "dim" }) }, "look.scheme"},
		{"outside the pack", func() fstest.MapFS { return goodFS(func(m map[string]any) { look(m)["crest"] = "../orbit/logo.svg" }) }, "plain path inside the pack"},
		{"an absolute path", func() fstest.MapFS { return goodFS(func(m map[string]any) { look(m)["crest"] = "/etc/passwd" }) }, "plain path inside the pack"},
		{"a hidden file", func() fstest.MapFS { return goodFS(func(m map[string]any) { look(m)["crest"] = ".logo.svg" }) }, "plain path inside the pack"},
		{"missing", func() fstest.MapFS { return goodFS(func(m map[string]any) { look(m)["background"] = "nope.png" }) }, "nope.png isn't in the pack"},
		{"a jpeg called png", func() fstest.MapFS {
			f := goodFS(nil)
			f["doomsday/shard.png"] = &fstest.MapFile{Data: jpegBytes}
			return f
		}, "aren't a png picture"},
		{"a gif", func() fstest.MapFS {
			f := goodFS(func(m map[string]any) { look(m)["tile"] = "tile.gif" })
			f["doomsday/tile.gif"] = &fstest.MapFile{Data: []byte("GIF89a")}
			return f
		}, "must be .png, .jpg, .webp or .svg"},
		{"a ttf", func() fstest.MapFS {
			f := goodFS(func(m map[string]any) { look(m)["font"] = "title.ttf" })
			f["doomsday/title.ttf"] = &fstest.MapFile{Data: []byte("\x00\x01\x00\x00")}
			return f
		}, "must be a .woff2"},
		{"too big", func() fstest.MapFS {
			f := goodFS(nil)
			f["doomsday/background.webp"] = &fstest.MapFile{Data: append(append([]byte{}, webpBytes...), bytes.Repeat([]byte{0}, 5<<20)...)}
			return f
		}, "at most 5"},
		{"a banner language", func() fstest.MapFS {
			return goodFS(func(m map[string]any) { m["banner"] = map[string]any{"eng": "x"} })
		}, `"eng" is not a two-letter language`},
		{"a line break", func() fstest.MapFS {
			return goodFS(func(m map[string]any) { m["banner"] = map[string]any{"en": "one\ntwo"} })
		}, "no line breaks"},
		{"a part", func() fstest.MapFS {
			return goodFS(func(m map[string]any) { m["apps"] = map[string]any{"nte": []any{"sound"}} })
		}, `"sound" is not a part`},
		{"particles", func() fstest.MapFS {
			return goodFS(func(m map[string]any) {
				look(m)["particles"] = map[string]any{"kind": "explode", "pictures": []any{}, "count": 500, "size": []any{50, 10}}
			})
		}, "look.particles.kind"},
		{"a link", func() fstest.MapFS {
			f := goodFS(nil)
			f["doomsday/logo.svg"] = &fstest.MapFile{Data: []byte("x"), Mode: fs.ModeSymlink}
			return f
		}, "plain file"},
	}
	for _, c := range cases {
		_, err := Load(c.fs(), "doomsday")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.what, err, c.want)
		}
	}
	if _, err := Load(goodFS(nil), "Doomsday!"); err == nil {
		t.Errorf("a bad folder name passes")
	}
}

func TestSVG(t *testing.T) {
	bad := map[string]string{
		"a script":        `<svg><script>alert(1)</script></svg>`,
		"an event":        `<svg onload="alert(1)"/>`,
		"a link out":      `<svg><use href="https://evil.example/x.svg#a"/></svg>`,
		"an xlink out":    `<svg xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="x.svg#a"/></svg>`,
		"a url out":       `<svg><rect style="fill:url(https://evil.example/a)"/></svg>`,
		"an import":       `<svg><style>@import url(#x);</style></svg>`,
		"a style url":     `<svg><style>.a{background:url( 'http://x' )}</style></svg>`,
		"javascript":      `<svg><rect fill="javascript:alert(1)"/></svg>`,
		"foreign":         `<svg><foreignObject><div/></foreignObject></svg>`,
		"an image":        `<svg><image href="#a"/></svg>`,
		"animation":       `<svg><set attributeName="href" to="javascript:alert(1)"/></svg>`,
		"a doctype":       `<!DOCTYPE svg [<!ENTITY x "y">]><svg/>`,
		"not svg":         `<html><body/></html>`,
		"two roots":       `<svg/><svg/>`,
		"broken":          `<svg><rect></svg>`,
		"empty":           ``,
		"an instruction":  `<?xml-stylesheet href="x.css"?><svg/>`,
		"a capital event": `<svg ONLOAD="alert(1)"/>`,
	}
	for what, s := range bad {
		if err := checkSVG([]byte(s)); err == nil {
			t.Errorf("%s passes", what)
		}
	}
	if err := checkSVG(svgBytes); err != nil {
		t.Errorf("a plain drawing: %v", err)
	}
}

func TestLoadAll(t *testing.T) {
	f := goodFS(nil)
	f["broken/theme.json"] = &fstest.MapFile{Data: []byte(`{"format":1`)}
	f["_drafts/theme.json"] = &fstest.MapFile{Data: []byte(`nonsense`)}
	f[".git/config"] = &fstest.MapFile{Data: []byte(`x`)}
	f["README.md"] = &fstest.MapFile{Data: []byte(`# packs`)}
	packs, broken, err := LoadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) != 1 || packs[0].ID != "doomsday" {
		t.Errorf("packs: %v", packs)
	}
	if len(broken) != 1 || broken[0].ID != "broken" || !strings.Contains(broken[0].Problems[0], "theme.json") {
		t.Errorf("broken: %+v", broken)
	}
	if v := Version(packs); len(v) != 16 || v == Version(nil) {
		t.Errorf("version %q", v)
	}
}

func pk(id string, days ...[2]string) *Pack {
	p := &Pack{ID: id}
	for _, d := range days {
		p.Days = append(p.Days, Window{From: d[0], To: d[1]})
	}
	return p
}

func TestActiveOn(t *testing.T) {
	week := pk("week", [2]string{"2026-12-14", "2026-12-20"})
	day := pk("premiere", [2]string{"2026-12-18", "2026-12-18"})
	xmas := pk("xmas", [2]string{"2026-12-24", "2026-12-25"}, [2]string{"2027-12-24", "2027-12-25"})
	packs := []*Pack{week, day, xmas}
	for date, want := range map[string]string{
		"2026-12-13": "", "2026-12-14": "week", "2026-12-18": "premiere", "2026-12-19": "week",
		"2026-12-21": "", "2026-12-25": "xmas", "2027-12-24": "xmas",
	} {
		got := ActiveOn(packs, date)
		if (got == nil && want != "") || (got != nil && got.ID != want) {
			t.Errorf("%s: %v, want %q", date, got, want)
		}
	}
	// Two of the same length: the later start, then the lower id.
	a := pk("a", [2]string{"2026-12-17", "2026-12-18"})
	b := pk("b", [2]string{"2026-12-18", "2026-12-19"})
	c := pk("c", [2]string{"2026-12-18", "2026-12-19"})
	if got := ActiveOn([]*Pack{a, c, b}, "2026-12-18"); got.ID != "b" {
		t.Errorf("tie: %s", got.ID)
	}
	// The same days for every app and for this one: this app's own wins,
	// whatever its id; a shorter shared one still wins over it.
	shared := pk("a-shared", [2]string{"2026-12-18", "2026-12-18"})
	own := pk("z-own", [2]string{"2026-12-18", "2026-12-18"})
	own.For = []string{"nte"}
	if got := ActiveOn([]*Pack{shared, own}, "2026-12-18"); got.ID != "z-own" {
		t.Errorf("own over shared: %s", got.ID)
	}
	ownWeek := pk("own-week", [2]string{"2026-12-14", "2026-12-20"})
	ownWeek.For = []string{"nte"}
	if got := ActiveOn([]*Pack{ownWeek, shared}, "2026-12-18"); got.ID != "a-shared" {
		t.Errorf("shorter first: %s", got.ID)
	}

	up := Upcoming(packs, "2026-12-19")
	if len(up) != 2 || up[0].ID != "week" || up[1].ID != "xmas" {
		t.Errorf("upcoming: %v %v", up[0].ID, up)
	}
}

func TestForPage(t *testing.T) {
	p, err := Load(goodFS(nil), "doomsday")
	if err != nil {
		t.Fatal(err)
	}
	all := ForPage(p, "orbit", AllParts, "/api/v1/event-themes/files/")
	if all.Colors == nil || all.Crest != "/api/v1/event-themes/files/doomsday/"+p.Hash+"/logo.svg" || all.Font == "" || all.Particles == nil || all.Wordmark == "" {
		t.Errorf("orbit: %+v", all)
	}
	if all.Particles.Count != 30 || all.Particles.Size != [2]int{12, 28} || len(all.Particles.Pictures) != 2 {
		t.Errorf("particles: %+v", all.Particles)
	}
	nte := ForPage(p, "nte", []string{PartCrest}, "/x/")
	if nte.Colors != nil || nte.Particles != nil || nte.Wordmark != "" || nte.Crest == "" || nte.Banner["pt"] == "" {
		t.Errorf("nte takes only crest and banner: %+v", nte)
	}
}

func TestTakesWhenMadeFor(t *testing.T) {
	shared := &Pack{}
	if got := shared.Takes("nte", []string{PartCrest}); strings.Join(got, ",") != "crest" {
		t.Errorf("shared, no apps entry: the default, got %v", got)
	}
	own := &Pack{For: []string{"nte"}}
	if got := own.Takes("nte", []string{PartCrest}); len(got) != len(AllParts) {
		t.Errorf("made for nte, no apps entry: every part, got %v", got)
	}
	listed := &Pack{For: []string{"nte"}, Apps: map[string][]string{"nte": {PartBanner}}}
	if got := listed.Takes("nte", []string{PartCrest}); strings.Join(got, ",") != "banner" {
		t.Errorf("made for nte with an apps entry: that list, got %v", got)
	}
}

func TestIsFor(t *testing.T) {
	p, err := Load(goodFS(nil), "doomsday")
	if err != nil {
		t.Fatal(err)
	}
	if !p.IsFor("orbit") || !p.IsFor("nte") {
		t.Error("without for: every app")
	}
	p, err = Load(goodFS(func(m map[string]any) { m["for"] = []any{"nte"} }), "doomsday")
	if err != nil {
		t.Fatal(err)
	}
	if p.IsFor("orbit") || !p.IsFor("nte") {
		t.Errorf("for nte only: %v", p.For)
	}
	for _, bad := range [][]any{{"Orbit"}, {"nte", "nte"}} {
		if _, err := Load(goodFS(func(m map[string]any) { m["for"] = bad }), "doomsday"); err == nil {
			t.Errorf("for %v: no problem reported", bad)
		}
	}
}

func TestNoneHidesMarkOrName(t *testing.T) {
	p, err := Load(goodFS(func(m map[string]any) { look(m)["crest"] = "none" }), "doomsday")
	if err != nil {
		t.Fatalf(`crest "none": %v`, err)
	}
	if _, ok := p.Files["none"]; ok {
		t.Error(`"none" is not a file`)
	}
	pp := ForPage(p, "orbit", AllParts, "/f/")
	if !pp.NoCrest || pp.Crest != "" || pp.NoWordmark || pp.Wordmark == "" {
		t.Errorf("page: crest %q no %v, wordmark %q no %v", pp.Crest, pp.NoCrest, pp.Wordmark, pp.NoWordmark)
	}
	if pp := ForPage(p, "nte", AllParts, "/f/"); !pp.NoCrest {
		t.Error("nte takes the crest: hidden too")
	}

	p, err = Load(goodFS(func(m map[string]any) { look(m)["wordmark"] = "none" }), "doomsday")
	if err != nil {
		t.Fatalf(`wordmark "none": %v`, err)
	}
	if pp := ForPage(p, "orbit", AllParts, "/f/"); !pp.NoWordmark || pp.Wordmark != "" || pp.NoCrest {
		t.Errorf("page: %+v", pp)
	}
	// nte's apps entry leaves the wordmark out: nothing hidden there.
	if pp := ForPage(p, "nte", AllParts, "/f/"); pp.NoWordmark {
		t.Error("a part the app doesn't take hides nothing")
	}

	_, err = Load(goodFS(func(m map[string]any) { look(m)["crest"] = "none"; look(m)["wordmark"] = "none" }), "doomsday")
	if err == nil || !strings.Contains(err.Error(), "can't both be") {
		t.Errorf("both none: %v", err)
	}
	_, err = Load(goodFS(func(m map[string]any) { look(m)["tile"] = "none" }), "doomsday")
	if err == nil || !strings.Contains(err.Error(), "look.tile") {
		t.Errorf(`tile "none" is a file name, and there's none: %v`, err)
	}
}

func TestSchedule(t *testing.T) {
	w := func(from, to string) []Window { return []Window{{From: from, To: to}} }
	fest := &Pack{ID: "fest", Days: w("2026-12-01", "2026-12-07")}
	premiere := &Pack{ID: "premiere", Days: w("2026-12-03", "2026-12-03")}
	nteOwn := &Pack{ID: "z-nte", For: []string{"nte"}, Days: w("2026-12-05", "2026-12-05")}
	orbitA := &Pack{ID: "a", For: []string{"orbit"}, Days: w("2026-12-20", "2026-12-21")}
	orbitB := &Pack{ID: "b", For: []string{"orbit"}, Days: w("2026-12-20", "2026-12-21")}
	later := &Pack{ID: "later", For: []string{"orbit"}, Days: w("2026-12-21", "2026-12-22")}
	packs := []*Pack{fest, premiere, nteOwn, orbitA, orbitB, later}

	got := Schedule(packs, "orbit")
	want := []Run{
		{From: "2026-12-01", To: "2026-12-02", Shown: "fest"},
		{From: "2026-12-03", To: "2026-12-03", Shown: "premiere", Hidden: []string{"fest"}, By: ByShorter},
		{From: "2026-12-04", To: "2026-12-07", Shown: "fest"},
		{From: "2026-12-20", To: "2026-12-20", Shown: "a", Hidden: []string{"b"}, By: ByName, Clash: true},
		{From: "2026-12-21", To: "2026-12-21", Shown: "later", Hidden: []string{"a", "b"}, By: ByLater, Clash: true},
		{From: "2026-12-22", To: "2026-12-22", Shown: "later"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("orbit:\n got %+v\nwant %+v", got, want)
	}

	got = Schedule(packs, "nte")
	want = []Run{
		{From: "2026-12-01", To: "2026-12-02", Shown: "fest"},
		{From: "2026-12-03", To: "2026-12-03", Shown: "premiere", Hidden: []string{"fest"}, By: ByShorter},
		{From: "2026-12-04", To: "2026-12-04", Shown: "fest"},
		{From: "2026-12-05", To: "2026-12-05", Shown: "z-nte", Hidden: []string{"fest"}, By: ByShorter},
		{From: "2026-12-06", To: "2026-12-07", Shown: "fest"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("nte:\n got %+v\nwant %+v", got, want)
	}

	// The same length: the app's own pack over a shared one.
	shared := &Pack{ID: "a-shared", Days: w("2026-12-05", "2026-12-05")}
	if got := Schedule([]*Pack{shared, nteOwn}, "nte"); len(got) != 1 || got[0].Shown != "z-nte" || got[0].By != ByOwn || got[0].Clash {
		t.Errorf("own over shared: %+v", got)
	}
	if got := Schedule(nil, "nte"); got != nil {
		t.Errorf("no packs: %+v", got)
	}
}

// TestSecret: a pack may carry a secret word (letters and digits); with one
// it needs no days; two packs one app would both see can't share a word;
// BySecret finds the pack by the word as typed.
func TestSecret(t *testing.T) {
	// A word, and no days: fine.
	p, err := Load(goodFS(func(m map[string]any) { m["secret"] = "frieren"; delete(m, "days") }), "doomsday")
	if err != nil {
		t.Fatalf("secret-only pack: %v", err)
	}
	if p.Secret != "frieren" || p.Days == nil || len(p.Days) != 0 {
		t.Errorf("pack: secret %q days %#v", p.Secret, p.Days)
	}
	// No word and no days: refused, saying either will do.
	_, err = Load(goodFS(func(m map[string]any) { delete(m, "days") }), "doomsday")
	if err == nil || !strings.Contains(err.Error(), "or a secret word") {
		t.Errorf("no days, no word: %v", err)
	}
	for _, bad := range []string{"ab", "Frieren", "frie ren", "frieren!", strings.Repeat("a", 25)} {
		_, err := Load(goodFS(func(m map[string]any) { m["secret"] = bad }), "doomsday")
		if err == nil || !strings.Contains(err.Error(), "secret:") {
			t.Errorf("secret %q: %v", bad, err)
		}
	}

	// Two packs, one word: refused only when an app would see both.
	pack := func(forApps []any) []byte {
		return manifestJSON(func(m map[string]any) {
			m["secret"] = "frieren"
			delete(m, "days")
			delete(m, "apps")
			m["look"] = map[string]any{"scheme": "dark", "colors": map[string]any{"bg": "#000", "card": "#111", "text": "#fff", "accent": "#f80"}}
			if forApps != nil {
				m["for"] = forApps
			}
		})
	}
	both := fstest.MapFS{
		"frieren-nte/theme.json":   {Data: pack([]any{"nte"})},
		"frieren-orbit/theme.json": {Data: pack([]any{"orbit"})},
	}
	packs, broken, _ := LoadAll(both)
	if len(packs) != 2 || len(broken) != 0 {
		t.Errorf("one word, one pack per app: %d good, %+v", len(packs), broken)
	}
	both["frieren-all/theme.json"] = &fstest.MapFile{Data: pack(nil)}
	packs, broken, _ = LoadAll(both)
	if len(packs) != 1 || packs[0].ID != "frieren-all" || len(broken) != 2 || !strings.Contains(broken[0].Problems[0], "frieren-all") {
		t.Errorf("a pack for every app (first by folder) takes the word from both: %d good, %+v", len(packs), broken)
	}

	// Found by the word as typed; another app's pack, a wrong word: nil.
	packs, _, _ = LoadAll(fstest.MapFS{"frieren-nte/theme.json": both["frieren-nte/theme.json"], "frieren-orbit/theme.json": both["frieren-orbit/theme.json"]})
	if got := BySecret(packs, "orbit", "  FRIEREN "); got == nil || got.ID != "frieren-orbit" {
		t.Errorf("orbit, FRIEREN: %+v", got)
	}
	if BySecret(packs, "lb", "frieren") != nil || BySecret(packs, "orbit", "himmel") != nil || BySecret(packs, "orbit", "") != nil {
		t.Error("BySecret matched what it shouldn't")
	}
}
