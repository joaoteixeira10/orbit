<script setup lang="ts">
import { vCountUp, celebrate, doneHold } from '@/lib/motion'
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Plus, Settings, UserPlus, FileText, ChevronRight, Sparkles, MapPin, Check } from '@lucide/vue'
import TaskRow from '@/components/tasks/TaskRow.vue'
import TaskDetailSheet from '@/components/tasks/TaskDetailSheet.vue'
import WsIcon from '@/components/ui/WsIcon.vue'
import Avatar from '@/components/ui/Avatar.vue'
import { plannerApi, tasksApi, type Home, type Task, type Occurrence } from '@/api/planner'
import { useWorkspacesStore } from '@/stores/workspaces'
import { useTasksStore } from '@/stores/tasks'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { onLiveEvent } from '@/lib/live'
import { CLIENT_ID } from '@/lib/api'
import { ICONS, MODULE_ROUTES } from '@/lib/icons'
import { ensureNoteColorStyles } from '@/components/notes/noteColors'
import NoteCapture from '@/components/notes/NoteCapture.vue'
import { useNotesStore } from '@/stores/notes'
import type { Note, NoteInput } from '@/api/planner'
import { orderedItems } from '@/components/notes/noteModel'
import { todayStr, dateStr, startOfDay, addDays, fmtDate, fmtTime, relDay, sameDay, allDayDate, parseDate, countdown, dueLabel } from '@/lib/dates'
import WorkspaceFeed from '@/components/WorkspaceFeed.vue'
import HolidayChip from '@/components/holiday/HolidayChip.vue'
import HolidayCorner from '@/components/holiday/HolidayCorner.vue'
import HolidayHang from '@/components/holiday/HolidayHang.vue'
import { useHolidayStore } from '@/stores/holiday'
import { habitsApi, counts as habitCounts, doneInWeek, mondayOf, type Habit } from '@/lib/habits'
import AppCard from '@/components/AppCard.vue'
import { loadMyApps, myApps } from '@/lib/connectedApps'
import { Button } from '@/components/shadcn/button'

// Home. At / it is Today across every workspace: what's late and due, the
// week's events, recently edited pages and pinned notes. At /w/:ws it is
// that workspace's overview, with its modules and members.
ensureNoteColorStyles()
const route = useRoute()
const wss = useWorkspacesStore()
const tasks = useTasksStore()
const auth = useAuthStore()
const toast = useToastStore()
const { t } = useI18n()

const wsId = computed(() => (typeof route.params.ws === 'string' ? route.params.ws : ''))
const workspace = computed(() => wss.byId(wsId.value))
// A holiday theme dresses the overview (mine and a workspace's): what hangs
// along the top, the cards' art, the bars; the countdown and the capture
// line on mine. Its colours and what falls are the shell's, on every page.
const holiday = useHolidayStore()
const themed = computed(() => !!holiday.active)
// A holiday or a season: what hangs and the cards' corners.
const dressed = computed(() => !!holiday.look)

// Today's habits: those that count today (a weekly one, any day), with a tick.
const todayHabits = computed(() => (data.value?.habits ?? []).filter((h) => habitCounts(h, new Date())))
const habitDone = (h: Habit) => h.checks.includes(todayStr())
const habitWeek = (h: Habit) => doneInWeek(new Set(h.checks), mondayOf(new Date()))
async function toggleHabit(h: Habit) {
  const day = todayStr()
  const done = !habitDone(h)
  // At once on screen; the server's answer replaces it.
  h.checks = done ? [...h.checks, day].sort() : h.checks.filter((x) => x !== day)
  try {
    const fresh = await habitsApi.check(h.id, day, done)
    h.checks = fresh.checks
    if (done && todayHabits.value.every(habitDone)) celebrate()
  } catch (e: any) {
    h.checks = done ? h.checks.filter((x) => x !== day) : [...h.checks, day].sort()
    toast.error(e.message)
  }
}
// Connected apps' cards (your own Home only): those with a card to show
// that are set to show on Home.
const appsOn = computed(() => !wsId.value && auth.features.connected_apps !== false)
const apps = computed(() => (appsOn.value ? (myApps.value ?? []).filter((a) => a.card_url && a.show_on_home) : []))
watch(appsOn, (on) => on && void loadMyApps(), { immediate: true })
const habitsLink = computed(() => {
  const ws = wsId.value || todayHabits.value[0]?.workspace_id
  return ws ? { name: 'ws-habits', params: { ws } } : null
})
// Something hangs along the top (the greeting moves down to make room).
const hung = computed(() => dressed.value && !!(holiday.look?.decor || holiday.look?.extraDecor))
const data = ref<Home | null>(null)
const loading = ref(true)

async function load() {
  const today = todayStr()
  const from = startOfDay(new Date())
  try {
    data.value = await plannerApi.home({ today, from: from.toISOString(), to: addDays(from, 7).toISOString(), ws: wsId.value || undefined })
  } catch (e: any) {
    if (e.status !== 404) toast.error(e.message)
  } finally {
    loading.value = false
  }
}
watch(wsId, () => {
  loading.value = true
  data.value = null
  void load()
  if (wsId.value && (workspace.value?.member_count ?? 1) > 1) void wss.loadMembers(wsId.value).catch(() => {})
})
let timer: ReturnType<typeof setTimeout> | null = null
let off: (() => void) | null = null
onMounted(() => {
  void load()
  if (wsId.value && (workspace.value?.member_count ?? 1) > 1) void wss.loadMembers(wsId.value).catch(() => {})
  off = onLiveEvent('ws', (e) => {
    if (e.origin === CLIENT_ID || (wsId.value && e.ws !== wsId.value)) return
    if (timer) clearTimeout(timer)
    timer = setTimeout(load, 300)
  })
})
onUnmounted(() => off?.())

// ---- Greeting ----
const name = computed(() => (auth.user?.display_name || auth.user?.username || '').split(' ')[0])
const greeting = computed(() => {
  const h = new Date().getHours()
  return t(h < 5 ? 'home.evening' : h < 12 ? 'home.morning' : h < 19 ? 'home.afternoon' : 'home.evening', { name: name.value })
})
const dateLine = computed(() => {
  const s = fmtDate(new Date(), { weekday: 'long', day: 'numeric', month: 'long' })
  return s.charAt(0).toUpperCase() + s.slice(1)
})

// ---- Tasks ----
const listColor = (x: Task) => wss.byId(x.workspace_id)?.color
const wsName = (x: Task) => (wsId.value ? '' : wss.byId(x.workspace_id)?.name ?? '')
const justDone = ref(new Set<string>())
async function toggle(x: Task) {
  const w = wss.byId(x.workspace_id)
  if (!w || w.role === 'viewer') return
  justDone.value.add(x.id)
  x.done = !x.done
  // The last one for today done: a little celebration.
  const day = data.value ? [...data.value.overdue, ...data.value.today] : []
  if (x.done && day.includes(x) && day.every((y) => y.done)) celebrate()
  // It goes after a moment counted from the tick, not from the server's answer.
  const gone = new Promise((ok) => setTimeout(ok, doneHold()))
  try {
    const r = await tasksApi.update(x.id, { completed: x.done })
    if (r.repeated) toast.success(t('tasks.repeated', { date: relDay(r.task.due!) }))
    if (tasks.tasks[x.workspace_id]) tasks.put(x.workspace_id, r.task)
  } catch (e: any) {
    x.done = !x.done
    toast.error(e.message)
  }
  await gone
  justDone.value.delete(x.id)
  void load()
}
const openTask = ref<{ ws: string; id: string } | null>(null)
async function open(x: Task) {
  if (!tasks.tasks[x.workspace_id]) await tasks.load(x.workspace_id).catch(() => {})
  openTask.value = { ws: x.workspace_id, id: x.id }
}
function closeTask() {
  openTask.value = null
  void load()
}

// Upcoming tasks grouped by day.
const upcomingByDay = computed(() => {
  const groups = new Map<string, Task[]>()
  for (const x of data.value?.upcoming ?? []) groups.set(x.due!, [...(groups.get(x.due!) ?? []), x])
  return [...groups]
})

// An event's bar: its calendar's colour — in a holiday or season theme, the theme's
// colours in turn (one per calendar colour, as they come), and the festive
// stripes for public holidays.
const barColors = computed(() => {
  const m = new Map<string, string>()
  const bars = holiday.look?.art.bars ?? []
  for (const e of data.value?.events ?? []) if (e.kind !== 'holiday' && !m.has(e.color)) m.set(e.color, bars[m.size % bars.length])
  return m
})
function barOf(e: Occurrence): string {
  if (!holiday.look) return e.color
  return e.kind === 'holiday' ? 'var(--h-festive)' : barColors.value.get(e.color) || e.color
}

// ---- Events, grouped by day ----
const eventsByDay = computed(() => {
  const days: { day: Date; items: Occurrence[] }[] = []
  const today = startOfDay(new Date())
  for (let i = 0; i < 7; i++) {
    const d = addDays(today, i)
    const items = (data.value?.events ?? []).filter((e) => {
      if (e.all_day) {
        const s = parseDate(allDayDate(e.start))
        const end = parseDate(allDayDate(e.end))
        return d >= s && d < end
      }
      const s = new Date(e.start)
      const end = new Date(e.end)
      return sameDay(s, d) || (s < d && end > d)
    })
    if (items.length) days.push({ day: d, items })
  }
  return days
})
const now = ref(Date.now())
const tick = setInterval(() => (now.value = Date.now()), 60000)
onUnmounted(() => clearInterval(tick))
const isNow = (e: Occurrence) => !e.all_day && new Date(e.start).getTime() <= now.value && new Date(e.end).getTime() > now.value

// ---- Workspace overview ----
const moduleRoute: Record<string, string> = MODULE_ROUTES
const modules = computed(() => (workspace.value?.modules ?? []).filter((m) => m !== 'home'))
const moduleIcon = (key: string) => ICONS[wss.modules.find((m) => m.key === key)?.icon ?? ''] ?? FileText
const members = computed(() => wss.members[wsId.value] ?? [])
function newWorkspace() {
  window.dispatchEvent(new CustomEvent('orbit:new-workspace'))
}
function settings(tab: 'general' | 'members' = 'general') {
  window.dispatchEvent(new CustomEvent('orbit:settings', { detail: { ws: wsId.value, tab } }))
}
// ---- Quick Notes (Today only): jot here; they wait in Quick Notes ----
const notesStore = useNotesStore()
async function jot(body: NoteInput) {
  try {
    await notesStore.create('me', body)
    await load()
  } catch (e: any) {
    toast.error(e.message)
  }
}
const noteLink = (n: Note) =>
  n.workspace_id ? { name: 'ws-notes', params: { ws: n.workspace_id }, query: { note: n.id } } : { name: 'my-notes', query: { note: n.id } }
const noteWhere = (n: Note) => (n.workspace_id ? wss.byId(n.workspace_id)?.name ?? '' : t('notes.mine.title'))

const nothing = computed(() => !!data.value && !data.value.overdue.length && !data.value.today.length && !data.value.upcoming.length && !data.value.events.length)
</script>

<template>
  <div class="home" :class="{ hung }">
    <HolidayHang v-if="dressed" />
    <!-- Header -->
    <header v-if="workspace" class="mb-8 flex flex-wrap items-center gap-4">
      <WsIcon :icon="workspace.icon" :color="workspace.color" :size="56" :name="workspace.name" />
      <div class="min-w-0 flex-1">
        <h1 class="large-title truncate">{{ workspace.name }}</h1>
        <p class="subhead mt-0.5 truncate">{{ workspace.description || t(`templates.${workspace.kind}.name`) }}</p>
      </div>
      <div class="flex items-center gap-2">
        <button v-if="members.length > 1" class="flex -space-x-2" :title="t('ws.members')" @click="settings('members')">
          <Avatar v-for="m in members.slice(0, 4)" :key="m.user_id" :name="m.display_name || m.username" :src="m.avatar_url" :size="30" class="ring-2 ring-(--bg)" />
        </button>
        <Button variant="secondary" size="sm" v-if="workspace.role === 'owner'" @click="settings('members')"><UserPlus class="h-4 w-4" />{{ t('ws.invite') }}</Button>
        <Button variant="ghost" size="icon" class="text-text-2" :title="t('ws.settings')" @click="settings()"><Settings class="h-[18px] w-[18px]" /></Button>
      </div>
    </header>
    <header v-else class="mb-6">
      <p class="eyebrow text-[14px] font-medium text-text-2">{{ dateLine }}</p>
      <div class="mt-1 flex flex-wrap items-center gap-x-3.5 gap-y-2">
        <h1 class="large-title">{{ greeting }}</h1>
        <HolidayChip v-if="themed" />
      </div>
    </header>
    <NoteCapture
      v-if="!workspace && !auth.privileges.read_only"
      class="jot-box mb-8"
      :placeholder="themed ? t(`holiday.placeholder.${holiday.active!.id}`) : t('notes.mine.capture')"
      @create="jot"
    />

    <p v-if="workspace?.archived_at" class="mb-6 rounded-lg border border-border px-4 py-2.5 text-[13px] text-text-2">{{ t('ws.archivedBanner') }}</p>

    <!-- Module shortcuts (workspace overview) -->
    <div v-if="workspace && modules.length" class="mods mb-8">
      <RouterLink v-for="(m, i) in modules" :key="m" :to="{ name: moduleRoute[m] ?? 'ws', params: { ws: workspace.id } }" class="mod card relative">
        <HolidayCorner v-if="dressed" :card="2 + i" />
        <span class="tile h-9 w-9 rounded-[10px]" :style="{ '--tile': workspace.color }"><component :is="moduleIcon(m)" class="h-5 w-5" :stroke-width="2.2" /></span>
        <span class="mt-3 block text-[15px] font-semibold">{{ t(`modules.${m}`) }}</span>
        <span class="block text-[12px] leading-snug text-text-3">{{ t(`modules.${m}Desc`) }}</span>
      </RouterLink>
    </div>

    <!-- First run: no workspaces -->
    <div v-if="!workspace && wss.loaded && !wss.active.length" class="hero card">
      <Sparkles class="mx-auto h-10 w-10 text-accent" :stroke-width="1.6" />
      <h2 class="title-2 mt-4">{{ t('home.welcome') }}</h2>
      <p class="subhead mx-auto mt-2 max-w-md">{{ t('home.welcomeHint') }}</p>
      <Button size="lg" v-if="auth.canCreateWorkspaces" class="mt-6" @click="newWorkspace"><Plus class="h-5 w-5" />{{ t('ws.new') }}</Button>
      <p v-else class="footnote mt-6">{{ t('home.askInvite') }}</p>
    </div>

    <template v-else-if="data">
    <div class="widgets">
      <!-- Today -->
      <section class="widget card relative p-5">
        <HolidayCorner v-if="dressed" :card="0" />
        <h2 class="widget-title w-today">{{ t('home.today') }}<span v-count-up="data.overdue.length + data.today.length || ''" class="count" /></h2>
        <template v-if="data.overdue.length">
          <h3 class="sub text-crit-text">{{ t('tasks.overdue') }}</h3>
          <TaskRow
            v-for="x in data.overdue"
            :key="x.id"
            :task="x"
            :color="listColor(x)"
            :workspace-name="wsName(x)"
            compact
            :editable="wss.byId(x.workspace_id)?.role !== 'viewer'"
            class="border-b border-(--line-soft)"
            @toggle="toggle(x)"
            @open="open(x)"
          />
        </template>
        <TaskRow
          v-for="x in data.today"
          :key="x.id"
          :task="x"
          :color="listColor(x)"
          :workspace-name="wsName(x)"
          compact
          :editable="wss.byId(x.workspace_id)?.role !== 'viewer'"
          class="border-b border-(--line-soft)"
          @toggle="toggle(x)"
          @open="open(x)"
        />
        <p v-if="!data.overdue.length && !data.today.length" class="empty-line">{{ t('home.nothingToday') }}</p>
      </section>

      <!-- This week -->
      <section v-if="upcomingByDay.length" class="widget card relative p-5">
        <HolidayCorner v-if="dressed" :card="2" />
        <h2 class="widget-title">{{ t('home.thisWeek') }}</h2>
        <div v-for="[day, list] in upcomingByDay" :key="day" class="mb-2">
          <h3 class="sub">{{ relDay(day) }}</h3>
          <TaskRow
            v-for="x in list"
            :key="x.id"
            :task="x"
            :color="listColor(x)"
            :workspace-name="wsName(x)"
            compact
            :editable="wss.byId(x.workspace_id)?.role !== 'viewer'"
            @toggle="toggle(x)"
            @open="open(x)"
          />
        </div>
      </section>
      <!-- Up next: events -->
      <section class="widget card relative p-5">
        <HolidayCorner v-if="dressed" :card="1" />
        <h2 class="widget-title w-next">{{ t('home.upNext') }}</h2>
        <div v-for="g in eventsByDay" :key="dateStr(g.day)" class="mb-3">
          <h3 class="sub">{{ relDay(dateStr(g.day)) }}</h3>
          <RouterLink
            v-for="e in g.items"
            :key="e.id + e.start"
            :to="{ name: 'ws-calendar', params: { ws: e.workspace_id }, query: { date: dateStr(g.day) } }"
            class="event"
            :class="{ now: isNow(e) }"
          >
            <span class="bar" :style="{ background: barOf(e) }" />
            <span class="min-w-0 flex-1">
              <span class="block truncate text-[14px] font-medium">{{ e.title }}</span>
              <span class="flex items-center gap-2 text-[12px] text-text-3">
                <span>{{ e.all_day ? t('home.allDay') : `${fmtTime(new Date(e.start))} – ${fmtTime(new Date(e.end))}` }}</span>
                <span v-if="e.location" class="inline-flex min-w-0 items-center gap-0.5 truncate"><MapPin class="h-3 w-3 shrink-0" />{{ e.location }}</span>
                <span v-if="!wsId">{{ wss.byId(e.workspace_id)?.name }}</span>
              </span>
            </span>
            <span v-if="isNow(e)" class="pill bg-crit-bg! text-crit-text!">{{ t('home.now') }}</span>
          </RouterLink>
        </div>
        <p v-if="!eventsByDay.length" class="empty-line">{{ t('home.noEvents') }}</p>
      </section>

      <!-- Today's habits -->
      <section v-if="todayHabits.length" class="widget card relative p-5" data-testid="home-habits">
        <HolidayCorner v-if="dressed" :card="3" />
        <h2 class="widget-title">
          {{ t('modules.habits') }}
          <span class="count">{{ todayHabits.filter(habitDone).length }}/{{ todayHabits.length }}</span>
          <RouterLink v-if="habitsLink" :to="habitsLink" class="ml-auto text-[13px] font-medium text-accent-text">{{ t('notes.mine.showAll') }}</RouterLink>
        </h2>
        <div v-for="h in todayHabits" :key="h.id" class="habit-row" :style="{ '--c': h.color || 'var(--accent)' }">
          <span class="emoji" aria-hidden="true">{{ h.icon || '•' }}</span>
          <span class="min-w-0 flex-1">
            <span class="block truncate text-[14.5px]" :class="{ 'text-text-3 line-through': habitDone(h) }">{{ h.title }}</span>
            <span class="block truncate text-[12px] text-text-3">
              <template v-if="h.schedule === 'weekly'">{{ t('home.habitWeek', { n: habitWeek(h), target: h.target }) }}</template>
              <template v-if="!wsId">{{ h.schedule === 'weekly' ? ' · ' : '' }}{{ wss.byId(h.workspace_id)?.name }}</template>
            </span>
          </span>
          <button
            type="button"
            class="habit-tick"
            :class="{ done: habitDone(h) }"
            :aria-pressed="habitDone(h)"
            :aria-label="habitDone(h) ? t('habits.markUndone', { day: t('home.today') }) : t('habits.markDone', { day: t('home.today') })"
            data-testid="home-habit-tick"
            @click="toggleHabit(h)"
          >
            <Check v-if="habitDone(h)" class="h-4 w-4" :stroke-width="3" />
          </button>
        </div>
      </section>

      <!-- Connected apps' cards -->
      <AppCard v-for="a in apps" :key="a.id" :app="a" />

      <!-- Exams to count down to -->
      <section v-if="data.exams?.length" class="widget card relative p-5" data-testid="exams">
        <HolidayCorner v-if="dressed" :card="3" />
        <h2 class="widget-title">{{ t('school.exams') }}</h2>
        <button v-for="x in data.exams" :key="x.id" type="button" class="exam-row" @click="open(x)">
          <span class="min-w-0 flex-1 text-left">
            <span class="block truncate text-[14.5px]">{{ x.title }}</span>
            <span class="block truncate text-[12px] text-text-3">{{ dueLabel(x.due, x.due_time) }}<template v-if="!wsId"> · {{ wss.byId(x.workspace_id)?.name }}</template></span>
          </span>
          <span class="countdown">{{ countdown(x.due!) }}</span>
        </button>
      </section>

      <section v-if="data.notes?.length" class="widget card relative p-5">
        <HolidayCorner v-if="dressed" :card="4" />
        <h2 class="widget-title">{{ t('home.pinnedNotes') }}</h2>
        <div class="mini-notes">
          <RouterLink
            v-for="n in data.notes"
            :key="n.id"
            :to="noteLink(n)"
            class="mini-note"
            :data-note="n.color"
          >
            <span v-if="n.title" class="block truncate text-[13.5px] font-semibold">{{ n.title }}</span>
            <span v-if="!n.checklist" class="mini-body">{{ n.body }}</span>
            <span v-else class="mt-0.5 block">
              <span v-for="it in orderedItems(n.items).slice(0, 4)" :key="it.id" class="flex items-center gap-1.5 text-[12.5px]" :class="{ 'text-text-3 line-through': it.done }">
                <span class="mini-check" :class="{ on: it.done }"><Check v-if="it.done" class="h-2 w-2" :stroke-width="4" /></span>
                <span class="truncate">{{ it.text }}</span>
              </span>
            </span>
            <span v-if="!wsId" class="mt-1.5 block truncate text-[11px] text-text-3">{{ noteWhere(n) }}</span>
          </RouterLink>
        </div>
      </section>

      <!-- Quick Notes: the latest, not pinned (pinned ones are above) -->
      <section v-if="!wsId && data.mine?.length" class="widget card relative p-5">
        <HolidayCorner v-if="dressed" :card="5" />
        <h2 class="widget-title">
          {{ t('notes.mine.title') }}
          <RouterLink :to="{ name: 'my-notes' }" class="ml-auto text-[13px] font-medium text-accent-text">{{ t('notes.mine.showAll') }}</RouterLink>
        </h2>
        <div class="mini-notes">
          <RouterLink v-for="n in data.mine" :key="n.id" :to="noteLink(n)" class="mini-note" :data-note="n.color">
            <span v-if="n.title" class="block truncate text-[13.5px] font-semibold">{{ n.title }}</span>
            <span v-if="!n.checklist" class="mini-body">{{ n.body }}</span>
            <span v-else class="mt-0.5 block">
              <span v-for="it in orderedItems(n.items).slice(0, 4)" :key="it.id" class="flex items-center gap-1.5 text-[12.5px]" :class="{ 'text-text-3 line-through': it.done }">
                <span class="mini-check" :class="{ on: it.done }"><Check v-if="it.done" class="h-2 w-2" :stroke-width="4" /></span>
                <span class="truncate">{{ it.text }}</span>
              </span>
            </span>
          </RouterLink>
        </div>
      </section>

      <!-- Recent pages -->
      <section v-if="data.pages.length" class="widget card relative p-5">
        <HolidayCorner v-if="dressed" :card="6" />
        <h2 class="widget-title">{{ t('home.recentPages') }}</h2>
        <div class="grid grid-cols-1 gap-1">
          <RouterLink v-for="p in data.pages" :key="p.id" :to="{ name: 'ws-page', params: { ws: p.workspace_id, page: p.id } }" class="page-link">
            <span class="grid h-8 w-8 shrink-0 place-items-center rounded-lg border border-border text-[16px]">
              <template v-if="p.icon">{{ p.icon }}</template><FileText v-else class="h-4 w-4 text-text-3" />
            </span>
            <span class="min-w-0 flex-1">
              <span class="block truncate text-[14px] font-medium">{{ p.title || t('pages.untitled') }}</span>
              <span class="block truncate text-[12px] text-text-3">{{ wsId ? '' : wss.byId(p.workspace_id)?.name + ' · ' }}{{ relDay(p.updated_at.slice(0, 10)) }}</span>
            </span>
            <ChevronRight class="h-4 w-4 text-text-faint" />
          </RouterLink>
        </div>
      </section>

      <!-- What members did -->
      <WorkspaceFeed v-if="wsId" :ws="wsId" />

    </div>
      <p v-if="nothing" class="footnote mt-2">{{ t('home.allClear') }}</p>
    </template>

    <!-- Loading: cards in outline, a light sweeping across them. -->
    <div v-else-if="loading" class="grid gap-6 lg:grid-cols-2" aria-busy="true">
      <div v-for="i in 4" :key="i" class="card p-5">
        <div class="shimmer h-5 w-32 rounded-md" />
        <div v-for="n in 3" :key="n" class="shimmer mt-4 h-3.5 rounded-md" :style="{ width: `${92 - n * 14}%` }" />
      </div>
    </div>

    <TaskDetailSheet v-if="openTask" :open="true" :ws="openTask.ws" :task-id="openTask.id" @close="closeTask" />
  </div>
</template>

<style scoped>
.home {
  position: relative;
  container: home / inline-size;
  padding: 32px clamp(16px, 4vw, 48px) 64px;
}
.home.hung {
  padding-top: 58px;
}
/* Cards flow into balanced columns: one on phones, two on laptops, three on
   wide screens, so the page uses the width it has. */
.widgets {
  column-gap: 24px;
}
/* Opening Home: the greeting, the capture line and the cards rise in, one
   after another (styles/motion.css; still when animations are off). */
.home > header,
.jot-box,
.mods > .mod,
.widgets > .widget {
  animation: rise-in 0.55s cubic-bezier(0.2, 0.8, 0.2, 1) both;
}
.jot-box {
  animation-delay: 50ms;
}
.widgets > .widget:nth-child(1) { animation-delay: 100ms; }
.widgets > .widget:nth-child(2) { animation-delay: 160ms; }
.widgets > .widget:nth-child(3) { animation-delay: 220ms; }
.widgets > .widget:nth-child(4) { animation-delay: 280ms; }
.widgets > .widget:nth-child(5) { animation-delay: 340ms; }
.widgets > .widget:nth-child(n + 6) { animation-delay: 400ms; }
@media (min-width: 1024px) {
  .widgets {
    columns: 2;
  }
}
@media (min-width: 1800px) {
  .widgets {
    columns: 3;
  }
}
.widget {
  break-inside: avoid;
  margin-bottom: 24px;
}
.habit-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 0;
}
.habit-row .emoji {
  width: 22px;
  text-align: center;
  font-size: 16px;
}
.habit-tick {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  flex-shrink: 0;
  border-radius: 999px;
  box-shadow: inset 0 0 0 2px var(--c);
  color: #fff;
  transition: transform 0.12s var(--spring), background 0.12s;
}
.habit-tick:active {
  transform: scale(0.9);
}
.habit-tick.done {
  background: var(--c);
  box-shadow: none;
}
.widget-title {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin-bottom: 8px;
  /* shadcn's CardTitle. */
  font: 600 17px/1.3 var(--font-sans);
  letter-spacing: -0.01em;
}
.widget-title .count {
  font-weight: 600;
  color: var(--text-3);
  font-size: 15px;
}
.sub {
  margin: 10px 0 2px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-3);
}
.empty-line {
  padding: 10px 0;
  font-size: 14px;
  color: var(--text-3);
}
.event {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 8px;
  margin: 0 -8px;
  border-radius: 9px;
}
.event:hover {
  background: var(--surface-hover);
}
.event .bar {
  width: 4px;
  align-self: stretch;
  border-radius: 4px;
}
.event.now {
  background: var(--crit-bg);
}
/* A holiday theme (styles/holiday.css): its headings, date line and late. */
.holiday-main .w-today {
  color: var(--h-primary) !important;
}
.holiday-main .w-next {
  color: var(--h-secondary) !important;
}
.holiday-main .eyebrow {
  color: var(--h-icon);
}
.holiday-main .sub.text-crit-text {
  color: var(--h-late);
}
/* The jot box sits under the greeting, as wide as a widget. */
.jot-box {
  margin-left: 0;
  max-width: min(100%, 680px);
}
.mini-notes {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 10px;
}
.mini-note {
  display: block;
  min-width: 0;
  padding: 10px 12px;
  border-radius: 12px;
  background: var(--note-bg);
  box-shadow: 0 0 0 1px var(--note-line);
  transition: transform 0.18s var(--spring), box-shadow 0.18s;
}
.mini-note:hover {
  transform: translateY(-1px);
  box-shadow: 0 0 0 1px var(--note-line), var(--shadow);
}
.mini-body {
  display: -webkit-box;
  margin-top: 2px;
  overflow: hidden;
  font-size: 12.5px;
  line-height: 1.4;
  white-space: pre-line;
  -webkit-line-clamp: 4;
  -webkit-box-orient: vertical;
}
.mini-check {
  display: grid;
  flex: none;
  place-items: center;
  width: 12px;
  height: 12px;
  border-radius: 999px;
  box-shadow: inset 0 0 0 1.2px var(--text-3);
}
.mini-check.on {
  background: var(--note-ink);
  box-shadow: none;
  color: #fff;
}
.page-link {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px;
  border-radius: 10px;
}
.page-link:hover {
  background: var(--surface-hover);
}
/* As many module tiles per row as fit (two on phones). */
.mods {
  display: grid;
  gap: 12px;
  grid-template-columns: repeat(auto-fill, minmax(min(200px, calc(50% - 6px)), 1fr));
}
/* A module card lifts as the pointer comes to it, its icon a little bigger. */
.mod {
  padding: 14px;
  transition: transform 0.25s var(--spring), box-shadow 0.25s var(--ease);
}
.mod:hover {
  transform: translateY(-5px);
  box-shadow: 0 0 0 1px var(--border), 0 14px 30px -10px rgb(0 0 0 / 0.28);
}
.mod .tile {
  transition: scale 0.25s var(--spring);
}
.mod:hover .tile {
  scale: 1.12;
}
.hero {
  padding: 48px 24px;
  text-align: center;
}
.exam-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 10px;
  padding: 8px 0;
  border-bottom: 1px solid var(--border);
}
.exam-row:last-child {
  border-bottom: 0;
}
.countdown {
  flex: none;
  padding: 3px 9px;
  border-radius: 999px;
  background: color-mix(in srgb, #ff3b30 12%, transparent);
  color: var(--crit-text);
  font-size: 12.5px;
  font-weight: 600;
}
</style>
