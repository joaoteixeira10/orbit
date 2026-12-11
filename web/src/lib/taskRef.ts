import { useWorkspacesStore } from '@/stores/workspaces'
import type { Task } from '@/api/planner'

// A task's short id, "WEB-12": its workspace's key (as it is now: the owner
// may have changed it since the task was loaded) and its number.
export function taskRef(t: Pick<Task, 'workspace_id' | 'number'> & { ref?: string }): string {
  const key = useWorkspacesStore().byId(t.workspace_id)?.task_key
  if (key && t.number > 0) return `${key}-${t.number}`
  return t.ref ?? ''
}

// The link that opens it: /t/WEB-12.
export function taskRefLink(ref: string): string {
  return `${location.origin}/t/${ref}`
}
