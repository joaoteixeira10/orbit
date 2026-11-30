<script setup lang="ts">
import PresenceAvatars from '@/components/ui/PresenceAvatars.vue'
import PageMeta from '@/components/pages/PageMeta.vue'
import type { PageField } from '@/lib/markdown'
import { usePresence } from '@/lib/presence'
import { ref, computed, watch, nextTick, onMounted, onUnmounted, shallowRef } from 'vue'
import { CollabLink } from '@/lib/collab'
import { joinPage } from '@/components/editor/together'
import { personColor } from '@/lib/presence'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter, onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router'
import { Star, MoreHorizontal, ChevronRight, FileText, Plus, Smile, Image, RotateCcw, AlertTriangle, Trash2, Archive, Users, Pencil, Check, CalendarDays, GraduationCap, CalendarCheck, LayoutTemplate, CheckCircle2, Table2, Lock, ListTree, LockKeyhole } from '@lucide/vue'
import { pagesApi, withContent, type Page } from '@/api/planner'
import { ApiError, CLIENT_ID } from '@/lib/api'
import { onLiveEvent } from '@/lib/live'
import { locale } from '@/lib/dates'
import { builtInTemplates, fill, type PageTemplate } from '@/lib/pageTemplates'
import { currentLocale } from '@/i18n'
import DatabaseView from '@/components/database/DatabaseView.vue'
import RowProps from '@/components/database/RowProps.vue'
import { newDatabase } from '@/lib/database'
import { usePagesStore } from '@/stores/pages'
import { useWorkspacesStore } from '@/stores/workspaces'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import PageMenu from '@/components/PageMenu.vue'
import WsIcon from '@/components/ui/WsIcon.vue'
import PageEditor from '@/components/editor/PageEditor.vue'
import MarkdownEditor from '@/components/editor/MarkdownEditor.vue'
import MarkdownView from '@/components/editor/MarkdownView.vue'
import PageHistory from '@/components/pages/PageHistory.vue'
import ShareSheet from '@/components/pages/ShareSheet.vue'
import AccessSheet from '@/components/pages/AccessSheet.vue'
import { rail, setRailOpen } from '@/lib/rail'
import { useGlossary } from '@/components/pages/useGlossary'
import { usePrefsStore, type PageEditorMode } from '@/stores/prefs'
import { toggleTask } from '@/lib/markdown'
import { seal, unseal, unlocked } from '@/lib/lock'
import { askUnlock } from '@/lib/lockPrompt'
import EmojiPicker from '@/components/editor/EmojiPicker.vue'
import CoverPicker from '@/components/editor/CoverPicker.vue'
import { coverBackground, randomCover } from '@/components/editor/covers'
import { Button } from '@/components/shadcn/button'

const route = useRoute()
const router = useRouter()
const pages = usePagesStore()
const wss = useWorkspacesStore()
const auth = useAuthStore()
const toast = useToastStore()
const { t } = useI18n()

const wsId = computed(() => String(route.params.ws ?? ''))
const pageId = computed(() => String(route.params.page ?? ''))
const ws = computed(() => wss.byId(wsId.value))

// ---- The page ----
const page = ref<Page | null>(null)
const loading = ref(true)
const missing = ref(false)
const invalid = ref(false)
const title = ref('')
const titleEl = ref<HTMLTextAreaElement | null>(null)
// Either editor (visual or Markdown); both hand out the page's Markdown.
const editorRef = ref<{ getContent(): string; setContent(c: string): void; focusStart(): void } | null>(null)

// ---- Reading and editing ----
// A page opens as it reads (MarkdownView); Edit opens it in the user's
// editor, visual or Markdown, switchable on the page. `draft` is the page's
// Markdown as it stands here: what the reader shows, what an editor opens
// with, what a ticked task box changes.
const prefs = usePrefsStore()
const editing = ref(false)
const mode = ref<PageEditorMode>(prefs.pageEditor)
const draft = ref('')
const currentContent = () => (editing.value && editorRef.value ? editorRef.value.getContent() : draft.value)
function syncDraft() {
  if (editing.value && editorRef.value) draft.value = editorRef.value.getContent()
}
async function startEdit(focus = true) {
  if (!editable.value) return
  editing.value = true
  await nextTick()
  if (focus) editorRef.value?.focusStart()
}
function stopEdit() {
  syncDraft()
  editing.value = false
  if (editGen !== savedGen) schedule(0)
}
function switchMode(m: PageEditorMode) {
  if (m === mode.value) return
  syncDraft()
  mode.value = m
  void prefs.setPageEditor(m)
}
// The visual editor can't show this page: edit its Markdown instead.
function onInvalid() {
  if (mode.value === 'visual') {
    syncDraft()
    mode.value = 'markdown'
    toast.info(t('editor.invalid'))
  } else invalid.value = true
}
// A task box ticked in the reading view.
function onToggle(index: number) {
  draft.value = toggleTask(draft.value, index)
  onEditorChange()
  schedule(0)
}

const canEditWs = computed(() => !!ws.value && ws.value.role !== 'viewer' && !ws.value.archived_at && !auth.privileges.read_only)
// A locked page (lib/lock): its text sealed; opened with my PIN it reads and
// saves as any page (sealed on the way out), never edited together.
const sealedOpen = ref(false)
const sealedMine = computed(() => !!page.value?.sealed && page.value.sealed_by === auth.user?.id)
const shut = computed(() => !!page.value?.sealed && !sealedOpen.value)
const editable = computed(() => !!page.value && page.value.can_edit && !page.value.trashed_at && canEditWs.value && !invalid.value && !shut.value)
const viewOnly = computed(() => !!page.value && !page.value.trashed_at && !ws.value?.archived_at && !editable.value && !invalid.value)
const favorite = computed(() => pages.find(pageId.value)?.favorite ?? page.value?.favorite ?? false)
const coverBg = computed(() => coverBackground(page.value?.cover))
// The loaded page is the one in the URL (not the previous one, mid-switch).
const ready = computed(() => !!page.value && page.value.id === pageId.value)

// ---- Saving ----
// The document saves ~800ms after the last change, with the version it was
// edited from; a 409 means someone else saved first (see `conflict`). Each
// load starts a new session so a late answer for a previous page is ignored.
let session = 0
const version = ref(0)
let editGen = 0 // bumped on every edit
let savedGen = 0 // the edit generation the server has
const dirty = ref(false)
const saving = ref(false)
const failed = ref(false)
const justSaved = ref(false)
const conflict = ref<Page | null>(null)
let inflight: Promise<void> | null = null
let contentTimer: ReturnType<typeof setTimeout> | undefined
let savedTimer: ReturnType<typeof setTimeout> | undefined

// Header fields (title, icon, cover) save on their own, without a version.
let titleDirty = false
let titleTimer: ReturnType<typeof setTimeout> | undefined
const metaSaving = ref(0)

function clearTimers() {
  clearTimeout(contentTimer)
  clearTimeout(titleTimer)
  clearTimeout(savedTimer)
}

async function load(id: string) {
  clearTimers()
  const s = ++session
  inflight = null
  saving.value = false
  failed.value = false
  dirty.value = false
  conflict.value = null
  invalid.value = false
  missing.value = false
  titleDirty = false
  editGen = savedGen = 0
  loading.value = true
  try {
    const p = await pagesApi.get(id)
    if (s !== session) return
    sealedOpen.value = false
    if (p.sealed && p.cipher && p.sealed_by === auth.user?.id && unlocked.value) {
      try {
        p.content = (await unseal<{ content: string }>(p.cipher)).content
        sealedOpen.value = true
      } catch {
        /* shut: the PIN opens it */
      }
    }
    if (s !== session) return
    page.value = p
    version.value = p.version
    title.value = p.title
    draft.value = p.content
    mode.value = prefs.pageEditor
    // An empty page opens ready to write; others open as they read.
    editing.value = editable.value && !p.content.trim()
    hasText.value = !!p.content.trim()
    await nextTick()
    autosize()
    // A brand-new page: start with its title.
    if (!p.title && !p.content && editable.value) titleEl.value?.focus()
  } catch (e: any) {
    if (s !== session) return
    page.value = null
    if (e instanceof ApiError && (e.status === 404 || e.status === 403)) missing.value = true
    else toast.error(e.message)
  } finally {
    if (s === session) loading.value = false
  }
}
watch(pageId, (id) => id && void load(id), { immediate: true })
// The workspaces may load after the page (a fresh sign-in): an empty page
// still opens ready to write once it turns out to be editable.
watch(editable, async (on) => {
  const p = page.value
  if (!on || !p || editing.value || p.content.trim() || draft.value.trim()) return
  editing.value = true
  await nextTick()
  if (!p.title) titleEl.value?.focus()
})

function onEditorChange() {
  if (!hasText.value) hasText.value = !!currentContent().trim()
  editGen++
  dirty.value = true
  justSaved.value = false
  schedule()
}
function schedule(ms = 800) {
  clearTimeout(contentTimer)
  contentTimer = setTimeout(() => void saveContent(), ms)
}

// saveContent saves the document if it has unsaved edits. `over` is the
// version to overwrite ("Keep mine" after a conflict).
function saveContent(over?: number): Promise<void> {
  clearTimeout(contentTimer)
  if (inflight) return inflight
  const p = page.value
  if (!p || !editable.value) return Promise.resolve()
  if (editGen === savedGen || (conflict.value && over === undefined)) return Promise.resolve()
  const s = session
  const gen = editGen
  // Editing together: one tab saves for everyone (the first one editing).
  if (together.value && !leader.value) return Promise.resolve()
  const content = currentContent()
  // Nothing actually changed (an editor settling in, a box ticked twice):
  // no save, no new version.
  if (content === p.content && over === undefined) {
    savedGen = gen
    dirty.value = false
    return Promise.resolve()
  }
  saving.value = true
  const run = (async () => {
    try {
      const saved = p.sealed
        ? await pagesApi.update(p.id, { cipher: await seal({ content }), version: over ?? version.value })
        : await pagesApi.update(p.id, { content, version: over ?? version.value }, !!together.value)
      if (s !== session || !page.value) return
      version.value = saved.version
      savedGen = gen
      failed.value = false
      conflict.value = null
      page.value = { ...page.value, content, version: saved.version, updated_at: saved.updated_at, updated_by: saved.updated_by }
      justSaved.value = true
      clearTimeout(savedTimer)
      savedTimer = setTimeout(() => (justSaved.value = false), 2500)
    } catch (e: any) {
      if (s !== session) return
      if (e instanceof ApiError && e.status === 409 && together.value) {
        void rejoin() // saved another way meanwhile: start over from it
      } else if (e instanceof ApiError && e.status === 409 && e.body?.page) {
        conflict.value = withContent(e.body.page as Page)
      } else if (e instanceof ApiError && e.status === 409) {
        // Moved to the trash meanwhile: the reload shows the banner.
        void refresh()
      } else {
        failed.value = true
        schedule(5000)
      }
    } finally {
      if (s === session) {
        saving.value = false
        inflight = null
        dirty.value = editGen !== savedGen
        // Typed while it was saving: save the rest soon.
        if (dirty.value && !conflict.value && !failed.value) schedule(300)
      }
    }
  })()
  inflight = run
  return run
}

async function saveTitle() {
  clearTimeout(titleTimer)
  const p = page.value
  if (!titleDirty || !p || !editable.value) return
  titleDirty = false
  const value = title.value.trim()
  await saveMeta(p.id, { title: value }, () => (titleDirty = true))
}

// saveMeta saves header fields (the sidebar tree was patched as they
// changed); favourites, which carry titles and icons, reload.
async function saveMeta(id: string, body: { title?: string; icon?: string; cover?: string }, onFail?: () => void) {
  metaSaving.value++
  try {
    const saved = await pagesApi.update(id, body)
    if (page.value?.id === id) page.value = { ...page.value, updated_at: saved.updated_at, updated_by: saved.updated_by }
    if (favorite.value) void wss.loadFavorites()
  } catch (e: any) {
    onFail?.()
    toast.error(e.message)
  } finally {
    metaSaving.value--
  }
}

// flush saves whatever is pending (⌘S, leaving the page, closing the tab).
async function flush() {
  clearTimeout(contentTimer)
  const titleJob = titleDirty ? saveTitle() : Promise.resolve()
  for (let i = 0; i < 3 && page.value; i++) {
    if (inflight) await inflight
    if (editGen === savedGen || conflict.value || !editable.value) break
    await saveContent()
  }
  await titleJob
}
const flushSoon = () => Promise.race([flush().catch(() => {}), new Promise((r) => setTimeout(r, 4000))])

onBeforeRouteLeave(async () => {
  await flushSoon()
})
onBeforeRouteUpdate(async (to, from) => {
  if (to.params.page !== from.params.page) await flushSoon()
})

// ---- Conflicts ----
function loadTheirs() {
  const p = conflict.value
  if (!p || !page.value) return
  editorRef.value?.setContent(p.content)
  draft.value = p.content
  version.value = p.version
  savedGen = editGen
  dirty.value = false
  failed.value = false
  conflict.value = null
  page.value = { ...page.value, content: p.content, version: p.version, updated_at: p.updated_at, updated_by: p.updated_by }
}
function keepMine() {
  const p = conflict.value
  if (!p) return
  conflict.value = null
  if (editGen === savedGen) editGen++
  void saveContent(p.version)
}

// ---- Live updates ----
// Someone else saved: refetch, and take their document when we have no edits
// of our own (with edits, our next save gets the 409 and the user chooses).
let liveTimer: ReturnType<typeof setTimeout> | undefined
const offLive = onLiveEvent('ws', (e) => {
  if (e.what !== 'pages' || String(e.ws) !== wsId.value || e.origin === CLIENT_ID || !page.value) return
  clearTimeout(liveTimer)
  liveTimer = setTimeout(() => void refresh(), 300)
})

// ---- Locking (lib/lock) ----
async function openSealed() {
  const p = page.value
  if (!p?.cipher || !sealedMine.value || !(await askUnlock())) return
  try {
    const content = (await unseal<{ content: string }>(p.cipher)).content
    page.value = { ...p, content }
    draft.value = content
    hasText.value = !!content.trim()
    sealedOpen.value = true
  } catch (e: any) {
    toast.error(e.message)
  }
}
async function lockPage() {
  menuOpen.value = false
  const p = page.value
  if (!p) return
  if (p.db || p.template) return toast.error(t('lock.cantLock'))
  if (!(await askUnlock())) return
  await saveContent()
  const content = currentContent()
  try {
    const saved = await pagesApi.update(p.id, { lock: true, cipher: await seal({ content }), version: version.value })
    version.value = saved.version
    sealedOpen.value = true
    page.value = { ...p, ...saved, content }
    pages.patch({ id: p.id, sealed: true })
    toast.success(t('lock.lockedDone'))
  } catch (e: any) {
    toast.error(e.message)
  }
}
async function unlockPage() {
  menuOpen.value = false
  const p = page.value
  if (!p || !sealedOpen.value) return
  await saveContent()
  const content = currentContent()
  try {
    const saved = await pagesApi.update(p.id, { lock: false, content, version: version.value })
    version.value = saved.version
    sealedOpen.value = false
    page.value = { ...p, ...saved, content }
    pages.patch({ id: p.id, sealed: false })
    toast.info(t('lock.unlockedDone'))
  } catch (e: any) {
    toast.error(e.message)
  }
}
// Locked again (by hand, or after a while unused): shut the page.
watch(unlocked, async (u) => {
  if (u || !sealedOpen.value || !page.value) return
  await saveContent()
  editing.value = false
  sealedOpen.value = false
  draft.value = ''
  page.value = { ...page.value, content: '' }
})

async function refresh() {
  const cur = page.value
  if (!cur) return
  const s = session
  let p: Page
  try {
    p = await pagesApi.get(cur.id)
  } catch (e: any) {
    if (s === session && e instanceof ApiError && (e.status === 404 || e.status === 403)) {
      page.value = null
      missing.value = true
    }
    return
  }
  if (s !== session || !page.value) return
  void loadBacklinks(cur.id)
  const editingTitle = titleDirty || document.activeElement === titleEl.value
  if (!editingTitle) title.value = p.title
  const next: Page = { ...page.value, title: editingTitle ? page.value.title : p.title, icon: p.icon, cover: p.cover, can_edit: p.can_edit, trashed_at: p.trashed_at, favorite: p.favorite }
  if (together.value) {
    // Editing together: the shared document is the content; the saved
    // version is the newest one (whoever saved it for everyone).
    if (p.version > version.value) {
      version.value = p.version
      Object.assign(next, { content: p.content, version: p.version, updated_at: p.updated_at, updated_by: p.updated_by })
    }
  } else if (p.version > version.value && editGen === savedGen && !inflight && !conflict.value) {
    editorRef.value?.setContent(p.content)
    draft.value = p.content
    version.value = p.version
    Object.assign(next, { content: p.content, version: p.version, updated_at: p.updated_at, updated_by: p.updated_by })
  } else if (p.version === version.value) {
    Object.assign(next, { updated_at: p.updated_at, updated_by: p.updated_by })
  }
  page.value = next
  await nextTick()
  autosize()
}

// ---- Databases: this page one, or a row of its parent ----
const isDb = computed(() => !!(pages.find(pageId.value)?.db ?? page.value?.db))
const parentDb = computed(() => {
  const parent = page.value?.parent_id
  return parent && pages.find(parent)?.db ? parent : ''
})
async function makeDatabase() {
  try {
    await pages.saveDB(pageId.value, newDatabase({ status: t('db.status'), todo: t('db.todo'), doing: t('db.doing'), done: t('db.doneOpt'), table: t('db.table') }))
    hasText.value = true
  } catch (e: any) {
    toast.error(e.message)
  }
}

// ---- Templates ----
// An empty page offers to start from a template: the built-in ones and the
// workspace's pages marked as templates. It fills the title (if none), the
// document, and a template page's icon and cover.
const hasText = ref(false)
const PLACEHOLDERS = ['date', 'time', 'weekday', 'week', 'monday', 'me'].map((k) => `{{${k}}}`).join(', ')
const BUILT_IN_ICONS: Record<string, unknown> = { meeting: CalendarDays, class: GraduationCap, weekly: CalendarCheck }
const ownTemplates = computed(() => (pages.byWs[wsId.value] ?? []).filter((p) => p.template && !p.trashed_at && p.id !== pageId.value))
// Whether this page is a template (its menu changes the tree's copy).
const isTemplate = computed(() => pages.find(pageId.value)?.template ?? page.value?.template ?? false)
const offerTemplates = computed(() => editable.value && !hasText.value && !isTemplate.value && !isDb.value)
async function useTemplate(tpl: PageTemplate | { id: string }) {
  const p = page.value
  if (!p) return
  let src: { title: string; content: string; icon?: string; cover?: string }
  if ('id' in tpl) {
    try {
      src = await pagesApi.get(tpl.id)
    } catch (e: any) {
      toast.error(e.message)
      return
    }
  } else src = tpl
  if (page.value?.id !== p.id) return
  const c = { now: new Date(), locale: locale(), me: auth.user?.display_name || auth.user?.username, workspace: ws.value?.name }
  const content = fill(src.content, c)
  if (!title.value.trim() && src.title) {
    title.value = fill(src.title, c)
    onTitleInput()
  }
  if (src.icon && !p.icon) setIcon(src.icon)
  if (src.cover && !p.cover) setCover(src.cover)
  draft.value = content
  hasText.value = true
  if (together.value || joining.value) {
    // Editing together, the shared document can't be replaced in place:
    // the template is saved as the page's, and the shared document starts
    // over from it (as after any save made another way).
    try {
      const saved = await pagesApi.update(p.id, { content, version: version.value })
      version.value = saved.version
      savedGen = editGen
      if (page.value) page.value = { ...page.value, content, version: saved.version, updated_at: saved.updated_at, updated_by: saved.updated_by }
    } catch (e: any) {
      toast.error(e.message)
      return
    }
    await rejoin()
    return
  }
  if (editing.value) editorRef.value?.setContent(content)
  else await startEdit(false)
  onEditorChange()
  schedule(0)
}

// ---- Header ----
function autosize() {
  const el = titleEl.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = `${el.scrollHeight}px`
}
function onTitleInput() {
  // A title is one line: pasted line breaks become spaces.
  if (title.value.includes('\n')) title.value = title.value.replace(/\s*\n+\s*/g, ' ')
  autosize()
  if (!page.value) return
  titleDirty = true
  pages.patch({ id: page.value.id, title: title.value })
  clearTimeout(titleTimer)
  titleTimer = setTimeout(() => void saveTitle(), 600)
}
function onTitleEnter(e: KeyboardEvent) {
  if (e.isComposing) return
  e.preventDefault()
  void saveTitle()
  if (editing.value) focusBody()
  else void startEdit()
}
// focusBody goes on into the document — once its editor is there (a new
// page's may still be loading; what's typed meanwhile stays out of the title).
function focusBody() {
  if (editorRef.value) return editorRef.value.focusStart()
  titleEl.value?.blur()
  const stop = watch(editorRef, (ed) => {
    if (!ed) return
    stop()
    void nextTick(() => ed.focusStart())
  })
  setTimeout(stop, 10000)
}
function onTitleDown(e: KeyboardEvent) {
  // ↓ at the end of the title continues into the document.
  const el = titleEl.value
  if (el && el.selectionStart === el.value.length && el.selectionEnd === el.value.length) {
    e.preventDefault()
    if (editing.value) focusBody()
    else void startEdit()
  }
}

const iconOpen = ref(false)
const iconAnchor = ref<HTMLElement | null>(null)
function openIcon(e: MouseEvent) {
  if (!editable.value) return
  iconAnchor.value = e.currentTarget as HTMLElement
  iconOpen.value = !iconOpen.value
}
function setIcon(icon: string) {
  if (!page.value) return
  page.value = { ...page.value, icon }
  pages.patch({ id: page.value.id, icon })
  void saveMeta(page.value.id, { icon })
}

const coverOpen = ref(false)
const coverAnchor = ref<HTMLElement | null>(null)
function setCover(cover: string) {
  if (!page.value) return
  page.value = { ...page.value, cover }
  void saveMeta(page.value.id, { cover })
}
function openCover(e: MouseEvent) {
  coverAnchor.value = e.currentTarget as HTMLElement
  coverOpen.value = !coverOpen.value
}

async function toggleFavorite() {
  const p = page.value
  if (!p) return
  const on = !favorite.value
  try {
    await pagesApi.favorite(p.id, on)
    if (page.value?.id === p.id) page.value = { ...page.value, favorite: on }
    pages.patch({ id: p.id, favorite: on })
    await wss.loadFavorites()
  } catch (e: any) {
    toast.error(e.message)
  }
}

const menuOpen = ref(false)
const menuBtn = ref<HTMLElement | null>(null)

// Breadcrumbs: the workspace, then the page's ancestors (long chains fold).
const ancestors = computed(() => pages.path(wsId.value, pageId.value).filter((p) => p.id !== pageId.value))
const crumbs = computed(() => {
  const a = ancestors.value
  if (a.length <= 2) return a.map((p) => ({ p, gap: false }))
  return [{ p: a[0], gap: false }, { p: a[a.length - 1], gap: true }]
})

// ---- Status: "Saving…", "Saved", or who edited when ----
const now = ref(Date.now())
let clock: ReturnType<typeof setInterval> | undefined

function ago(iso: string): string {
  const d = new Date(iso)
  const sec = (d.getTime() - now.value) / 1000
  if (Math.abs(sec) < 45) return t('editor.justNow')
  const rtf = new Intl.RelativeTimeFormat(locale(), { numeric: 'auto' })
  const min = sec / 60
  if (Math.abs(min) < 60) return rtf.format(Math.round(min), 'minute')
  const h = min / 60
  if (Math.abs(h) < 24) return rtf.format(Math.round(h), 'hour')
  const days = h / 24
  if (Math.abs(days) < 7) return rtf.format(Math.round(days), 'day')
  const sameYear = d.getFullYear() === new Date(now.value).getFullYear()
  return new Intl.DateTimeFormat(locale(), { day: 'numeric', month: 'short', year: sameYear ? undefined : 'numeric' }).format(d)
}
function memberName(uid: string): string {
  const m = (wss.members[wsId.value] ?? []).find((x) => x.user_id === uid)
  return m ? m.display_name || m.username : t('editor.someone')
}
const status = computed(() => {
  if (!page.value) return ''
  if (saving.value || metaSaving.value || (dirty.value && !conflict.value && !failed.value)) return t('common.saving')
  if (failed.value) return t('editor.saveFailed')
  if (dirty.value) return t('editor.unsaved')
  if (justSaved.value) return t('common.saved')
  const when = ago(page.value.updated_at)
  const by = page.value.updated_by
  if (!by || by === auth.user?.id || (ws.value?.member_count ?? 1) <= 1) return t('pages.edited', { when })
  return t('editor.editedBy', { when, name: memberName(by) })
})

// The workspace's glossary terms, explained where this page uses them.
const glossary = useGlossary(wsId, pageId)

// ---- The side panel: this page's outline and notes go in it ----
const contentEl = ref<HTMLElement | null>(null)
// While editing, the editor's text is read every moment the panel is open.
let outlineTimer: ReturnType<typeof setInterval> | undefined
watch(
  () => rail.open && editing.value,
  (on) => {
    clearInterval(outlineTimer)
    if (on) outlineTimer = setInterval(syncDraft, 1500)
  },
  { immediate: true },
)
watch(
  [draft, contentEl, () => editable.value && !editing.value],
  () => {
    rail.page = { content: draft.value, root: contentEl.value, canTick: editable.value && !editing.value, toggle: onToggle }
  },
  { immediate: true },
)
onUnmounted(() => {
  clearInterval(outlineTimer)
  rail.page = null
})

// ---- Who can see it (?access=1) ----
const accessOpen = computed(() => route.query.access === '1')
const openAccess = () => router.replace({ query: { ...route.query, access: '1' } })
const closeAccess = () => router.replace({ query: { ...route.query, access: undefined } })
function accessChanged(p: Page) {
  if (page.value) page.value = { ...page.value, restricted: p.restricted, allowed_users: p.allowed_users }
}

// ---- Guest links (?share=1) ----
const shareOpen = computed(() => route.query.share === '1')
const closeShare = () => router.replace({ query: { ...route.query, share: undefined } })

// ---- History (?history=1) ----
const historyOpen = computed(() => route.query.history === '1')
const openHistory = () => router.replace({ query: { ...route.query, history: '1' } })
const closeHistory = () => router.replace({ query: { ...route.query, history: undefined } })
// restoreVersion saves what's waiting, then puts the version back and shows it.
async function restoreVersion(vid: string) {
  try {
    await flush()
    const p = await pagesApi.restoreVersion(vid)
    editorRef.value?.setContent(p.content)
    draft.value = p.content
    version.value = p.version
    savedGen = editGen
    dirty.value = false
    failed.value = false
    if (!titleDirty) title.value = p.title
    if (page.value) page.value = { ...page.value, title: p.title, content: p.content, version: p.version, updated_at: p.updated_at, updated_by: p.updated_by }
    pages.patch({ id: p.id, title: p.title })
    void closeHistory()
    toast.success(t('history.restored'))
  } catch (e: any) {
    toast.error(e.message)
  }
}

// Names for "Edited by" in shared workspaces.
watch(
  ws,
  (w) => {
    if (w && w.member_count > 1 && !wss.members[w.id]) void wss.loadMembers(w.id).catch(() => {})
  },
  { immediate: true },
)

// ---- Trash ----
async function restore() {
  const p = page.value
  if (!p) return
  try {
    await pagesApi.restore(p.id)
    await pages.load(wsId.value)
    void wss.loadFavorites()
    toast.success(t('pages.restored'))
    await load(p.id)
  } catch (e: any) {
    toast.error(e.message)
  }
}

// ---- Linked from: pages and tasks that link here ----
const backlinks = ref<{ pages: { id: string; title: string; icon: string }[]; tasks: { id: string; title: string; done: boolean }[] }>({ pages: [], tasks: [] })
async function loadBacklinks(id: string) {
  try {
    const b = await pagesApi.backlinks(id)
    if (pageId.value === id) backlinks.value = b
  } catch {
    if (pageId.value === id) backlinks.value = { pages: [], tasks: [] }
  }
}
watch(pageId, (id) => {
  backlinks.value = { pages: [], tasks: [] }
  if (id) void loadBacklinks(id)
}, { immediate: true })
const linkedFrom = computed(() => backlinks.value.pages.length + backlinks.value.tasks.length)

// ---- Pages inside ----
const children = computed(() =>
  (pages.byWs[wsId.value] ?? []).filter((p) => p.parent_id === pageId.value && !p.trashed_at).sort((a, b) => a.rank - b.rank),
)
async function addInside() {
  const p = page.value
  if (!p) return
  try {
    const child = await pagesApi.create(wsId.value, { parent_id: p.id, title: '' })
    await pages.load(wsId.value)
    pages.toggle(p.id, true)
    router.push({ name: 'ws-page', params: { ws: wsId.value, page: child.id } })
  } catch (e: any) {
    toast.error(e.message)
  }
}

// ---- Keyboard and page lifecycle ----
function onKey(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && !e.shiftKey && !e.altKey && e.key.toLowerCase() === 's') {
    e.preventDefault()
    void flush()
    return
  }
  // E while reading opens the editor (when no field has the keyboard).
  const target = e.target as HTMLElement
  const typing = target.closest('input, textarea, [contenteditable="true"]')
  if (!editing.value && !typing && !e.metaKey && !e.ctrlKey && !e.altKey && e.key.toLowerCase() === 'e' && editable.value) {
    e.preventDefault()
    void startEdit()
  }
}
function onBeforeUnload(e: BeforeUnloadEvent) {
  if (editGen === savedGen && !titleDirty) return
  void flush()
  e.preventDefault()
  e.returnValue = ''
}
function onVisibility() {
  if (document.visibilityState === 'hidden') void flush()
}

onMounted(() => {
  window.addEventListener('keydown', onKey)
  window.addEventListener('beforeunload', onBeforeUnload)
  window.addEventListener('resize', autosize)
  document.addEventListener('visibilitychange', onVisibility)
  clock = setInterval(() => (now.value = Date.now()), 30_000)
})
onUnmounted(() => {
  offLive()
  clearTimers()
  clearTimeout(liveTimer)
  clearInterval(clock)
  window.removeEventListener('keydown', onKey)
  window.removeEventListener('beforeunload', onBeforeUnload)
  window.removeEventListener('resize', autosize)
  document.removeEventListener('visibilitychange', onVisibility)
})

// ---- Editing together ----
// Editing visually, the page is a shared document (lib/collab): everyone
// editing it sees the others' changes as they type, and their cursors. One
// tab saves the Markdown for everyone: the first one there editing.
const together = shallowRef<{ link: CollabLink; me: { name: string; color: string } } | null>(null)
// Who else is on this page now (editing it with me, or reading).
const here = usePresence('page', pageId, computed(() => !!together.value))
const joining = ref(false)
const joinFailed = ref(false)
const togetherKey = ref(0)
const togetherOn = computed(() => editing.value && mode.value === 'visual' && editable.value && ready.value && !page.value?.sealed)
const leader = computed(() => {
  const eds = here.people.value.filter((x) => x.editing)
  return !eds.length || eds[0].client === CLIENT_ID
})
let joinGen = 0
async function join() {
  const p = page.value
  if (!p || together.value || joining.value) return
  const gen = ++joinGen
  joining.value = true
  const link = new CollabLink('page', p.id)
  link.onReset = () => void rejoin()
  try {
    await joinPage(link, draft.value)
  } catch {
    await link.stop()
    if (gen === joinGen) joinFailed.value = true // edit alone: saves as before
    return
  } finally {
    if (gen === joinGen) joining.value = false
  }
  if (gen !== joinGen) return void link.stop()
  const u = auth.user
  together.value = { link, me: { name: u?.display_name || u?.username || '?', color: personColor(u?.id ?? '') } }
  togetherKey.value++
}
async function leaveTogether() {
  joinGen++
  joining.value = false
  const t = together.value
  if (!t) return
  syncDraft()
  together.value = null
  await t.link.stop()
}
// Saved another way (another editor, the API, a version put back): start
// over from what's saved.
async function rejoin() {
  await leaveTogether()
  const cur = page.value
  if (!cur) return
  try {
    const p = await pagesApi.get(cur.id)
    draft.value = p.content
    version.value = p.version
    page.value = { ...cur, content: p.content, version: p.version, updated_at: p.updated_at, updated_by: p.updated_by }
    savedGen = editGen
    dirty.value = false
  } catch {
    return
  }
  if (togetherOn.value) void join()
}
watch(togetherOn, (on) => (on ? void join() : void leaveTogether()), { immediate: true })
watch(pageId, () => {
  joinFailed.value = false
  void leaveTogether()
})
// Became the one saving (the other left): save what's waiting.
watch(leader, (on) => {
  if (on && together.value && dirty.value) schedule(300)
})
onUnmounted(() => void leaveTogether())

// Tags and properties saved (under the title): the page and the tree know.
function onMetaSaved(b: { tags?: string[]; fields?: PageField[] }) {
  if (page.value) page.value = { ...page.value, ...b }
  if (b.tags && page.value) pages.patch({ id: page.value.id, tags: b.tags })
}
</script>

<template>
  <div class="page-view">
    <!-- Bar: breadcrumbs, status, favourite, actions -->
    <div class="page-bar px-4 sm:px-8">
      <nav class="crumbs" :aria-label="t('editor.breadcrumbs')">
        <RouterLink v-if="ws" :to="{ name: 'ws-pages', params: { ws: ws.id } }" class="crumb">
          <WsIcon :icon="ws.icon" :color="ws.color" :size="16" :name="ws.name" />
          <span class="truncate">{{ ws.name }}</span>
        </RouterLink>
        <template v-for="c in crumbs" :key="c.p.id">
          <ChevronRight class="crumb-sep" />
          <template v-if="c.gap">
            <span class="crumb-gap">…</span>
            <ChevronRight class="crumb-sep" />
          </template>
          <RouterLink :to="{ name: 'ws-page', params: { ws: wsId, page: c.p.id } }" class="crumb">
            <span v-if="c.p.icon" class="crumb-emoji">{{ c.p.icon }}</span>
            <span class="truncate">{{ c.p.title || t('pages.untitled') }}</span>
          </RouterLink>
        </template>
        <template v-if="page && ready">
          <ChevronRight class="crumb-sep" />
          <span class="crumb current" aria-current="page">
            <span v-if="page.icon" class="crumb-emoji">{{ page.icon }}</span>
            <span class="truncate">{{ title.trim() || t('pages.untitled') }}</span>
          </span>
        </template>
      </nav>
      <div v-if="page && ready" class="flex shrink-0 items-center gap-0.5">
        <button type="button" class="status hover:underline" :class="{ 'text-warn-text': failed }" aria-live="polite" :title="t('history.open')" data-testid="page-status" @click="openHistory">{{ status }}</button>
        <button v-if="page.restricted" type="button" class="pill ml-1.5" :title="t('access.title')" data-testid="page-lock" @click="openAccess"><Lock class="h-3 w-3" />{{ t('access.restricted') }}</button>
        <span v-if="viewOnly" class="pill ml-1.5"><Users class="h-3 w-3" />{{ t('editor.viewOnly') }}</span>
        <template v-if="editable">
          <template v-if="editing">
            <div class="seg ml-2 hidden sm:inline-flex" role="tablist" :title="t('editor.modeHint')">
              <button role="tab" :aria-selected="mode === 'visual'" :class="{ on: mode === 'visual' }" @click="switchMode('visual')">{{ t('editor.modeVisual') }}</button>
              <button role="tab" :aria-selected="mode === 'markdown'" :class="{ on: mode === 'markdown' }" @click="switchMode('markdown')">{{ t('editor.modeMarkdown') }}</button>
            </div>
            <Button size="sm" class="ml-1.5" @click="stopEdit"><Check class="h-3.5 w-3.5" />{{ t('editor.doneEditing') }}</Button>
          </template>
          <Button variant="secondary" size="sm" v-else class="ml-2" :title="t('editor.edit') + ' (E)'" @click="startEdit()"><Pencil class="h-3.5 w-3.5" />{{ t('editor.edit') }}</Button>
        </template>
        <Button variant="ghost" size="icon" type="button" class="text-text-2 ml-1" :class="{ 'text-accent': rail.open }" :title="t('outline.title')" :aria-label="t('outline.title')" :aria-pressed="rail.open" data-testid="outline-toggle" @click="setRailOpen(!rail.open)">
          <ListTree class="h-[18px] w-[18px]" />
        </Button>
        <Button variant="ghost" size="icon"
          v-if="!page.trashed_at"
          class="text-text-2 ml-1"
          :class="{ 'fav-on': favorite }"
          :title="favorite ? t('pages.unfavorite') : t('pages.favorite')"
          :aria-label="favorite ? t('pages.unfavorite') : t('pages.favorite')"
          :aria-pressed="favorite"
          @click="toggleFavorite"
        >
          <Star class="h-[18px] w-[18px]" :fill="favorite ? 'currentColor' : 'none'" />
        </Button>
        <PresenceAvatars :people="here.others.value" class="mr-1" />
        <Button variant="ghost" size="icon" v-if="canEditWs && !page.trashed_at" ref="menuBtn" class="text-text-2" :title="t('editor.options')" :aria-label="t('editor.options')" @click="menuOpen = !menuOpen">
          <MoreHorizontal class="h-[18px] w-[18px]" />
        </Button>
      </div>
    </div>

    <!-- Not found -->
    <div v-if="missing" class="empty-state mx-auto max-w-md px-4 pt-24">
      <FileText class="mx-auto mb-3 h-10 w-10 text-text-faint" :stroke-width="1.5" />
      <p class="text-[15px] text-text-2">{{ t('editor.notFound') }}</p>
      <Button as-child variant="outline" size="sm"><RouterLink v-if="ws" class="mt-4" :to="{ name: 'ws-pages', params: { ws: wsId } }">{{ t('editor.backToPages') }}</RouterLink></Button>
    </div>

    <!-- Loading -->
    <div v-else-if="!page || !ready" class="page-col px-4 pt-16 sm:px-8" aria-busy="true">
      <div v-if="loading" class="skeleton">
        <div class="sk sk-title shimmer" />
        <div class="sk shimmer w-[92%]" />
        <div class="sk shimmer w-[78%]" />
        <div class="sk shimmer w-[85%]" />
      </div>
    </div>

    <template v-else>
      <!-- Banners -->
      <div v-if="page.trashed_at || conflict || invalid || ws?.archived_at" class="page-col px-4 pt-2 sm:px-8">
        <div v-if="page.trashed_at" class="banner banner-crit">
          <Trash2 class="h-4 w-4 shrink-0" />
          <span class="flex-1">{{ t('editor.trashed') }}</span>
          <Button variant="secondary" size="sm" v-if="canEditWs" @click="restore"><RotateCcw class="h-3.5 w-3.5" />{{ t('pages.restore') }}</Button>
        </div>
        <div v-else-if="ws?.archived_at" class="banner">
          <Archive class="h-4 w-4 shrink-0" />
          <span class="flex-1">{{ t('ws.archivedBanner') }}</span>
        </div>
        <div v-if="conflict" class="banner banner-warn" role="alert">
          <AlertTriangle class="h-4 w-4 shrink-0" />
          <span class="flex-1">{{ t('editor.conflict') }}</span>
          <span class="flex shrink-0 gap-1.5">
            <Button variant="secondary" size="sm" @click="loadTheirs">{{ t('editor.loadTheirs') }}</Button>
            <Button size="sm" @click="keepMine">{{ t('editor.keepMine') }}</Button>
          </span>
        </div>
        <div v-if="invalid" class="banner banner-warn">
          <AlertTriangle class="h-4 w-4 shrink-0" />
          <span class="flex-1">{{ t('editor.invalid') }}</span>
        </div>
      </div>

      <!-- Cover -->
      <div v-if="coverBg" class="cover" :style="{ background: coverBg }">
        <div v-if="editable" class="cover-actions">
          <button class="cover-btn" type="button" @click="openCover">{{ t('editor.changeCover') }}</button>
          <button class="cover-btn" type="button" @click="setCover('')">{{ t('editor.remove') }}</button>
        </div>
      </div>

      <div ref="contentEl" class="px-4 sm:px-8">
        <div class="page-col">
          <header class="page-head" :class="{ 'has-cover': !!coverBg, 'has-icon': !!page.icon }">
            <button
              v-if="page.icon"
              class="page-icon"
              type="button"
              :disabled="!editable"
              :title="editable ? t('editor.changeIcon') : undefined"
              :aria-label="t('editor.changeIcon')"
              @click="openIcon"
            >
              {{ page.icon }}
            </button>
            <div v-if="editable && (!page.icon || !coverBg)" class="page-add">
              <Button variant="ghost" size="sm" v-if="!page.icon" class="text-text-3" type="button" @click="openIcon"><Smile class="h-4 w-4" />{{ t('editor.addIcon') }}</Button>
              <Button variant="ghost" size="sm" v-if="!coverBg" class="text-text-3" type="button" @click="setCover(randomCover())"><Image class="h-4 w-4" />{{ t('editor.addCover') }}</Button>
            </div>
            <textarea
              ref="titleEl"
              v-model="title"
              class="page-title"
              rows="1"
              :placeholder="t('pages.untitled')"
              :readonly="!editable"
              :aria-label="t('common.name')"
              maxlength="300"
              spellcheck="true"
              @input="onTitleInput"
              @blur="saveTitle"
              @keydown.enter="onTitleEnter"
              @keydown.down="onTitleDown"
            />
          </header>

          <div v-if="offerTemplates" class="templates" data-testid="page-templates">
            <span class="cap">{{ t('pages.startWith') }}</span>
            <Button variant="secondary" size="sm" v-for="b in builtInTemplates(currentLocale())" :key="b.key" type="button" @click="useTemplate(b)">
              <component :is="BUILT_IN_ICONS[b.key]" class="h-3.5 w-3.5" />{{ t(`pages.tpl.${b.key}`) }}
            </Button>
            <Button variant="secondary" size="sm" type="button" data-testid="make-database" @click="makeDatabase"><Table2 class="h-3.5 w-3.5" />{{ t('db.database') }}</Button>
            <Button variant="secondary" size="sm" v-for="o in ownTemplates" :key="o.id" type="button" @click="useTemplate({ id: o.id })">
              <span v-if="o.icon">{{ o.icon }}</span><LayoutTemplate v-else class="h-3.5 w-3.5" />{{ o.title || t('pages.untitled') }}
            </Button>
          </div>
          <PageMeta :ws="wsId" :page-id="page.id" :tags="page.tags ?? []" :fields="page.fields ?? []" :editable="editable" @saved="onMetaSaved" />
          <RowProps v-if="parentDb" :ws="wsId" :page-id="page.id" :db-id="parentDb" :editable="editable" />
          <DatabaseView v-if="isDb" :ws="wsId" :page-id="page.id" :editable="editable" />
          <p v-if="isTemplate && editable" class="tpl-note"><LayoutTemplate class="h-3.5 w-3.5 shrink-0" />{{ t('pages.isTemplate', { fields: PLACEHOLDERS }) }}</p>

          <div v-if="shut" class="sealed-page" data-testid="page-locked">
            <LockKeyhole class="h-8 w-8 text-text-3" />
            <p class="text-[14px] text-text-2">{{ sealedMine ? t('lock.lockedHint') : t('lock.lockedOther') }}</p>
            <Button variant="secondary" v-if="sealedMine" data-testid="page-unlock" @click="openSealed">{{ t('lock.openIt') }}</Button>
          </div>
          <p v-else-if="editing && togetherOn && !together && !joinFailed" class="py-6 text-center text-[13px] text-text-3" data-testid="together-joining">{{ t('presence.joining') }}</p>
          <component
            :is="mode === 'markdown' ? MarkdownEditor : PageEditor"
            v-else-if="editing"
            :key="page.id + mode + (together ? `-t${togetherKey}` : '')"
            ref="editorRef"
            :content="draft"
            :editable="editable"
            :page-id="page.id"
            :ws="wsId"
            :together="mode === 'markdown' ? undefined : (together ?? undefined)"
            @change="onEditorChange"
            @invalid="onInvalid"
          />
          <MarkdownView v-else-if="draft.trim()" :content="draft" :editable="editable" math :terms="glossary" @toggle="onToggle" @edit="startEdit()" />
          <p v-else-if="!isDb" class="empty-read">
            {{ t('editor.emptyRead') }}
            <Button variant="link" v-if="editable" type="button" @click="startEdit()"><Pencil class="h-4 w-4" />{{ t('editor.edit') }}</Button>
          </p>

          <!-- Linked from -->
          <section v-if="linkedFrom" class="subpages" data-testid="backlinks">
            <h2 class="cap mb-1.5 px-2">{{ t('editor.linkedFrom') }}</h2>
            <RouterLink v-for="b in backlinks.pages" :key="b.id" :to="{ name: 'ws-page', params: { ws: wsId, page: b.id } }" class="sub-row">
              <span v-if="b.icon" class="sub-icon">{{ b.icon }}</span>
              <FileText v-else class="h-[18px] w-[18px] shrink-0 text-text-3" :stroke-width="1.8" />
              <span class="truncate" :class="{ 'text-text-3': !b.title }">{{ b.title || t('pages.untitled') }}</span>
            </RouterLink>
            <RouterLink v-for="b in backlinks.tasks" :key="b.id" :to="{ name: 'ws-tasks', params: { ws: wsId, list: 'all' }, query: { task: b.id } }" class="sub-row">
              <CheckCircle2 class="h-[18px] w-[18px] shrink-0" :class="b.done ? 'text-ok' : 'text-text-3'" :stroke-width="1.8" />
              <span class="truncate" :class="{ 'text-text-3 line-through': b.done }">{{ b.title }}</span>
            </RouterLink>
          </section>

          <!-- Pages inside -->
          <section v-if="!isDb && (children.length || editable)" class="subpages">
            <h2 v-if="children.length" class="cap mb-1.5 px-2">{{ t('editor.subpages') }}</h2>
            <RouterLink v-for="c in children" :key="c.id" :to="{ name: 'ws-page', params: { ws: wsId, page: c.id } }" class="sub-row">
              <span v-if="c.icon" class="sub-icon">{{ c.icon }}</span>
              <FileText v-else class="h-[18px] w-[18px] shrink-0 text-text-3" :stroke-width="1.8" />
              <span class="truncate" :class="{ 'text-text-3': !c.title }">{{ c.title || t('pages.untitled') }}</span>
            </RouterLink>
            <button v-if="editable" class="sub-row sub-add" type="button" @click="addInside">
              <Plus class="h-[18px] w-[18px] shrink-0" />
              <span>{{ t('pages.addSub') }}</span>
            </button>
          </section>

        </div>
      </div>
    </template>

    <PageMenu
      v-if="menuOpen && page"
      :page-id="page.id"
      :ws="wsId"
      :anchor="menuBtn"
      :lock="!page.sealed ? (editable && !isDb && !isTemplate ? 'lock' : '') : sealedMine && sealedOpen ? 'unlock' : ''"
      @close="menuOpen = false"
      @lock="lockPage"
      @unlock="unlockPage"
    />
    <AccessSheet v-if="page && editable" :open="accessOpen" :page="page" :ws="wsId" @close="closeAccess" @changed="accessChanged" />
    <ShareSheet v-if="page" :open="shareOpen" :page-id="page.id" :editable="editable" @close="closeShare" />
    <PageHistory v-if="page" :open="historyOpen" :ws="wsId" :page-id="page.id" :title="title" :editable="editable" @close="closeHistory" @restore="restoreVersion" />
    <EmojiPicker v-if="iconOpen" :anchor="iconAnchor" :removable="!!page?.icon" @pick="setIcon" @close="iconOpen = false" />
    <CoverPicker v-if="coverOpen" :anchor="coverAnchor" :current="page?.cover ?? ''" @pick="setCover" @close="coverOpen = false" />
  </div>
</template>

<style scoped>
.sealed-page {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 48px 16px;
  text-align: center;
}
.page-view {
  min-height: 100%;
  padding-bottom: 96px;
}
.page-col {
  max-width: 740px;
  margin: 0 auto;
}
.templates {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: -4px 0 18px;
}
.templates .cap {
  margin-right: 4px;
}
.tpl-note {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: -4px 0 14px;
  font-size: 12.5px;
  color: var(--text-3);
}
.empty-read {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 0 24px;
  color: var(--text-3);
  font-size: 15px;
}

/* ---- Bar ---- */
.page-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 48px;
}
.crumbs {
  display: flex;
  align-items: center;
  gap: 2px;
  min-width: 0;
  flex: 1;
  overflow: hidden;
  font-size: 13.5px;
}
.crumb {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  max-width: 220px;
  padding: 3px 6px;
  border-radius: 6px;
  color: var(--text-2);
  white-space: nowrap;
  transition: background 0.12s var(--ease), color 0.12s var(--ease);
}
a.crumb:hover {
  background: var(--surface-hover);
  color: var(--text);
}
.crumb.current {
  color: var(--text);
  font-weight: 500;
}
.crumb:first-child {
  flex-shrink: 0;
  max-width: 160px;
}
.crumb-emoji {
  font-size: 14px;
  line-height: 1;
}
.crumb-sep {
  width: 14px;
  height: 14px;
  flex: none;
  color: var(--text-faint);
}
.crumb-gap {
  padding: 0 4px;
  color: var(--text-3);
}
.status {
  font-size: 12.5px;
  color: var(--text-3);
  white-space: nowrap;
  max-width: 260px;
  overflow: hidden;
  text-overflow: ellipsis;
}
@media (max-width: 640px) {
  .crumb {
    max-width: 120px;
  }
  .crumb:not(.current):not(:first-child),
  .crumb-gap,
  .crumb-gap + .crumb-sep {
    display: none;
  }
  /* A phone shows the workspace's name in the bar above and the page's
     title just below: only the workspace's icon stays (back to its pages),
     and on the narrowest, nothing. */
  .crumbs > .crumb-sep,
  .crumb.current,
  .crumb:first-child > .truncate {
    display: none;
  }
}
@media (max-width: 359px) {
  .crumbs {
    display: none;
  }
}
@media (max-width: 640px) {
  .status {
    max-width: 92px;
  }
}
.fav-on {
  color: var(--yellow);
}
.fav-on:hover {
  color: var(--yellow);
}

/* ---- Banners ---- */
.banner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 10px;
  margin-top: 8px;
  padding: 9px 12px;
  border-radius: 11px;
  font-size: 13.5px;
  background: var(--fill-2);
  color: var(--text-2);
}
.banner-warn {
  background: var(--warn-bg);
  color: var(--warn-text);
}
.banner-crit {
  background: var(--crit-bg);
  color: var(--crit-text);
}
.banner [data-slot='button'] {
  white-space: nowrap;
}

/* ---- Cover ---- */
.cover {
  position: relative;
  height: clamp(130px, 26vh, 250px);
  margin-top: 8px;
}
.cover-actions {
  position: absolute;
  right: 16px;
  bottom: 12px;
  display: flex;
  gap: 6px;
  opacity: 0;
  transition: opacity 0.18s var(--ease);
}
.cover:hover .cover-actions,
.cover:focus-within .cover-actions {
  opacity: 1;
}
@media (hover: none) {
  .cover-actions {
    opacity: 1;
  }
}
.cover-btn {
  padding: 4px 10px;
  border: 0;
  border-radius: 7px;
  font-size: 12.5px;
  font-weight: 500;
  color: #1d1d1f;
  background: rgba(255, 255, 255, 0.78);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.12);
  cursor: pointer;
}
.cover-btn:hover {
  background: rgba(255, 255, 255, 0.95);
}
html.dark .cover-btn {
  color: #f5f5f7;
  background: rgba(44, 44, 46, 0.78);
}
html.dark .cover-btn:hover {
  background: rgba(58, 58, 60, 0.95);
}

/* ---- Head: icon, add buttons, title ---- */
.page-head {
  position: relative;
  padding-top: 40px;
}
.page-head.has-cover {
  padding-top: 18px;
}
.page-head.has-cover.has-icon {
  padding-top: 0;
}
.page-icon {
  display: block;
  font-size: 64px;
  line-height: 1.1;
  padding: 2px 6px;
  margin-left: -6px;
  border: 0;
  border-radius: 12px;
  background: transparent;
  cursor: pointer;
  transition: background 0.12s var(--ease);
}
.page-icon:hover:not(:disabled) {
  background: var(--surface-hover);
}
.page-icon:disabled {
  cursor: default;
}
.has-cover .page-icon {
  margin-top: -40px;
  position: relative;
}
.page-add {
  display: flex;
  gap: 4px;
  margin-left: -10px;
  margin-top: 6px;
  min-height: 28px;
  opacity: 0;
  transition: opacity 0.18s var(--ease);
}
.page-head:hover .page-add,
.page-head:focus-within .page-add {
  opacity: 1;
}
@media (hover: none) {
  .page-add {
    opacity: 1;
  }
}
.page-title {
  display: block;
  width: 100%;
  margin: 6px 0 14px;
  padding: 0;
  border: 0;
  outline: none;
  resize: none;
  overflow: hidden;
  background: transparent;
  color: var(--text);
  font: 700 34px/1.18 var(--font-display);
  letter-spacing: -0.025em;
  caret-color: var(--ws);
}
.page-title::placeholder {
  color: var(--text-faint);
}
.page-title:focus-visible {
  box-shadow: none;
}
@media (max-width: 640px) {
  .page-title {
    font-size: 28px;
  }
  .page-icon {
    font-size: 52px;
  }
}

/* ---- Pages inside ---- */
.subpages {
  margin-top: 28px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
}
.sub-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 10px;
  min-height: 36px;
  padding: 6px 8px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--text);
  font-size: 15px;
  text-align: left;
  cursor: pointer;
  transition: background 0.12s var(--ease);
}
.sub-row:hover {
  background: var(--surface-hover);
}
.sub-icon {
  width: 18px;
  text-align: center;
  font-size: 16px;
  line-height: 1;
}
.sub-add {
  color: var(--text-3);
}
.sub-add:hover {
  color: var(--text-2);
}

/* ---- Loading ---- */
.skeleton .sk {
  height: 14px;
  margin-top: 14px;
  border-radius: 7px;
}
.skeleton .sk-title {
  height: 34px;
  width: 55%;
  margin: 0 0 28px;
  border-radius: 9px;
}
</style>
