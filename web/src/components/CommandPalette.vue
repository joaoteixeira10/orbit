<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Search, FileText, CheckCircle2, Circle, CalendarDays, Plus, Settings, Moon, Sun, House, CornerDownLeft, StickyNote, NotebookPen, Brush, Bookmark, Sheet, Workflow, Waypoints, Paperclip, Plug, Keyboard } from '@lucide/vue'
import { myApps } from '@/lib/connectedApps'
import { openFile } from '@/lib/fileView'
import WsIcon from './ui/WsIcon.vue'
import { plannerApi, pagesApi, type SearchHit } from '@/api/planner'
import { useWorkspacesStore } from '@/stores/workspaces'
import { usePagesStore } from '@/stores/pages'
import { usePrefsStore } from '@/stores/prefs'
import { useToastStore } from '@/stores/toast'
import { relDay, fmtDate, parseDate } from '@/lib/dates'
import { drawingsApi } from '@/components/draw/drawing'
import { NAV_ACTIONS, TASK_KEYS, taskPage, shortcutsOpen, touchOnly } from '@/lib/taskKeys'

// ⌘K / Ctrl+K: search pages, tasks, notes and events in every workspace, jump to a
// workspace, or run a quick action. Arrows move, Enter opens, Esc closes.
const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{ close: []; newWorkspace: []; newTask: [ws: string]; quickNote: [] }>()
const router = useRouter()
const route = useRoute()
const wss = useWorkspacesStore()
const pages = usePagesStore()
const prefs = usePrefsStore()
const toast = useToastStore()
const { t } = useI18n()

const q = ref('')
const hits = ref<SearchHit[]>([])
const sel = ref(0)
const input = ref<HTMLInputElement | null>(null)
let seq = 0

watch(
  () => props.open,
  async (o) => {
    if (!o) return
    q.value = ''
    hits.value = []
    sel.value = 0
    await nextTick()
    input.value?.focus()
  },
)
let timer: ReturnType<typeof setTimeout> | null = null
watch(q, (v) => {
  sel.value = 0
  if (timer) clearTimeout(timer)
  if (v.trim().length < 2) {
    hits.value = []
    return
  }
  const my = ++seq
  timer = setTimeout(async () => {
    try {
      const r = await plannerApi.search(v.trim())
      if (my === seq) hits.value = r
    } catch {
      /* keep the last results */
    }
  }, 160)
})

const currentWs = computed(() => (typeof route.params.ws === 'string' ? route.params.ws : ''))

interface Item {
  key: string
  label: string
  sub?: string
  icon?: unknown
  ws?: string
  done?: boolean
  kbd?: string[] // its keyboard shortcut
  run: () => void
}
// On the board or a task list, the shortcuts for the task in hand (taken
// when ⌘K opens: the palette takes the focus).
const keyed = ref<ReturnType<NonNullable<typeof taskPage.value>['target']>>(null)
watch(
  () => props.open,
  (o) => {
    if (o) keyed.value = taskPage.value?.target() ?? null
  },
)
const keyLabel = (k: string[]) => (touchOnly() ? undefined : k)
const actions = computed<Item[]>(() => {
  const ql = q.value.trim().toLowerCase()
  const out: Item[] = [
    { key: 'a-home', label: t('nav.today'), icon: House, run: () => router.push({ name: 'home' }) },
    { key: 'a-cal', label: t('nav.calendar'), icon: CalendarDays, run: () => router.push({ name: 'calendar' }) },
  ]
  if (myApps.value?.length) out.push({ key: 'a-apps', label: t('connected.title'), icon: Plug, run: () => router.push({ name: 'connected-apps' }) })
  if (currentWs.value) {
    out.push({ key: 'a-page', label: t('cmd.newPage'), icon: Plus, run: newPage })
    const pg = taskPage.value
    out.push({ key: 'a-task', label: t('cmd.newTask'), icon: Plus, kbd: pg ? keyLabel(['N']) : undefined, run: () => (pg ? pg.run('new') : emit('newTask', currentWs.value)) })
    const tk = keyed.value
    if (pg && tk)
      for (const k of TASK_KEYS) {
        if (k.action === 'new' || NAV_ACTIONS.includes(k.action)) continue
        out.push({ key: 'k-' + k.action, label: t(`keys.act.${k.action}`), sub: tk.title, icon: Keyboard, kbd: keyLabel(k.keys), run: () => pg.run(k.action, tk.id) })
      }
    if (wss.byId(currentWs.value)?.modules.includes('notes'))
      out.push({ key: 'a-note', label: t('cmd.newNote'), icon: Plus, run: () => router.push({ name: 'ws-notes', params: { ws: currentWs.value }, query: { new: '1' } }) })
    out.push({ key: 'a-graph', label: t('graph.title'), sub: wss.byId(currentWs.value)?.name, icon: Waypoints, run: () => router.push({ name: 'ws-graph', params: { ws: currentWs.value } }) })
  }
  out.push({ key: 'a-quick', label: t('notes.mine.action'), sub: '⌥N', icon: NotebookPen, run: () => emit('quickNote') })
  out.push({ key: 'a-draw', label: t('draw.newSketch'), sub: t('draw.quick'), icon: Brush, run: () => void newSketch() })
  out.push({ key: 'a-ws', label: t('ws.new'), icon: Plus, run: () => emit('newWorkspace') })
  out.push({ key: 'a-theme', label: prefs.isDark() ? t('cmd.lightMode') : t('cmd.darkMode'), icon: prefs.isDark() ? Sun : Moon, run: () => prefs.setTheme(prefs.isDark() ? 'light' : 'dark') })
  out.push({ key: 'a-keys', label: t('keys.open'), icon: Keyboard, kbd: keyLabel(['?']), run: () => (shortcutsOpen.value = true) })
  out.push({ key: 'a-settings', label: t('nav.settings'), icon: Settings, run: () => router.push({ name: 'settings' }) })
  for (const w of wss.active) out.push({ key: 'w-' + w.id, label: w.name, sub: t('cmd.workspace'), ws: w.id, run: () => router.push({ name: 'ws', params: { ws: w.id } }) })
  return ql ? out.filter((i) => i.label.toLowerCase().includes(ql)) : out
})
// A task opens in its list's panel. Already on that list (its List, Board or
// Timeline), it opens right there; else the list opens, in the view it was
// last shown in, with the task open (?task=, lib/taskViews).
function openTaskHit(ws: string, list: string | undefined, id: string) {
  const here = !!list && ['ws-tasks', 'ws-board', 'ws-timeline'].includes(String(route.name)) && route.params.ws === ws && route.params.list === list
  if (here) void router.push({ query: { ...route.query, task: id } })
  else void router.push({ name: 'ws-tasks', params: { ws, list }, query: { task: id } })
}
const results = computed<Item[]>(() =>
  hits.value.map((h) => {
    const w = wss.byId(h.workspace_id)
    const where = w?.name ?? ''
    if (h.kind === 'page')
      return { key: 'p-' + h.id, label: h.title || t('pages.untitled'), sub: h.snippet ? `${where} · ${h.snippet}` : where, icon: h.icon || FileText, run: () => router.push({ name: 'ws-page', params: { ws: h.workspace_id, page: h.id } }) }
    if (h.kind === 'task')
      return { key: 't-' + h.id, label: h.title, sub: [h.number && w?.task_key ? `${w.task_key}-${h.number}` : '', where, h.due ? relDay(h.due) : ''].filter(Boolean).join(' · '), icon: h.done ? CheckCircle2 : Circle, done: h.done, run: () => openTaskHit(h.workspace_id, h.list_id, h.id) }
    if (h.kind === 'note') {
      // A personal note (no workspace) is in Quick Notes.
      const at = h.workspace_id ? where : t('notes.mine.title')
      const to = h.workspace_id ? { name: 'ws-notes', params: { ws: h.workspace_id }, query: { note: h.id } } : { name: 'my-notes', query: { note: h.id } }
      return { key: 'n-' + h.id, label: h.title || h.snippet || '', sub: h.title && h.snippet ? `${at} · ${h.snippet}` : at, icon: StickyNote, run: () => router.push(to) }
    }
    if (h.kind === 'bookmark')
      return { key: 'b-' + h.id, label: h.title, sub: h.snippet ? `${where} · ${h.snippet}` : where, icon: Bookmark, run: () => window.open(h.snippet || '', '_blank', 'noopener,noreferrer') }
    if (h.kind === 'journal')
      return { key: 'j-' + h.id, label: fmtDate(parseDate(h.id), { weekday: 'short', day: 'numeric', month: 'long', year: 'numeric' }), sub: h.snippet ? `${where} · ${h.snippet}` : where, icon: NotebookPen, run: () => router.push({ name: 'ws-journal', params: { ws: h.workspace_id }, query: { date: h.id } }) }
    if (h.kind === 'sheet')
      return { key: 's-' + h.id, label: h.title || t('sheets.untitled'), sub: h.snippet ? `${where} · ${h.snippet}` : where, icon: Sheet, run: () => router.push({ name: 'ws-sheet', params: { ws: h.workspace_id, id: h.id } }) }
    if (h.kind === 'diagram')
      return { key: 'd-' + h.id, label: h.title || t('diagrams.untitled'), sub: h.snippet ? `${where} · ${h.snippet}` : where, icon: Workflow, run: () => router.push({ name: 'ws-diagram', params: { ws: h.workspace_id, id: h.id } }) }
    if (h.kind === 'file') {
      // No workspace: one of My files. It opens in the file viewer.
      const at = h.workspace_id ? where : t('myFiles.title')
      return { key: 'f-' + h.id, label: h.title, sub: h.snippet ? `${at} · ${h.snippet}` : at, icon: Paperclip, run: () => openFile(h.id) }
    }
    if (h.kind === 'drawing') {
      // No workspace: a Quick Draw sketch.
      const at = h.workspace_id ? where : t('draw.quick')
      const to = h.workspace_id ? { name: 'ws-whiteboard', params: { ws: h.workspace_id, id: h.id } } : { name: 'my-drawing', params: { id: h.id } }
      return { key: 'd-' + h.id, label: h.title || t('draw.untitled'), sub: h.snippet ? `${at} · ${h.snippet}` : at, icon: Brush, run: () => router.push(to) }
    }
    return { key: 'e-' + h.id, label: h.title, sub: [where, h.start ? fmtDate(new Date(h.start), { day: 'numeric', month: 'short', year: 'numeric' }) : ''].filter(Boolean).join(' · '), icon: CalendarDays, run: () => router.push({ name: 'ws-calendar', params: { ws: h.workspace_id }, query: { date: h.start?.slice(0, 10) } }) }
  }),
)
const all = computed(() => [...results.value, ...actions.value])

// A new Quick Draw sketch, open.
async function newSketch() {
  try {
    const d = await drawingsApi.create('me', '')
    router.push({ name: 'my-drawing', params: { id: d.id } })
  } catch (e: any) {
    toast.error(e.message)
  }
}

async function newPage() {
  try {
    const p = await pagesApi.create(currentWs.value, { title: '' })
    await pages.load(currentWs.value)
    router.push({ name: 'ws-page', params: { ws: currentWs.value, page: p.id } })
  } catch (e: any) {
    toast.error(e.message)
  }
}

function choose(i: Item) {
  emit('close')
  i.run()
}
function onKey(e: KeyboardEvent) {
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    sel.value = Math.min(all.value.length - 1, sel.value + 1)
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    sel.value = Math.max(0, sel.value - 1)
  } else if (e.key === 'Enter') {
    e.preventDefault()
    const i = all.value[sel.value]
    if (i) choose(i)
  } else if (e.key === 'Escape') {
    emit('close')
  }
}
watch(sel, async () => {
  await nextTick()
  document.querySelector('.cmd-item.on')?.scrollIntoView({ block: 'nearest' })
})
</script>

<template>
  <Teleport to="body">
    <Transition name="sheet">
      <div v-if="open" class="cmd-backdrop fixed inset-0 z-50 flex items-start justify-center bg-black/10 px-4 pt-[12vh] supports-backdrop-filter:backdrop-blur-xs dark:bg-black/40" @mousedown.self="emit('close')">
        <!-- shadcn-vue's CommandDialog: a search row, then the list. -->
        <div class="sheet-panel cmd w-full max-w-[600px] overflow-hidden rounded-xl shadow-lg2 ring-1 ring-foreground/10" role="dialog" aria-modal="true" :aria-label="t('cmd.title')">
          <div class="flex h-12 items-center gap-2 px-3">
            <Search class="size-4 shrink-0 text-text-3" />
            <input ref="input" v-model="q" class="w-full bg-transparent text-sm outline-hidden placeholder:text-muted-foreground" :placeholder="t('cmd.placeholder')" @keydown="onKey" />
            <kbd class="rounded-md bg-fill px-1.5 py-0.5 text-[11px] text-text-3">esc</kbd>
          </div>
          <div class="max-h-[50vh] overflow-y-auto border-t border-border p-1">
            <div v-if="results.length" class="cap px-2.5 pb-1 pt-1.5">{{ t('cmd.results') }}</div>
            <button
              v-for="(i, n) in all"
              :key="i.key"
              class="cmd-item flex w-full items-center gap-2.5 rounded-md px-2 py-1.5 text-left"
              :class="{ on: n === sel }"
              @mouseenter="sel = n"
              @click="choose(i)"
            >
              <WsIcon v-if="i.ws" :icon="wss.byId(i.ws)?.icon" :color="wss.byId(i.ws)?.color" :size="22" :name="i.label" />
              <span v-else-if="typeof i.icon === 'string'" class="grid h-[22px] w-[22px] place-items-center text-[15px]">{{ i.icon }}</span>
              <component :is="i.icon" v-else class="h-[18px] w-[22px] shrink-0 text-text-2" :class="{ 'text-ok': i.done }" />
              <span class="min-w-0 flex-1">
                <span class="block truncate text-[14px]" :class="{ 'text-text-3 line-through': i.done }">{{ i.label }}</span>
                <span v-if="i.sub" class="block truncate text-[12px] text-text-3">{{ i.sub }}</span>
              </span>
              <span v-if="i.kbd" class="flex shrink-0 gap-1" :aria-label="i.kbd.join(' ')"><kbd v-for="k in i.kbd" :key="k" class="rounded-md bg-fill px-1.5 py-0.5 text-[11px] text-text-3">{{ k }}</kbd></span>
              <CornerDownLeft v-if="n === sel" class="h-4 w-4 shrink-0 text-text-3" />
            </button>
            <div v-if="q.trim().length >= 2 && !all.length" class="py-8 text-center text-[13px] text-text-3">{{ t('cmd.nothing') }}</div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.cmd {
  background: var(--sheet-bg);
}
/* The chosen item: the menu highlight (the accent). */
.cmd-item.on {
  background: var(--accent);
  color: var(--accent-fg);
}
.cmd-item.on span,
.cmd-item.on svg {
  color: var(--accent-fg) !important;
}
.cmd-item.on kbd {
  background: color-mix(in srgb, var(--accent-fg) 22%, transparent);
  color: var(--accent-fg);
}
</style>
