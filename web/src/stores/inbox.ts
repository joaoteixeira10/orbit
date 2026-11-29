import { defineStore } from 'pinia'
import { inboxApi, type InboxItem } from '@/api/planner'
import { onLiveEvent } from '@/lib/live'
import { renderNotification } from '@/lib/inbox'
import { pushState } from '@/lib/push'
import { useToastStore } from '@/stores/toast'
import { i18n } from '@/i18n'

// The notification inbox (the bell): the newest notifications, how many are
// unread, and live updates — a new one is added (or a grouped one moves to
// the top) as it happens.
// closeRead closes this device's system notifications (Web Push) for
// notifications already read — on this device or another: a push that came
// late (the device was asleep) mustn't sit there once it's been seen.
async function closeRead(readIds: Set<string>) {
  try {
    const reg = await navigator.serviceWorker?.getRegistration()
    for (const n of (await reg?.getNotifications()) ?? []) {
      if (n.data?.id && readIds.has(n.data.id)) n.close()
    }
  } catch {
    /* no service worker here */
  }
}

export const useInboxStore = defineStore('inbox', {
  state: () => ({
    items: [] as InboxItem[],
    unread: 0,
    more: false,
    loaded: false,
  }),
  actions: {
    async load() {
      const r = await inboxApi.list()
      this.items = r.items
      this.unread = r.unread
      this.more = r.more
      this.loaded = true
      void closeRead(new Set(r.items.filter((n) => n.read).map((n) => n.id)))
    },
    async loadMore() {
      const last = this.items[this.items.length - 1]
      if (!last) return
      const r = await inboxApi.list(last.updated_at)
      this.items.push(...r.items.filter((n) => !this.items.some((x) => x.id === n.id)))
      this.more = r.more
    },
    // put adds or replaces one, newest first.
    put(n: InboxItem) {
      const old = this.items.find((x) => x.id === n.id)
      this.items = [n, ...this.items.filter((x) => x.id !== n.id)]
      if (!n.read && (!old || old.read)) this.unread++
    },
    async markRead(ids: string[]) {
      const fresh = this.items.filter((n) => ids.includes(n.id) && !n.read)
      if (!fresh.length) return
      for (const n of fresh) n.read = true
      this.unread = Math.max(0, this.unread - fresh.length)
      void closeRead(new Set(fresh.map((n) => n.id)))
      try {
        await inboxApi.read({ ids: fresh.map((n) => n.id) })
      } catch (e: any) {
        // Not saved: show what the server has (still unread), and say so.
        useToastStore().error(i18n.global.t('inbox.readFailed', { error: e?.message ?? '' }))
        await this.load().catch(() => {})
      }
    },
    // snooze puts one off until then: it leaves the list (and comes back
    // as a new notification).
    async snooze(id: string, until: string) {
      const n = this.items.find((x) => x.id === id)
      await inboxApi.snooze(id, until)
      this.items = this.items.filter((x) => x.id !== id)
      if (n && !n.read) this.unread = Math.max(0, this.unread - 1)
    },
    async markAll() {
      for (const n of this.items) n.read = true
      void closeRead(new Set(this.items.map((n) => n.id)))
      this.unread = 0
      try {
        await inboxApi.read({ all: true })
      } catch (e: any) {
        useToastStore().error(i18n.global.t('inbox.readFailed', { error: e?.message ?? '' }))
        await this.load().catch(() => {})
      }
    },
  },
})

let wired = false
// wireInboxLive keeps the inbox current and shows a toast for what's about
// the user (reminders, a task given to them, a workspace change). With push
// off on this device and Orbit in the background, a reminder still becomes
// a system notification while the tab is open.
export function wireInboxLive() {
  if (wired) return
  wired = true
  const s = useInboxStore()
  onLiveEvent('notification', (e) => {
    const n = e.notification as InboxItem | undefined
    if (!n) return
    s.put(n)
    if (n.count > 1 || n.kind === 'activity' || n.kind === 'git' || n.kind === 'digest') return
    const { title, body } = renderNotification(n)
    useToastStore().info(body ? `${title} — ${body}` : title)
    if (n.kind === 'reminder' && pushState.value !== 'on' && 'Notification' in window && Notification.permission === 'granted' && document.visibilityState !== 'visible') {
      new Notification(title, { body, tag: n.id, icon: '/favicon-192.png' })
    }
  })
  // Read on another tab or device.
  onLiveEvent('notifications-read', () => void s.load().catch(() => {}))
  // Back from a break (the app in the background, the connection down):
  // what came meanwhile.
  onLiveEvent('resync', () => void s.load().catch(() => {}))
}
