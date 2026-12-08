<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Loader2, Plus, Search, Send, X } from '@lucide/vue'
import { notifyApi } from '@/api'
import type { NotifConfig, NotifStatus } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import { sameServer } from '@/lib/secretServer'
import Overlay from '@/components/ui/Overlay.vue'
import Confirm from '@/components/ui/Confirm.vue'
import Checkbox from '@/components/ui/Checkbox.vue'
import { Button } from '@/components/shadcn/button'
import { Input } from '@/components/shadcn/input'

// Owner → Notifications: the channels set up (each with how it did last — a
// test or a real delivery), and the ones that can be added. A channel is
// added or changed in its own window, tested there before or after saving.
type Key = keyof NotifConfig
type Field = { key: string; label: string; type?: 'text' | 'number' | 'secret' | 'check'; placeholder?: string }
type Kind = { key: Key; name: string; kind: 'email' | 'chat' | 'push' | 'developer'; mark: string; color: string; fields: Field[]; hint?: string }

const { t } = useI18n()
const toast = useToastStore()

const cfg = ref<NotifConfig | null>(null)
const status = ref<Record<string, NotifStatus>>({})

const KINDS = computed<Kind[]>(() => [
  {
    key: 'email', name: t('adm.notify.email'), kind: 'email', mark: '@', color: '#5E5CE6',
    fields: [
      { key: 'host', label: t('adm.notify.host'), placeholder: 'smtp.example.org' },
      { key: 'port', label: t('adm.notify.port'), type: 'number', placeholder: '587' },
      { key: 'username', label: t('admin.colUsername') },
      { key: 'password', label: t('adm.password'), type: 'secret' },
      { key: 'from', label: t('adm.notify.from'), placeholder: 'orbit@example.org' },
      { key: 'start_tls', label: t('adm.notify.startTls'), type: 'check' },
    ],
    hint: t('adm.notify.emailTestTo'),
  },
  { key: 'slack', name: 'Slack', kind: 'chat', mark: 'S', color: '#7B3F84', fields: [{ key: 'webhook_url', label: t('adm.notify.webhookUrl'), type: 'secret', placeholder: 'https://hooks.slack.com/services/…' }], hint: t('adm.notify.slackHint', { hook: t('adm.notify.slackHook') }) },
  { key: 'teams', name: 'Microsoft Teams', kind: 'chat', mark: 'T', color: '#4B53BC', fields: [{ key: 'webhook_url', label: t('adm.notify.workflowUrl'), type: 'secret', placeholder: 'https://….logic.azure.com/workflows/…' }], hint: t('adm.notify.teamsHint', { path: t('adm.notify.teamsPath') }) },
  { key: 'discord', name: 'Discord', kind: 'chat', mark: 'D', color: '#5865F2', fields: [{ key: 'webhook_url', label: t('adm.notify.webhookUrl'), type: 'secret', placeholder: 'https://discord.com/api/webhooks/…' }] },
  {
    key: 'telegram', name: 'Telegram', kind: 'chat', mark: 'Tg', color: '#2B9FD8',
    fields: [{ key: 'bot_token', label: t('adm.notify.botToken'), type: 'secret' }, { key: 'chat_id', label: t('adm.notify.chatId') }],
  },
  {
    key: 'ntfy', name: 'ntfy', kind: 'push', mark: 'n', color: '#3A8F67',
    fields: [{ key: 'server_url', label: t('adm.notify.serverUrl'), placeholder: 'https://ntfy.sh' }, { key: 'topic', label: t('adm.notify.topic') }, { key: 'token', label: t('adm.notify.tokenOptional'), type: 'secret' }],
  },
  {
    key: 'gotify', name: 'Gotify', kind: 'push', mark: 'G', color: '#3D8A9A',
    fields: [{ key: 'server_url', label: t('adm.notify.serverUrl'), placeholder: 'https://gotify.example.org' }, { key: 'token', label: t('adm.notify.appToken'), type: 'secret' }],
  },
  {
    key: 'webhook', name: t('adm.notify.webhook'), kind: 'developer', mark: '{ }', color: '#6B7280',
    fields: [{ key: 'url', label: 'URL', placeholder: 'https://hooks.example.org/orbit' }, { key: 'secret', label: t('adm.notify.secret'), type: 'secret', placeholder: t('adm.notify.secretPlaceholder') }],
    hint: t('adm.notify.webhookHint', { event: 'X-Orbit-Event: audit.user.create', header: 'X-Orbit-Signature' }),
  },
])

// A channel's settings as they are when none are set.
function blank(k: Key): any {
  switch (k) {
    case 'email': return { enabled: false, host: '', port: 587, username: '', password: '', from: '', start_tls: true }
    case 'telegram': return { enabled: false, bot_token: '', chat_id: '' }
    case 'ntfy': return { enabled: false, server_url: '', topic: '', token: '' }
    case 'gotify': return { enabled: false, server_url: '', token: '' }
    case 'webhook': return { enabled: false, url: '', secret: '' }
    default: return { enabled: false, webhook_url: '' }
  }
}

async function load() {
  const c = await notifyApi.getConfig()
  // Tolerate older payloads.
  for (const k of ['webhook', 'teams', 'slack'] as Key[]) if (!c[k]) (c as any)[k] = blank(k)
  cfg.value = c
  await loadStatus()
}
async function loadStatus() {
  status.value = await notifyApi.status().catch(() => ({}))
}
onMounted(() => void load().catch((e) => toast.error(e.message)))

const on = computed(() => KINDS.value.filter((k) => cfg.value?.[k.key]?.enabled))
const query = ref('')
const addable = computed(() => {
  const q = query.value.trim().toLowerCase()
  return KINDS.value.filter((k) => !cfg.value?.[k.key]?.enabled && (!q || k.name.toLowerCase().includes(q) || t(`adm.notify.kind.${k.kind}`).toLowerCase().includes(q)))
})
const allOn = computed(() => KINDS.value.every((k) => cfg.value?.[k.key]?.enabled))

const host = (u: string) => {
  try {
    return new URL(u).host
  } catch {
    return u
  }
}
function summary(k: Key): string {
  const c: any = cfg.value?.[k] ?? {}
  switch (k) {
    case 'email': return [c.host, c.port && t('adm.notify.portN', { n: c.port })].filter(Boolean).join(' · ')
    case 'telegram': return c.chat_id ? t('adm.notify.chat', { id: c.chat_id }) : ''
    case 'ntfy': return [host(c.server_url), c.topic].filter(Boolean).join(' · ')
    case 'gotify': return host(c.server_url)
    case 'webhook': return [host(c.url), c.secret && t('adm.notify.signed')].filter(Boolean).join(' · ')
    default: return t('adm.notify.webhookSummary')
  }
}
const when = (iso: string) => (Date.now() - new Date(iso).getTime() < 120_000 ? t('acct.status.justNow') : relTime(iso))
function stateOf(k: Key): 'ok' | 'failed' | 'untested' {
  const s = status.value[k]
  return !s ? 'untested' : s.ok ? 'ok' : 'failed'
}
function stateTitle(k: Key): string {
  const s = status.value[k]
  if (!s) return ''
  return s.ok ? t('adm.notify.lastOk', { when: when(s.at) }) : t('adm.notify.lastFailed', { when: when(s.at), error: s.error ?? '' })
}

// ---- The channel's window ----
const editing = ref<Kind | null>(null)
const draft = ref<any>({})
const busy = ref('') // save | test
const result = ref<{ ok: boolean; text: string } | null>(null)
function open(k: Kind) {
  editing.value = k
  draft.value = { ...blank(k.key), ...(cfg.value?.[k.key] ?? {}) }
  result.value = null
}
// A saved password or token is for the server it was given for: once the
// channel names another, its field empties (and fills back if that's undone).
const HIDDEN = '********' // how the server sends a saved secret
const secretKey = computed(() => ({ email: 'password', ntfy: 'token', gotify: 'token' })[editing.value?.key as string] ?? '')
const moved = computed(() => {
  const was: any = editing.value && cfg.value?.[editing.value.key]
  if (!secretKey.value || was?.[secretKey.value] !== HIDDEN) return false
  if (editing.value!.key === 'email') return (draft.value.host ?? '').trim().toLowerCase() !== was.host.trim().toLowerCase() || Number(draft.value.port) !== was.port
  return !sameServer(draft.value.server_url, was.server_url)
})
watch(moved, (m) => {
  const k = secretKey.value
  if (!k) return
  if (m && draft.value[k] === HIDDEN) draft.value[k] = ''
  else if (!m && draft.value[k] === '' && (cfg.value as any)?.[editing.value!.key]?.[k] === HIDDEN) draft.value[k] = HIDDEN
}, { flush: 'sync' })
async function persist() {
  const k = editing.value!.key
  cfg.value = await notifyApi.updateConfig({ ...cfg.value!, [k]: { ...draft.value, enabled: true } })
  draft.value = { ...draft.value, ...(cfg.value as any)[k] } // secrets come back hidden
}
async function save() {
  busy.value = 'save'
  try {
    await persist()
    await loadStatus()
    toast.success(t('adm.notify.saved'))
    editing.value = null
  } catch (e: any) {
    toast.error(e.message)
  } finally {
    busy.value = ''
  }
}
// Saves what's in the window first, so the test is of what's shown.
async function test() {
  const k = editing.value!.key
  busy.value = 'test'
  result.value = null
  try {
    await persist()
    await notifyApi.test(k)
    result.value = { ok: true, text: t('adm.notify.testOk') }
  } catch (e: any) {
    result.value = { ok: false, text: t('adm.notify.testFailed', { error: e.message }) }
  } finally {
    busy.value = ''
    await loadStatus()
  }
}

// ---- Removing one ----
const removing = ref<Kind | null>(null)
async function remove(k: Kind) {
  removing.value = null
  try {
    cfg.value = await notifyApi.updateConfig({ ...cfg.value!, [k.key]: blank(k.key) })
    await loadStatus()
    toast.success(t('adm.notify.removed', { name: k.name }))
  } catch (e: any) {
    toast.error(e.message)
  }
}
</script>

<template>
  <div v-if="cfg" class="grid items-start gap-6 lg:grid-cols-[minmax(240px,300px)_minmax(0,1fr)]" data-testid="notify-channels">
    <!-- Add a channel -->
    <aside class="card order-2 p-3 lg:order-1" data-testid="notify-add">
      <h3 class="px-1 pb-2 text-[14px] font-semibold">{{ t('adm.notify.add') }}</h3>
      <div v-if="!allOn" class="relative mb-2">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-text-3" />
        <Input v-model="query" type="search" class="pl-8" :placeholder="t('adm.notify.search')" :aria-label="t('adm.notify.search')" data-testid="notify-search" />
      </div>
      <ul class="flex flex-col">
        <li v-for="k in addable" :key="k.key">
          <button type="button" class="add-row" :data-testid="`notify-add-${k.key}`" @click="open(k)">
            <span class="mark" :style="{ background: k.color }" aria-hidden="true">{{ k.mark }}</span>
            <span class="min-w-0 flex-1 truncate text-left text-[13.5px]">{{ k.name }}</span>
            <span class="text-[12px] text-text-3">{{ t(`adm.notify.kind.${k.kind}`) }}</span>
            <Plus class="h-4 w-4 text-accent" />
          </button>
        </li>
      </ul>
      <p v-if="allOn" class="px-1 py-2 text-[12.5px] text-text-3">{{ t('adm.notify.allAdded') }}</p>
      <p v-else-if="!addable.length" class="px-1 py-2 text-[12.5px] text-text-3">{{ t('adm.notify.noMatch') }}</p>
    </aside>

    <!-- Your channels -->
    <section class="order-1 min-w-0 lg:order-2">
      <div class="mb-1 flex items-baseline gap-2">
        <h3 class="text-[16px] font-semibold">{{ t('adm.notify.yours') }}</h3>
        <span class="text-[12.5px] tabular-nums text-text-3" data-testid="notify-count">{{ t('adm.notify.ofTotal', { n: on.length, total: KINDS.length }) }}</span>
      </div>
      <p class="mb-3 text-[12.5px] text-text-3">{{ t('adm.notify.perUser') }}</p>
      <div v-if="on.length" class="card divide-y divide-border overflow-hidden">
        <div v-for="k in on" :key="k.key" class="chan-row" :data-testid="`notify-channel-${k.key}`">
          <span class="mark mark-lg" :style="{ background: k.color }" aria-hidden="true">{{ k.mark }}</span>
          <!-- a minimum width, so on a narrow phone the state and buttons go under it -->
          <div class="min-w-[min(100%,9rem)] flex-1">
            <div class="text-[13.5px] font-semibold">{{ k.name }}</div>
            <div class="truncate text-[12.5px] text-text-3">{{ summary(k.key) }}</div>
            <div v-if="stateOf(k.key) === 'failed'" class="mt-0.5 text-[12px] [overflow-wrap:anywhere] text-crit-text">{{ status[k.key]?.error }}</div>
          </div>
          <div class="flex shrink-0 items-center gap-1">
            <span class="state" :class="stateOf(k.key)" :title="stateTitle(k.key)" :data-testid="`notify-state-${k.key}`">
              <span class="dot" aria-hidden="true" />{{ t(`adm.notify.state.${stateOf(k.key)}`) }}
            </span>
            <Button variant="link" size="sm" :data-testid="`notify-edit-${k.key}`" @click="open(k)">{{ t('adm.notify.edit') }}</Button>
            <Button variant="ghost" size="icon" class="text-text-3 h-8 w-8" :title="t('adm.notify.remove', { name: k.name })" :aria-label="t('adm.notify.remove', { name: k.name })" :data-testid="`notify-remove-${k.key}`" @click="removing = k">
              <X class="h-4 w-4" />
            </Button>
          </div>
        </div>
      </div>
      <p v-else class="card px-4 py-8 text-center text-[13px] text-text-3">{{ t('adm.notify.none') }}</p>
    </section>

    <!-- A channel's window -->
    <Overlay :open="!!editing" :title="editing?.name" @close="editing = null">
      <div v-if="editing" class="flex flex-col gap-3" data-testid="notify-sheet">
        <p v-if="editing.hint" class="text-[12.5px] leading-relaxed text-text-3">{{ editing.hint }}</p>
        <template v-for="f in editing.fields" :key="f.key">
          <Checkbox v-if="f.type === 'check'" v-model="draft[f.key]" class="text-text-2">{{ f.label }}</Checkbox>
          <div v-else>
            <label class="label" :for="`nf-${f.key}`">{{ f.label }}</label>
            <Input
              :id="`nf-${f.key}`"
              v-model="draft[f.key]"
              :type="f.type === 'secret' ? 'password' : f.type === 'number' ? 'number' : 'text'"
              :placeholder="f.placeholder"
              autocomplete="off"
              :data-testid="`notify-field-${f.key}`"
              :aria-describedby="moved && f.key === secretKey ? 'nf-again' : undefined"
              @update:model-value="f.type === 'number' && (draft[f.key] = Number($event) || 0)"
            />
            <p v-if="moved && f.key === secretKey" id="nf-again" class="mt-1 text-[12px] text-warn-text" role="status" data-testid="notify-secret-again">{{ t('adm.notify.secretAgain') }}</p>
          </div>
        </template>
        <p v-if="result" class="text-[12.5px] [overflow-wrap:anywhere]" :class="result.ok ? 'text-ok-text' : 'text-crit-text'" role="status" data-testid="notify-result">{{ result.text }}</p>
      </div>
      <template #footer>
        <div class="flex flex-wrap items-center justify-end gap-2">
          <Button variant="ghost" :disabled="!!busy" data-testid="notify-test" @click="test">
            <Loader2 v-if="busy === 'test'" class="h-4 w-4 animate-spin" /><Send v-else class="h-4 w-4" />{{ t('adm.notify.sendTest') }}
          </Button>
          <span class="flex-1" aria-hidden="true" />
          <Button variant="ghost" @click="editing = null">{{ t('common.cancel') }}</Button>
          <Button :disabled="!!busy" data-testid="notify-save" @click="save"><Loader2 v-if="busy === 'save'" class="h-4 w-4 animate-spin" />{{ t('common.save') }}</Button>
        </div>
      </template>
    </Overlay>

    <Confirm
      :open="!!removing"
      :title="t('adm.notify.removeTitle', { name: removing?.name ?? '' })"
      :message="t('adm.notify.removeBody')"
      :confirm-label="t('common.delete')"
      danger
      @confirm="removing && remove(removing)"
      @close="removing = null"
    />
  </div>
  <div v-else class="text-[13px] text-text-3">{{ t('common.loading') }}</div>
</template>

<style scoped>
.mark {
  display: grid;
  place-items: center;
  flex: none;
  width: 28px;
  height: 28px;
  border-radius: 8px;
  color: #fff;
  font-size: 11px;
  font-weight: 700;
}
.mark-lg {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  font-size: 13px;
}
.add-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 10px;
  padding: 8px 6px;
  border-radius: 10px;
}
.add-row:hover {
  background: var(--surface-hover);
}
.chan-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
  padding: 12px 14px;
}
.state {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding-right: 6px;
  font-size: 12.5px;
  white-space: nowrap;
}
.state .dot {
  width: 7px;
  height: 7px;
  border-radius: 9999px;
  background: currentColor;
}
.state.ok {
  color: var(--ok-text);
}
.state.failed {
  color: var(--crit-text);
}
.state.untested {
  color: var(--warn-text);
}
</style>
