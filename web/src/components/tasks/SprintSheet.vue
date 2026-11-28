<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plus, Pencil, Trash2, Flag, ChevronDown } from '@lucide/vue'
import Overlay from '@/components/ui/Overlay.vue'
import Confirm from '@/components/ui/Confirm.vue'
import { Button } from '@/components/shadcn/button'
import { Input } from '@/components/shadcn/input'
import { Textarea } from '@/components/shadcn/textarea'
import { NativeSelect } from '@/components/shadcn/native-select'
import { useTasksStore } from '@/stores/tasks'
import { useToastStore } from '@/stores/toast'
import { gitApi, type GitMilestone } from '@/api/planner'
import { addDays, dateStr, fmtDate, parseDate, todayStr } from '@/lib/dates'
import { BACKLOG, currentSprint, loadSprints, openSprints, setSprintPick, sprintPick, sprintsApi, sprintsOf, type Burndown, type Sprint } from '@/lib/sprints'

// A list's sprints: each with its days, goal and progress (done of its
// tasks), the one running today marked; made and edited here, closed (its
// unfinished tasks to another open sprint or the backlog) or deleted (its
// tasks to the backlog). One opened shows its burndown. On a git-linked
// list a sprint can stand for a milestone.
const props = defineProps<{ open: boolean; ws: string; listId: string; editable: boolean; git?: boolean }>()
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const tasks = useTasksStore()
const toast = useToastStore()

const all = computed(() => sprintsOf(props.listId))
const openOnes = computed(() => openSprints(props.listId))
const closed = computed(() => all.value.filter((s) => s.closed_at).toReversed())
const current = computed(() => currentSprint(props.listId))
const showClosed = ref(false)
const span = (s: { start: string; end: string }) => `${fmtDate(parseDate(s.start))} – ${fmtDate(parseDate(s.end), { day: 'numeric', month: 'short', year: 'numeric' })}`

// ---- the form (a new sprint or one being edited) ----
const form = ref<{ id: string; name: string; goal: string; start: string; end: string; milestone: number } | null>(null)
const milestones = ref<GitMilestone[]>([])
const busy = ref(false)
watch(
  () => props.open,
  (o) => {
    if (!o) return
    form.value = null
    opened.value = ''
    void loadSprints(props.listId, true)
  },
)
async function loadMilestones() {
  if (props.git && !milestones.value.length) milestones.value = await gitApi.milestones(props.listId).catch(() => [])
}
function newSprint() {
  // after the last one, two weeks long
  const last = all.value.reduce((m, s) => (s.end > m ? s.end : m), '')
  const start = last && last >= todayStr() ? dateStr(addDays(parseDate(last), 1)) : todayStr()
  form.value = { id: '', name: t('sprints.defaultName', { n: all.value.length + 1 }), goal: '', start, end: dateStr(addDays(parseDate(start), 13)), milestone: 0 }
  void loadMilestones()
}
function edit(s: Sprint) {
  form.value = { id: s.id, name: s.name, goal: s.goal, start: s.start, end: s.end, milestone: s.git_milestone_id ?? 0 }
  void loadMilestones()
}
const formOk = computed(() => !!form.value && !!form.value.name.trim() && !!form.value.start && !!form.value.end && form.value.end >= form.value.start)
async function save() {
  const f = form.value
  if (!f || !formOk.value || busy.value) return
  busy.value = true
  try {
    const body = {
      name: f.name.trim(), goal: f.goal.trim(), start: f.start, end: f.end,
      ...(props.git ? { git_milestone_id: f.milestone, git_milestone: milestones.value.find((m) => m.ref === f.milestone)?.title ?? '' } : {}),
    }
    if (f.id) await sprintsApi.update(f.id, body)
    else {
      const s = await sprintsApi.create(props.listId, body)
      // a list's first sprint, running now: show it
      if (!openOnes.value.length && s.start <= todayStr() && todayStr() <= s.end) setSprintPick(props.listId, s.id)
    }
    await loadSprints(props.listId, true)
    if (props.git) void tasks.load(props.ws) // a milestone's issues joined it
    form.value = null
  } catch (e: any) {
    toast.error(e.message)
  } finally {
    busy.value = false
  }
}

// ---- one opened: its burndown, closing it ----
const opened = ref('')
const burn = ref<Burndown | null>(null)
const moveTo = ref('')
async function toggle(s: Sprint) {
  if (opened.value === s.id) {
    opened.value = ''
    return
  }
  opened.value = s.id
  burn.value = null
  moveTo.value = openOnes.value.find((x) => x.id !== s.id && x.start >= s.start)?.id ?? ''
  burn.value = await sprintsApi.burndown(s.id).catch(() => null)
}
async function closeSprint(s: Sprint) {
  busy.value = true
  try {
    const r = await sprintsApi.close(s.id, moveTo.value)
    toast.success(t('sprints.closed', { name: s.name, n: r.moved }, r.moved))
    if (sprintPick(props.listId) === s.id) setSprintPick(props.listId, moveTo.value || BACKLOG)
    await Promise.all([loadSprints(props.listId, true), tasks.load(props.ws)])
    opened.value = ''
  } catch (e: any) {
    toast.error(e.message)
  } finally {
    busy.value = false
  }
}
const toDelete = ref<Sprint | null>(null)
async function destroy() {
  const s = toDelete.value
  toDelete.value = null
  if (!s) return
  try {
    await sprintsApi.remove(s.id)
    if (sprintPick(props.listId) === s.id) setSprintPick(props.listId, '')
    await Promise.all([loadSprints(props.listId, true), tasks.load(props.ws)])
  } catch (e: any) {
    toast.error(e.message)
  }
}

// ---- the burndown, as a small chart: what's left each day, and the ideal line ----
const W = 320
const H = 110
const chart = computed(() => {
  const b = burn.value
  if (!b || !b.total) return null
  const days = Math.max(1, Math.round((parseDate(b.end).getTime() - parseDate(b.start).getTime()) / 86400000))
  const x = (d: string) => (Math.round((parseDate(d).getTime() - parseDate(b.start).getTime()) / 86400000) / days) * W
  const y = (n: number) => H - (n / b.total) * H
  return {
    ideal: `M0,${y(b.total)} L${W},${y(0)}`,
    line: b.days.map((d, i) => `${i ? 'L' : 'M'}${x(d.date).toFixed(1)},${y(d.remaining).toFixed(1)}`).join(' '),
    last: b.days.at(-1),
  }
})
</script>

<template>
  <Overlay :open="open" :title="form ? (form.id ? t('sprints.edit') : t('sprints.new')) : t('sprints.title')" size="md" @close="emit('close')">
    <!-- the form -->
    <form v-if="form" class="space-y-4" data-testid="sprint-form" @submit.prevent="save">
      <div>
        <label class="label" for="sprintName">{{ t('sprints.name') }}</label>
        <Input id="sprintName" v-model="form.name" name="name" maxlength="100" required autocomplete="off" />
      </div>
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="label" for="sprintStart">{{ t('sprints.start') }}</label>
          <Input id="sprintStart" v-model="form.start" type="date" name="start" required />
        </div>
        <div>
          <label class="label" for="sprintEnd">{{ t('sprints.end') }}</label>
          <Input id="sprintEnd" v-model="form.end" type="date" name="end" :min="form.start" required />
        </div>
      </div>
      <div>
        <label class="label" for="sprintGoal">{{ t('sprints.goal') }}</label>
        <Textarea id="sprintGoal" v-model="form.goal" name="goal" rows="2" maxlength="500" :placeholder="t('sprints.goalPh')" />
      </div>
      <div v-if="git">
        <label class="label" for="sprintMilestone">{{ t('sprints.milestone') }}</label>
        <NativeSelect id="sprintMilestone" v-model.number="form.milestone" name="milestone" class="w-full">
          <option :value="0">{{ t('sprints.noMilestone') }}</option>
          <option v-for="m in milestones" :key="m.ref" :value="m.ref">{{ m.title }}</option>
        </NativeSelect>
        <p class="mt-1 text-[12px] text-text-3">{{ t('sprints.milestoneHint') }}</p>
      </div>
    </form>

    <!-- the sprints -->
    <div v-else class="space-y-3" data-testid="sprint-sheet">
      <p v-if="!all.length" class="text-[13px] leading-relaxed text-text-2">{{ t('sprints.none') }}</p>
      <div v-for="s in openOnes" :key="s.id" class="sprint-card" :class="{ now: s.id === current?.id }">
        <button type="button" class="flex w-full items-start gap-3 text-left" :aria-expanded="opened === s.id" @click="toggle(s)">
          <span class="min-w-0 flex-1">
            <span class="flex items-center gap-2">
              <span class="truncate text-[14.5px] font-semibold">{{ s.name }}</span>
              <span v-if="s.id === current?.id" class="now-pill">{{ t('sprints.now') }}</span>
              <span v-if="s.git_milestone" class="inline-flex items-center gap-1 text-[12px] text-text-3"><Flag class="h-3 w-3" />{{ s.git_milestone }}</span>
            </span>
            <span class="block text-[12.5px] text-text-3">{{ span(s) }} · {{ t('sprints.progress', { done: s.done, n: s.tasks }) }}</span>
            <span v-if="s.goal" class="mt-0.5 block text-[13px] text-text-2">{{ s.goal }}</span>
          </span>
          <ChevronDown class="mt-1 h-4 w-4 shrink-0 text-text-3 transition" :class="{ 'rotate-180': opened === s.id }" />
        </button>
        <div class="bar mt-2" aria-hidden="true"><span :style="{ width: s.tasks ? `${(s.done / s.tasks) * 100}%` : '0%' }" /></div>
        <div v-if="opened === s.id" class="mt-3 space-y-3 border-t border-line-soft pt-3">
          <div v-if="chart" class="burn">
            <svg :viewBox="`-4 -4 ${W + 8} ${H + 8}`" role="img" :aria-label="t('sprints.burndownLabel', { n: chart.last?.remaining ?? 0 })" data-testid="sprint-burndown">
              <path :d="chart.ideal" class="ideal" />
              <path :d="chart.line" class="line" />
            </svg>
            <p class="text-[12px] text-text-3">{{ t('sprints.burndown', { n: chart.last?.remaining ?? 0, total: burn?.total ?? 0 }) }}</p>
          </div>
          <p v-else-if="burn" class="text-[12.5px] text-text-3">{{ t('sprints.noTasks') }}</p>
          <div v-if="editable" class="flex flex-wrap items-end gap-2">
            <div class="min-w-[180px] flex-1">
              <label class="label" :for="`move-${s.id}`">{{ t('sprints.unfinishedTo') }}</label>
              <NativeSelect :id="`move-${s.id}`" v-model="moveTo" size="sm" class="w-full">
                <option value="">{{ t('sprints.backlog') }}</option>
                <option v-for="o in openOnes.filter((x) => x.id !== s.id)" :key="o.id" :value="o.id">{{ o.name }}</option>
              </NativeSelect>
            </div>
            <Button size="sm" type="button" :disabled="busy" data-testid="sprint-close" @click="closeSprint(s)">{{ t('sprints.close') }}</Button>
            <Button size="sm" variant="ghost" type="button" @click="edit(s)"><Pencil class="h-3.5 w-3.5" />{{ t('common.edit') }}</Button>
            <Button size="sm" variant="ghost" type="button" class="text-danger!" @click="toDelete = s"><Trash2 class="h-3.5 w-3.5" />{{ t('common.delete') }}</Button>
          </div>
        </div>
      </div>
      <div v-if="closed.length" class="pt-1">
        <button type="button" class="flex items-center gap-1 text-[13px] font-medium text-text-2" :aria-expanded="showClosed" @click="showClosed = !showClosed">
          <ChevronDown class="h-3.5 w-3.5 transition" :class="{ 'rotate-180': showClosed }" />{{ t('sprints.closedList', { n: closed.length }) }}
        </button>
        <div v-if="showClosed" class="mt-2 space-y-1.5">
          <div v-for="s in closed" :key="s.id" class="flex items-center gap-3 rounded-lg px-3 py-2 text-[13px] text-text-2 bg-fill-2">
            <span class="min-w-0 flex-1 truncate"><b class="font-medium text-text">{{ s.name }}</b> · {{ span(s) }}</span>
            <span class="shrink-0 tabular-nums">{{ t('sprints.progress', { done: s.done, n: s.tasks }) }}</span>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <template v-if="form">
        <Button variant="secondary" type="button" @click="form = null">{{ t('common.cancel') }}</Button>
        <Button type="button" :disabled="!formOk || busy" data-testid="sprint-save" @click="save">{{ form.id ? t('common.save') : t('sprints.create') }}</Button>
      </template>
      <template v-else>
        <Button v-if="editable" variant="secondary" type="button" class="mr-auto" data-testid="sprint-new" @click="newSprint"><Plus class="h-4 w-4" />{{ t('sprints.new') }}</Button>
        <Button type="button" @click="emit('close')">{{ t('common.close') }}</Button>
      </template>
    </template>
  </Overlay>

  <Confirm
    :open="!!toDelete"
    :title="t('sprints.deleteTitle', { name: toDelete?.name ?? '' })"
    :message="t('sprints.deleteBody')"
    :confirm-label="t('common.delete')"
    danger
    @confirm="destroy"
    @close="toDelete = null"
  />
</template>

<style scoped>
.sprint-card {
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
}
.sprint-card.now {
  border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
}
.now-pill {
  padding: 0 7px;
  border-radius: 999px;
  background: var(--accent-bg, color-mix(in srgb, var(--accent) 15%, transparent));
  color: var(--accent-text);
  font-size: 11px;
  font-weight: 600;
}
.bar {
  height: 4px;
  border-radius: 999px;
  background: var(--fill-2);
  overflow: hidden;
}
.bar span {
  display: block;
  height: 100%;
  background: var(--ok);
  transition: width 0.3s;
}
.burn svg {
  width: 100%;
  height: 120px;
}
.burn .ideal {
  fill: none;
  stroke: var(--text-3);
  stroke-width: 1.5;
  stroke-dasharray: 4 4;
}
.burn .line {
  fill: none;
  stroke: var(--accent);
  stroke-width: 2.5;
  stroke-linejoin: round;
  stroke-linecap: round;
}
</style>
