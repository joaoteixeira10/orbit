// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.

package themepack

import (
	"slices"
	"sort"
	"time"
)

// ActiveOn is the pack that's on for date ("2006-01-02", the person's own
// day), or nil. When windows overlap, the shortest wins (a one-day event
// beats a week); then a pack made for the app (its "for") over one for
// every app; then the one that started later; then the lower ID. packs are
// the ones for the app already (IsFor). The page does the same with
// web/src/lib/eventThemes.ts (activeOn).
func ActiveOn(packs []*Pack, date string) *Pack {
	var best *Pack
	var bestW Window
	for _, p := range packs {
		for _, w := range p.Days {
			if w.From > date || w.To < date {
				continue
			}
			if best == nil || beats(p, w, best, bestW) {
				best, bestW = p, w
			}
		}
	}
	return best
}

// beats says whether pack p's window w wins over best's bestW (ActiveOn).
func beats(p *Pack, w Window, best *Pack, bestW Window) bool {
	if length(w) != length(bestW) {
		return shorter(w, bestW)
	}
	if own, bestOwn := len(p.For) > 0, len(best.For) > 0; own != bestOwn {
		return own
	}
	if w.From != bestW.From {
		return w.From > bestW.From
	}
	return p.ID < best.ID
}

// Upcoming is the packs with a day from date on, soonest first (by the
// start of their next window): what the owner's card lists.
func Upcoming(packs []*Pack, date string) []*Pack {
	next := map[string]string{}
	var out []*Pack
	for _, p := range packs {
		for _, w := range p.Days {
			if w.To < date {
				continue
			}
			start := max(w.From, date)
			if n, ok := next[p.ID]; !ok || start < n {
				next[p.ID] = start
			}
		}
		if _, ok := next[p.ID]; ok {
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if next[out[i].ID] != next[out[j].ID] {
			return next[out[i].ID] < next[out[j].ID]
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func shorter(a, b Window) bool { return length(a) < length(b) }

func length(w Window) int {
	from, err1 := time.Parse(day, w.From)
	to, err2 := time.Parse(day, w.To)
	if err1 != nil || err2 != nil {
		return 1 << 30
	}
	return int(to.Sub(from).Hours()/24) + 1
}

// Why one pack shows over another on a day (Run.By), in the order ActiveOn
// decides: the shorter window, the pack made for the app, the later start,
// the lower ID.
const (
	ByShorter = "shorter"
	ByOwn     = "own"
	ByLater   = "later"
	ByName    = "name"
)

// Run is a stretch of days on which the same pack shows for an app, with
// the packs also on but hidden, and what put the shown one first.
type Run struct {
	From   string   `json:"from"`
	To     string   `json:"to"`
	Shown  string   `json:"shown"`            // the pack's ID
	Hidden []string `json:"hidden,omitempty"` // also on these days, not shown
	By     string   `json:"by,omitempty"`     // with Hidden: shorter | own | later | name
	// Clash: only the later start or the name decided, so the packs are
	// most likely set up wrong (the same days for the same app by mistake).
	Clash bool `json:"clash,omitempty"`
}

// Schedule is every stretch of days with a pack on for app, in order: the
// shelf's calendar and the owner card's warnings. Only packs for the app
// count (IsFor).
func Schedule(packs []*Pack, app string) []Run {
	type on struct {
		p *Pack
		w Window
	}
	byDate := map[string][]on{}
	for _, p := range packs {
		if !p.IsFor(app) {
			continue
		}
		for _, w := range p.Days {
			from, err1 := time.Parse(day, w.From)
			to, err2 := time.Parse(day, w.To)
			if err1 != nil || err2 != nil || to.Before(from) {
				continue
			}
			for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
				date := d.Format(day)
				list := byDate[date]
				// A pack with two windows over the same day: its better one.
				if i := slices.IndexFunc(list, func(o on) bool { return o.p == p }); i >= 0 {
					if beats(p, w, p, list[i].w) {
						list[i].w = w
					}
					continue
				}
				byDate[date] = append(list, on{p, w})
			}
		}
	}
	dates := make([]string, 0, len(byDate))
	for d := range byDate {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	var out []Run
	for _, date := range dates {
		list := byDate[date]
		sort.SliceStable(list, func(i, j int) bool { return beats(list[i].p, list[i].w, list[j].p, list[j].w) })
		r := Run{From: date, To: date, Shown: list[0].p.ID}
		if len(list) > 1 {
			for _, o := range list[1:] {
				r.Hidden = append(r.Hidden, o.p.ID)
			}
			sort.Strings(r.Hidden)
			r.By = why(list[0].p, list[0].w, list[1].p, list[1].w)
			r.Clash = r.By == ByLater || r.By == ByName
		}
		if n := len(out); n > 0 && nextDay(out[n-1].To) == date && sameRun(out[n-1], r) {
			out[n-1].To = date
			continue
		}
		out = append(out, r)
	}
	return out
}

// why says what put p's window w before q's window v (they're in ActiveOn's
// order already).
func why(p *Pack, w Window, q *Pack, v Window) string {
	switch {
	case length(w) != length(v):
		return ByShorter
	case (len(p.For) > 0) != (len(q.For) > 0):
		return ByOwn
	case w.From != v.From:
		return ByLater
	default:
		return ByName
	}
}

func sameRun(a, b Run) bool {
	return a.Shown == b.Shown && a.By == b.By && slices.Equal(a.Hidden, b.Hidden)
}

func nextDay(date string) string {
	d, err := time.Parse(day, date)
	if err != nil {
		return ""
	}
	return d.AddDate(0, 0, 1).Format(day)
}
