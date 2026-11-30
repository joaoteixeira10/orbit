<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { aboutApi } from '@/api'
import type { About } from '@/api/types'
import { useBrandingStore } from '@/stores/branding'
import { useAuthStore } from '@/stores/auth'
import { ApiError } from '@/lib/api'
import { fmtDate, relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import { Loader2, RefreshCw } from '@lucide/vue'
import { Button } from '@/components/shadcn/button'
import { NativeSelect } from '@/components/shadcn/native-select'
import Overlay from '@/components/ui/Overlay.vue'

const branding = useBrandingStore()
const auth = useAuthStore()
const about = ref<About | null>(null)
const online = ref(false)
const open = ref(false)
const { t } = useI18n()
const toast = useToastStore()

async function refresh() {
  try {
    about.value = await aboutApi.get()
    online.value = true
  } catch (e) {
    // An HTTP error means the server answered: only a network failure is "offline".
    online.value = e instanceof ApiError
  }
}
onMounted(refresh)
// /about is refused while a forced password change or two-factor setup is
// pending; fetch it again once that is done.
watch(
  () => !auth.user?.must_change_password && !auth.mustSetupOtp,
  (ready, was) => {
    if (ready && !was) refresh()
  },
)

// The dot reflects the update-check result (for whoever may see it — the
// owner, system.updates; others see only whether the server answers):
//   red    = backend unreachable
//   grey   = update checking disabled, or no release info yet
//   amber  = a newer release is available
//   green  = checked against the release server and up to date (or, for
//            the others, online)
const dotClass = computed(() => {
  if (!online.value) return 'bg-crit'
  const a = about.value
  if (a && !a.can_check_updates) return 'bg-ok'
  if (!a || !a.update_check_enabled || !a.latest_version) return 'bg-text-3'
  return a.update_available ? 'bg-warn' : 'bg-ok'
})
const statusLabel = computed(() => {
  if (!online.value) return t('acct.status.offline')
  const a = about.value
  if (a && !a.can_check_updates) return t('acct.status.online')
  if (!a || !a.update_check_enabled) return t('acct.status.updatesOff')
  if (!a.latest_version) return t('acct.status.noReleaseInfo')
  return a.update_available ? t('acct.status.updateAvailable') : t('acct.status.upToDate')
})

// The backend reports the version with or without a leading "v" (dev default
// "1.0.0", release builds may stamp "v1.2.3"); normalize to exactly one "v".
const withV = (s?: string | null) => (s ? 'v' + String(s).replace(/^v/i, '') : '—')

// "Changes" links to the repository's release notes / changelog.
const changesUrl = computed(() => {
  if (!about.value?.repository_url) return ''
  return `${about.value.repository_url.replace(/\/+$/, '')}/releases`
})

// Version history, newest-first, collapsed to the latest few with a "show more".
const HISTORY_PREVIEW = 3
const showAllHistory = ref(false)
const history = computed(() => (about.value ? about.value.version_history.toReversed() : []))
const shownHistory = computed(() => (showAllHistory.value ? history.value : history.value.slice(0, HISTORY_PREVIEW)))

// Check now, and how often — for whoever may.
const checking = ref(false)
async function checkNow() {
  checking.value = true
  try {
    about.value = await aboutApi.checkNow()
  } catch (e: any) {
    toast.error(e?.message || String(e))
  } finally {
    checking.value = false
  }
}
const HOURS = [1, 6, 12, 24, 168]
const checkedWhen = (iso: string) => (Date.now() - new Date(iso).getTime() < 120_000 ? t('acct.status.justNow') : relTime(iso))
async function setEvery(e: Event) {
  const h = Number((e.target as HTMLSelectElement).value)
  try {
    about.value = await aboutApi.setInterval(h)
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

function openDialog() {
  open.value = true
  showAllHistory.value = false
  refresh()
}
</script>

<template>
  <button
    class="flex w-full items-center justify-between gap-2 whitespace-nowrap rounded-lg px-2 py-1.5 text-[11.5px] hover:bg-surface-hover"
    data-testid="server-status"
    @click="openDialog"
  >
    <span class="flex min-w-0 items-center gap-2">
      <span class="h-2 w-2 shrink-0 rounded-full" :class="dotClass" />
      <span class="truncate text-text-2">{{ statusLabel }}</span>
    </span>
    <span class="truncate font-mono text-text-3" :title="withV(about?.version)">{{ withV(about?.version) }}</span>
  </button>

  <Overlay :open="open" :title="t('acct.status.about')" mode="centered" wide @close="open = false">
    <div v-if="about" class="grid grid-cols-2 gap-x-8 gap-y-5 text-[13px]">
      <div>
        <div class="font-semibold text-accent-text">{{ branding.appName }}</div>
        <a v-if="about.repository_url" :href="about.repository_url" target="_blank" rel="noopener" class="text-accent hover:underline">
          {{ withV(about.version) }}
        </a>
        <span v-else class="text-text-2">{{ withV(about.version) }}</span>
      </div>

      <div v-if="about.can_check_updates" data-testid="about-updates">
        <div class="font-semibold">{{ t('acct.status.updates') }}</div>
        <span v-if="!about.update_check_enabled" class="text-text-3">{{ t('acct.status.checkingDisabled') }}</span>
        <template v-else>
          <span v-if="!about.latest_version" class="text-text-3">{{ t('acct.status.noReleaseInfoLower') }}</span>
          <span v-else-if="about.update_available" class="text-warn-text">{{ t('acct.status.newRelease', { version: withV(about.latest_version) }) }}</span>
          <span v-else class="text-ok-text">{{ t('acct.status.upToDateLower') }}</span>
          <div class="mt-0.5 text-[12px] text-text-3" data-testid="about-checked">
            {{ about.update_checked_at ? t('acct.status.checkedAgo', { when: checkedWhen(about.update_checked_at) }) : t('acct.status.notChecked') }}
            <template v-if="!about.can_set_update_check && about.update_check_hours"> · {{ t('acct.status.everyShort', { every: t(`acct.status.hours.${about.update_check_hours}`) }) }}</template>
          </div>
          <div v-if="about.update_check_error" class="mt-0.5 text-[12px] [overflow-wrap:anywhere] text-warn-text">{{ t('acct.status.checkFailed', { error: about.update_check_error }) }}</div>
          <div class="mt-2 flex flex-wrap items-center gap-2">
            <Button variant="secondary" size="sm" :disabled="checking" data-testid="about-check-now" @click="checkNow">
              <Loader2 v-if="checking" class="h-3.5 w-3.5 animate-spin" /><RefreshCw v-else class="h-3.5 w-3.5" />
              {{ checking ? t('acct.status.checking') : t('acct.status.checkNow') }}
            </Button>
            <label v-if="about.can_set_update_check" class="flex items-center gap-1.5 text-[12px] text-text-2">
              {{ t('acct.status.every') }}
              <NativeSelect class="h-8 w-auto" :model-value="String(about.update_check_hours ?? 6)" data-testid="about-every" @change="setEvery">
                <option v-for="h in HOURS" :key="h" :value="String(h)">{{ t(`acct.status.hours.${h}`) }}</option>
              </NativeSelect>
            </label>
          </div>
        </template>
      </div>

      <div>
        <div class="font-semibold">{{ t('nav.repository') }}</div>
        <a v-if="about.repository_url" :href="about.repository_url" target="_blank" rel="noopener" class="break-all text-accent hover:underline">
          {{ about.repository_url.replace(/^https?:\/\//, '') }}
        </a>
        <span v-else class="text-text-3">—</span>
      </div>
      <div>
        <div class="font-semibold">{{ t('acct.status.changes') }}</div>
        <a v-if="changesUrl" :href="changesUrl" target="_blank" rel="noopener" class="text-accent hover:underline">
          {{ t('acct.status.releaseNotes') }}
        </a>
        <span v-else class="text-text-3">—</span>
      </div>

      <div>
        <div class="font-semibold">{{ t('acct.status.database') }}</div>
        <div class="capitalize text-text-2">{{ about.db_driver }}</div>
      </div>

      <div class="col-span-2">
        <div class="mb-1 font-semibold">{{ t('acct.status.history') }}</div>
        <ul v-if="history.length" class="flex flex-col gap-0.5 text-text-2">
          <li v-for="(h, i) in shownHistory" :key="i">
            {{ t('acct.status.installed', { version: h.version, date: fmtDate(h.installed_at) }) }}
          </li>
        </ul>
        <div v-else class="text-text-3">{{ t('acct.status.noHistory') }}</div>
        <button
          v-if="history.length > HISTORY_PREVIEW"
          type="button"
          class="mt-1.5 text-[12px] text-accent hover:underline"
          @click="showAllHistory = !showAllHistory"
        >
          {{ showAllHistory ? t('acct.status.showLess') : t('acct.status.showMore', { n: history.length - HISTORY_PREVIEW }) }}
        </button>
      </div>
    </div>
    <div v-else class="text-[13px] text-text-3">{{ t('common.loading') }}</div>
  </Overlay>
</template>
