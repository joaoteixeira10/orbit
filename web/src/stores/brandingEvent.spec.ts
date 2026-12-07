/* An event theme's "none" (noCrest / noWordmark) hides the app's own mark
   or name while it's on, and only then. */
import { describe, it, expect, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useBrandingStore } from './branding'
import { useEventThemeStore } from './eventTheme'
import type { EventPack } from '@/lib/eventThemes'

beforeEach(() => { setActivePinia(createPinia()) })

function on(extra: Partial<EventPack>) {
  const ev = useEventThemeStore()
  ev.enabled = true
  ev.today = '2026-12-18'
  ev.packs = [{ id: 'p', name: 'P', hash: 'h', scheme: 'dark', days: [{ from: '2026-12-18', to: '2026-12-18' }], ...extra } as EventPack]
}

describe('an event theme hiding the mark or the name', () => {
  it('keeps both without "none"', () => {
    const b = useBrandingStore()
    b.showLogo = true
    b.showAppName = true
    on({})
    expect([b.showMark, b.showName]).toEqual([true, true])
  })
  it('hides the mark for crest "none"', () => {
    const b = useBrandingStore()
    b.showLogo = true
    b.showAppName = true
    on({ noCrest: true })
    expect([b.showMark, b.showName]).toEqual([false, true])
  })
  it('hides the name for wordmark "none"', () => {
    const b = useBrandingStore()
    b.showLogo = true
    b.showAppName = true
    on({ noWordmark: true })
    expect([b.showMark, b.showName]).toEqual([true, false])
  })
  it('not on its day: nothing hidden', () => {
    const b = useBrandingStore()
    b.showLogo = true
    b.showAppName = true
    on({ noCrest: true })
    useEventThemeStore().today = '2026-12-19'
    expect(b.showMark).toBe(true)
  })
})
