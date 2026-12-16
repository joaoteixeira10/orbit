import type { Habit } from '@/lib/habits'
// The planner's endpoints: workspaces and members, pages, task lists and
// tasks, the calendar (events, subscriptions, feeds), Home and search.
// Shapes mirror the Go handlers (api/internal/api/handlers_*.go).
import type { PageField } from '@/lib/markdown'
import { api } from '@/lib/api'
import type { TaskFilter } from '@/lib/taskFilter'
import type { Database, PropValue, Props } from '@/lib/database'
import type { Upload } from '@/lib/uploads'

export type WSRole = 'owner' | 'editor' | 'viewer'
export type ModuleKey = 'home' | 'notes' | 'pages' | 'tasks' | 'calendar' | string
export type WorkspaceKind = 'school' | 'work' | 'personal' | 'shared' | 'custom'

export interface CatalogModule {
  key: ModuleKey
  icon: string
  soon: boolean
}
export interface Column {
  id: string
  name: string
  color?: string
  done: boolean
  limit?: number // cards it should hold at most (0 / none: no limit)
  archived?: boolean // put away with its cards: off the board and the list until shown or restored
}
export interface Template {
  kind: WorkspaceKind
  icon: string
  color: string
  modules: ModuleKey[]
  lists: { name: string; color: string; icon: string; columns: Column[] }[]
  pages: string[]
}

export interface Workspace {
  id: string
  name: string
  icon: string
  color: string
  kind: WorkspaceKind
  description: string
  modules: ModuleKey[]
  role: WSRole
  position: number
  member_count: number
  muted: boolean // I muted others' activity in it
  created_by: string
  archived_at?: string | null
  grade_scale: number // what marks are out of (Grades): 20, 100, 10, 5
  holidays: string // the country whose public holidays its calendar shows ("" none)
  assistant_off: boolean // the built-in assistant is kept out of it
  assistant_notes: string // what the assistant is told about it
  task_key: string // its tasks' short ids: WEB in WEB-12
  created_at: string
  updated_at: string
}
export interface Member {
  user_id: string
  username: string
  display_name: string
  avatar_url: string
  role: WSRole
  direct_role?: WSRole | '' // their own ("" in only through groups)
  groups?: string[] // the groups that bring them in
  joined_at: string
}

export interface PageSummary {
  id: string
  workspace_id: string
  parent_id: string | null
  folder_id?: string // a folder it's filed in
  restricted?: boolean // only some people see it (and what's under it)
  glossary?: boolean // its terms are explained in the workspace's other pages
  title: string
  icon: string
  rank: number
  updated_at: string
  trashed_at?: string | null
  favorite: boolean
  template?: boolean // offered when a new page starts empty
  db?: Database // it's a database of the pages inside it
  props?: Props // its values, as a row of its parent's database
  tags?: string[] // any page's tags
  sealed?: boolean // locked (lib/lock): its text sealed with someone's PIN
}
export interface Page extends PageSummary {
  sealed_by?: string // who locked it (only they open it)
  cipher?: string // a locked page's Markdown, sealed
  fields?: PageField[] // its own properties (any page)
  cover: string
  content: string
  version: number
  created_by: string
  updated_by: string
  created_at: string
  can_edit: boolean
  allowed_users?: string[] // a restricted page's
}

// A page as it was after a save (one person's saves close together are one).
export interface PageVersion {
  id: string
  version: number
  title: string
  content?: string
  user_id: string
  restored?: number // the version it put back
  via?: 'assistant' | 'mcp' // saved for them by the assistant, or an app through MCP
  created_at: string
  updated_at: string
  chars?: number
}

export interface TaskList {
  id: string
  workspace_id: string
  name: string
  color: string
  icon: string
  columns: Column[]
  rank: number
  open_count: number
  done_count?: number
  folder_id?: string // the folder it's the project of
  git?: GitLink // the list holds a repository's issues
  archived_at?: string | null // put away: out of Today, the calendar, reminders
}
// A list's link to a repository on Gitea / Forgejo or GitHub.
export interface GitLink {
  host: string
  owner: string
  repo: string
  mode: 'issues' | 'labels' | 'project'
  url: string
  synced_at?: string
  last_error?: string
  linked_by: string
  bot_login?: string // members without their own account act as this bot ("" = read only)
  write: 'own' | 'bot' | 'none' // how my changes reach git; none = I can only read
  instant: boolean // a webhook tells Orbit of changes on git
  hook_at?: string // its last post
}
export interface GitHookSetup {
  auto: boolean // Orbit made the webhook
  url: string
  secret?: string // to add it by hand (shown once)
}
export interface GitMilestone {
  ref: number
  title: string
  due_on?: string
}
export interface Task {
  id: string
  workspace_id: string
  number: number // its place in its workspace's count: 12 in WEB-12
  ref?: string // its short id, as the server had it
  list_id: string
  column_id: string
  parent_id: string | null
  title: string
  notes: string
  priority: 0 | 1 | 2 | 3
  estimate?: number // minutes (0 / none: not estimated)
  kind: '' | 'exam' // an exam is counted down to
  tags: string[]
  start: string | null // YYYY-MM-DD (floating), on or before due: the timeline bar's left end
  due: string | null // YYYY-MM-DD (floating)
  due_time: string | null // HH:MM
  repeat: string // RRULE
  rank: number
  completed_at: string | null
  done: boolean
  assignee_ids: string[] // who it's for
  assignee_id: string | null // the first of them (older clients)
  comment_count: number
  created_by: string
  created_at: string
  updated_at: string
  // Its issue or pull request on git (a task of a linked list, or linked by hand).
  git_host?: string
  git_repo?: string // owner/repo
  git_number?: number
  git_url?: string
  git_state?: 'open' | 'closed' | 'merged'
  git_pull?: boolean
  git_dirty?: boolean // a change didn't reach git yet
  git_error?: string // in a change's answer: saved, but git refused it
  git_milestone?: string // its issue's milestone (a linked list's task)
  git_milestone_id?: number
  focus_minutes?: number // time focused on it
  goal_id?: string // the goal it counts towards
  sprint_id?: string // the sprint of its list it's in (none: the backlog)
  waits_on?: string[] // tasks it starts after (finish-to-start)
}
export interface TaskInput {
  list_id?: string
  column_id?: string
  parent_id?: string
  title?: string
  notes?: string
  priority?: number
  estimate?: number // minutes (0 clears)
  kind?: 'task' | 'exam' // "task" makes it a plain task again
  git_milestone_id?: number // a linked list's task: a milestone's ref (0 = none)
  goal_id?: string // a goal of its workspace ("" none)
  sprint_id?: string // a sprint of its list ("" the backlog)
  git_milestone?: string
  tags?: string[]
  start?: string // "" clears
  due?: string // "" clears
  due_time?: string
  repeat?: string
  assignee_ids?: string[]
  completed?: boolean
  after_id?: string
  waits_on?: string[] // the whole list
}

// A quick note: a short text, or a checklist (items) when checklist is set.
export type NoteColor = '' | 'yellow' | 'orange' | 'red' | 'pink' | 'purple' | 'blue' | 'teal' | 'green' | 'brown' | 'gray'
export interface NoteItem {
  id: string // "" for a new item; the server gives it one
  text: string
  done: boolean
}
export interface Note {
  id: string
  workspace_id: string // "" for a personal note (Quick Notes)
  owner_id: string // personal notes: whose
  title: string
  body: string
  checklist: boolean
  items: NoteItem[]
  color: NoteColor
  pinned: boolean
  lang: string // how its text is coloured: "" guessed, "text", "markdown", a code language
  rank: number
  created_by: string
  updated_by: string
  created_at: string
  updated_at: string
  attachments?: Upload[] // files on the note (in lists)
  remind_at?: string | null // a one-off reminder
  drawing?: { id: string; preview: string } // its drawing (Excalidraw)
  // Locked (lib/lock): its text only as cipher, sealed with sealed_by's PIN.
  sealed?: boolean
  sealed_by?: string
  cipher?: string
}
export interface NoteInput {
  title?: string
  body?: string
  checklist?: boolean // switching converts the lines (text ↔ items)
  items?: NoteItem[]
  color?: NoteColor
  pinned?: boolean
  lang?: string
  remind_at?: string // RFC 3339; "" takes it off
  lock?: boolean // true: lock it (with cipher); false: remove the lock (with its text)
  cipher?: string // a locked note's text, sealed
}

// One entry of the notification inbox. It says what happened (kind, verb,
// params), not the sentence: lib/inbox.ts words it in the reader's language.
export interface InboxItem {
  id: string
  kind: 'reminder' | 'assigned' | 'comment' | 'workspace' | 'activity' | 'git' | 'digest'
  verb: string
  workspace_id: string
  actor_id: string
  params: Record<string, any>
  link: string
  count: number
  read: boolean
  created_at: string
  updated_at: string
}
export interface PushDevice {
  id: string
  user_agent: string
  last_used_at?: string | null
  created_at: string
}

export interface Occurrence {
  kind: 'event' | 'external' | 'holiday' | 'block' // block: my time set aside for a task
  task_id?: string // a block's task
  id: string
  workspace_id: string
  subscription_id?: string
  title: string
  location?: string
  notes?: string
  start: string
  end: string
  all_day: boolean
  color: string
  own_color?: boolean // the event's own colour, not its calendar's
  recurring: boolean
  course_id?: string // a class of a course (changed in Courses)
  tz?: string // an Orbit event's own time zone
  calendar_id?: string // an extra synced calendar it's in ("" the workspace's Events)
  read_only?: boolean // that calendar may only be read: changed where it comes from
}
export interface CalendarData {
  events: Occurrence[]
  tasks: Task[]
}
export interface CalEvent {
  id: string
  workspace_id: string
  title: string
  notes: string
  location: string
  starts_at: string
  ends_at: string
  all_day: boolean
  tz: string
  rrule: string
  color: string
  remind_minutes: number | null
  exdates: string[]
  calendar_id?: string // an extra synced calendar ("" the workspace's Events)
}
export interface EventInput {
  title?: string
  notes?: string
  location?: string
  starts_at?: string
  ends_at?: string
  all_day?: boolean
  tz?: string
  rrule?: string
  color?: string
  remind_minutes?: number // < 0 removes
  calendar_id?: string // an extra synced calendar ("" the workspace's Events)
}
export interface Subscription {
  id: string
  workspace_id: string
  name: string
  url_host: string
  color: string
  refresh_minutes: number
  fetched_at?: string | null
  last_error?: string
  event_count: number
}
export interface Feed {
  id: string
  name: string
  prefix: string
  workspace_ids: string[]
  include_tasks: boolean
  last_used_at?: string | null
  created_at: string
}

export interface Home {
  overdue: Task[]
  today: Task[]
  upcoming: Task[]
  events: Occurrence[]
  pages: PageSummary[]
  notes: Note[] // pinned
  mine: Note[] // my latest personal notes, not pinned (Today only)
  exams: Task[] // the next ones (60 days), soonest first
  habits?: Habit[] // my own, from workspaces with Habits on
}
export interface SearchHit {
  kind: 'page' | 'task' | 'event' | 'note' | 'drawing' | 'journal' | 'bookmark' | 'sheet' | 'diagram' | 'file'
  id: string
  workspace_id: string
  title: string
  icon?: string
  snippet?: string
  number?: number // a task's (with its workspace's key, its short id)
  due?: string | null
  done?: boolean
  start?: string
  list_id?: string
  folder_id?: string // a file: the folder it shows in
  on_kind?: 'page' | 'task' | 'note' // a file: what it's on
  on_id?: string
}

const j = (body: unknown) => JSON.stringify(body)
const qs = (p: Record<string, string | undefined>) =>
  new URLSearchParams(Object.entries(p).filter(([, v]) => v !== undefined && v !== '') as [string, string][]).toString()

export const plannerApi = {
  catalog: () => api<{ modules: CatalogModule[]; templates: Template[] }>('/catalog'),
  home: (p: { today: string; from: string; to: string; ws?: string }) => api<Home>(`/home?${qs(p)}`),
  search: (q: string, ws?: string) => api<SearchHit[]>(`/search?${qs({ q, ws })}`),
  lookupUser: (q: string) => api<{ id: string; username: string; display_name: string; avatar_url: string }>(`/users/lookup?${qs({ q })}`),
}

export interface ImportReport {
  lists: number
  tasks: number
  pages: number
  notes: number
  events: number
  courses: number
  comments: number
  files: number
  added: string[] | null
  missing: string[] | null
  skipped: string[] | null
}

export const workspacesApi = {
  list: () => api<Workspace[]>('/workspaces'),
  get: (id: string) => api<{ workspace: Workspace; members: Member[] }>(`/workspaces/${id}`),
  create: (b: { name: string; icon?: string; color?: string; kind?: WorkspaceKind; description?: string; modules?: ModuleKey[]; starter?: boolean; locale?: string }) =>
    api<Workspace>('/workspaces', { method: 'POST', body: j(b) }),
  update: (id: string, b: Partial<{ name: string; icon: string; color: string; description: string; modules: ModuleKey[]; archived: boolean; grade_scale: number; holidays: string; assistant_off: boolean; assistant_notes: string; task_key: string }>) =>
    api<Workspace>(`/workspaces/${id}`, { method: 'PUT', body: j(b) }),
  remove: (id: string) => api<void>(`/workspaces/${id}`, { method: 'DELETE' }),
  // A whole workspace as a file (transfer) and back (import), between Orbits.
  importFile: (file: File, people: boolean) => {
    const form = new FormData()
    form.append('file', file, file.name || 'workspace.orbit.zip')
    form.append('people', String(people))
    return api<{ workspace: Workspace; report: ImportReport }>('/workspaces/import', { method: 'POST', body: form })
  },
  order: (ids: string[]) => api<void>('/me/workspace-order', { method: 'PUT', body: j({ ids }) }),
  mute: (id: string, muted: boolean) => api<void>(`/workspaces/${id}/mute`, { method: 'PUT', body: j({ muted }) }),
  members: (id: string) => api<Member[]>(`/workspaces/${id}/members`),
  addMember: (id: string, user: string, role: WSRole) => api<Member[]>(`/workspaces/${id}/members`, { method: 'POST', body: j({ user, role }) }),
  setRole: (id: string, uid: string, role: WSRole) => api<Member[]>(`/workspaces/${id}/members/${uid}`, { method: 'PUT', body: j({ role }) }),
  removeMember: (id: string, uid: string) => api<void>(`/workspaces/${id}/members/${uid}`, { method: 'DELETE' }),
}

// Invite links: an owner makes one (a role, days, uses); its token is shown
// once. Whoever opens /join/<token> joins, signed in or making an account.
export interface Invite {
  id: string
  workspace_id: string
  prefix: string
  role: 'editor' | 'viewer'
  created_by: string
  created_at: string
  expires_at: string
  max_uses: number
  uses: number
}
export interface InvitePreview {
  workspace: string
  icon: string
  color: string
  invited_by: string
  role: 'editor' | 'viewer'
  can_sign_up: boolean
  expires_at: string
  member_count: number
}
export const invitesApi = {
  list: (ws: string) => api<Invite[]>(`/workspaces/${ws}/invites`),
  create: (ws: string, b: { role: 'editor' | 'viewer'; days: number; max_uses: number }) =>
    api<{ invite: Invite; token: string; path: string }>(`/workspaces/${ws}/invites`, { method: 'POST', body: j(b) }),
  revoke: (ws: string, id: string) => api<void>(`/workspaces/${ws}/invites/${id}`, { method: 'DELETE' }),
  preview: (token: string) => api<InvitePreview>(`/invites/${encodeURIComponent(token)}`),
  accept: (token: string) => api<{ workspace_id: string; already_member: boolean }>(`/invites/${encodeURIComponent(token)}/accept`, { method: 'POST' }),
  signup: (token: string, b: { username: string; display_name: string; email: string; password: string }) =>
    api<{ access_token: string; workspace_id: string }>(`/invites/${encodeURIComponent(token)}/signup`, { method: 'POST', body: j(b) }),
}

export const withContent = (p: Page): Page => ({ ...p, content: p.content ?? '' })

export const pagesApi = {
  list: (ws: string) => api<PageSummary[]>(`/workspaces/${ws}/pages`),
  trash: (ws: string) => api<PageSummary[]>(`/workspaces/${ws}/trash`),
  create: (ws: string, b: { parent_id?: string | null; folder_id?: string; title?: string; icon?: string; content?: string; after_id?: string; db?: Database; props?: Props }) =>
    api<Page>(`/workspaces/${ws}/pages`, { method: 'POST', body: j(b) }),
  // An empty page comes without "content"; the app always has a string.
  get: (id: string) => api<Page>(`/pages/${id}`).then(withContent),
  // What links to a page: other pages, and tasks whose notes do.
  backlinks: (id: string) => api<{ pages: PageSummary[]; tasks: { id: string; title: string; list_id: string; done: boolean }[] }>(`/pages/${id}/backlinks`),
  // together: saved by the tab that saves for everyone editing it at once.
  update: (id: string, b: { title?: string; icon?: string; cover?: string; content?: string; version?: number; template?: boolean; glossary?: boolean; db?: Database | null; props?: Record<string, PropValue | null>; tags?: string[]; fields?: PageField[]; lock?: boolean; cipher?: string }, together = false) =>
    api<Page>(`/pages/${id}`, { method: 'PUT', body: j(b), headers: together ? { 'X-Orbit-Collab': '1' } : undefined }).then(withContent),
  // A workspace's tags (most used first), and its pages with one.
  tags: (ws: string) => api<{ tag: string; count: number }[]>(`/workspaces/${ws}/tags`),
  withTag: (ws: string, tag: string) => api<PageSummary[]>(`/workspaces/${ws}/pages?tag=${encodeURIComponent(tag)}`),
  move: (id: string, parent_id: string | null, after_id: string) => api<PageSummary>(`/pages/${id}/move`, { method: 'POST', body: j({ parent_id, after_id }) }),
  trashPage: (id: string) => api<void>(`/pages/${id}`, { method: 'DELETE' }),
  destroy: (id: string) => api<void>(`/pages/${id}?permanent=1`, { method: 'DELETE' }),
  restore: (id: string) => api<PageSummary>(`/pages/${id}/restore`, { method: 'POST' }),
  duplicate: (id: string) => api<Page>(`/pages/${id}/duplicate`, { method: 'POST' }),
  // Who can see it: everyone in the workspace, or only these people (you always).
  setAccess: (id: string, b: { restricted: boolean; user_ids?: string[] }) => api<Page>(`/pages/${id}/access`, { method: 'PUT', body: j(b) }).then(withContent),
  // History: its versions (newest first, no text), one with its text, one put back.
  versions: (id: string) => api<PageVersion[]>(`/pages/${id}/versions`),
  version: (vid: string) => api<PageVersion>(`/page-versions/${vid}`),
  restoreVersion: (vid: string) => api<Page>(`/page-versions/${vid}/restore`, { method: 'POST' }).then(withContent),
  favorite: (id: string, on: boolean) => api<void>(`/pages/${id}/favorite`, { method: on ? 'POST' : 'DELETE' }),
  favorites: () => api<PageSummary[]>('/me/favorites'),
}

export interface GitAccount {
  id: string
  kind: 'gitea' | 'github' | 'gitlab' // Gitea / Forgejo, GitHub or GitLab
  base_url: string
  login: string
  last_error?: string
  checked_at?: string
  via: 'token' | 'oauth' // pasted a token, or signed in with the server
}
// The owner's registrations of Orbit on servers, for "Sign in with …".
export interface GitOAuthApps {
  apps: { base_url: string; client_id: string; has_secret: boolean }[]
  redirect_uri: string
}
export interface GitRepo {
  id: number
  full_name: string
  name: string
  description: string
  private: boolean
  html_url: string
  owner: { login: string }
}
export interface GitBoards {
  supported: boolean // the server's API has project boards
  projects: { id: number; title: string }[]
  labels: { id: number; name: string; color: string }[]
}
export interface GitListInput {
  account_id: string
  owner: string
  repo: string
  mode: GitLink['mode']
  project_id?: number
  labels?: string[]
  name?: string
}

export const gitApi = {
  accounts: () => api<{ accounts: GitAccount[]; servers: string[]; sign_in: string[] }>('/me/git'),
  // "Sign in with …": where to send the browser.
  startSignIn: (base_url: string) => api<{ url: string }>('/me/git/oauth/start', { method: 'POST', body: j({ base_url }) }),
  oauthApps: () => api<GitOAuthApps>('/git/oauth-apps'),
  setOAuthApps: (apps: { base_url: string; client_id: string; client_secret?: string }[]) => api<GitOAuthApps>('/git/oauth-apps', { method: 'PUT', body: j({ apps }) }),
  connect: (base_url: string, token: string) => api<GitAccount>('/me/git', { method: 'POST', body: j({ base_url, token }) }),
  disconnect: (id: string) => api<void>(`/me/git/${id}`, { method: 'DELETE' }),
  repos: (id: string, q: string) => api<GitRepo[]>(`/me/git/${id}/repos?${qs({ q })}`),
  boards: (id: string, owner: string, repo: string) => api<GitBoards>(`/me/git/${id}/boards?${qs({ owner, repo })}`),
  createList: (ws: string, b: GitListInput) => api<TaskList>(`/workspaces/${ws}/lists/git`, { method: 'POST', body: j(b) }),
  unlinkList: (id: string) => api<void>(`/lists/${id}/git`, { method: 'DELETE' }),
  syncList: (id: string) => api<TaskList>(`/lists/${id}/git/sync`, { method: 'POST' }),
  setBot: (id: string, token: string) => api<TaskList>(`/lists/${id}/git/bot`, { method: 'PUT', body: j({ token }) }),
  hookOn: (id: string) => api<GitHookSetup>(`/lists/${id}/git/hook`, { method: 'POST' }),
  hookOff: (id: string) => api<void>(`/lists/${id}/git/hook`, { method: 'DELETE' }),
  milestones: (id: string) => api<GitMilestone[]>(`/lists/${id}/git/milestones`),
  linkTask: (id: string, url: string) => api<Task>(`/tasks/${id}/git`, { method: 'POST', body: j({ url }) }),
  unlinkTask: (id: string) => api<Task>(`/tasks/${id}/git`, { method: 'DELETE' }),
}

// A smart list: a saved task filter (yours, or shared with the workspace).
export interface SmartList {
  id: string
  workspace_id: string
  owner_id: string
  name: string
  color: string
  icon: string
  shared: boolean
  rank: number
  can_edit: boolean
  filter: TaskFilter
}
export type SmartListInput = Partial<Pick<SmartList, 'name' | 'color' | 'icon' | 'shared' | 'filter'>>
export const smartListsApi = {
  list: (ws: string) => api<SmartList[]>(`/workspaces/${ws}/smart-lists`),
  create: (ws: string, b: SmartListInput) => api<SmartList>(`/workspaces/${ws}/smart-lists`, { method: 'POST', body: j(b) }),
  update: (id: string, b: SmartListInput) => api<SmartList>(`/smart-lists/${id}`, { method: 'PUT', body: j(b) }),
  remove: (id: string) => api<void>(`/smart-lists/${id}`, { method: 'DELETE' }),
}

export const tasksApi = {
  lists: (ws: string) => api<TaskList[]>(`/workspaces/${ws}/lists`),
  createList: (ws: string, b: { name: string; color?: string; icon?: string; columns?: Column[]; folder_id?: string }) =>
    api<TaskList>(`/workspaces/${ws}/lists`, { method: 'POST', body: j(b) }),
  updateList: (id: string, b: Partial<{ name: string; color: string; icon: string; columns: Column[]; archived: boolean }>) =>
    api<TaskList>(`/lists/${id}`, { method: 'PUT', body: j(b) }),
  removeList: (id: string) => api<void>(`/lists/${id}`, { method: 'DELETE' }),
  orderLists: (ws: string, ids: string[]) => api<void>(`/workspaces/${ws}/lists/order`, { method: 'PUT', body: j({ ids }) }),
  list: (ws: string, p: { list?: string; state?: 'active' | 'done' | 'all' } = {}) => api<Task[]>(`/workspaces/${ws}/tasks?${qs(p)}`),
  create: (ws: string, b: TaskInput) => api<Task>(`/workspaces/${ws}/tasks`, { method: 'POST', body: j(b) }),
  update: (id: string, b: TaskInput) => api<{ task: Task; repeated: boolean; shifted?: number }>(`/tasks/${id}`, { method: 'PUT', body: j(b) }),
  move: (id: string, b: { column_id: string; list_id?: string; after_id?: string }) => api<Task>(`/tasks/${id}/move`, { method: 'POST', body: j(b) }),
  // The task a short id (WEB-12) names in my workspaces (more than one when two have that key).
  byRef: (ref: string) => api<{ id: string; workspace_id: string; list_id: string; title: string; ref: string }[]>(`/tasks/ref/${encodeURIComponent(ref)}`),
  remove: (id: string) => api<void>(`/tasks/${id}`, { method: 'DELETE' }),
}

// Notes of a workspace, or — ws "me" — the user's own Quick Notes.
const notesBase = (ws: string) => (ws === 'me' ? '/me/notes' : `/workspaces/${ws}/notes`)
export const notesApi = {
  list: (ws: string) => api<Note[]>(notesBase(ws)),
  create: (ws: string, b: NoteInput) => api<Note>(notesBase(ws), { method: 'POST', body: j(b) }),
  update: (id: string, b: NoteInput) => api<Note>(`/notes/${id}`, { method: 'PUT', body: j(b) }),
  remove: (id: string) => api<void>(`/notes/${id}`, { method: 'DELETE' }),
  order: (ws: string, ids: string[]) => api<void>(`${notesBase(ws)}/order`, { method: 'PUT', body: j({ ids }) }),
  // move puts a note in a workspace ("" = my Quick Notes).
  move: (id: string, workspace_id: string) => api<Note>(`/notes/${id}/move`, { method: 'POST', body: j({ workspace_id }) }),
}

export const inboxApi = {
  list: (before?: string) => api<{ items: InboxItem[]; unread: number; more: boolean }>(`/me/notifications?${qs({ before })}`),
  read: (b: { ids?: string[]; all?: boolean }) => api<void>('/me/notifications/read', { method: 'POST', body: j(b) }),
  snooze: (id: string, until: string) => api<void>(`/me/notifications/${id}/snooze`, { method: 'POST', body: j({ until }) }),
}

export const pushApi = {
  info: () => api<{ available: boolean; public_key: string; devices: PushDevice[] }>('/me/push'),
  subscribe: (sub: PushSubscriptionJSON) => api<void>('/me/push', { method: 'POST', body: j(sub) }),
  remove: (b: { endpoint?: string; id?: string }) => api<void>('/me/push/remove', { method: 'POST', body: j(b) }),
  test: () => api<{ devices: number }>('/me/push/test', { method: 'POST' }),
}

export interface CalDAVLink {
  id: string
  workspace_id: string
  provider?: string // "" CalDAV | "google"
  calendar_url: string
  calendar_name: string
  host: string
  username: string
  synced_at?: string | null
  last_error?: string
  event_count: number
  // An extra calendar of the account (its own events, in its colour), and
  // whether it may only be read (its events only come in).
  extra?: boolean
  color?: string
  read_only?: boolean
  // Google: instant updates while watched (until then), or why not.
  watch_until?: string | null
  watch_error?: string
  pushed_at?: string | null // when Google last said it changed
}
export interface AccountCalendar {
  key: string // Google: its id; CalDAV: its address
  name: string
  color: string
  writable: boolean
  linked: boolean // synced in this workspace already
}
export interface CalDAVCalendar {
  url: string
  name: string
  color: string
}

export const calendarApi = {
  holidayCountries: () => api<{ code: string; name: string }[]>('/holidays/countries'),
  workspace: (ws: string, p: { from: string; to: string; from_date?: string; to_date?: string }) => api<CalendarData>(`/workspaces/${ws}/calendar?${qs(p)}`),
  mine: (p: { from: string; to: string; from_date?: string; to_date?: string }) => api<CalendarData>(`/calendar?${qs(p)}`),
  createEvent: (ws: string, b: EventInput) => api<CalEvent>(`/workspaces/${ws}/events`, { method: 'POST', body: j(b) }),
  getEvent: (id: string) => api<CalEvent>(`/events/${id}`),
  // scope: for a series, only one occurrence (this) or it and those after (following).
  updateEvent: (id: string, b: EventInput, scope?: { scope: 'this' | 'following'; occurrence: string }) =>
    api<CalEvent>(`/events/${id}${scope ? `?${qs(scope)}` : ''}`, { method: 'PUT', body: j(b) }),
  removeEvent: (id: string, occurrence?: string, following = false) =>
    api<void>(`/events/${id}${occurrence ? `?${qs(following ? { occurrence, scope: 'following' } : { occurrence })}` : ''}`, { method: 'DELETE' }),
  subscriptions: (ws: string) => api<Subscription[]>(`/workspaces/${ws}/subscriptions`),
  subscribe: (ws: string, b: { name?: string; url: string; color?: string; refresh_minutes?: number }) =>
    api<Subscription>(`/workspaces/${ws}/subscriptions`, { method: 'POST', body: j(b) }),
  updateSubscription: (id: string, b: Partial<{ name: string; url: string; color: string; refresh_minutes: number }>) =>
    api<Subscription>(`/subscriptions/${id}`, { method: 'PUT', body: j(b) }),
  refreshSubscription: (id: string) => api<Subscription>(`/subscriptions/${id}/refresh`, { method: 'POST' }),
  unsubscribe: (id: string) => api<void>(`/subscriptions/${id}`, { method: 'DELETE' }),
  // Two-way sync with a calendar on a CalDAV server (iCloud, Nextcloud…).
  caldav: (ws: string) => api<{ link: CalDAVLink | null; links?: CalDAVLink[] }>(`/workspaces/${ws}/caldav`),
  // More calendars of a synced calendar's account, each its own calendar here.
  accountCalendars: (ws: string, link: string) => api<AccountCalendar[]>(`/workspaces/${ws}/caldav/${link}/calendars`),
  addCalendar: (ws: string, link: string, b: { key: string; name?: string; color?: string }) =>
    api<{ link: CalDAVLink | null; links?: CalDAVLink[] }>(`/workspaces/${ws}/caldav/${link}/calendars`, { method: 'POST', body: j(b) }),
  removeCalendar: (ws: string, link: string) => api<{ link: CalDAVLink | null; links?: CalDAVLink[] }>(`/workspaces/${ws}/caldav/${link}`, { method: 'DELETE' }),
  caldavCalendars: (ws: string, b: { url: string; username: string; password: string }) =>
    api<CalDAVCalendar[]>(`/workspaces/${ws}/caldav/calendars`, { method: 'POST', body: j(b) }),
  setCalDAV: (ws: string, b: { url: string; username: string; password: string; calendar_url: string; calendar_name: string }) =>
    api<{ link: CalDAVLink }>(`/workspaces/${ws}/caldav`, { method: 'PUT', body: j(b) }),
  syncCalDAV: (ws: string) => api<{ link: CalDAVLink | null; links?: CalDAVLink[] }>(`/workspaces/${ws}/caldav/sync`, { method: 'POST' }),
  unlinkCalDAV: (ws: string) => api<void>(`/workspaces/${ws}/caldav`, { method: 'DELETE' }),
  // Google Calendar: signed in with Google, then a calendar picked.
  googleStatus: () => api<{ available: boolean }>('/google/status'),
  googleStart: (ws: string) => api<{ url: string }>(`/workspaces/${ws}/google/start`, { method: 'POST' }),
  googleCalendars: (ws: string, pending: string) =>
    api<{ email: string; calendars: { id: string; name: string; color: string; writable?: boolean }[] }>(`/workspaces/${ws}/google/calendars?${qs({ pending })}`),
  googleLink: (ws: string, b: { pending: string; calendar_id: string; calendar_name: string }) =>
    api<{ link: CalDAVLink | null; links?: CalDAVLink[] }>(`/workspaces/${ws}/google/link`, { method: 'POST', body: j(b) }),
  feeds: () => api<Feed[]>('/me/feeds'),
  createFeed: (b: { name?: string; workspace_ids?: string[]; include_tasks?: boolean }) =>
    api<{ feed: Feed; url: string; webcal: string }>('/me/feeds', { method: 'POST', body: j(b) }),
  removeFeed: (id: string) => api<void>(`/me/feeds/${id}`, { method: 'DELETE' }),
}

// School: courses (shared by the workspace, with a weekly timetable that
// fills the calendar) and grades (each person's own).
export interface CourseSlot {
  id: string
  course_id: string
  weekday: number // 1 Monday … 7 Sunday
  start: string // HH:MM
  end: string
  room: string
  kind: string
  event_id: string
}
export interface Course {
  id: string
  workspace_id: string
  name: string
  code: string
  teacher: string
  room: string
  color: string
  tag: string
  term_start: string | null
  term_end: string | null
  tz: string
  weight: number
  notes: string
  rank: number
  slots: CourseSlot[]
  open_tasks: number
  average: number | null // mine, on the workspace's scale
  grade_count: number
  target: number | null // my goal
  page_id: string | null // its notes page
}
export type SlotInput = Pick<CourseSlot, 'weekday' | 'start' | 'end' | 'room' | 'kind'> & { id?: string }
export type CourseInput = Partial<Pick<Course, 'name' | 'code' | 'teacher' | 'room' | 'color' | 'tag' | 'tz' | 'weight' | 'notes'>> & {
  term_start?: string
  term_end?: string
  slots?: SlotInput[]
}
export interface Grade {
  id: string
  workspace_id: string
  course_id: string
  owner_id: string
  title: string
  score: number
  out_of: number
  weight: number
  date: string | null
  created_at: string
}
export type GradeInput = Partial<Pick<Grade, 'title' | 'score' | 'out_of' | 'weight'>> & { date?: string }

export const coursesApi = {
  list: (ws: string) => api<Course[]>(`/workspaces/${ws}/courses`),
  create: (ws: string, b: CourseInput) => api<Course>(`/workspaces/${ws}/courses`, { method: 'POST', body: j(b) }),
  update: (id: string, b: CourseInput) => api<Course>(`/courses/${id}`, { method: 'PUT', body: j(b) }),
  remove: (id: string) => api<void>(`/courses/${id}`, { method: 'DELETE' }),
  page: (id: string) => api<{ page_id: string }>(`/courses/${id}/page`, { method: 'POST' }),
  setGoal: (id: string, target: number | null) => api<void>(`/courses/${id}/goal`, { method: 'PUT', body: j({ target }) }),
  grades: (ws: string) => api<Grade[]>(`/workspaces/${ws}/grades`),
  addGrade: (course: string, b: GradeInput) => api<Grade>(`/courses/${course}/grades`, { method: 'POST', body: j(b) }),
  updateGrade: (id: string, b: GradeInput) => api<Grade>(`/grades/${id}`, { method: 'PUT', body: j(b) }),
  removeGrade: (id: string) => api<void>(`/grades/${id}`, { method: 'DELETE' }),
}

// Comments on a task (Markdown; any member, viewers too).
export interface TaskComment {
  id: string
  task_id: string
  workspace_id: string
  author_id: string
  author_name: string
  author_avatar: string
  body: string
  created_at: string
  edited_at?: string
  git_author?: string // a git login: written on the issue by someone who isn't a member
  git_error?: string // saved, but it didn't reach the issue
}
// A line of a task's activity (created, renamed, assigned, moved, done…).
export interface TaskActivity {
  id: string
  kind: 'created' | 'renamed' | 'due' | 'start' | 'priority' | 'estimate' | 'tags' | 'sprint' | 'parent' | 'assigned' | 'unassigned' | 'moved' | 'status' | 'completed' | 'reopened' | 'notes'
    | 'subtask_added' | 'subtask_done' | 'subtask_reopened'
  actor_id: string
  actor_name: string
  params: Record<string, any>
  created_at: string
}
export const commentsApi = {
  activity: (task: string) => api<TaskActivity[]>(`/tasks/${task}/activity`),
  list: (task: string) => api<TaskComment[]>(`/tasks/${task}/comments`),
  add: (task: string, body: string) => api<TaskComment>(`/tasks/${task}/comments`, { method: 'POST', body: j({ body }) }),
  update: (id: string, body: string) => api<TaskComment>(`/comments/${id}`, { method: 'PUT', body: j({ body }) }),
  remove: (id: string) => api<void>(`/comments/${id}`, { method: 'DELETE' }),
}

// A workspace's activity feed.
export interface ActivityLine {
  id: string
  workspace_id: string
  actor_id: string
  actor_name: string
  actor_avatar: string
  verb: 'task_added' | 'task_done' | 'page_added' | 'note_added' | 'event_added' | 'commented' | 'member_joined'
  title: string
  link: string
  created_at: string
}
export const activityApi = {
  list: (ws: string, before?: string) => api<ActivityLine[]>(`/workspaces/${ws}/activity${before ? `?${qs({ before })}` : ''}`),
}

// ---- Time blocks: my time set aside for tasks (the week planner) ----
export interface TimeBlock {
  id: string
  task_id: string
  workspace_id: string
  starts_at: string
  ends_at: string
  title: string
  done: boolean
  color: string
}
export const blocksApi = {
  list: (from: string, to: string) => api<TimeBlock[]>(`/me/blocks?${qs({ from, to })}`),
  // plan replaces my blocks in [from, to) in those workspaces.
  plan: (b: { from: string; to: string; workspace_ids: string[]; blocks: { task_id: string; starts_at: string; ends_at: string }[] }) =>
    api<TimeBlock[]>('/me/blocks', { method: 'PUT', body: j(b) }),
  remove: (id: string) => api<void>(`/me/blocks/${id}`, { method: 'DELETE' }),
}
