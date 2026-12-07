import { defineStore } from 'pinia'
import { currentLocale } from '@/i18n'
import { api } from '@/lib/api'
import { mediaPrefs } from '@/lib/media'
import { applyMotion, lookChange, themeSweep } from '@/lib/motion'

// daynight: light by day, dark by night, at the person's times (this device's clock).
export type Theme = 'light' | 'dark' | 'system' | 'daynight'
export type TimeFormat = '24h' | '12h'
// How pages are edited: visually (blocks) or as Markdown source.
export type PageEditorMode = 'visual' | 'markdown'
// Editors that may keep their own look whatever Orbit's theme.
export type EditorKind = 'sheets' | 'diagrams' | 'whiteboards'
export type EditorTheme = 'follow' | 'light' | 'dark'
type EditorThemes = Partial<Record<EditorKind, 'light' | 'dark'>>

function readEditorThemes(): EditorThemes {
  try {
    return JSON.parse(localStorage.getItem('orbit_editor_themes') || '{}') as EditorThemes
  } catch {
    return {}
  }
}

interface ServerPrefs {
  timezone: string
  theme: Theme
  accent_color: string
  week_start?: 0 | 1
  time_format?: TimeFormat
  device_tz?: string
  locale?: string
  page_editor?: PageEditorMode
  dev_theme?: string // "" = as the instance | none | a developer theme id
  day_from?: string // daynight theme: light from (HH:MM)
  night_from?: string // and dark from
  holiday_theme?: string // "" = as the instance | off | auto | a holiday
  season_theme?: string // "" = as the instance | off | auto | a season
  event_themes?: string // "" = on (the default) | off
  event_theme_preview?: string // the owner's preview of a pack (its id) | ""
  event_theme_secret?: string // the pack they turned on with its secret word | ""
  remote_images?: 'ask' | 'always'
  sketch_colors?: string[] // their own palette in Quick Draw
  editor_themes?: EditorThemes
  calendar_colors?: Record<string, string>
  task_views?: Record<string, TaskView> // how each task list is shown (absent: list)
  calendar_hidden?: Record<string, string[]> // per calendar ("all" or a workspace id): keys kept out of view
  focus_lengths?: number[] // own focus timer lengths, minutes
  holiday_effects?: boolean // a holiday theme's falling snow, bats, confetti…
  glass?: number // liquid glass: 0 (solid) to 100
  animations?: boolean // the app's motion (off = still)
  background?: Backdrop // what's behind the page
}

// How a task list is shown: Tasks' views.
export type TaskView = 'list' | 'board' | 'timeline'

// What's behind the page (styles/backdrop.css): the plain ground, a glow of
// the accent's colours, the glow with a dot grid or a line grid, or an
// aurora. Each person's own.
export const BACKDROPS = ['plain', 'glow', 'dots', 'grid', 'aurora'] as const
export type Backdrop = (typeof BACKDROPS)[number]
const asBackdrop = (v: unknown): Backdrop => (BACKDROPS.includes(v as Backdrop) ? (v as Backdrop) : 'plain')
// The scheme of the event theme on now, if any: set by the event theme
// store (a function here, so prefs needn't import it: no store cycle).
let eventSchemeOf: () => 'dark' | 'light' | null = () => null
export function setEventScheme(f: () => 'dark' | 'light' | null) {
  eventSchemeOf = f
}
function eventScheme() {
  return eventSchemeOf()
}

function applyBackdrop(b: Backdrop) {
  const root = document.documentElement
  if (b === 'plain') delete root.dataset.bg
  else root.dataset.bg = b
}

// Liquid glass on <html>: the class, and how liquid as --glass (0–1).
function applyGlass(level: number) {
  const root = document.documentElement
  root.classList.toggle('glass', level > 0)
  if (level > 0) root.style.setProperty('--glass', String(level / 100))
  else root.style.removeProperty('--glass')
}
let glassTimer = 0
function readGlass(): number {
  const n = Number(localStorage.getItem('orbit_glass') ?? 0)
  return Number.isFinite(n) ? Math.min(100, Math.max(0, Math.round(n))) : 0
}

function browserTZ(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || ''
  } catch {
    return ''
  }
}

// The default first day of the week and clock for this browser's language.
function localeDefaults(): { weekStart: 0 | 1; timeFormat: TimeFormat } {
  const lang = navigator.language || 'en'
  const us = /^en-(US|CA)|^pt-BR/.test(lang)
  return { weekStart: us ? 0 : 1, timeFormat: /^en-(US|CA|AU)/.test(lang) ? '12h' : '24h' }
}

// Push the per-user accent into the branding store and repaint. Lazy import
// avoids a store cycle (branding never imports prefs).
function pushAccent(color: string) {
  void import('@/stores/branding').then((m) => {
    const b = m.useBrandingStore()
    b.userAccentColor = color
    b.applyAccent()
  })
}

// Push this person's developer theme into the branding store and repaint
// (cached for the first paint; cleared at sign-out).
function pushDevTheme(choice: string) {
  if (choice) localStorage.setItem('orbit_dev_theme', choice)
  else localStorage.removeItem('orbit_dev_theme')
  void import('@/stores/branding').then((m) => {
    const b = m.useBrandingStore()
    b.userDevTheme = choice
    b.applyAccent()
    b.applyFavicon()
  })
}

// Push this person's holiday and season themes into the branding store (the
// holiday store follows; cached for the first paint; cleared at sign-out).
function pushHolidays(holiday: string, season: string) {
  for (const [k, v] of [['orbit_holiday_theme', holiday], ['orbit_season_theme', season]] as const) {
    if (v) localStorage.setItem(k, v)
    else localStorage.removeItem(k)
  }
  void import('@/stores/branding').then((m) => {
    const b = m.useBrandingStore()
    b.userHolidayTheme = holiday
    b.userSeasonTheme = season
  })
}

// isNight: is it dark time now, between nightFrom and dayFrom (either may be
// the earlier; the night runs over midnight when dayFrom comes first).
export function isNight(now: Date, dayFrom: string, nightFrom: string): boolean {
  const min = (hm: string) => {
    const [h, m] = hm.split(':').map(Number)
    return (h || 0) * 60 + (m || 0)
  }
  const t = now.getHours() * 60 + now.getMinutes()
  const day = min(dayFrom)
  const night = min(nightFrom)
  if (day === night) return false
  return day < night ? t < day || t >= night : t >= night && t < day
}

// Per-user UI preferences. Backed by the server (UserPrefs) so they follow the
// user across devices; localStorage is a cache for instant first paint.
export const usePrefsStore = defineStore('prefs', {
  state: () => ({
    theme: (localStorage.getItem('orbit_theme') as Theme) || 'system',
    // With the daynight theme: when light and dark begin (HH:MM).
    dayFrom: localStorage.getItem('orbit_day_from') || '07:00',
    nightFrom: localStorage.getItem('orbit_night_from') || '20:00',
    // "local" = use the device/browser timezone (the default).
    timezone: localStorage.getItem('orbit_timezone') || 'local',
    // Personal accent override ("" = follow the org accent).
    accentColor: localStorage.getItem('orbit_accent') || '',
    sketchColors: [] as string[],
    editorThemes: readEditorThemes(),
    // Own colours for calendars (a workspace id, list:<id>, sub:<id>, holidays).
    calendarColors: {} as Record<string, string>,
    // How each task list is shown (a list id, or a smart list's key); absent: list.
    taskViews: {} as Record<string, TaskView>,
    // Calendars kept out of view, per calendar ("all" = of all workspaces,
    // else a workspace id): a workspace id, events:<ws>, list:<id>, sub:<id>, holidays.
    calendarHidden: {} as Record<string, string[]>,
    // Own lengths for the focus timer (minutes), besides 15, 25 and 50.
    focusLengths: [] as number[],
    // A holiday theme's falling snow, bats, confetti… (the theme is the owner's).
    holidayEffects: true,
    // Liquid glass: how much the sidebar, bars, windows and menus are glass
    // (0 = solid, the default; to 100).
    glass: readGlass(),
    background: asBackdrop(localStorage.getItem('orbit_background')),
    // The app's motion: switching theme, opening pages, finishing a task…
    animations: localStorage.getItem('orbit_animations') !== '0',
    weekStart: (Number(localStorage.getItem('orbit_week_start') ?? localeDefaults().weekStart) === 0 ? 0 : 1) as 0 | 1,
    timeFormat: ((localStorage.getItem('orbit_time_format') as TimeFormat) || localeDefaults().timeFormat) as TimeFormat,
    pageEditor: (localStorage.getItem('orbit_page_editor') === 'markdown' ? 'markdown' : 'visual') as PageEditorMode,
    // Own developer theme ("" = as the instance), when the owner allows it.
    devTheme: localStorage.getItem('orbit_dev_theme') || '',
    // Own holiday and season themes ("" = as the instance), when allowed.
    holidayTheme: localStorage.getItem('orbit_holiday_theme') || '',
    seasonTheme: localStorage.getItem('orbit_season_theme') || '',
    // Event themes (from the theme shelf): on their days, unless turned
    // off; the owner may preview one whatever its days.
    eventThemes: localStorage.getItem('orbit_event_themes') === 'off' ? 'off' : '',
    eventThemePreview: localStorage.getItem('orbit_event_preview') || '',
    eventThemeSecret: localStorage.getItem('orbit_event_secret') || '',
    // Images from other sites in pages: after a click (ask) or at once.
    remoteImages: (localStorage.getItem('orbit_remote_images') === 'always' ? 'always' : 'ask') as 'ask' | 'always',
  }),
  actions: {
    isDark(): boolean {
      // An event theme is one look: its own dark or light while it's on.
      const ev = eventScheme()
      if (ev) return ev === 'dark'
      if (this.theme === 'dark') return true
      if (this.theme === 'light') return false
      if (this.theme === 'daynight') return isNight(new Date(), this.dayFrom, this.nightFrom)
      return window.matchMedia('(prefers-color-scheme: dark)').matches
    },
    // Each minute (the app's clock): with the daynight theme, day turns to
    // night (and back) on its own — with the same sweep as a click.
    tickTheme() {
      if (this.theme !== 'daynight') return
      const dark = this.isDark()
      if (dark === document.documentElement.classList.contains('dark')) return
      themeSweep(async () => {
        this.applyTheme()
        await import('@/stores/branding')
      })
    },
    async setDayNight(dayFrom: string, nightFrom: string) {
      this.dayFrom = dayFrom
      this.nightFrom = nightFrom
      localStorage.setItem('orbit_day_from', dayFrom)
      localStorage.setItem('orbit_night_from', nightFrom)
      this.tickTheme()
      await this.persist({ day_from: dayFrom, night_from: nightFrom })
    },
    applyTheme() {
      document.documentElement.classList.toggle('dark', this.isDark())
      document.querySelector('meta[name="color-scheme"]')?.setAttribute('content', this.isDark() ? 'dark' : 'light')
      applyGlass(this.glass)
      applyBackdrop(this.background)
      applyMotion(this.animations)
      // Re-resolve accent + favicon (the manifest background follows light/dark).
      // Lazy import avoids a store cycle and tolerates branding not yet loaded.
      void import('@/stores/branding').then((m) => {
        const b = m.useBrandingStore()
        b.applyAccent()
        b.applyFavicon()
      })
    },

    // Apply server values without writing back (used on login/restore).
    hydrateFromServer(p: ServerPrefs) {
      this.theme = p.theme
      this.timezone = p.timezone
      this.accentColor = p.accent_color || ''
      this.weekStart = p.week_start === 0 ? 0 : 1
      this.timeFormat = p.time_format === '12h' ? '12h' : '24h'
      this.pageEditor = p.page_editor === 'markdown' ? 'markdown' : 'visual'
      localStorage.setItem('orbit_page_editor', this.pageEditor)
      localStorage.setItem('orbit_week_start', String(this.weekStart))
      localStorage.setItem('orbit_time_format', this.timeFormat)
      localStorage.setItem('orbit_theme', p.theme)
      this.dayFrom = p.day_from || '07:00'
      this.nightFrom = p.night_from || '20:00'
      localStorage.setItem('orbit_day_from', this.dayFrom)
      localStorage.setItem('orbit_night_from', this.nightFrom)
      localStorage.setItem('orbit_timezone', p.timezone)
      localStorage.setItem('orbit_accent', this.accentColor)
      pushAccent(this.accentColor)
      this.devTheme = p.dev_theme || ''
      pushDevTheme(this.devTheme)
      this.holidayTheme = p.holiday_theme || ''
      this.seasonTheme = p.season_theme || ''
      pushHolidays(this.holidayTheme, this.seasonTheme)
      this.eventThemes = p.event_themes === 'off' ? 'off' : ''
      this.eventThemePreview = p.event_theme_preview || ''
      this.eventThemeSecret = p.event_theme_secret || ''
      localStorage.setItem('orbit_event_themes', this.eventThemes)
      localStorage.setItem('orbit_event_preview', this.eventThemePreview)
      localStorage.setItem('orbit_event_secret', this.eventThemeSecret)
      this.remoteImages = p.remote_images === 'always' ? 'always' : 'ask'
      this.sketchColors = p.sketch_colors ?? []
      this.editorThemes = p.editor_themes ?? {}
      this.calendarColors = p.calendar_colors ?? {}
      this.taskViews = p.task_views ?? {}
      this.calendarHidden = p.calendar_hidden ?? {}
      // Kept in this browser before (one device only): moved to the account once.
      try {
        const local = localStorage.getItem('orbit_cal_hidden')
        if (local) {
          if (!Object.keys(this.calendarHidden).length) {
            const old = JSON.parse(local) as Record<string, unknown>
            const moved: Record<string, string[]> = {}
            for (const [scope, keys] of Object.entries(old)) {
              if (Array.isArray(keys) && keys.length) moved[scope] = keys.filter((k): k is string => typeof k === 'string' && !!k)
            }
            if (Object.keys(moved).length) {
              this.calendarHidden = moved
              void this.persist({ calendar_hidden: moved })
            }
          }
          localStorage.removeItem('orbit_cal_hidden')
        }
      } catch {
        /* private mode, or not JSON */
      }
      this.focusLengths = p.focus_lengths ?? []
      this.holidayEffects = p.holiday_effects !== false
      this.glass = Math.min(100, Math.max(0, Math.round(p.glass ?? 0)))
      localStorage.setItem('orbit_glass', String(this.glass))
      this.animations = p.animations !== false
      localStorage.setItem('orbit_animations', this.animations ? '1' : '0')
      this.background = asBackdrop(p.background)
      localStorage.setItem('orbit_background', this.background)
      localStorage.setItem('orbit_editor_themes', JSON.stringify(this.editorThemes))
      mediaPrefs.remoteImages = this.remoteImages
      localStorage.setItem('orbit_remote_images', this.remoteImages)
      this.applyTheme()
      // Reminders need the zone this browser is in (while the setting is "local").
      const tz = browserTZ()
      if (tz && tz !== p.device_tz) void this.persist({ device_tz: tz })
      // The server words push notifications in the language last used here.
      const lang = currentLocale()
      if (lang !== p.locale) void this.persist({ locale: lang })
    },

    async setTheme(t: Theme) {
      const wasDark = this.isDark()
      this.theme = t
      localStorage.setItem('orbit_theme', t)
      if (wasDark === this.isDark()) this.applyTheme()
      // Light ↔ dark sweeps in; the accent and favicon settle before the
      // new look is captured.
      else
        themeSweep(async () => {
          this.applyTheme()
          await import('@/stores/branding')
        })
      await this.persist({ theme: t })
    },
    async setTimezone(tz: string) {
      this.timezone = tz
      localStorage.setItem('orbit_timezone', tz)
      await this.persist({ timezone: tz })
    },
    async setWeekStart(v: 0 | 1) {
      this.weekStart = v
      localStorage.setItem('orbit_week_start', String(v))
      await this.persist({ week_start: v })
    },
    async setPageEditor(v: PageEditorMode) {
      this.pageEditor = v
      localStorage.setItem('orbit_page_editor', v)
      await this.persist({ page_editor: v })
    },
    async setTimeFormat(v: TimeFormat) {
      this.timeFormat = v
      localStorage.setItem('orbit_time_format', v)
      await this.persist({ time_format: v })
    },
    async setRemoteImages(v: 'ask' | 'always') {
      this.remoteImages = v
      mediaPrefs.remoteImages = v
      localStorage.setItem('orbit_remote_images', v)
      await this.persist({ remote_images: v })
    },
    // Pick this person's developer theme ("" = as the instance, "none").
    // A new look sweeps in, as light ↔ dark does (lookChange).
    async setDevTheme(choice: string) {
      lookChange(() => {
        this.devTheme = choice
        pushDevTheme(choice)
      })
      await this.persist({ dev_theme: choice })
    },
    // Pick this person's holiday or season theme ("" = as the instance).
    async setHolidayTheme(choice: string) {
      lookChange(() => {
        this.holidayTheme = choice
        pushHolidays(choice, this.seasonTheme)
      })
      await this.persist({ holiday_theme: choice })
    },
    async setSeasonTheme(choice: string) {
      lookChange(() => {
        this.seasonTheme = choice
        pushHolidays(this.holidayTheme, choice)
      })
      await this.persist({ season_theme: choice })
    },
    // Event themes on their days ("") or never ("off"), for this person.
    async setEventThemes(v: '' | 'off') {
      lookChange(() => {
        this.eventThemes = v
      })
      localStorage.setItem('orbit_event_themes', v)
      await this.persist({ event_themes: v })
    },
    // The owner's preview of a pack ("" = none), whatever its days.
    async setEventThemePreview(id: string) {
      lookChange(() => {
        this.eventThemePreview = id
      })
      localStorage.setItem('orbit_event_preview', id)
      await this.persist({ event_theme_preview: id })
    },
    // The pack turned on with its secret word (set when the server accepts
    // the word; turned off here, "").
    setEventThemeSecret(id: string) {
      lookChange(() => {
        this.eventThemeSecret = id
      })
      localStorage.setItem('orbit_event_secret', id)
    },
    async clearEventThemeSecret() {
      this.setEventThemeSecret('')
      await this.persist({ event_theme_secret: '' })
    },
    // An editor's look: as Orbit's, or always light / dark.
    editorTheme(kind: EditorKind): EditorTheme {
      return this.editorThemes[kind] ?? 'follow'
    },
    // editorDark: is this editor shown dark now?
    editorDark(kind: EditorKind): boolean {
      const own = this.editorThemes[kind]
      return own ? own === 'dark' : document.documentElement.classList.contains('dark')
    },
    // editorClass: the class that keeps an editor in its own look ('' = Orbit's).
    editorClass(kind: EditorKind): string {
      const own = this.editorThemes[kind]
      return own ? `theme-${own}` : ''
    },
    async setEditorTheme(kind: EditorKind, v: EditorTheme) {
      const next = { ...this.editorThemes }
      if (v === 'follow') delete next[kind]
      else next[kind] = v
      this.editorThemes = next
      localStorage.setItem('orbit_editor_themes', JSON.stringify(next))
      await this.persist({ editor_themes: { [kind]: v } as any })
    },
    // How a task list is shown, kept on the account (list: forgotten).
    async setTaskView(key: string, v: TaskView) {
      if ((this.taskViews[key] ?? 'list') === v) return
      const next = { ...this.taskViews }
      if (v === 'list') delete next[key]
      else next[key] = v
      this.taskViews = next
      await this.persist({ task_views: { [key]: v } }).catch(() => {})
    },
    // A calendar's colour for this person ("" = the calendar's own again).
    async setCalendarColor(key: string, color: string) {
      const next = { ...this.calendarColors }
      if (color) next[key] = color
      else delete next[key]
      this.calendarColors = next
      await this.persist({ calendar_colors: { [key]: color } })
    },
    // Which calendars stay out of view in one calendar ("all" or a workspace id).
    async setCalendarHidden(scope: string, keys: string[]) {
      const next = { ...this.calendarHidden }
      if (keys.length) next[scope] = keys
      else delete next[scope]
      this.calendarHidden = next
      await this.persist({ calendar_hidden: { [scope]: keys } })
    },
    // Their own lengths for the focus timer.
    async setHolidayEffects(on: boolean) {
      this.holidayEffects = on
      await this.persist({ holiday_effects: on })
    },
    // Liquid glass, 0–100: shown as it moves, saved once it rests.
    setGlass(level: number) {
      this.glass = Math.min(100, Math.max(0, Math.round(level)))
      localStorage.setItem('orbit_glass', String(this.glass))
      applyGlass(this.glass)
      window.clearTimeout(glassTimer)
      glassTimer = window.setTimeout(() => void this.persist({ glass: this.glass }), 400)
    },
    // What's behind the page.
    async setBackground(b: Backdrop) {
      lookChange(() => {
        this.background = asBackdrop(b)
        applyBackdrop(this.background)
      }, { fade: true })
      localStorage.setItem('orbit_background', asBackdrop(b))
      await this.persist({ background: asBackdrop(b) })
    },
    // The app's animations on or off (the system's reduced motion still wins).
    async setAnimations(on: boolean) {
      this.animations = on
      localStorage.setItem('orbit_animations', on ? '1' : '0')
      applyMotion(on)
      await this.persist({ animations: on })
    },
    async setFocusLengths(lengths: number[]) {
      this.focusLengths = lengths
      await this.persist({ focus_lengths: lengths })
    },
    // Their own palette in Quick Draw.
    async setSketchColors(colors: string[]) {
      this.sketchColors = colors
      await this.persist({ sketch_colors: colors })
    },
    // Set ("" clears) the personal accent; repaints immediately + persists.
    async setAccentColor(color: string) {
      lookChange(() => {
        this.accentColor = color
        pushAccent(color)
      }, { fade: true })
      localStorage.setItem('orbit_accent', color)
      await this.persist({ accent_color: color })
    },

    // Push a partial update to the server (best-effort; local state already set).
    async persist(patch: Partial<ServerPrefs>) {
      try {
        await api('/me/prefs', { method: 'PUT', body: JSON.stringify(patch) })
      } catch {
        /* offline / not yet authed — local cache still applies */
      }
    },
  },
})
