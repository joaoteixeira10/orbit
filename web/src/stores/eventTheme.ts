import { defineStore } from 'pinia'
import { eventThemesApi, type EventEveryone } from '@/api'
import { activeOn, localDate, type EventPack } from '@/lib/eventThemes'
import { eventLook } from '@/lib/eventLook'
import type { Look } from '@/lib/holidayThemes'
import { setEventScheme, usePrefsStore } from '@/stores/prefs'
import { useBrandingStore } from '@/stores/branding'
import { lookChange } from '@/lib/motion'

// the first load shows what's there; later changes sweep in
let loadedOnce = false

// Event themes (PROJECT-BLUEPRINT §9.6): the packs the server keeps from
// the theme shelf, and the one on for this person now, first match wins:
// the owner's preview; the pack they turned on with its secret word; none,
// if they turned event themes off; the owner's pick for everyone (until
// its last day); the pack whose days today is in (their own day; the
// shortest window wins). While one is
// on it is the Event theme: its look over holiday and season themes
// (stores/holiday.ts), its crest, tab icon and accent (stores/branding.ts),
// its dark or light (stores/prefs.ts), its banner (EventBanner.vue).
export const useEventThemeStore = defineStore('eventTheme', {
  state: () => ({
    enabled: false, // the server has a shelf
    packs: [] as EventPack[],
    everyone: null as EventEveryone | null, // the owner's pick
    secrets: true, // secret words work (the owner's switch)
    today: localDate(),
  }),
  getters: {
    active(): EventPack | null {
      if (!this.enabled || useBrandingStore().impersonating) return null
      const prefs = usePrefsStore()
      if (prefs.eventThemePreview) {
        const p = this.packs.find((x) => x.id === prefs.eventThemePreview)
        if (p) return p
      }
      if (this.mine) return this.mine
      if (prefs.eventThemes === 'off') return null
      const e = this.everyone
      if (e && (!e.until || this.today <= e.until)) {
        const p = this.packs.find((x) => x.id === e.id)
        if (p) return p
      }
      return activeOn(this.packs, this.today)
    },
    // The pack this person turned on with its secret word (while words work).
    mine(): EventPack | null {
      const id = usePrefsStore().eventThemeSecret
      if (!id || !this.secrets) return null
      return this.packs.find((x) => x.id === id) ?? null
    },
    // Shown because the owner previews it (not because of its days).
    previewing(): boolean {
      const prefs = usePrefsStore()
      return !!this.active && this.active.id === prefs.eventThemePreview
    },
    look(): Look | null {
      return this.active ? eventLook(this.active) : null
    },
  },
  actions: {
    async load() {
      try {
        const r = await eventThemesApi.list()
        const next = { enabled: r.enabled, packs: r.packs ?? [], everyone: r.everyone ?? null, secrets: r.secrets !== false }
        const now = { enabled: this.enabled, packs: this.packs, everyone: this.everyone, secrets: this.secrets }
        if (JSON.stringify(next) === JSON.stringify(now)) return
        const assign = () => {
          this.enabled = next.enabled
          this.packs = next.packs
          this.everyone = next.everyone
          this.secrets = next.secrets
        }
        // after the first load, a change (turned on for everyone, a pack
        // updated on the shelf) sweeps in (TODO 206); the start just shows it
        if (loadedOnce) lookChange(assign)
        else assign()
        loadedOnce = true
      } catch {
        // Keep what was there: a passing error shouldn't drop the look.
      }
    },
    // A secret word (from the secret code): the server's pack, now this
    // person's until they turn it off. Throws the server's answer (no such
    // word, words off, too many tries).
    async unlock(word: string): Promise<EventPack> {
      const { pack } = await eventThemesApi.secret(word)
      this.packs = [...this.packs.filter((x) => x.id !== pack.id), pack]
      const prefs = usePrefsStore()
      prefs.setEventThemeSecret(pack.id)
      // A word typed means "this, now": the owner's own preview (which wins
      // over it) ends.
      if (prefs.eventThemePreview) await prefs.setEventThemePreview('')
      return pack
    },
    // The app's clock: a new day may start or end a pack.
    tick() {
      const d = localDate()
      if (d !== this.today) this.today = d
    },
    clear() {
      loadedOnce = false
      this.enabled = false
      this.packs = []
      this.everyone = null
    },
  },
})

// While an event theme is on, the app wears its scheme (prefs.isDark).
setEventScheme(() => {
  try {
    const ev = useEventThemeStore().active
    return ev?.colors ? ev.scheme : null // only a pack that recolours brings its dark or light
  } catch {
    return null // before the app's stores exist
  }
})
