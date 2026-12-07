import { defineStore } from 'pinia'
import { useBrandingStore } from '@/stores/branding'
import { cssVars, resolveHoliday, type Holiday, type Look, type Mode } from '@/lib/holidayThemes'
import { resolveSeason, type Season } from '@/lib/seasonThemes'
import { useEventThemeStore } from '@/stores/eventTheme'
import type { EventPack } from '@/lib/eventThemes'
import { eventParticles } from '@/lib/eventLook'
import type { Particles } from '@/lib/holidayThemes'

// The custom properties apply() set last, removed before the next.
let applied: string[] = []

// An event theme's background picture and font (html.event-theme,
// .event-bg, .event-font; styles/holiday.css): set, or taken off with null.
let eventFont: FontFace | null = null
let eventFontSrc = ''
function applyEvent(p: EventPack | null) {
  const root = document.documentElement
  root.classList.toggle('event-theme', !!p)
  root.classList.toggle('event-bg', !!p?.background)
  if (p?.background) root.style.setProperty('--event-bg', `url("${p.background}")`)
  else root.style.removeProperty('--event-bg')
  const font = p?.font ?? ''
  if (eventFont && eventFontSrc !== font) {
    document.fonts.delete(eventFont)
    eventFont = null
  }
  root.classList.toggle('event-font', !!font)
  if (font && !eventFont) {
    const f = new FontFace('OrbitEventFont', `url("${font}") format("woff2")`, { display: 'swap' })
    eventFont = f
    eventFontSrc = font
    document.fonts.add(f)
    void f.load().catch(() => root.classList.remove('event-font'))
  }
}

// Holiday and season themes: which one shows — the owner's settings (or this
// person's own, when the owner lets each choose): off, auto (the one whose
// days today is in) or one of them now — and its colours
// as --h-* on <html>, in light or dark (styles/holiday.css: the sidebar, the
// main column and every window). A holiday in its days wins over the season;
// only a holiday has its mark, countdown and capture line; both hang
// things on Home and dress a card's corner. `now`
// ticks every minute (the shell), so a theme starts and ends, and New Year's
// hours count down.
export const useHolidayStore = defineStore('holiday', {
  state: () => ({ now: new Date() }),
  getters: {
    active(): Holiday | null {
      const b = useBrandingStore()
      if (b.impersonating) return null // the impersonation theme instead
      if (useEventThemeStore().active) return null // an event theme sets holidays aside
      const set = b.effectiveHolidayTheme
      return set === 'off' ? null : resolveHoliday(set, this.now)
    },
    // The season, while no holiday shows.
    season(): Season | null {
      if (this.active) return null
      const b = useBrandingStore()
      if (b.impersonating) return null
      if (useEventThemeStore().active) return null // an event theme sets seasons aside
      const set = b.effectiveSeasonTheme
      return set === 'off' ? null : resolveSeason(set, this.now)
    },
    // The event theme that's on (from the theme shelf), if any.
    event(): Look | null {
      return useEventThemeStore().look
    },
    // What colours the app now: an event theme (when it brings colours;
    // while one is on, holidays and seasons are set aside either way), else
    // the holiday, else the season.
    look(): Look | null {
      if (useEventThemeStore().active) return this.event
      return this.active ?? this.season
    },
    // What falls now: an event theme's pictures (whether or not it brings
    // colours), else the look's.
    particles(): Particles | null {
      const ev = useEventThemeStore().active
      const p = ev ? eventParticles(ev) : (this.look?.particles ?? null)
      return p && p.count > 0 ? p : null
    },
    // The look's picture behind the page, for this mode (a holiday's, e.g.
    // Christmas); an event theme's own picture is applyEvent's.
    background(): string {
      if (useEventThemeStore().active) return ''
      return this.look?.art.background?.[this.mode] ?? ''
    },
    mode(): Mode {
      const ev = useEventThemeStore().active
      if (ev?.colors) return ev.scheme // one look: its own dark or light
      return useBrandingStore().dark ? 'dark' : 'light'
    },
  },
  actions: {
    tick() {
      this.now = new Date()
    },
    apply() {
      const root = document.documentElement
      for (const k of applied) root.style.removeProperty(k)
      applied = []
      const h = this.look
      root.classList.toggle('holiday', !!h)
      const ev = useEventThemeStore().active
      applyEvent(ev)
      // No event: the holiday's own picture, if it has one (the same layer:
      // styles/event-theme.css, under a veil of the look's ground).
      if (!ev) {
        const bg = this.background
        root.classList.toggle('event-bg', !!bg)
        if (bg) root.style.setProperty('--event-bg', `url("${bg}")`)
        else root.style.removeProperty('--event-bg')
      }
      if (!h) {
        delete root.dataset.holiday
        return
      }
      root.dataset.holiday = h.id
      const a = h.art
      const vars: Record<string, string> = {
        ...cssVars(h, this.mode),
        '--h-tile-bg': a.tile.background,
        '--h-tile-overlay': a.tile.overlay,
        '--h-tile-icon': a.tileIcon,
        '--h-box-calendar': a.iconBoxes.calendar,
        '--h-box-quickNotes': a.iconBoxes.quickNotes,
        '--h-box-quickDraw': a.iconBoxes.quickDraw,
        '--h-box-myFiles': a.iconBoxes.myFiles,
        '--h-box-workspace': a.iconBoxes.workspace,
        '--h-box-avatar': a.iconBoxes.avatar,
        '--h-done-in': a.done[0],
        '--h-done-out': a.done[1],
        '--h-done-glow': a.done[2],
        '--h-festive': a.festiveBar,
      }
      for (const [k, v] of Object.entries(vars)) {
        root.style.setProperty(k, v)
        applied.push(k)
      }
    },
    // clear takes the theme off (signing out: the sign-in page stays plain).
    clear() {
      const root = document.documentElement
      for (const k of applied) root.style.removeProperty(k)
      applied = []
      root.classList.remove('holiday')
      delete root.dataset.holiday
      applyEvent(null)
    },
  },
})
