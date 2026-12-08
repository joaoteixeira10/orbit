<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Copy, Plus, Users, X } from '@lucide/vue'
import Toggle from '@/components/ui/Toggle.vue'
import Confirm from '@/components/ui/Confirm.vue'
import Overlay from '@/components/ui/Overlay.vue'
import SCIMSettings from '@/components/admin/SCIMSettings.vue'
import { oidcApi } from '@/api'
import type { OIDCConfig, SSOLast } from '@/api/types'
import { api } from '@/lib/api'
import { relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import { useBrandingStore } from '@/stores/branding'
import { Button } from '@/components/shadcn/button'
import { Input } from '@/components/shadcn/input'
import { Textarea } from '@/components/shadcn/textarea'

// Owner → SSO: the identity providers people sign in with (each its own
// button on the login page) on the right, each with how it did last — its
// last sign-in, or its last failure and why — and SCIM under them; on the
// left, starting points to add one (Authentik, Keycloak, Entra, any OpenID
// Connect, Google, SAML), each filling in what it can. A provider is set up
// in its own window. A provider's groups claim keeps its groups as Orbit
// groups.
const { t } = useI18n()
const toast = useToastStore()
const branding = useBrandingStore()

type Kind = 'oidc' | 'google' | 'saml'
type Preset = 'authentik' | 'keycloak' | 'entra' | 'oidc' | 'google' | 'saml'
type Look = { mark: string; color: string }

const list = ref<OIDCConfig[]>([])
const editing = ref<(OIDCConfig & { domainsText: string; isNew: boolean; preset: Preset }) | null>(null)
const busy = ref(false)
const removing = ref<OIDCConfig | null>(null)
const callback = `${location.origin}/api/v1/auth/oidc/callback`

const PRESETS: { key: Preset; kind: Kind; testid: string }[] = [
  { key: 'authentik', kind: 'oidc', testid: 'sso-add-authentik' },
  { key: 'keycloak', kind: 'oidc', testid: 'sso-add-keycloak' },
  { key: 'entra', kind: 'oidc', testid: 'sso-add-entra' },
  { key: 'oidc', kind: 'oidc', testid: 'sso-add' },
  { key: 'google', kind: 'google', testid: 'sso-add-google' },
  { key: 'saml', kind: 'saml', testid: 'sso-add-saml' },
]
const LOOK: Record<Preset, Look> = {
  authentik: { mark: 'A', color: '#E8553E' },
  keycloak: { mark: 'K', color: '#4D5A6A' },
  entra: { mark: 'E', color: '#0F6CBD' },
  oidc: { mark: 'ID', color: '#5856D6' },
  google: { mark: 'G', color: '#4285F4' },
  saml: { mark: 'SAML', color: '#6B7280' },
}
// What a saved provider looks like: its kind, or the OpenID Connect provider
// its issuer gives away.
function presetOf(p: OIDCConfig): Preset {
  if (p.kind === 'google' || p.kind === 'saml') return p.kind
  const i = (p.issuer ?? '').toLowerCase()
  if (i.includes('microsoftonline.com') || i.includes('login.microsoft')) return 'entra'
  if (i.includes('/realms/')) return 'keycloak'
  if (i.includes('/application/o/')) return 'authentik'
  return 'oidc'
}
const ISSUER_PH: Record<Preset, string> = {
  authentik: 'https://authentik.example.org/application/o/orbit/',
  keycloak: 'https://keycloak.example.org/realms/main',
  entra: 'https://login.microsoftonline.com/<tenant id>/v2.0',
  oidc: 'https://idp.example.com/realms/main',
  google: '',
  saml: '',
}

async function load() {
  try {
    list.value = await oidcApi.providers()
  } catch (e: any) {
    toast.error(e.message)
  }
}

// ---- SCIM's row ----
interface SCIMSummary {
  enabled: boolean
  url: string
  last?: SSOLast
}
const scim = ref<SCIMSummary | null>(null)
const scimOpen = ref(false)
async function loadSCIM() {
  scim.value = await api<SCIMSummary>('/scim-config').catch(() => null)
}
onMounted(() => void Promise.all([load(), loadSCIM()]))

// ---- How each did last ----
const ago = (iso: string) => (Date.now() - new Date(iso).getTime() < 120_000 ? t('acct.status.justNow') : relTime(iso))
type State = { tone: 'off' | 'ok' | 'failed' | 'never'; text: string; error?: string }
function stateOf(enabled: boolean, last: SSOLast | undefined, words: Record<string, string>): State {
  if (!enabled) return { tone: 'off', text: t(`${words.base}.off`) }
  const ok = last?.ok_at ? new Date(last.ok_at).getTime() : 0
  const fail = last?.fail_at ? new Date(last.fail_at).getTime() : 0
  if (fail > ok) return { tone: 'failed', text: t(`${words.base}.failed`, { when: ago(last!.fail_at!) }), error: last?.error }
  if (ok) return { tone: 'ok', text: t(`${words.base}.ok`, { when: ago(last!.ok_at!) }) }
  return { tone: 'never', text: t(`${words.base}.never`) }
}
const providerState = (p: OIDCConfig) => stateOf(p.enabled, p.last, { base: 'adm.sso.state' })
const scimState = computed(() => (scim.value ? stateOf(scim.value.enabled, scim.value.last, { base: 'adm.sso.scimRow' }) : null))

function host(u?: string) {
  try {
    return u ? new URL(u).host : ''
  } catch {
    return u ?? ''
  }
}
function summary(p: OIDCConfig): string {
  const parts = [p.kind === 'google' ? 'accounts.google.com' : p.kind === 'saml' ? (p.issuer ? host(p.issuer) : t('adm.sso.samlPasted')) : host(p.issuer)]
  if (p.domains?.length) parts.push(p.domains.join(', '))
  if (p.group_claim) parts.push(t('adm.sso.groupsFrom', { claim: p.group_claim }))
  return parts.filter(Boolean).join(' · ')
}

// ---- A provider's window ----
function edit(p?: OIDCConfig, preset: Preset = 'oidc') {
  const kind: Kind = preset === 'google' || preset === 'saml' ? preset : 'oidc'
  const name = preset === 'oidc' ? '' : t(`adm.sso.preset.${preset}`)
  const base: OIDCConfig = p ?? {
    id: '', name: preset === 'saml' ? '' : name, kind, enabled: true, issuer: '', client_id: '', client_secret: '',
    redirect_url: kind === 'saml' ? '' : callback, scopes: '', role_claim: '', default_role: '', allow_admin: false,
    group_claim: ['authentik', 'keycloak', 'entra'].includes(preset) ? 'groups' : '', domains: [], metadata_xml: '',
  }
  if (!p) {
    const taken = (id: string) => list.value.some((x) => x.id === id)
    const want = !list.value.length ? 'default' : ['authentik', 'keycloak', 'entra', 'google'].includes(preset) ? preset : ''
    base.id = want && !taken(want) ? want : ''
  }
  editing.value = { ...base, domainsText: (base.domains ?? []).join(', '), isNew: !p, preset: p ? presetOf(p) : preset }
}

// A saved client secret is for the issuer it was given for: with another one
// its field empties (and fills back if that's undone).
const HIDDEN = '********' // how the server sends a saved secret
const issuerMoved = computed(() => {
  const e = editing.value
  const was = e && !e.isNew && e.kind === 'oidc' ? list.value.find((p) => p.id === e.id) : undefined
  const bare = (s?: string) => (s ?? '').trim().replace(/\/+$/, '')
  return !!was?.has_secret && bare(was.issuer) !== bare(e!.issuer)
})
watch(issuerMoved, (m) => {
  const e = editing.value
  if (!e) return
  if (m && e.client_secret === HIDDEN) e.client_secret = ''
  else if (!m && e.has_secret && !e.client_secret) e.client_secret = HIDDEN
}, { flush: 'sync' })

async function save() {
  const e = editing.value
  if (!e?.id) return
  busy.value = true
  try {
    const { domainsText, isNew: _n, preset: _p, last: _l, ...cfg } = e
    cfg.domains = domainsText.split(/[\s,]+/).filter(Boolean)
    await oidcApi.saveProvider(e.id, cfg)
    editing.value = null
    toast.success(t('adm.sso.saved'))
    await Promise.all([load(), branding.load()])
  } catch (err: any) {
    toast.error(err.message)
  } finally {
    busy.value = false
  }
}
async function remove() {
  const p = removing.value
  removing.value = null
  if (!p?.id) return
  try {
    await oidcApi.removeProvider(p.id)
    await Promise.all([load(), branding.load()])
  } catch (e: any) {
    toast.error(e.message)
  }
}
// Orbit's side of a SAML provider, for the identity provider.
const spBase = (id?: string) => `${location.origin}/api/v1/auth/saml/${id || '<id>'}`
async function copy(s: string) {
  await navigator.clipboard?.writeText(s).catch(() => {})
  toast.info(t('scim.copied'))
}
async function test() {
  const issuer = editing.value?.kind === 'google' ? 'https://accounts.google.com' : editing.value?.issuer
  if (!issuer) return
  try {
    await oidcApi.testDiscovery(issuer)
    toast.success(t('adm.sso.discoveryOk'))
  } catch (e: any) {
    toast.error(e.message)
  }
}
const windowTitle = computed(() => {
  const e = editing.value
  if (!e) return ''
  return e.isNew ? t(`adm.sso.preset.${e.preset}`) : e.name || e.id || ''
})
</script>

<template>
  <div class="grid items-start gap-6 lg:grid-cols-[minmax(240px,300px)_minmax(0,1fr)]" data-testid="sso-providers">
    <!-- Add a provider -->
    <aside class="card order-2 p-3 lg:order-1" data-testid="sso-add-list">
      <h3 class="px-1 text-[14px] font-semibold">{{ t('adm.sso.addTitle') }}</h3>
      <p class="px-1 pb-2 pt-0.5 text-[12px] text-text-3">{{ t('adm.sso.addHint') }}</p>
      <ul class="flex flex-col">
        <li v-for="p in PRESETS" :key="p.key">
          <button type="button" class="add-row" :data-testid="p.testid" @click="edit(undefined, p.key)">
            <span class="mark" :style="{ background: LOOK[p.key].color }" aria-hidden="true">{{ LOOK[p.key].mark }}</span>
            <span class="min-w-0 flex-1 truncate text-left text-[13.5px]">{{ t(`adm.sso.preset.${p.key}`) }}</span>
            <span class="text-[12px] text-text-3">{{ p.kind === 'oidc' ? 'OIDC' : t(`adm.sso.kindLabel.${p.kind}`) }}</span>
            <Plus class="h-4 w-4 text-accent" />
          </button>
        </li>
      </ul>
    </aside>

    <!-- Sign-in providers, and SCIM -->
    <section class="order-1 min-w-0 lg:order-2">
      <div class="mb-1 flex items-baseline gap-2">
        <h3 class="text-[16px] font-semibold">{{ t('adm.sso.listTitle') }}</h3>
        <span class="text-[12.5px] tabular-nums text-text-3">{{ list.length }}</span>
      </div>
      <p class="mb-3 text-[12.5px] text-text-3">{{ t('adm.sso.hintMany') }}</p>
      <div v-if="list.length" class="card divide-y divide-border overflow-hidden">
        <div v-for="p in list" :key="p.id" class="row" data-testid="sso-provider">
          <span class="mark mark-lg" :style="{ background: LOOK[presetOf(p)].color }" aria-hidden="true">{{ LOOK[presetOf(p)].mark }}</span>
          <div class="min-w-0 flex-1">
            <div class="text-[13.5px] font-semibold">{{ p.name }} <span class="font-mono text-[11.5px] font-normal text-text-3">{{ p.id }}</span></div>
            <div class="truncate text-[12.5px] text-text-3">{{ t(`adm.sso.kindLabel.${p.kind ?? 'oidc'}`) }} · {{ summary(p) }}</div>
            <div v-if="providerState(p).error" class="mt-0.5 text-[12px] [overflow-wrap:anywhere] text-crit-text" data-testid="sso-error">{{ providerState(p).error }}</div>
          </div>
          <div class="flex shrink-0 items-center gap-1">
            <span class="state" :class="providerState(p).tone" data-testid="sso-state"><span class="dot" aria-hidden="true" />{{ providerState(p).text }}</span>
            <Button variant="link" size="sm" data-testid="sso-edit" @click="edit(p)">{{ t('adm.sso.edit') }}</Button>
            <Button variant="ghost" size="icon" class="text-text-3 h-8 w-8" :title="t('adm.sso.removeNamed', { name: p.name })" :aria-label="t('adm.sso.removeNamed', { name: p.name })" @click="removing = p">
              <X class="h-4 w-4" />
            </Button>
          </div>
        </div>
      </div>
      <p v-else class="card px-4 py-8 text-center text-[13px] text-text-3">{{ t('adm.sso.none') }}</p>

      <!-- Provisioning (SCIM) -->
      <div v-if="scim && scimState" class="card row mt-4" data-testid="scim-row">
        <span class="mark mark-lg" style="background: #8E6CC7" aria-hidden="true"><Users class="h-4 w-4" /></span>
        <div class="min-w-0 flex-1">
          <div class="text-[13.5px] font-semibold">{{ t('scim.title') }}</div>
          <div class="truncate text-[12.5px] text-text-3">{{ scim.url }}</div>
          <div v-if="scimState.error" class="mt-0.5 text-[12px] [overflow-wrap:anywhere] text-crit-text">{{ scimState.error }}</div>
        </div>
        <div class="flex shrink-0 items-center gap-1">
          <span class="state" :class="scimState.tone" data-testid="scim-state"><span class="dot" aria-hidden="true" />{{ scimState.text }}</span>
          <Button variant="link" size="sm" data-testid="scim-edit" @click="scimOpen = true">{{ t('adm.sso.edit') }}</Button>
        </div>
      </div>
    </section>

    <!-- A provider's window -->
    <Overlay :open="!!editing" :title="windowTitle" size="lg" @close="editing = null">
      <form v-if="editing" id="sso-form" class="flex flex-col gap-3" data-testid="sso-form" @submit.prevent="save">
        <div class="flex items-center justify-between gap-4 rounded-xl border border-border px-4 py-2.5">
          <span class="text-[13px] font-medium">{{ editing.enabled ? t('adm.sso.on') : t('adm.sso.off') }}</span>
          <Toggle v-model="editing.enabled" :aria-label="t('adm.sso.on')" />
        </div>
        <p v-if="editing.kind === 'oidc' && editing.isNew" class="text-[12.5px] leading-relaxed text-text-3" data-testid="sso-preset-hint">{{ t(`adm.sso.presetHint.${editing.preset}`) }}</p>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="label">{{ t('adm.sso.name') }}</label>
            <Input v-model="editing.name" :placeholder="t('adm.sso.namePh')" data-testid="sso-name" />
          </div>
          <div>
            <label class="label">{{ t('adm.sso.id') }}</label>
            <Input v-model="editing.id" class="font-mono" :disabled="!editing.isNew" pattern="[a-z0-9][a-z0-9-]*" maxlength="32" required data-testid="sso-id" />
          </div>
        </div>
        <!-- SAML: the identity provider's metadata; Orbit's side to give it. -->
        <template v-if="editing.kind === 'saml'">
          <div>
            <label class="label">{{ t('adm.sso.samlMetadataUrl') }}</label>
            <Input v-model="editing.issuer" placeholder="https://login.microsoftonline.com/…/federationmetadata/2007-06/federationmetadata.xml" data-testid="sso-saml-url" />
          </div>
          <div>
            <label class="label">{{ t('adm.sso.samlMetadataXml') }}</label>
            <Textarea v-model="editing.metadata_xml" class="min-h-[80px] font-mono text-[11.5px]" spellcheck="false" />
          </div>
          <div class="rounded-lg border border-border p-3 text-[12px]" data-testid="sso-saml-sp">
            <div class="mb-1 font-medium text-text-2">{{ t('adm.sso.samlGive') }}</div>
            <div v-for="row in [
              [t('adm.sso.samlEntity'), spBase(editing.id) + '/metadata'],
              [t('adm.sso.samlAcs'), spBase(editing.id) + '/acs'],
            ]" :key="row[0]" class="flex items-center gap-2 py-0.5">
              <span class="w-40 shrink-0 text-text-3">{{ row[0] }}</span>
              <code class="min-w-0 flex-1 truncate font-mono text-[11.5px]">{{ row[1] }}</code>
              <Button variant="ghost" type="button" class="px-1.5 py-0.5" :aria-label="t('scim.copy')" @click="copy(row[1])"><Copy class="h-3.5 w-3.5" /></Button>
            </div>
          </div>
        </template>
        <template v-else>
          <!-- What to register at the provider. -->
          <div class="rounded-lg border border-border p-3 text-[12px]" data-testid="sso-redirect-give">
            <div class="mb-1 font-medium text-text-2">{{ t('adm.sso.redirectGive') }}</div>
            <div class="flex items-center gap-2">
              <code class="min-w-0 flex-1 truncate font-mono text-[11.5px]">{{ editing.redirect_url || callback }}</code>
              <Button variant="ghost" type="button" class="px-1.5 py-0.5" :aria-label="t('scim.copy')" @click="copy(editing.redirect_url || callback)"><Copy class="h-3.5 w-3.5" /></Button>
            </div>
          </div>
          <div v-if="editing.kind !== 'google'">
            <label class="label">{{ t('adm.sso.issuer') }}</label>
            <Input v-model="editing.issuer" :placeholder="ISSUER_PH[editing.preset]" data-testid="sso-issuer" />
          </div>
          <p v-else class="text-[12px] text-text-3">{{ t('adm.sso.googleHint', { callback }) }}</p>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="label">{{ t('adm.sso.clientId') }}</label><Input v-model="editing.client_id" data-testid="sso-client-id" /></div>
            <div>
              <label class="label">{{ t('adm.sso.clientSecret') }}</label>
              <Input v-model="editing.client_secret" type="password" autocomplete="new-password" :placeholder="editing.has_secret && !issuerMoved ? t('adm.sso.secretUnchanged') : ''" :aria-describedby="issuerMoved ? 'sso-secret-again' : undefined" data-testid="sso-client-secret" />
            </div>
          </div>
          <p v-if="issuerMoved" id="sso-secret-again" class="-mt-1 text-[12px] text-warn-text" role="status" data-testid="sso-secret-again">{{ t('adm.sso.secretAgain') }}</p>
          <div>
            <label class="label">{{ t('adm.sso.redirect') }}</label>
            <Input v-model="editing.redirect_url" :placeholder="callback" />
            <p class="mt-1 text-[11px] text-text-3">{{ t('adm.sso.redirectHint') }}</p>
          </div>
        </template>
        <div>
          <label class="label">{{ t('adm.sso.domains') }}</label>
          <Input v-model="editing.domainsText" :placeholder="editing.kind === 'google' ? 'example.org' : t('adm.sso.domainsAny')" data-testid="sso-domains" />
          <p class="mt-1 text-[11px] text-text-3">{{ t('adm.sso.domainsHint') }}</p>
        </div>
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <div v-if="editing.kind === 'oidc'"><label class="label">{{ t('adm.sso.scopes') }}</label><Input v-model="editing.scopes" placeholder="groups" /></div>
          <div v-if="editing.kind !== 'google'"><label class="label">{{ editing.kind === 'saml' ? t('adm.sso.groupAttr') : t('adm.sso.groupClaim') }}</label><Input v-model="editing.group_claim" placeholder="groups" data-testid="sso-group-claim" /></div>
          <div v-if="editing.kind !== 'google'"><label class="label">{{ editing.kind === 'saml' ? t('adm.sso.roleAttr') : t('adm.sso.roleClaim') }}</label><Input v-model="editing.role_claim" placeholder="roles" /></div>
          <div><label class="label">{{ t('adm.sso.defaultRole') }}</label><Input v-model="editing.default_role" :placeholder="t('adm.sso.defaultRoleNone')" /></div>
        </div>
        <p class="text-[11px] text-text-3">{{ t('adm.sso.provisioning') }} {{ t('adm.sso.groupsHint') }}</p>
        <div class="flex items-center justify-between gap-4 rounded-xl border border-border bg-surface-2 px-4 py-3">
          <div>
            <div class="text-[13px] font-semibold">{{ t('admin.ssoAllowAdmin') }}</div>
            <div class="text-[12px] text-text-3">{{ t('admin.ssoAllowAdminHint') }}</div>
          </div>
          <Toggle :model-value="!!editing.allow_admin" @update:model-value="(v) => editing && (editing.allow_admin = v)" />
        </div>
      </form>
      <template #footer>
        <div v-if="editing" class="flex flex-wrap items-center gap-2">
          <Button v-if="editing.kind !== 'saml'" variant="ghost" type="button" data-testid="sso-check" @click="test">{{ t('adm.sso.checkIssuer') }}</Button>
          <span class="flex-1" aria-hidden="true" />
          <Button variant="ghost" type="button" @click="editing = null">{{ t('common.cancel') }}</Button>
          <Button type="submit" form="sso-form" :disabled="busy || !editing.id" data-testid="sso-save">{{ busy ? t('common.saving') : t('adm.sso.save') }}</Button>
        </div>
      </template>
    </Overlay>

    <!-- SCIM's window -->
    <Overlay :open="scimOpen" :title="t('scim.title')" @close="(scimOpen = false), loadSCIM()">
      <SCIMSettings bare @changed="loadSCIM" />
    </Overlay>

    <Confirm :open="!!removing" :title="t('adm.sso.removeTitle')" :message="t('adm.sso.removeAsk', { name: removing?.name ?? '' })" :confirm-label="t('common.delete')" danger @confirm="remove" @close="removing = null" />
  </div>
</template>

<style scoped>
.mark {
  display: grid;
  place-items: center;
  flex: none;
  min-width: 28px;
  height: 28px;
  padding: 0 4px;
  border-radius: 8px;
  color: #fff;
  font-size: 10.5px;
  font-weight: 700;
}
.mark-lg {
  min-width: 36px;
  height: 36px;
  border-radius: 10px;
  font-size: 11.5px;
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
.row {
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
.state.never {
  color: var(--warn-text);
}
.state.off {
  color: var(--text-3);
}
</style>
