// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.
import { describe, expect, it } from 'vitest'
import { KEY_GAP, SECRET_ARROWS, SecretCode, TOTAL, WORD_PAUSE, type SecretKey } from './eventSecret'

// Types keys step ms apart from t0, then waits WORD_PAUSE and finishes:
// the word, or null.
function type(code: SecretCode, keys: (string | SecretKey)[], t0 = 1000, step = 100): string | null {
  let t = t0
  for (const k of keys) {
    code.feed(typeof k === 'string' ? { key: k } : k, t)
    t += step
  }
  return code.finish(t - step + WORD_PAUSE)
}
const word = (w: string) => [...w]

describe('the secret code', () => {
  it('reads the word after the arrows once the typing stops: no Enter', () => {
    expect(type(new SecretCode(), [...SECRET_ARROWS, ...word('Frieren')])).toBe('frieren')
  })
  it('not before the pause', () => {
    const c = new SecretCode()
    for (const [i, k] of [...SECRET_ARROWS, ...word('frieren')].entries()) c.feed({ key: k }, 1000 + i * 100)
    const lastKey = 1000 + 14 * 100
    expect(c.finish(lastKey + WORD_PAUSE - 1)).toBeNull()
    expect(c.armed).toBe(true) // still taking the word
    expect(c.finish(lastKey + WORD_PAUSE)).toBe('frieren')
  })
  it('eats the word’s keys, leaves the arrows alone', () => {
    const c = new SecretCode()
    for (const k of SECRET_ARROWS) expect(c.feed({ key: k }, 1000)).toBe('none')
    expect(c.armed).toBe(true)
    expect(c.feed({ key: 'f' }, 1100)).toBe('eaten')
  })
  it('never matches the Konami arrows', () => {
    const konami = ['ArrowUp', 'ArrowUp', 'ArrowDown', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'ArrowLeft', 'ArrowRight']
    const c = new SecretCode()
    expect(type(c, [...konami, ...word('frieren')])).toBeNull()
    expect(c.armed).toBe(false)
  })
  it('ignores keys typed into a text field, or with a modifier', () => {
    expect(type(new SecretCode(), [...SECRET_ARROWS.map((key) => ({ key, inField: true })), ...word('frieren')])).toBeNull()
    expect(type(new SecretCode(), [...SECRET_ARROWS, { key: 'f', metaKey: true }, ...word('rieren')])).toBeNull()
  })
  it('gives up when the keys are too slow, or the whole too long', () => {
    expect(type(new SecretCode(), [...SECRET_ARROWS, ...word('frieren')], 1000, KEY_GAP + 1)).toBeNull()
    const keys = [...SECRET_ARROWS, ...word('abcdefghijklmnopqrstuvw')]
    expect(type(new SecretCode(), keys, 1000, Math.ceil(TOTAL / keys.length) + 50)).toBeNull()
  })
  it('Enter is no part of it: it stops the code', () => {
    expect(type(new SecretCode(), [...SECRET_ARROWS, ...word('frieren'), 'Enter'])).toBeNull()
  })
  it('starts again after a wrong key; Backspace and Escape', () => {
    expect(type(new SecretCode(), ['ArrowDown', 'ArrowDown', 'ArrowUp', 'x', ...SECRET_ARROWS, ...word('friereX'), 'Backspace', 'n'])).toBe('frieren')
    expect(type(new SecretCode(), [...SECRET_ARROWS, ...word('fri'), 'Escape', ...word('eren')])).toBeNull()
  })
  it('a word under three letters is no word', () => {
    expect(type(new SecretCode(), [...SECRET_ARROWS, 'a', 'b'])).toBeNull()
  })
})
