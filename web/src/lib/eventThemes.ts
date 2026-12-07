// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.
//
// Event themes on the page: the packs the app's server keeps from the theme
// shelf (GET …/event-themes), already cut to the parts this app takes, with
// their files as addresses on the app. Which one is on is decided here, in
// the person's own time zone, by the same rule as the server's
// themepack.ActiveOn.

export interface EventWindow {
  from: string // 2026-12-18
  to: string
}

export interface EventColors {
  bg: string
  side?: string
  card: string
  field?: string
  text: string
  muted?: string
  faint?: string
  accent: string
  onAccent?: string
  accent2?: string
  accent3?: string
  late?: string
}

export interface EventParticles {
  kind: 'fall' | 'rise'
  pictures: string[]
  count: number
  size: [number, number]
  seconds: [number, number]
  spin: boolean
}

export interface EventPack {
  id: string
  name: string
  hash: string
  days: EventWindow[]
  scheme: 'dark' | 'light'
  /** Made for these apps (this one among them); absent: every app. */
  for?: string[]
  banner?: Record<string, string>
  colors?: EventColors
  font?: string
  background?: string
  crest?: string
  /** look.crest "none": the app's mark is hidden while the pack is on. */
  noCrest?: boolean
  wordmark?: string
  /** look.wordmark "none": the app's name is hidden while the pack is on. */
  noWordmark?: boolean
  tile?: string
  particles?: EventParticles
}

/** The person's own day, as 2026-12-18. */
export function localDate(d: Date = new Date()): string {
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

function length(w: EventWindow): number {
  const a = Date.parse(w.from + 'T00:00:00Z')
  const b = Date.parse(w.to + 'T00:00:00Z')
  return Number.isFinite(a) && Number.isFinite(b) ? Math.round((b - a) / 864e5) + 1 : Infinity
}

/** Whether pack p's window w wins over best's (activeOn). */
function beats(p: EventPack, w: EventWindow, best: EventPack, bestW: EventWindow): boolean {
  if (length(w) !== length(bestW)) return length(w) < length(bestW)
  const own = !!p.for?.length
  if (own !== !!best.for?.length) return own
  if (w.from !== bestW.from) return w.from > bestW.from
  return p.id < best.id
}

/** The pack that's on for date, or null: the shortest window wins, then a
 *  pack made for this app over one for every app, then the one that
 *  started later, then the lower id. */
export function activeOn(packs: EventPack[], date: string): EventPack | null {
  let best: EventPack | null = null
  let bestW: EventWindow | null = null
  for (const p of packs) {
    for (const w of p.days) {
      if (w.from > date || w.to < date) continue
      if (!best || !bestW || beats(p, w, best, bestW)) {
        best = p
        bestW = w
      }
    }
  }
  return best
}

/** The banner line in the person's language, else English, else any. */
export function bannerFor(p: EventPack, lang: string): string {
  const b = p.banner ?? {}
  return b[lang.slice(0, 2)] ?? b.en ?? Object.values(b)[0] ?? ''
}

/** "18 Dec" or "18–19 Dec" or "30 Dec – 2 Jan", for the owner's card. */
export function windowLabel(w: EventWindow, locale: string): string {
  const d = (s: string) => new Date(s + 'T12:00:00')
  const short = new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'short' })
  if (w.from === w.to) return short.format(d(w.from))
  return short.formatRange(d(w.from), d(w.to))
}
