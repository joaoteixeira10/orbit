/* Which pack is on for a person, first match wins: the owner's preview;
   their secret pack (while words work); none if they turned event themes
   off; the owner's pick for everyone (until its last day); the calendar. */
import { describe, it, expect, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useEventThemeStore } from './eventTheme'
import { usePrefsStore } from './prefs'
import type { EventPack } from '@/lib/eventThemes'

beforeEach(() => { setActivePinia(createPinia()) })

const pack = (id: string, days: [string, string][] = []): EventPack =>
  ({ id, name: id, hash: 'h', scheme: 'dark', days: days.map(([from, to]) => ({ from, to })) }) as EventPack

function store() {
  const ev = useEventThemeStore()
  ev.enabled = true
  ev.today = '2026-12-18'
  ev.packs = [pack('calendar', [['2026-12-18', '2026-12-18']]), pack('picked'), pack('secret'), pack('preview')]
  return ev
}

describe('the event theme on now', () => {
  it('is the calendar’s with nothing else', () => {
    expect(store().active?.id).toBe('calendar')
  })
  it('the owner’s pick wins over the calendar, until its last day', () => {
    const ev = store()
    ev.everyone = { id: 'picked', until: '2026-12-18' }
    expect(ev.active?.id).toBe('picked')
    ev.today = '2026-12-19'
    expect(ev.active?.id).not.toBe('picked')
    ev.everyone = { id: 'picked' } // until stopped
    expect(ev.active?.id).toBe('picked')
  })
  it('turned off: neither the pick nor the calendar, but the secret pack stays', () => {
    const ev = store()
    const prefs = usePrefsStore()
    ev.everyone = { id: 'picked' }
    prefs.eventThemes = 'off'
    expect(ev.active).toBeNull()
    prefs.eventThemeSecret = 'secret'
    expect(ev.active?.id).toBe('secret')
  })
  it('the secret pack wins over the pick, unless words are off', () => {
    const ev = store()
    const prefs = usePrefsStore()
    ev.everyone = { id: 'picked' }
    prefs.eventThemeSecret = 'secret'
    expect(ev.active?.id).toBe('secret')
    ev.secrets = false
    expect(ev.mine).toBeNull()
    expect(ev.active?.id).toBe('picked')
  })
  it('the owner’s preview wins over everything', () => {
    const ev = store()
    const prefs = usePrefsStore()
    prefs.eventThemeSecret = 'secret'
    prefs.eventThemePreview = 'preview'
    expect(ev.active?.id).toBe('preview')
  })
})
