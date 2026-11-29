<script setup lang="ts">
/* Admin → Audit log, the layout every project's audit screen shares
   (PORTING item 39, the blueprint §6.5; NTE's first): When (in each
   person's 12- or 24-hour clock), What (plain words), Who (the name, with
   Orbit's "via admin" tag, and the IP under it), Details (what it was done
   to folded in), Result (OK or Failed, with the error or reason). Above it:
   a search, the "Show" filter, Verify integrity and Download CSV. Each entry
   is chained to the one before (verify). */
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Search, VenetianMask } from '@lucide/vue'
import { auditApi } from '@/api'
import type { AuditEntry } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import { fmtDate } from '@/lib/format'
import { downloadAuthed } from '@/lib/api'
import { onLiveEvent } from '@/lib/live'
import { Button } from '@/components/shadcn/button'
import { NativeSelect } from '@/components/shadcn/native-select'

const { t, te } = useI18n()
const toast = useToastStore()
const PER_PAGE = 100

const q = ref('')
const show = ref('')
const entries = ref<AuditEntry[]>([])
const page = ref(1)
const more = ref(false)
const loaded = ref(false)
let seq = 0

// The "Show" filter: action prefixes (the server's ?prefix=), or the
// impersonations (their start, end, and what was done meanwhile).
const IMP = 'impersonation'
const FILTERS = computed(() => [
  { v: '', label: t('audit.all') },
  { v: 'auth.,session.', label: t('audit.fAuth') },
  { v: 'auth.login_failed,auth.lockout', label: t('audit.fFailed') },
  { v: 'user.,role.,group.,scim.', label: t('audit.fUsers') },
  { v: IMP, label: t('audit.impersonations') },
  { v: 'workspace.,page.,comment.,course.,calendar.', label: t('audit.fWorkspaces') },
  { v: 'git.,google.,assistant.', label: t('audit.fApps') },
  { v: 'owner.,security.,settings.,notifications.,backup.,audit.,lock.', label: t('audit.fOwner') },
])
function params(): { q: string; prefix: string; imp: boolean } {
  return { q: q.value.trim(), prefix: show.value === IMP ? '' : show.value, imp: show.value === IMP }
}

async function load(append = false) {
  const my = ++seq
  const p = append ? page.value + 1 : 1
  const f = params()
  try {
    const res = await auditApi.list(p, PER_PAGE, f.q, f.imp, f.prefix)
    if (my !== seq) return
    entries.value = append ? entries.value.concat(res.items) : res.items
    page.value = p
    more.value = p * PER_PAGE < res.total
  } catch (e: any) {
    toast.error(t('audit.cantLoad'), e?.message)
  } finally {
    loaded.value = true
  }
}

let timer: ReturnType<typeof setTimeout> | null = null
watch(q, () => {
  if (timer) clearTimeout(timer)
  timer = setTimeout(() => load(), 250)
})
watch(show, () => load())
// Accounts, roles or workspaces changed: the first page again (unless
// searching, filtering or paging back).
const offs = ['users', 'roles', 'workspaces'].map((ev) => onLiveEvent(ev, () => !q.value && !show.value && page.value === 1 && load()))
onMounted(() => load())
onUnmounted(() => {
  offs.forEach((off) => off())
  if (timer) clearTimeout(timer)
})

/* ---- verify, CSV ---- */
const verify = ref<{ ok: boolean; checked: number; broken_at?: string } | null>(null)
const verifying = ref(false)
async function verifyChain() {
  verifying.value = true
  try {
    verify.value = await auditApi.verify()
  } catch (e: any) {
    toast.error(t('audit.verifyFailed'), e?.message)
  } finally {
    verifying.value = false
  }
}
const downloading = ref(false)
async function downloadCsv() {
  downloading.value = true
  try {
    const f = params()
    const s = new URLSearchParams()
    if (f.q) s.set('q', f.q)
    if (f.prefix) s.set('prefix', f.prefix)
    if (f.imp) s.set('impersonation', '1')
    await downloadAuthed('/audit/export' + (s.size ? `?${s}` : ''), `orbit-audit-${new Date().toISOString().slice(0, 10)}.csv`)
  } catch (e: any) {
    toast.error(t('audit.csvFailed'), e?.message)
  } finally {
    downloading.value = false
  }
}

/* ---- a row ---- */
function parsed(a: AuditEntry): Record<string, any> {
  try {
    const d = JSON.parse(a.detail || '{}')
    return d && typeof d === 'object' && !Array.isArray(d) ? d : {}
  } catch {
    return {}
  }
}
const what = (a: AuditEntry) => {
  const k = 'audit.act.' + a.action.replace(/\./g, '_')
  return te(k) ? t(k) : a.action
}
const FAILS = ['auth.login_failed', 'auth.lockout', 'auth.refresh_reuse']
function result(a: AuditEntry) {
  const d = parsed(a)
  return { ok: d.ok !== false && !d.error && !FAILS.includes(a.action), error: String(d.error ?? ''), reason: String(d.reason ?? '') }
}
function who(a: AuditEntry) {
  const d = parsed(a)
  if (a.user_id) return a.user_name
  if (d.actor) return String(d.actor)
  return a.action === 'auth.login_failed' ? '—' : t('audit.system')
}
// Under the name: how it came in (an API token, SCIM…) and from where.
const where = (a: AuditEntry) => [parsed(a).via, a.ip].filter(Boolean).join(' · ')

// The detail fields said elsewhere (or plumbing), not repeated in Details.
const SHOWN = ['targets', 'ok', 'error', 'reason', 'actor', 'via', 'scope', 'route', 'changed', 'username', 'name', 'role_ids', 'method']
// a field's name in words (its JSON name when unknown)
const field = (k: string) => (te(`audit.field.${k}`) ? t(`audit.field.${k}`) : k.replace(/_/g, ' '))
// a value in words: on/off for a switch, a list joined
function val(v: unknown): string {
  if (v === true) return t('audit.on')
  if (v === false) return t('audit.off')
  if (Array.isArray(v)) return v.join(', ')
  return String(v)
}
// "field: value" (just the field for an image, a long text or a secret, "…")
const pair = (k: string, v: unknown) => (v === '…' ? field(k) : field(k) + ': ' + val(v))
// What it was done to: the entry's targets, else its target's name, else
// the kind and a short id (a setting's key whole).
function targets(a: AuditEntry): string[] {
  const d = parsed(a)
  if (Array.isArray(d.targets) && d.targets.length) return d.targets.map(String)
  if (a.target_name) return [a.target_name]
  if (!a.target_type || a.target_type === 'settings') return []
  const id = /^[0-9a-f-]{36}$/.test(a.target_id) ? a.target_id.slice(0, 8) : a.target_id
  return [`${a.target_type}${id ? ' ' + id : ''}`]
}
function details(a: AuditEntry) {
  const d = parsed(a)
  const parts: string[] = []
  if (d.scope) parts.push(String(d.scope))
  if (d.username && !a.user_id && d.username !== d.actor) parts.push(t('audit.as', { name: d.username }))
  const ts = targets(a).filter((x) => x !== a.user_name || a.target_type !== 'user' || a.target_id !== a.user_id)
  if (ts.length > 3) parts.push(ts.slice(0, 3).join(', ') + ' ' + t('audit.nMore', { n: ts.length - 3 }))
  else if (ts.length) parts.push(ts.join(', '))
  if (d.name && !ts.includes(d.name)) parts.push('“' + d.name + '”')
  if (d.method) parts.push(t('audit.with', { method: d.method }))
  // what a change of settings or of an account changed
  if (d.changed && typeof d.changed === 'object')
    for (const [k, v] of Object.entries(d.changed).sort(([x], [y]) => x.localeCompare(y))) parts.push(pair(k, v))
  // anything else simple (or a list), as "field: value"
  for (const [k, v] of Object.entries(d)) {
    if (SHOWN.includes(k) || v === null || v === '' || (typeof v === 'object' && !Array.isArray(v))) continue
    parts.push(pair(k, v))
  }
  return parts.join(' · ')
}
</script>

<template>
  <section class="panel">
    <div class="panel-head flex-wrap">
      <!-- the search and the filter: a search landmark -->
      <search class="flex w-full flex-wrap items-center gap-2 sm:w-auto">
        <label class="search w-full sm:w-auto">
          <Search class="h-4 w-4 shrink-0" aria-hidden="true" />
          <input v-model="q" type="search" name="q" :placeholder="t('audit.search')" :aria-label="t('audit.searchLabel')" autocomplete="off" autocorrect="off" autocapitalize="none" spellcheck="false" enterkeyhint="search" />
        </label>
        <NativeSelect v-model="show" name="show" size="sm" :aria-label="t('audit.show')" class="w-full sm:w-60" data-testid="audit-show">
          <option v-for="f in FILTERS" :key="f.v" :value="f.v">{{ f.label }}</option>
        </NativeSelect>
      </search>
      <Button variant="secondary" size="sm" type="button" :disabled="verifying" @click="verifyChain">{{ t('audit.verify') }}</Button>
      <Button variant="secondary" size="sm" type="button" :disabled="downloading" :title="t('audit.csvHint')" @click="downloadCsv">{{ t('audit.csv') }}</Button>
      <span v-if="verify" role="status" class="verify" :class="verify.ok ? 'ok' : 'bad'">
        {{ verify.ok ? t('audit.intact', { n: verify.checked }) : t('audit.broken', { id: verify.broken_at }) }}
      </span>
    </div>
    <!-- keyboard-scrollable, named region; the header row stays in view -->
    <div class="table-wrap" tabindex="0" role="region" :aria-label="t('audit.title')">
      <table v-if="entries.length" class="list">
        <thead>
          <tr><th>{{ t('audit.when') }}</th><th>{{ t('audit.what') }}</th><th>{{ t('audit.who') }}</th><th>{{ t('audit.details') }}</th><th>{{ t('audit.result') }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="a in entries" :key="a.id" :class="{ failed: !result(a).ok }">
            <td class="nowrap small faint">{{ fmtDate(a.created_at) }}</td>
            <td :class="result(a).ok ? 'what' : 'what err'">{{ what(a) }}</td>
            <td :data-label="t('audit.who')">
              <!-- Done by an admin signed in as them: said plainly, beside the name. -->
              <span class="who">
                <b>{{ who(a) }}</b>
                <span v-if="a.impersonator_name" class="via-admin" :title="t('audit.viaTitle', { admin: a.impersonator_name })" data-testid="audit-via-admin">
                  <VenetianMask class="h-3 w-3" aria-hidden="true" />{{ t('audit.via', { admin: a.impersonator_name }) }}
                </span>
              </span>
              <div v-if="where(a)" class="faint small mono">{{ where(a) }}</div>
            </td>
            <td class="details muted" :class="{ empty: !details(a) }" :data-label="t('audit.details')" :title="details(a)"><div class="clamp">{{ details(a) }}</div></td>
            <td :data-label="t('audit.result')">
              <span v-if="result(a).ok" class="ok-mark">{{ t('audit.ok') }}</span>
              <span v-else class="err">{{ t('audit.failed') }}</span>
              <div v-if="result(a).error" class="err small">{{ result(a).error }}</div>
              <div v-if="result(a).reason" class="muted small">{{ t('audit.reason') }}: {{ result(a).reason }}</div>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty-state">{{ !loaded ? t('audit.loading') : q || show ? t('audit.noMatch') : t('audit.none') }}</div>
    </div>
    <div v-if="more" class="panel-body"><Button variant="secondary" size="sm" type="button" @click="load(true)">{{ t('audit.older') }}</Button></div>
  </section>
</template>

<style scoped>
.who {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
}
.via-admin {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 8px;
  border-radius: 999px;
  background: var(--warn-bg);
  color: var(--warn-text);
  font-size: 11px;
  font-weight: 500;
  white-space: nowrap;
}
.panel-head { justify-content: flex-start; }
.panel-head .search { height: 32px; min-width: 260px; }
.verify { font-size: 12px; font-weight: 550; }
.verify.ok { color: var(--ok); }
.verify.bad { color: var(--crit); }
.table-wrap { overflow: auto; max-block-size: min(640px, 75vh); container-type: inline-size; }
.table-wrap:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
table.list thead th { position: sticky; inset-block-start: 0; z-index: 1; background: var(--surface); }
table.list { width: 100%; min-width: 860px; border-collapse: collapse; font-size: 12.5px; }
table.list th { text-align: left; font-weight: 500; color: var(--text-2); font-size: 13px; padding: 10px 14px; border-bottom: 1px solid var(--border); white-space: nowrap; }
table.list td { padding: 9px 14px; border-bottom: 1px solid var(--line-soft); vertical-align: top; }
table.list tr:last-child td { border-bottom: 0; }
table.list tr.failed td { background: color-mix(in srgb, var(--crit) 5%, transparent); }
table.list tr.failed td:first-child { box-shadow: inset 3px 0 var(--crit); }
.what { color: var(--text); }
.details { max-width: 360px; }
.clamp { display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; overflow-wrap: anywhere; }
.nowrap { white-space: nowrap; }
.mono { font-family: var(--font-mono); }
.ok-mark { color: var(--ok); font-weight: 550; }
/* Narrow (a phone, a small window): each entry a card — When and What on
   top, then Who, Details and Result, each with its label (the header row
   hidden). The responsive-table guide's stacked layout. */
@container (width < 640px) {
  table.list { min-width: 0; }
  table.list, table.list tbody, table.list tr, table.list td { display: block; }
  table.list thead { display: none; }
  table.list tr { padding: 10px 14px; border-bottom: 1px solid var(--line-soft); }
  table.list tr:last-child { border-bottom: 0; }
  table.list td { padding: 1px 0; border-bottom: 0; }
  table.list tr.failed { background: color-mix(in srgb, var(--crit) 5%, transparent); box-shadow: inset 3px 0 var(--crit); }
  table.list tr.failed td { background: none; box-shadow: none; }
  table.list td[data-label]::before { content: attr(data-label) ": "; color: var(--text-3); font-size: 11.5px; }
  .details { max-width: none; }
  .details.empty { display: none; }
  .details .clamp { -webkit-line-clamp: 3; line-clamp: 3; }
}
</style>
