// Tasks' views: one place for a workspace's task lists, shown as a List, a
// Board or a Timeline (and Charts beside them). Each view is its own route,
// on the same list key: a list's id, or a smart list's (today, scheduled,
// all, completed) or a saved smart list's id.
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { TaskView } from '@/stores/prefs'

export const TASK_VIEW_ROUTE: Record<TaskView, string> = { list: 'ws-tasks', board: 'ws-board', timeline: 'ws-timeline' }

// Smart lists that make sense on a board and a timeline (open tasks, from
// every list); Completed and saved smart lists are shown as a list only.
export const SMART_VIEWABLE = ['today', 'scheduled', 'all']

/** The views a list key can be shown in (isList: the key is a task list's id). */
export function viewsFor(key: string, isList: boolean): TaskView[] {
  return isList || !key || SMART_VIEWABLE.includes(key) ? ['list', 'board', 'timeline'] : ['list']
}

/**
 * The task open in a view's panel, and `?task=<id>` in the address: a link
 * (⌘K, a notification, the Today page) opens that task in whichever view the
 * list shows (List, Board or Timeline). Going to another task (J, K) or
 * closing lets go of the address's one, so the same link opens it again.
 */
export function useOpenTask() {
  const route = useRoute()
  const router = useRouter()
  const openTask = ref('')
  watch(
    () => route.query.task,
    (id) => {
      if (typeof id === 'string' && id) openTask.value = id
    },
    { immediate: true },
  )
  watch(openTask, (id) => {
    const q = route.query.task
    if (typeof q === 'string' && q && q !== id) void router.replace({ query: { ...route.query, task: undefined } })
  })
  const closeTask = () => (openTask.value = '')
  return { openTask, closeTask }
}
