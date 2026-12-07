// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.
import { describe, expect, it } from 'vitest'
import { activeOn, bannerFor, localDate, type EventPack } from './eventThemes'

const pk = (id: string, ...days: [string, string][]): EventPack => ({
  id, name: id, hash: '0'.repeat(16), scheme: 'dark', days: days.map(([from, to]) => ({ from, to })),
})

describe('event themes', () => {
  // The same cases as themepack's TestActiveOn: the page and the server agree.
  const week = pk('week', ['2026-12-14', '2026-12-20'])
  const day = pk('premiere', ['2026-12-18', '2026-12-18'])
  const xmas = pk('xmas', ['2026-12-24', '2026-12-25'], ['2027-12-24', '2027-12-25'])
  const packs = [week, day, xmas]

  it('picks the pack that is on, the shortest window first', () => {
    const on = (d: string) => activeOn(packs, d)?.id ?? ''
    expect(on('2026-12-13')).toBe('')
    expect(on('2026-12-14')).toBe('week')
    expect(on('2026-12-18')).toBe('premiere')
    expect(on('2026-12-19')).toBe('week')
    expect(on('2026-12-21')).toBe('')
    expect(on('2026-12-25')).toBe('xmas')
    expect(on('2027-12-24')).toBe('xmas')
  })

  it('breaks a tie by the later start, then the lower id', () => {
    const a = pk('a', ['2026-12-17', '2026-12-18'])
    const b = pk('b', ['2026-12-18', '2026-12-19'])
    const c = pk('c', ['2026-12-18', '2026-12-19'])
    expect(activeOn([a, c, b], '2026-12-18')?.id).toBe('b')
  })

  it("prefers the app's own pack over a shared one on the same days", () => {
    const shared = pk('a-shared', ['2026-12-18', '2026-12-18'])
    const own = { ...pk('z-own', ['2026-12-18', '2026-12-18']), for: ['nte'] }
    expect(activeOn([shared, own], '2026-12-18')?.id).toBe('z-own')
    const ownWeek = { ...pk('own-week', ['2026-12-14', '2026-12-20']), for: ['nte'] }
    expect(activeOn([ownWeek, shared], '2026-12-18')?.id).toBe('a-shared')
  })

  it("uses the person's own day", () => {
    expect(localDate(new Date(2026, 11, 18, 23, 59))).toBe('2026-12-18')
    expect(localDate(new Date(2026, 0, 5, 0, 1))).toBe('2026-01-05')
  })

  it('says the banner in their language', () => {
    const p = { ...day, banner: { en: 'Out today', pt: 'Estreia hoje' } }
    expect(bannerFor(p, 'pt-PT')).toBe('Estreia hoje')
    expect(bannerFor(p, 'de')).toBe('Out today')
    expect(bannerFor({ ...day, banner: { pt: 'Só' } }, 'en')).toBe('Só')
    expect(bannerFor(day, 'en')).toBe('')
  })
})
