import { onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ApiError } from '@/lib/api'
import { SecretCode, WORD_PAUSE, inTextField } from '@/lib/eventSecret'
import { useEventThemeStore } from '@/stores/eventTheme'
import { useToastStore } from '@/stores/toast'

// The secret code (lib/eventSecret.ts), listened for while the app shell is
// up: ↓↓↑↑→←→← and a pack's secret word — anywhere but a text field —
// turns that pack on for this person, a moment after the last letter (no
// key ends the word: the typing stopping does). Arrows keep their job; once they're
// in, the word's keys are the code's (stopped here, so a letter doesn't
// also work a shortcut). Nothing happens without a shelf, or with secret
// words turned off by the owner. Call it from a component's setup.
// One listener per page, whatever reloads a module: the last one set up
// replaces any earlier (a page kept open across a live reload kept the old
// one, which caught the word's keys first).
const LISTENER = '__eventSecretCode'

export function useEventSecretCode() {
  const { t } = useI18n()
  const ev = useEventThemeStore()
  const toast = useToastStore()
  const code = new SecretCode()
  let busy = false
  let pause: ReturnType<typeof setTimeout> | undefined

  async function tryWord(word: string) {
    if (busy) return
    busy = true
    try {
      const p = await ev.unlock(word)
      toast.success(t('eventThemes.secretOn', { name: p.name }))
    } catch (e: any) {
      const status = e instanceof ApiError ? e.status : 0
      if (status === 404) toast.info(t('eventThemes.secretNone'))
      else if (status === 403) toast.info(t('eventThemes.secretOff'))
      else toast.error(e.message)
    } finally {
      busy = false
    }
  }

  function onKey(e: KeyboardEvent) {
    if (!ev.enabled || !ev.secrets || e.repeat) return
    clearTimeout(pause)
    const wasArmed = code.armed
    const step = code.feed({ key: e.key, ctrlKey: e.ctrlKey, metaKey: e.metaKey, altKey: e.altKey, inField: inTextField(e.target) }, performance.now())
    if (step === 'none') {
      // The arrows are in: say so, so the word isn't typed into the void.
      if (!wasArmed && code.armed) toast.info(t('eventThemes.secretArmed'))
      return
    }
    e.preventDefault()
    e.stopImmediatePropagation()
    // The word is done when no key comes for WORD_PAUSE.
    pause = setTimeout(() => {
      const word = code.finish(performance.now())
      if (word) void tryWord(word)
    }, WORD_PAUSE + 20) // a hair over, so finish sees the whole pause
  }

  onMounted(() => {
    const w = window as unknown as Record<string, ((e: KeyboardEvent) => void) | undefined>
    const old = w[LISTENER]
    if (old) window.removeEventListener('keydown', old, true)
    w[LISTENER] = onKey
    window.addEventListener('keydown', onKey, true)
  })
  onUnmounted(() => {
    clearTimeout(pause)
    window.removeEventListener('keydown', onKey, true)
    const w = window as unknown as Record<string, ((e: KeyboardEvent) => void) | undefined>
    if (w[LISTENER] === onKey) delete w[LISTENER]
  })
}
