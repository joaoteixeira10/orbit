import { describe, expect, it } from 'vitest'
import { eventLook } from './eventLook'
import type { EventPack } from './eventThemes'

const pack = (scheme: 'dark' | 'light', tile?: string): EventPack => ({
  id: 'p', name: 'p', hash: '0'.repeat(16), scheme, days: [{ from: '2026-12-18', to: '2026-12-18' }], tile,
  colors: { bg: scheme === 'light' ? '#f7f8f2' : '#08110f', card: '#eef4e7', text: scheme === 'light' ? '#2f3a29' : '#e8f0ec', accent: '#496a3f' },
})

// The selected Today item has white text on the tile.
describe('event look tile', () => {
  it('fades a dark pack’s picture toward its page', () => {
    const t = eventLook(pack('dark', '/t.webp'))!.art.tile
    expect(t.background).toBe('url("/t.webp")')
    expect(t.overlay).toContain('#08110f')
  })
  it('darkens a light pack’s picture toward its text', () => {
    const t = eventLook(pack('light', '/t.webp'))!.art.tile
    expect(t.overlay).toContain('#2f3a29')
    expect(t.overlay).not.toContain('transparent 40%')
  })
  it('keeps a light pack’s plain tile dark', () => {
    const t = eventLook(pack('light'))!.art.tile
    expect(t.background).toContain('#2f3a29')
    expect(t.overlay).toBe('none')
  })
})
