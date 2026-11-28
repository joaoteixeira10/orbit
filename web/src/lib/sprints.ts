// Sprints: a task list's time boxes. The API, a cache per list (shared by
// the Board, Tasks and the task sheet), and which sprint each list shows —
// remembered per browser: a sprint, "backlog" (in none), or "" (all tasks).
// A list with an open sprint running today shows that one by default.
import { reactive } from 'vue'
import { api } from '@/lib/api'
import { todayStr } from '@/lib/dates'
import { onLiveEvent } from '@/lib/live'

export interface Sprint {
  id: string
  list_id: string
  workspace_id: string
  name: string
  goal: string
  start: string // YYYY-MM-DD
  end: string // YYYY-MM-DD
  closed_at?: string | null
  git_milestone_id?: number
  git_milestone?: string
  tasks: number // top-level tasks in it
  done: number
}
export type SprintInput = Partial<Pick<Sprint, 'name' | 'goal' | 'start' | 'end' | 'git_milestone_id' | 'git_milestone'>>
export interface Burndown {
  start: string
  end: string
  total: number
  days: { date: string; remaining: number }[]
}

const j = (b: unknown) => JSON.stringify(b)
export const sprintsApi = {
  list: (listId: string) => api<Sprint[]>(`/lists/${listId}/sprints`),
  create: (listId: string, b: SprintInput) => api<Sprint>(`/lists/${listId}/sprints`, { method: 'POST', body: j(b) }),
  update: (id: string, b: SprintInput) => api<Sprint>(`/sprints/${id}`, { method: 'PUT', body: j(b) }),
  remove: (id: string) => api<void>(`/sprints/${id}`, { method: 'DELETE' }),
  close: (id: string, moveTo: string) => api<{ sprint: Sprint; moved: number }>(`/sprints/${id}/close`, { method: 'POST', body: j({ move_to: moveTo }) }),
  burndown: (id: string) => api<Burndown>(`/sprints/${id}/burndown?today=${todayStr()}`),
}

/** BACKLOG: the tasks of a list in no sprint. */
export const BACKLOG = 'backlog'

const state = reactive<{ byList: Record<string, Sprint[]>; pick: Record<string, string> }>({ byList: {}, pick: {} })
const loading = new Map<string, Promise<void>>()

export function sprintsOf(listId: string): Sprint[] {
  return state.byList[listId] ?? []
}
export const openSprints = (listId: string) => sprintsOf(listId).filter((s) => !s.closed_at)
/** The open sprint running today (the earliest, when they overlap). */
export function currentSprint(listId: string): Sprint | undefined {
  const d = todayStr()
  return openSprints(listId).find((s) => s.start <= d && d <= s.end)
}

export function loadSprints(listId: string, force = false): Promise<void> {
  if (!listId) return Promise.resolve()
  if (!force && state.byList[listId]) return Promise.resolve()
  const busy = loading.get(listId)
  if (busy && !force) return busy
  const p = sprintsApi
    .list(listId)
    .then((l) => {
      state.byList[listId] = l
    })
    .catch(() => {
      state.byList[listId] ??= []
    })
    .finally(() => loading.delete(listId))
  loading.set(listId, p)
  return p
}

const pickKey = (listId: string) => `orbit_sprint_${listId}`
/** Which sprint a list shows: a sprint id, BACKLOG, or "" (all). */
export function sprintPick(listId: string): string {
  if (listId in state.pick) return state.pick[listId]
  let v: string | null = null
  try {
    v = localStorage.getItem(pickKey(listId))
  } catch {
    /* private window */
  }
  if (v !== null && (v === '' || v === BACKLOG || openSprints(listId).some((s) => s.id === v))) return v
  return currentSprint(listId)?.id ?? ''
}
export function setSprintPick(listId: string, v: string) {
  state.pick[listId] = v
  try {
    localStorage.setItem(pickKey(listId), v)
  } catch {
    /* private window */
  }
}
/** Whether a task shows under a pick. */
export function inPick(pick: string, sprintId: string | undefined): boolean {
  if (!pick) return true
  if (pick === BACKLOG) return !sprintId
  return sprintId === pick
}
/** What a task added under a pick gets ("" for all or the backlog). */
export const sprintForNew = (pick: string) => (pick && pick !== BACKLOG ? pick : '')

// Tasks changed elsewhere: the counts of the lists loaded are fresh again.
onLiveEvent('ws', (e) => {
  if (e?.what !== 'tasks') return
  for (const id of Object.keys(state.byList)) void loadSprints(id, true)
})
