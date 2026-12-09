<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { CircleAlert, Eye, KeyRound, RefreshCw, Ticket, TriangleAlert, Users } from '@lucide/vue'
import { eventThemesApi, type OwnerEventTheme, type OwnerEventThemes } from '@/api'
import { localDate, windowLabel } from '@/lib/eventThemes'
import { onLiveEvent } from '@/lib/live'
import { usePrefsStore } from '@/stores/prefs'
import { useEventThemeStore } from '@/stores/eventTheme'
import { useToastStore } from '@/stores/toast'
import { Button } from '@/components/shadcn/button'
import { Input } from '@/components/shadcn/input'
import Toggle from '@/components/ui/Toggle.vue'

// Owner → Branding → Event themes (only when the server has a theme shelf):
// the shelf's state, every pack with its days (on now, not shown today,
// coming, past), the clashes (packs on the same days where only the start
// or the name decides), the broken ones with why, Preview for me (the owner
// alone, whatever the days), Turn on for everyone (whatever the days, until a
// last day or until stopped), the secret-words switch, and Check now.
const { t, locale } = useI18n()
const prefs = usePrefsStore()
const ev = useEventThemeStore()
const toast = useToastStore()
const data = ref<OwnerEventThemes | null>(null)
const checking = ref(false)

async function load() {
  try {
    data.value = await eventThemesApi.owner()
  } catch (e: any) {
    toast.error(e.message)
  }
}
async function check() {
  checking.value = true
  try {
    data.value = await eventThemesApi.check()
    await ev.load()
    toast.success(t('eventThemes.checked'))
  } catch (e: any) {
    toast.error(e.message)
  } finally {
    checking.value = false
  }
}
let offs: (() => void)[] = []
onMounted(() => {
  void load()
  // a change, or a catch-up after the live stream was down (one may be missed)
  offs = [onLiveEvent('event-themes', () => void load()), onLiveEvent('resync', () => void load())]
})
onUnmounted(() => offs.forEach((off) => off()))

const when = (iso?: string) => (iso ? new Date(iso).toLocaleString(locale.value, { dateStyle: 'medium', timeStyle: 'short' }) : '')
const today = computed(() => ev.today || localDate())
function state(p: OwnerEventTheme): 'on' | 'past' | 'coming' | 'nodays' {
  if (!p.days.length) return 'nodays'
  if (p.days.some((w) => w.from <= today.value && today.value <= w.to)) return 'on'
  return p.days.every((w) => w.to < today.value) ? 'past' : 'coming'
}
const overlaps = computed(() => data.value?.overlaps ?? [])
const nameOf = (id: string) => data.value?.packs.find((p) => p.id === id)?.name ?? id
// On today but another pack wins the day: that one's name.
function shownInstead(p: OwnerEventTheme): string {
  const r = overlaps.value.find((r) => r.from <= today.value && today.value <= r.to && r.hidden.includes(p.id))
  return r ? nameOf(r.shown) : ''
}
const clashes = computed(() => overlaps.value.filter((r) => r.clash && r.to >= today.value))
function clashText(r: (typeof overlaps.value)[number]): string {
  return t('eventThemes.clash', {
    days: windowLabel({ from: r.from, to: r.to }, locale.value),
    shown: nameOf(r.shown),
    hidden: r.hidden.map((id) => `“${nameOf(id)}”`).join(', '),
    why: t(r.by === 'later' ? 'eventThemes.byLater' : 'eventThemes.byName'),
  })
}
const status = computed(() => data.value?.status)
const broken = computed(() => status.value?.broken ?? [])
async function preview(id: string) {
  await prefs.setEventThemePreview(prefs.eventThemePreview === id ? '' : id)
}

// The owner's pick: on for everyone now, until its last day.
const everyone = computed(() => data.value?.everyone ?? null)
const everyoneName = computed(() => (everyone.value ? data.value?.packs.find((p) => p.id === everyone.value!.id)?.name ?? '' : ''))
const busy = ref(false)
async function setEveryone(id: string, until = '') {
  busy.value = true
  try {
    data.value = await eventThemesApi.setEveryone(id, until)
    await ev.load()
    if (until === '' || !id) toast.success(id ? t('eventThemes.everyoneStarted', { name: nameOf(id) }) : t('eventThemes.everyoneStopped'))
  } catch (e: any) {
    toast.error(e.message)
  } finally {
    busy.value = false
  }
}
async function setSecrets(allow: boolean) {
  try {
    data.value = await eventThemesApi.setSecrets(allow)
    await ev.load()
  } catch (e: any) {
    toast.error(e.message)
  }
}
</script>

<template>
  <div v-if="data?.enabled" class="card overflow-hidden" data-testid="event-themes-admin">
    <div class="flex items-center gap-2 border-b border-border px-5 py-3">
      <Ticket class="h-[18px] w-[18px] text-text-2" /><h3 class="flex-1 text-[14px] font-semibold">{{ t('eventThemes.title') }}</h3>
      <Button variant="secondary" size="sm" :disabled="checking" data-testid="event-check" @click="check">
        <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': checking }" />{{ t('eventThemes.checkNow') }}
      </Button>
    </div>
    <div class="flex flex-col gap-4 p-5">
      <p class="text-[12px] text-text-3">{{ t('eventThemes.hint') }}</p>

      <div class="rounded-xl border border-border px-3.5 py-2.5 text-[12px]" data-testid="event-shelf">
        <div class="flex flex-wrap items-baseline gap-x-2">
          <span class="font-semibold">{{ t('eventThemes.shelf') }}</span>
          <span class="truncate text-text-2">{{ status?.shelf }}</span>
        </div>
        <div v-if="status?.branch" class="text-text-3">{{ t('eventThemes.following', { branch: status.branch, commit: status.commit }) }}</div>
        <div v-if="status?.last_ok" class="text-text-3">{{ t('eventThemes.lastOk', { when: when(status.last_ok) }) }}</div>
        <div v-if="status?.failing_since" class="mt-1 flex items-start gap-1.5 text-danger">
          <CircleAlert class="mt-px h-3.5 w-3.5 shrink-0" />{{ t('eventThemes.failing', { when: when(status.failing_since), error: status.error }) }}
        </div>
      </div>

      <div v-if="everyone" class="flex flex-wrap items-center gap-x-3 gap-y-2 rounded-xl border border-accent/50 px-3.5 py-2.5" data-testid="event-everyone">
        <Users class="h-4 w-4 shrink-0 text-accent" />
        <div class="min-w-0 flex-1 basis-56">
          <div class="text-[13px] font-semibold">{{ t('eventThemes.everyoneOn', { name: everyoneName || everyone.id }) }}</div>
          <div class="text-[12px] text-text-3">{{ everyoneName ? t('eventThemes.everyoneHint') : t('eventThemes.everyoneGone') }}</div>
        </div>
        <label class="flex items-center gap-2 text-[12px] text-text-2">
          {{ t('eventThemes.until') }}
          <Input
            type="date"
            class="h-8 w-auto"
            :model-value="everyone.until ?? ''"
            :min="today"
            :disabled="busy"
            data-testid="event-everyone-until"
            @change="setEveryone(everyone.id, ($event.target as HTMLInputElement).value)"
          />
        </label>
        <Button variant="secondary" size="sm" :disabled="busy" data-testid="event-everyone-stop" @click="setEveryone('')">{{ t('eventThemes.stop') }}</Button>
      </div>

      <div class="flex items-center justify-between gap-4 rounded-xl border border-border px-3.5 py-2.5" data-testid="event-secrets">
        <div class="min-w-0">
          <div class="flex items-center gap-1.5 text-[13px] font-semibold"><KeyRound class="h-3.5 w-3.5 text-text-2" />{{ t('eventThemes.secrets') }}</div>
          <div class="text-[12px] text-text-3">{{ t('eventThemes.secretsHint') }}</div>
        </div>
        <Toggle :model-value="data.secrets !== false" :aria-label="t('eventThemes.secrets')" data-testid="event-secrets-toggle" @update:model-value="setSecrets" />
      </div>

      <div>
        <div class="mb-2 text-[13px] font-semibold">{{ t('eventThemes.packs') }}</div>
        <div v-if="!data.packs.length" class="text-[12px] text-text-3">{{ t('eventThemes.none') }}</div>
        <!-- About five packs show; the rest scroll inside the card, so a full
             shelf doesn't stretch the page. -->
        <ul class="flex max-h-[22rem] flex-col gap-2 overflow-y-auto overscroll-contain pr-1" data-testid="event-pack-list">
          <li v-for="p in data.packs" :key="p.id" class="flex flex-wrap items-center gap-x-3 gap-y-2 rounded-xl border border-border px-3 py-2" :data-testid="`event-pack-${p.id}`">
            <img v-if="p.crest" :src="p.crest" alt="" class="h-8 w-8 shrink-0 rounded-lg object-contain" />
            <!-- No crest (the app keeps its own mark): a plain tile, so every row lines up. -->
            <span v-else class="ev-nocrest" aria-hidden="true"><Ticket class="h-4 w-4" /></span>
            <div class="min-w-0 flex-1 basis-40">
              <div class="flex flex-wrap items-center gap-x-2">
                <span class="truncate text-[13px] font-semibold">{{ p.name }}</span>
                <span v-if="everyone?.id === p.id" class="ev-state on" :data-testid="`event-everyone-${p.id}`">{{ t('eventThemes.onForEveryone') }}</span>
                <span v-else-if="state(p) === 'on' && everyone && everyoneName" class="ev-state">{{ t('eventThemes.notShownEveryone', { name: everyoneName }) }}</span>
                <span v-else-if="state(p) === 'on' && shownInstead(p)" class="ev-state" :data-testid="`event-hidden-${p.id}`">{{ t('eventThemes.notShownToday', { name: shownInstead(p) }) }}</span>
                <span v-else-if="state(p) === 'on'" class="ev-state on">{{ t('eventThemes.onNow') }}</span>
                <span v-else-if="state(p) === 'past'" class="ev-state">{{ t('eventThemes.past') }}</span>
                <span v-if="p.secret" class="ev-state" :data-testid="`event-secret-${p.id}`"><KeyRound class="mr-1 inline h-3 w-3 align-[-2px]" />{{ t('eventThemes.secretWord') }}</span>
              </div>
              <div class="truncate text-[12px] text-text-3">{{ p.days.length ? p.days.map((w) => windowLabel(w, locale)).join(' · ') : t('eventThemes.noDays') }}</div>
            </div>
            <!-- The two together: on a narrow card they move under the name as one row. -->
            <div class="flex flex-wrap gap-2">
              <Button
                v-if="everyone?.id !== p.id"
                variant="secondary"
                size="sm"
                :disabled="busy"
                :data-testid="`event-everyone-on-${p.id}`"
                @click="setEveryone(p.id)"
              >
                <Users class="h-3.5 w-3.5" />{{ t('eventThemes.turnOnEveryone') }}
              </Button>
              <Button
                :variant="prefs.eventThemePreview === p.id ? 'default' : 'secondary'"
                size="sm"
                :aria-pressed="prefs.eventThemePreview === p.id"
                :data-testid="`event-preview-${p.id}`"
                @click="preview(p.id)"
              >
                <Eye class="h-3.5 w-3.5" />{{ prefs.eventThemePreview === p.id ? t('eventThemes.previewOn') : t('eventThemes.preview') }}
              </Button>
            </div>
          </li>
        </ul>
      </div>

      <ul v-if="clashes.length" class="flex flex-col gap-1.5" data-testid="event-clashes">
        <li v-for="r in clashes" :key="r.from + r.shown" class="flex items-start gap-2 rounded-xl border border-danger/40 px-3 py-2 text-[12px]">
          <TriangleAlert class="mt-px h-3.5 w-3.5 shrink-0 text-danger" />
          <span>{{ clashText(r) }}</span>
        </li>
      </ul>

      <ul v-if="broken.length" class="flex max-h-[12rem] flex-col gap-1.5 overflow-y-auto overscroll-contain pr-1" data-testid="event-broken">
        <li v-for="b in broken" :key="b.id" class="flex items-start gap-2 rounded-xl border border-danger/40 px-3 py-2 text-[12px]">
          <CircleAlert class="mt-px h-3.5 w-3.5 shrink-0 text-danger" />
          <span><b>{{ b.id }}</b> — {{ t('eventThemes.broken', { problems: b.problems.join('; ') }) }}</span>
        </li>
      </ul>
      <p class="text-[12px] text-text-3">{{ t('eventThemes.howTo') }}</p>
    </div>
  </div>
</template>

<style scoped>
.ev-state {
  border-radius: 999px;
  padding: 0 7px;
  background: var(--fill-2);
  color: var(--text-2);
  font-size: 11px;
  font-weight: 600;
}
.ev-nocrest {
  display: grid;
  place-items: center;
  width: 2rem;
  height: 2rem;
  flex-shrink: 0;
  border-radius: 0.5rem;
  background: var(--fill-2);
  color: var(--text-3);
}
.ev-state.on {
  background: var(--accent-bg);
  color: var(--accent-text);
}
</style>
