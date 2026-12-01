// Connected apps: other apps linked to Orbit (docs/INTEGRATIONS.md) — their
// cards on Home (fetched by Orbit's server with the app's token) and their
// notifications in the bell.
import { ref } from 'vue'
import { api } from '@/lib/api'

export interface ConnectedApp {
  id: string
  name: string
  card_url: string
  show_on_home: boolean
  has_token: boolean
  incoming: boolean
  incoming_url?: string // only when the address was just made
  last_error?: string
  checked_at?: string
}
export interface AppCardItem {
  id: string
  text: string
  done: boolean
  note?: string
  link?: string
  toggle?: boolean
}
export interface AppCard {
  title: string
  subtitle?: string
  link?: string
  sections: { title?: string; progress?: { done: number; total: number }; items?: AppCardItem[] }[]
  lines?: { text: string; link?: string }[]
}
export interface AppInput {
  name?: string
  card_url?: string
  token?: string
  clear_token?: boolean
  show_on_home?: boolean
  incoming?: boolean
}

const j = (b: unknown) => JSON.stringify(b)
export const appsApi = {
  list: () => api<ConnectedApp[]>('/me/apps'),
  create: (b: AppInput) => api<ConnectedApp>('/me/apps', { method: 'POST', body: j(b) }),
  update: (id: string, b: AppInput) => api<ConnectedApp>(`/me/apps/${id}`, { method: 'PUT', body: j(b) }),
  remove: (id: string) => api<void>(`/me/apps/${id}`, { method: 'DELETE' }),
  newIncoming: (id: string) => api<ConnectedApp>(`/me/apps/${id}/incoming`, { method: 'POST' }),
  stopIncoming: (id: string) => api<ConnectedApp>(`/me/apps/${id}/incoming`, { method: 'DELETE' }),
  card: (id: string) => api<AppCard>(`/me/apps/${id}/card`),
  tick: (id: string, item: string, done: boolean) => api<AppCard>(`/me/apps/${id}/card`, { method: 'POST', body: j({ item, done }) }),
}

// The person's apps, shared by the sidebar, Today and the Connected apps
// page; Settings keeps it current as apps are connected and removed.
export const myApps = ref<ConnectedApp[] | null>(null)
export async function loadMyApps(): Promise<ConnectedApp[]> {
  try {
    myApps.value = await appsApi.list()
  } catch {
    myApps.value ??= []
  }
  return myApps.value
}
