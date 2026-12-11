import { ref, shallowRef, onMounted, onBeforeUnmount, nextTick, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTasksStore } from '@/stores/tasks'
import { useWorkspacesStore } from '@/stores/workspaces'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import type { Task } from '@/api/planner'

// Keyboard shortcuts on the board and the task lists: single keys that act
// on the task in hand — the one open in the panel, else the card or row
// with the keyboard focus, else the one under the mouse. Nothing while
// typing, while another sheet or menu is open, or on a phone; they can be
// turned off (the ? sheet), for screen readers and voice control that send
// keys of their own. Each one is also a ⌘K command, with its key beside it.

export type TaskAction = 'new' | 'open' | 'left' | 'right' | 'done' | 'p0' | 'p1' | 'p2' | 'p3' | 'me' | 'rename'

// The keys, as the ? sheet and ⌘K show them (and what each press matches).
export const TASK_KEYS: { action: TaskAction; keys: string[] }[] = [
  { action: 'new', keys: ['N'] },
  { action: 'open', keys: ['O'] },
  { action: 'left', keys: ['⇧', '←'] },
  { action: 'right', keys: ['⇧', '→'] },
  { action: 'done', keys: ['X'] },
  { action: 'p0', keys: ['0'] },
  { action: 'p1', keys: ['1'] },
  { action: 'p2', keys: ['2'] },
  { action: 'p3', keys: ['3'] },
  { action: 'me', keys: ['I'] },
  { action: 'rename', keys: ['R'] },
]

function actionOf(e: KeyboardEvent): TaskAction | '' {
  if (e.shiftKey && e.key === 'ArrowLeft') return 'left'
  if (e.shiftKey && e.key === 'ArrowRight') return 'right'
  if (e.shiftKey) return ''
  const k = e.key.toLowerCase()
  if (k === 'n') return 'new'
  if (k === 'o') return 'open'
  if (k === 'x') return 'done'
  if (k === 'i') return 'me'
  if (k === 'r') return 'rename'
  if (k === '0' || k === '1' || k === '2' || k === '3') return `p${k}` as TaskAction
  return ''
}

// ---- On or off (this browser) ----
const offKey = 'orbit.keysOff'
function readOff() {
  try {
    return localStorage.getItem(offKey) === '1'
  } catch {
    return false
  }
}
export const keysOn = ref(!readOff())
export function setKeysOn(on: boolean) {
  keysOn.value = on
  try {
    if (on) localStorage.removeItem(offKey)
    else localStorage.setItem(offKey, '1')
  } catch {
    /* private window: for now only */
  }
}

// The ? sheet (mounted once by the app shell).
export const shortcutsOpen = ref(false)

// What a shortcut did, read out by screen readers (the shell's live region).
export const said = ref('')
export function announce(msg: string) {
  said.value = ''
  void nextTick(() => (said.value = msg))
}

// A phone or tablet without a mouse: no shortcuts (an on-screen keyboard
// only types).
export function touchOnly() {
  return typeof window !== 'undefined' && !!window.matchMedia?.('(hover: none) and (pointer: coarse)').matches
}

// typing: the key goes into a field (or an editor), not to us.
export function typing(el: EventTarget | null) {
  const n = el as HTMLElement | null
  if (!n || !n.closest) return false
  if (n.isContentEditable) return true
  return !!n.closest('input, textarea, select, [contenteditable=""], [contenteditable="true"], [role="textbox"], [role="combobox"]')
}

// blocked: another sheet, dialog or menu is open (the task panel is ours).
export function blocked() {
  if (document.querySelector('[data-dismissable-layer]')) return true
  return [...document.querySelectorAll('[role="dialog"], [role="alertdialog"]')].some((d) => !d.querySelector('[data-testid="task-sheet"]'))
}

// ---- The page's handlers (the board or the list), for ⌘K ----
export interface TaskKeysPage {
  target: () => Task | null
  run: (a: TaskAction, id?: string) => void // id: that task, not the one in hand
}
export const taskPage = shallowRef<TaskKeysPage | null>(null)

export interface TaskKeysOptions {
  ws: Readonly<Ref<string>>
  openId: Ref<string>
  open: (id: string) => void
  close: () => void
  newTask: () => void
}

// useTaskKeys wires the shortcuts on a page that shows tasks (cards or rows
// marked data-task-id).
export function useTaskKeys(o: TaskKeysOptions) {
  const tasks = useTasksStore()
  const wss = useWorkspacesStore()
  const auth = useAuthStore()
  const toast = useToastStore()
  const { t } = useI18n()

  // What an action did, for the live region.
  function say(a: TaskAction, tk: Task) {
    const title = tk.title
    if (a === 'left' || a === 'right') {
      const column = tasks.listsOf(o.ws.value).find((l) => l.id === tk.list_id)?.columns.find((c) => c.id === tk.column_id)?.name ?? ''
      return t('keys.said.moved', { title, column })
    }
    if (a === 'done') return t(tk.done ? 'keys.said.done' : 'keys.said.reopened', { title })
    if (a === 'me') return t(tk.assignee_ids.includes(auth.user?.id ?? '') ? 'keys.said.assigned' : 'keys.said.unassigned', { title })
    return t('keys.said.priority', { title, p: t(`tasks.prio.${tk.priority}`) })
  }

  // The card or row last focused or pointed at (⌘K takes the focus away).
  let lastId = ''
  let byMouse = false
  const find = (id: string) => (id ? (tasks.tasksOf(o.ws.value).find((x) => x.id === id) ?? null) : null)
  function idIn(el: EventTarget | null) {
    const n = (el as HTMLElement | null)?.closest?.('[data-task-id]') as HTMLElement | null
    return n?.dataset.taskId ?? ''
  }
  function target(): Task | null {
    if (o.openId.value) return find(o.openId.value)
    return find(idIn(document.activeElement)) ?? find(lastId)
  }
  const onFocus = (e: FocusEvent) => {
    const id = idIn(e.target)
    if (id) {
      lastId = id
      byMouse = false
    }
  }
  // Off the cards, the mouse lets go of the one it pointed at.
  const onOver = (e: PointerEvent) => {
    if (e.pointerType !== 'mouse') return
    const id = idIn(e.target)
    if (id) {
      lastId = id
      byMouse = true
    } else if (byMouse) lastId = ''
  }

  function editable(tk: Task) {
    const w = wss.byId(o.ws.value)
    if (!w || w.role === 'viewer' || w.archived_at || auth.privileges.read_only) return false
    return tasks.listsOf(o.ws.value).find((l) => l.id === tk.list_id)?.git?.write !== 'none'
  }

  async function act(a: TaskAction, id?: string) {
    if (a === 'new') return o.newTask()
    const tk = id ? find(id) : target()
    if (!tk) return
    if (a === 'open') return o.openId.value ? o.close() : o.open(tk.id)
    if (a === 'rename') {
      if (!editable(tk)) return
      if (o.openId.value !== tk.id) o.open(tk.id)
      // The panel slides in: its title field shows a moment later.
      for (let i = 0; i < 30; i++) {
        await nextTick()
        const el = document.getElementById('task-title') as HTMLTextAreaElement | null
        if (el) {
          el.focus()
          el.select()
          return
        }
        await new Promise((r) => setTimeout(r, 20))
      }
      return
    }
    if (!editable(tk)) return
    // It stays the task in hand (a card moved from under the mouse too),
    // and keeps the focus in its new column.
    lastId = tk.id
    byMouse = false
    const focused = idIn(document.activeElement) === tk.id
    try {
      if (a === 'left' || a === 'right') {
        const cols = tasks.listsOf(o.ws.value).find((l) => l.id === tk.list_id)?.columns ?? []
        const at = cols.findIndex((c) => c.id === tk.column_id)
        const to = cols[at + (a === 'left' ? -1 : 1)]
        if (at < 0 || !to) return
        await tasks.move(o.ws.value, tk.id, to.id, '^')
      } else if (a === 'done') {
        await tasks.update(o.ws.value, tk.id, { completed: !tk.done })
      } else if (a === 'me') {
        const me = auth.user?.id
        if (!me) return
        const ids = tk.assignee_ids.includes(me) ? tk.assignee_ids.filter((x) => x !== me) : [...tk.assignee_ids, me]
        await tasks.update(o.ws.value, tk.id, { assignee_ids: ids })
      } else {
        await tasks.update(o.ws.value, tk.id, { priority: Number(a.slice(1)) })
      }
      const now = find(tk.id)
      if (now) announce(say(a, now))
      // Only if the focus went with the old card (not if the next key took it).
      await nextTick()
      if (focused && (!document.activeElement || document.activeElement === document.body)) {
        const el = document.querySelector<HTMLElement>(`[data-task-id="${tk.id}"]`)
        ;(el?.matches('[tabindex]') ? el : el?.querySelector<HTMLElement>('button, [tabindex]'))?.focus()
      }
    } catch (e: any) {
      toast.error(e.message)
    }
  }

  function onKey(e: KeyboardEvent) {
    if (!keysOn.value || e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey || e.repeat) return
    if (typing(e.target) || blocked()) return
    const a = actionOf(e)
    if (!a) return
    e.preventDefault()
    void act(a)
  }

  const page: TaskKeysPage = { target, run: (a, id) => void act(a, id) }
  onMounted(() => {
    taskPage.value = page
    if (touchOnly()) return
    window.addEventListener('keydown', onKey)
    document.addEventListener('focusin', onFocus)
    document.addEventListener('pointerover', onOver)
  })
  onBeforeUnmount(() => {
    if (taskPage.value === page) taskPage.value = null
    window.removeEventListener('keydown', onKey)
    document.removeEventListener('focusin', onFocus)
    document.removeEventListener('pointerover', onOver)
  })
  return { target, run: page.run }
}
