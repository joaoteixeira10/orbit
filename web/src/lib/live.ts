// Live updates over Server-Sent Events — a small client-side event bus fed by a
// single long-lived stream. The server pushes typed messages ({"type":"…"}) and
// views subscribe to the types they care about:
//   - "privileges": the current user's permissions changed → re-fetch /auth/me
//     (handled internally below) so privilege-gated UI updates without a reload.
//   - "users" / "roles": the lists changed → the admin views re-fetch.
//   - "ws": something in a workspace changed ({ws, what, origin}) → its stores
//     reload (a tab skips the events it caused itself).
//   - "reminder": a task or event is due → a toast and a system notification.
//
// EventSource can't send an Authorization header, so we first fetch a one-time
// ticket (authenticated) and open the stream with ?ticket=. That ticket is
// single-use, so we close on error and reconnect ourselves with a fresh one.
import { api, getAccessToken } from '@/lib/api'

const STREAM = '/api/v1/auth/events'
const RECONNECT_MS = 5000
// The server pings every 25 s: nothing for this long and the stream is
// taken for dead (a laptop woke from sleep on a connection that died
// silently) — reconnect, and catch up.
const SILENT_MS = 70_000
let lastHeard = 0

export interface LiveEvent {
  type: string
  [key: string]: unknown
}
type Handler = (e: LiveEvent) => void

const handlers = new Map<string, Set<Handler>>()
let es: EventSource | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let running = false

// onLiveEvent registers a handler for a server event type and returns an
// unsubscribe function (call it in onUnmounted).
export function onLiveEvent(type: string, handler: Handler): () => void {
  let set = handlers.get(type)
  if (!set) {
    set = new Set()
    handlers.set(type, set)
  }
  set.add(handler)
  return () => {
    handlers.get(type)?.delete(handler)
  }
}

function dispatch(raw: string) {
  let ev: LiveEvent
  try {
    ev = JSON.parse(raw)
  } catch {
    return
  }
  if (!ev?.type) return
  handlers.get(ev.type)?.forEach((h) => h(ev))
}

async function open() {
  if (!running || es || !getAccessToken()) return
  try {
    const { ticket } = await api<{ ticket: string }>('/auth/events/ticket', { method: 'POST' })
    if (!running) return // stopped while the ticket was in flight
    const source = new EventSource(`${STREAM}?ticket=${encodeURIComponent(ticket)}`)
    es = source
    source.onmessage = (e) => {
      lastHeard = Date.now()
      dispatch(e.data)
    }
    source.addEventListener('ping', () => (lastHeard = Date.now()))
    // Connected again after a break: what came meanwhile wasn't heard.
    source.onopen = () => {
      lastHeard = Date.now()
      if (connectedBefore) resync()
      connectedBefore = true
    }
    source.onerror = () => {
      source.close()
      if (es === source) es = null
      scheduleReconnect()
    }
  } catch {
    scheduleReconnect()
  }
}

// resync tells the listeners ('resync') that events may have been missed
// (the stream was down, or the app was in the background, where a phone
// suspends it): they fetch what's current.
let connectedBefore = false
function resync() {
  handlers.get('resync')?.forEach((h) => h({ type: 'resync' }))
}
// reconnectNow drops the stream (if any) and opens a fresh one.
function reconnectNow() {
  es?.close()
  es = null
  if (reconnectTimer) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
  void open()
}
// The watchdog: a stream silent past SILENT_MS is dead — reconnect (its
// onopen catches up).
if (typeof window !== 'undefined') {
  setInterval(() => {
    if (running && es && lastHeard && Date.now() - lastHeard > SILENT_MS) {
      lastHeard = 0
      reconnectNow()
    }
  }, 15_000)
  // Back to the window (a desktop: focus changes where visibility may not):
  // catch up, at most every 30 s.
  let lastFocusSync = 0
  window.addEventListener('focus', () => {
    if (!running || Date.now() - lastFocusSync < 30_000) return
    lastFocusSync = Date.now()
    if (!es || es.readyState === EventSource.CLOSED) reconnectNow()
    else resync()
  })
}
// Back on screen (a phone app reopened, a tab shown again): reconnect now if
// the stream dropped, and catch up either way.
if (typeof document !== 'undefined') {
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState !== 'visible' || !running) return
    if (!es || es.readyState === EventSource.CLOSED) {
      es = null
      if (reconnectTimer) {
        clearTimeout(reconnectTimer)
        reconnectTimer = null
      }
      void open()
    }
    resync()
  })
}

function scheduleReconnect() {
  if (!running || reconnectTimer) return
  reconnectTimer = setTimeout(() => {
    reconnectTimer = null
    open()
  }, RECONNECT_MS)
}

// startLiveUpdates opens the stream (idempotent — safe to call on every fetchMe).
export function startLiveUpdates() {
  if (running) return
  running = true
  open()
}

// stopLiveUpdates closes the stream and cancels any pending reconnect.
export function stopLiveUpdates() {
  running = false
  connectedBefore = false
  if (reconnectTimer) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
  es?.close()
  es = null
}

// restartLiveUpdates reopens the stream as whoever is signed in now (the
// stream belongs to one person: impersonating, or returning, switches it).
export function restartLiveUpdates() {
  stopLiveUpdates()
  startLiveUpdates()
}

// Built-in handler: re-sync the session when the server says privileges changed.
// Dynamic import avoids a static import cycle (the auth store starts the stream).
onLiveEvent('privileges', async () => {
  const { useAuthStore } = await import('@/stores/auth')
  await useAuthStore().fetchMe()
})
// Built-in handler: a backup was restored — the data changed under every open
// page, and everyone signs in again.
onLiveEvent('restored', async () => {
  const { useAuthStore } = await import('@/stores/auth')
  useAuthStore().clear()
  location.reload()
})
