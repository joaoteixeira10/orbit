import { describe, expect, it, vi } from 'vitest'
import { applyMotion, lookChange, moving, spotlight, themeSweep, vCountUp } from './motion'

describe('motion', () => {
  it('turns the app still and moving again', () => {
    applyMotion(false)
    expect(document.documentElement.classList.contains('no-motion')).toBe(true)
    expect(moving()).toBe(false)
    applyMotion(true)
    expect(moving()).toBe(true)
  })

  it('switches the theme at once when still or without view transitions', () => {
    const apply = vi.fn()
    applyMotion(false)
    themeSweep(apply)
    expect(apply).toHaveBeenCalledTimes(1)
    applyMotion(true)
    themeSweep(apply) // no startViewTransition here
    expect(apply).toHaveBeenCalledTimes(2)
    expect(document.documentElement.classList.contains('theme-sweep')).toBe(false)
  })

  it('sweeps with a view transition when moving', async () => {
    const finished = Promise.resolve()
    const start = vi.fn((cb: () => void) => (cb(), { finished }))
    ;(document as any).startViewTransition = start
    const apply = vi.fn()
    applyMotion(true)
    themeSweep(apply)
    expect(start).toHaveBeenCalled()
    expect(apply).toHaveBeenCalled()
    expect(document.documentElement.classList.contains('theme-sweep')).toBe(true)
    await finished
    await Promise.resolve()
    expect(document.documentElement.classList.contains('theme-sweep')).toBe(false)
    delete (document as any).startViewTransition
  })

  it('changes a look at once when still, else sweeps (or fades) after the new picture decodes', async () => {
    const apply = vi.fn()
    applyMotion(false)
    lookChange(apply)
    expect(apply).toHaveBeenCalledTimes(1)
    applyMotion(true)
    let cb: () => Promise<void> = async () => {}
    let done!: () => void
    const finished = new Promise<void>((ok) => (done = ok))
    ;(document as any).startViewTransition = vi.fn((f: () => Promise<void>) => ((cb = f), { finished }))
    const root = document.documentElement
    root.style.setProperty('--event-bg', 'url("/holiday/x.webp")')
    const decode = vi.fn(() => Promise.resolve())
    const RealImage = globalThis.Image
    ;(globalThis as any).Image = class { src = ''; decode = decode }
    lookChange(apply, { fade: true })
    expect(root.classList.contains('theme-fade')).toBe(true)
    await cb()
    expect(apply).toHaveBeenCalledTimes(2)
    expect(decode).toHaveBeenCalled() // the picture first
    done()
    await finished
    await Promise.resolve()
    expect(root.classList.contains('theme-fade')).toBe(false)
    ;(globalThis as any).Image = RealImage
    root.style.removeProperty('--event-bg')
    delete (document as any).startViewTransition
  })

  it('a transition skipped by the next one is no error (the page still changes)', async () => {
    applyMotion(true)
    const skipped = () => Promise.reject(new DOMException('Transition was skipped', 'AbortError'))
    ;(document as any).startViewTransition = vi.fn((f: () => void) => {
      void Promise.resolve().then(f)
      return { finished: Promise.resolve(), ready: skipped(), updateCallbackDone: skipped() }
    })
    const apply = vi.fn()
    lookChange(apply)
    themeSweep(apply)
    await new Promise((ok) => setTimeout(ok, 0)) // an unhandled rejection would fail the run here
    expect(apply).toHaveBeenCalledTimes(2)
    delete (document as any).startViewTransition
  })

  it('shows a count at once when still, and blanks as they are', () => {
    applyMotion(false)
    const el = document.createElement('span')
    vCountUp.mounted(el, { value: 12 })
    expect(el.textContent).toBe('12')
    vCountUp.updated(el, { value: '', oldValue: 12 })
    expect(el.textContent).toBe('')
    applyMotion(true)
  })

  it('lights a date up even when still (it answers a click)', () => {
    applyMotion(false)
    const el = document.createElement('span')
    const animate = vi.fn()
    ;(el as any).animate = animate
    spotlight(el)
    spotlight(el, 'area')
    expect(animate).toHaveBeenCalledTimes(2)
    applyMotion(true)
  })
})
