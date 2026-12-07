// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.

// The secret code that turns a pack on for one person: ↓↓↑↑→←→← (the
// Konami arrows turned around, so it never meets the Konami egg), then the
// pack's secret word. No key ends it: the word is done when the typing
// stops for WORD_PAUSE (the caller waits, then calls finish). The page
// sends the word to the server, which knows the words; the page never does.
//
// Guards, so it only ever happens on purpose:
// - keys typed into a text field, or with Ctrl, ⌘ or Alt, are never read;
// - each key within KEY_GAP of the one before, the whole of it within TOTAL;
// - once the arrows are in, the word's keys are the code's (the caller
//   stops them, so a letter doesn't also work an app's own shortcut).

export const SECRET_ARROWS = ['ArrowDown', 'ArrowDown', 'ArrowUp', 'ArrowUp', 'ArrowRight', 'ArrowLeft', 'ArrowRight', 'ArrowLeft']
export const KEY_GAP = 3000 // ms between two keys
export const TOTAL = 20000 // ms from the first arrow to the word's last letter
export const WORD_PAUSE = 1000 // ms of no typing that ends the word
export const MAX_WORD = 24

/** The parts of a key press the code looks at (a KeyboardEvent has them). */
export interface SecretKey {
  key: string
  ctrlKey?: boolean
  metaKey?: boolean
  altKey?: boolean
  /** Typed into a text field (see inTextField). */
  inField?: boolean
}

/** What a key did: nothing for the code, or part of the word (the caller
 *  stops it, then calls finish after WORD_PAUSE with no other key). */
export type SecretStep = 'none' | 'eaten'

export class SecretCode {
  private arrows = 0
  private word = ''
  private first = 0
  private last = 0

  /** Whether the arrows are in and it's taking the word. */
  get armed(): boolean {
    return this.arrows === SECRET_ARROWS.length
  }

  reset() {
    this.arrows = 0
    this.word = ''
  }

  feed(k: SecretKey, now: number): SecretStep {
    if (k.inField || k.ctrlKey || k.metaKey || k.altKey) {
      this.reset()
      return 'none'
    }
    if (this.arrows > 0 && (now - this.last > KEY_GAP || now - this.first > TOTAL)) this.reset()
    this.last = now

    if (this.armed) {
      if (/^[a-z0-9]$/i.test(k.key) && this.word.length < MAX_WORD) {
        this.word += k.key.toLowerCase()
        return 'eaten'
      }
      if (k.key === 'Backspace') {
        this.word = this.word.slice(0, -1)
        return 'eaten'
      }
      if (k.key === 'Shift') return 'eaten'
      if (k.key === 'Escape') {
        this.reset()
        return 'eaten'
      }
      this.reset() // anything else (Enter too): not the code after all
      return 'none'
    }

    if (k.key === SECRET_ARROWS[this.arrows]) {
      if (this.arrows === 0) this.first = now
      this.arrows++
      return 'none' // arrows keep their own job (scrolling)
    }
    this.reset()
    if (k.key === SECRET_ARROWS[0]) {
      this.first = now
      this.arrows = 1
    }
    return 'none'
  }

  /** The word, once the typing has stopped for WORD_PAUSE (now is when the
   *  caller's wait ended); null if there's none, it's under three letters,
   *  or the whole took too long. Either way the code starts again. */
  finish(now: number): string | null {
    const word = this.armed && now - this.last >= WORD_PAUSE && this.last - this.first <= TOTAL ? this.word : ''
    if (this.armed && now - this.last < WORD_PAUSE) return null // still typing: not yet
    this.reset()
    return word.length >= 3 ? word : null
  }
}

/** Whether a key event's target is somewhere text is typed. */
export function inTextField(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null
  if (!el || typeof el.closest !== 'function') return false
  if (el.isContentEditable) return true
  return !!el.closest('input, textarea, select, [contenteditable=""], [contenteditable="true"], [role="textbox"]')
}
