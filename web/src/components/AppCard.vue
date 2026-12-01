<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, ExternalLink, Plug } from '@lucide/vue'
import { useToastStore } from '@/stores/toast'
import { useHolidayStore } from '@/stores/holiday'
import HolidayCorner from '@/components/holiday/HolidayCorner.vue'
import { appsApi, type AppCard, type AppCardItem, type ConnectedApp } from '@/lib/connectedApps'
import { onLiveEvent } from '@/lib/live'

// A connected app's card (Today, and the Connected apps page): what the app
// says, as text (Orbit's server fetched and cleaned it), its sections with
// their progress and items — ticking one tells the app, and its answer is
// what shows. It fetches again when the app says its card changed (a live
// "app-card"), and on coming back to the tab (at most every 30 s) for apps
// that don't say.
const props = defineProps<{ app: ConnectedApp }>()
const { t } = useI18n()
const toast = useToastStore()
const holiday = useHolidayStore()
const card = ref<AppCard | null>(null)
const error = ref('')
let lastLoad = 0
let loading = false
let again = false
async function load() {
  // One fetch at a time; a change told meanwhile fetches once more after.
  if (loading) {
    again = true
    return
  }
  loading = true
  lastLoad = Date.now()
  try {
    card.value = await appsApi.card(props.app.id)
    error.value = ''
  } catch (e: any) {
    error.value = e.message
  } finally {
    loading = false
    if (again) {
      again = false
      void load()
    }
  }
}
onMounted(load)
const offs = [
  onLiveEvent('app-card', (e) => {
    if (e.app === props.app.id) void load()
  }),
  onLiveEvent('resync', () => {
    if (Date.now() - lastLoad > 30_000) void load()
  }),
]
onUnmounted(() => offs.forEach((off) => off()))
defineExpose({ load })
async function tick(it: AppCardItem) {
  const done = !it.done
  it.done = done // at once; the app's answer replaces it
  try {
    card.value = await appsApi.tick(props.app.id, it.id, done)
    if (loading) again = true // a fetch from before the tick mustn't win
  } catch (e: any) {
    it.done = !done
    toast.error(t('connected.cardFailed', { error: e.message }))
  }
}
const pct = (p: { done: number; total: number }) => `${Math.round((p.done / p.total) * 100)}%`
</script>

<template>
  <section class="widget card relative p-5" data-testid="app-card">
    <HolidayCorner v-if="holiday.look" :card="3" />
    <h2 class="app-title">
      <Plug class="h-4 w-4 text-text-3" aria-hidden="true" />
      <span class="min-w-0 truncate">{{ card?.title || app.name }}</span>
      <a v-if="card?.link" :href="card.link" target="_blank" rel="noopener noreferrer" class="ml-auto text-text-3 hover:text-text-2" :aria-label="app.name"><ExternalLink class="h-4 w-4" /></a>
    </h2>
    <p v-if="error" class="text-[12.5px] text-crit-text">{{ t('connected.cardFailed', { error }) }}</p>
    <template v-else-if="card">
      <p v-if="card.subtitle" class="-mt-1 mb-2 text-[12.5px] text-text-3">{{ card.subtitle }}</p>
      <div v-for="(s, i) in card.sections" :key="i" class="mb-3 last:mb-0">
        <div v-if="s.title || s.progress" class="mb-1 flex items-center gap-2 text-[13px]">
          <span v-if="s.title" class="font-semibold">{{ s.title }}</span>
          <span v-if="s.progress" class="ml-auto tabular-nums text-text-3">{{ s.progress.done }}/{{ s.progress.total }}</span>
        </div>
        <div v-if="s.progress" class="app-bar mb-2" role="progressbar" :aria-valuenow="s.progress.done" :aria-valuemax="s.progress.total" :aria-label="s.title || app.name"><span :style="{ width: pct(s.progress) }" /></div>
        <div v-for="it in s.items ?? []" :key="it.id" class="app-item">
          <button v-if="it.toggle" type="button" class="app-tick" :class="{ done: it.done }" :aria-pressed="it.done" :aria-label="it.text" data-testid="app-card-tick" @click="tick(it)">
            <Check v-if="it.done" class="h-3 w-3" :stroke-width="3" />
          </button>
          <span v-else class="app-dot" :class="{ done: it.done }" aria-hidden="true" />
          <component :is="it.link ? 'a' : 'span'" :href="it.link" :target="it.link ? '_blank' : undefined" :rel="it.link ? 'noopener noreferrer' : undefined" class="min-w-0 flex-1 truncate text-[13.5px]" :class="{ 'text-text-3 line-through': it.done }">{{ it.text }}</component>
          <span v-if="it.note" class="shrink-0 text-[12px] text-text-3">{{ it.note }}</span>
        </div>
      </div>
      <div v-for="(l, i) in card.lines ?? []" :key="'l' + i" class="truncate text-[13px] text-text-2">
        <a v-if="l.link" :href="l.link" target="_blank" rel="noopener noreferrer" class="hover:underline">{{ l.text }}</a>
        <template v-else>{{ l.text }}</template>
      </div>
    </template>
    <div v-else class="skeleton shimmer h-16 rounded-lg" aria-busy="true" />
  </section>
</template>

<style scoped>
/* Its own title row: Home's widget-title is scoped to Home, so it doesn't
   reach inside this card. */
.app-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
  font: 600 17px/1.3 var(--font-sans);
  letter-spacing: -0.01em;
}
.app-bar {
  height: 4px;
  border-radius: 999px;
  background: var(--fill-2);
  overflow: hidden;
}
.app-bar span {
  display: block;
  height: 100%;
  background: var(--accent);
}
.app-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 3px 0;
}
.app-tick {
  display: grid;
  place-items: center;
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  border-radius: 999px;
  box-shadow: inset 0 0 0 1.5px var(--border-2);
  color: #fff;
}
.app-tick.done {
  background: var(--accent);
  box-shadow: none;
}
.app-dot {
  width: 8px;
  height: 8px;
  margin: 0 6px;
  flex-shrink: 0;
  border-radius: 999px;
  background: var(--border-2);
}
.app-dot.done {
  background: var(--ok);
}
</style>
