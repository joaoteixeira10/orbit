// Tasks' views: one place for a workspace's task lists, shown as a List, a
// Board or a Timeline (and Charts beside them). Each view is its own route,
// on the same list key: a list's id, or a smart list's (today, scheduled,
// all, completed) or a saved smart list's id.
import type { TaskView } from '@/stores/prefs'

export const TASK_VIEW_ROUTE: Record<TaskView, string> = { list: 'ws-tasks', board: 'ws-board', timeline: 'ws-timeline' }

// Smart lists that make sense on a board and a timeline (open tasks, from
// every list); Completed and saved smart lists are shown as a list only.
export const SMART_VIEWABLE = ['today', 'scheduled', 'all']

/** The views a list key can be shown in (isList: the key is a task list's id). */
export function viewsFor(key: string, isList: boolean): TaskView[] {
  return isList || !key || SMART_VIEWABLE.includes(key) ? ['list', 'board', 'timeline'] : ['list']
}
