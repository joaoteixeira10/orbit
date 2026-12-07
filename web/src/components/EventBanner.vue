<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Sparkles, X } from '@lucide/vue'
import { useEventThemeStore } from '@/stores/eventTheme'
import { usePrefsStore } from '@/stores/prefs'
import { bannerFor } from '@/lib/eventThemes'
import { Button } from '@/components/shadcn/button'

// The event theme's line over the page while it's on (its banner, in the
// person's language), closed for the day with ×. While the owner previews a
// pack, it says so, with Stop. A dark strip in the event's own colours: its
// crest, the line (the event's name in it lit in the accent), a thin
// accent edge.
const { t, locale } = useI18n()
const ev = useEventThemeStore()
const prefs = usePrefsStore()

const KEY = 'orbit_event_banner_closed'
const closed = ref(localStorage.getItem(KEY) ?? '')
const mark = computed(() => (ev.active ? `${ev.active.id}@${ev.today}` : ''))
const line = computed(() => (ev.active ? bannerFor(ev.active, locale.value) : ''))
const show = computed(() => !!ev.active && (ev.previewing || (!!line.value && closed.value !== mark.value)))

// The line in three parts, the event's name lit when the line says it: the
// whole name, else without a "(…)" after it, else its last part ("Doomsday"
// of "Avengers: Doomsday (NTE)").
const parts = computed(() => {
  const text = line.value || ev.active?.name || ''
  const name = ev.active?.name ?? ''
  const bare = name.replace(/\s*\([^)]*\)\s*$/, '')
  for (const n of [name, bare, bare.split(':').pop()?.trim() ?? '']) {
    if (n.length < 3) continue
    const i = text.toLowerCase().indexOf(n.toLowerCase())
    if (i >= 0) return { before: text.slice(0, i), lit: text.slice(i, i + n.length), after: text.slice(i + n.length) }
  }
  return { before: text, lit: '', after: '' }
})

function close() {
  closed.value = mark.value
  try {
    localStorage.setItem(KEY, mark.value)
  } catch {
    /* kept for this page only */
  }
}
</script>

<template>
  <div v-if="show" class="event-banner" role="status" data-testid="event-banner">
    <div class="ev-line">
      <img v-if="ev.active?.crest" :src="ev.active.crest" alt="" class="ev-crest" aria-hidden="true" />
      <Sparkles v-else class="ev-spark" aria-hidden="true" />
      <span class="ev-text">{{ parts.before }}<b v-if="parts.lit" class="ev-lit">{{ parts.lit }}</b>{{ parts.after }}</span>
    </div>
    <div class="ev-end">
      <template v-if="ev.previewing">
        <span class="ev-chip">{{ t('eventThemes.previewing') }}</span>
        <Button variant="secondary" size="sm" class="h-7" @click="prefs.setEventThemePreview('')">{{ t('eventThemes.stopPreview') }}</Button>
      </template>
      <Button v-else variant="ghost" size="icon" class="ev-close h-7 w-7" :aria-label="t('common.close')" @click="close"><X class="h-4 w-4" /></Button>
    </div>
  </div>
</template>

<style scoped>
/* The event's own colours when it brings them (--h-*), else the app's. */
.event-banner {
  --ev-accent: var(--h-a1, var(--accent));
  --ev-ground: var(--h-side, var(--h-bg, var(--bg)));
  --ev-text: var(--h-text, var(--text));
  position: sticky;
  top: 0;
  z-index: 30;
  display: grid;
  grid-template-columns: 1fr auto;
  align-items: center;
  gap: 12px;
  min-height: 40px;
  padding: 5px 10px 5px 16px;
  background:
    radial-gradient(60% 140% at 50% 0%, color-mix(in srgb, var(--ev-accent) 16%, transparent), transparent 70%),
    linear-gradient(color-mix(in srgb, var(--ev-ground) 92%, transparent), color-mix(in srgb, var(--ev-ground) 92%, transparent));
  backdrop-filter: blur(10px);
  border-bottom: 1px solid color-mix(in srgb, var(--ev-accent) 45%, transparent);
  box-shadow: 0 1px 14px -6px color-mix(in srgb, var(--ev-accent) 60%, transparent);
  color: var(--ev-text);
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.01em;
}
.ev-line {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: center;
  gap: 10px;
}
.ev-crest {
  width: 22px;
  height: 22px;
  flex: none;
  object-fit: contain;
}
.ev-spark {
  width: 16px;
  height: 16px;
  flex: none;
  color: var(--ev-accent);
}
.ev-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ev-lit {
  color: var(--ev-accent);
  font-weight: 700;
}
html.event-font .ev-text {
  font-family: 'OrbitEventFont', var(--font-sans, system-ui), sans-serif;
  font-synthesis: none; /* a pack's font may have one weight: never smeared bold */
}
.ev-end {
  display: flex;
  align-items: center;
  gap: 8px;
}
.ev-chip {
  border: 1px solid color-mix(in srgb, var(--ev-accent) 45%, transparent);
  border-radius: 999px;
  padding: 1px 8px;
  color: var(--ev-accent);
  font-size: 11px;
  white-space: nowrap;
}
.ev-close {
  color: color-mix(in srgb, var(--ev-text) 60%, transparent);
}
.ev-close:hover {
  color: var(--ev-text);
}
@media (max-width: 640px) {
  .ev-line {
    justify-content: flex-start;
  }
  .ev-chip {
    display: none;
  }
}
</style>

<style>
/* With the floating sidebar (glass, wide windows), the banner floats too: a
   pane beside it, its top level with the sidebar's, rounded, ringed in the
   accent (unscoped: it hangs on html.glass). */
@media (min-width: 1024px) {
  html.glass .event-banner {
    top: 8px;
    margin: 8px 8px 0;
    border: 1px solid color-mix(in srgb, var(--ev-accent) 35%, transparent);
    border-radius: 14px;
  }
}
</style>
