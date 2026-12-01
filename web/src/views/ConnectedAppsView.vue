<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { LayoutGrid, Plug, Settings, TriangleAlert } from '@lucide/vue'
import { Button } from '@/components/shadcn/button'
import AppCard from '@/components/AppCard.vue'
import { useAuthStore } from '@/stores/auth'
import { loadMyApps, myApps } from '@/lib/connectedApps'

// Connected apps: a place of one's own (with Today, Calendar, Quick Notes…)
// holding the cards of every app the person connected, whether or not they
// also show on Today. Personal: no workspace, nobody else sees them. The
// apps are listed on the side (on a phone, a row above): All shows every
// card (each one folds), an app shows its own (/connected/<id>).
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const withCard = computed(() => (myApps.value ?? []).filter((a) => a.card_url))
const notifOnly = computed(() => (myApps.value ?? []).filter((a) => !a.card_url))
const picked = computed(() => (typeof route.params.id === 'string' ? route.params.id : ''))
const shown = computed(() => (picked.value ? withCard.value.filter((a) => a.id === picked.value) : withCard.value))
onMounted(async () => {
  if (auth.features.connected_apps === false) {
    void router.replace({ name: 'home' })
    return
  }
  await loadMyApps()
  // an app no longer there (disconnected): back to All
  if (picked.value && !withCard.value.some((a) => a.id === picked.value)) void router.replace({ name: 'connected-apps' })
})
</script>

<template>
  <div class="apps-view" data-testid="connected-apps-page">
    <header class="mb-6 flex flex-wrap items-end gap-x-4 gap-y-3">
      <div class="min-w-[min(100%,15rem)] flex-1">
        <h1 class="large-title">{{ t('connected.title') }}</h1>
        <p class="subhead mt-0.5">{{ t('connected.page.sub') }}</p>
      </div>
      <Button variant="secondary" data-testid="connected-manage" @click="router.push({ name: 'settings', hash: '#apps' })"><Settings class="h-4 w-4" />{{ t('connected.page.manage') }}</Button>
    </header>
    <div v-if="myApps === null" class="skeleton shimmer h-32 rounded-xl" aria-busy="true" />
    <p v-else-if="!myApps.length" class="text-[14px] text-text-3" data-testid="connected-none">{{ t('connected.page.none') }}</p>
    <div v-else class="apps-layout">
      <nav class="card apps-list" :aria-label="t('connected.page.apps')" data-testid="connected-list">
        <RouterLink :to="{ name: 'connected-apps' }" class="app-row" :class="{ on: !picked }" :aria-current="!picked ? 'page' : undefined" data-testid="connected-all">
          <LayoutGrid class="h-4 w-4 shrink-0 text-text-3" aria-hidden="true" />
          <span class="min-w-0 flex-1 truncate">{{ t('connected.page.all') }}</span>
          <span class="text-[12px] tabular-nums text-text-3">{{ withCard.length }}</span>
        </RouterLink>
        <RouterLink
          v-for="a in withCard"
          :key="a.id"
          :to="{ name: 'connected-apps', params: { id: a.id } }"
          class="app-row"
          :class="{ on: picked === a.id }"
          :aria-current="picked === a.id ? 'page' : undefined"
          data-testid="connected-app"
        >
          <Plug class="h-4 w-4 shrink-0 text-text-3" aria-hidden="true" />
          <span class="min-w-0 flex-1 truncate">{{ a.name }}</span>
          <TriangleAlert v-if="a.last_error" class="h-3.5 w-3.5 shrink-0 text-crit-text" :aria-label="t('connected.page.problem')" />
        </RouterLink>
        <div v-for="a in notifOnly" :key="a.id" class="app-row quiet" data-testid="connected-notif-only">
          <Plug class="h-4 w-4 shrink-0 text-text-3" aria-hidden="true" />
          <span class="min-w-0 flex-1 truncate">{{ a.name }}</span>
          <span class="shrink-0 text-[11.5px] text-text-3">{{ t('connected.page.notifOnlyShort') }}</span>
        </div>
      </nav>
      <div class="min-w-0">
        <div class="cards" :class="{ one: !!picked }">
          <AppCard v-for="a in shown" :key="a.id" :app="a" />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.apps-view {
  padding: 32px clamp(16px, 4vw, 48px) 96px;
}
/* The apps on the side, as Owner → Notifications lists its channels; on a
   phone a row of chips above the cards. */
.apps-layout {
  display: grid;
  gap: 24px;
  align-items: start;
}
@media (min-width: 1024px) {
  .apps-layout {
    grid-template-columns: minmax(220px, 280px) minmax(0, 1fr);
  }
  .apps-list {
    position: sticky;
    top: 16px;
  }
}
.apps-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px;
}
.app-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 36px;
  padding: 6px 10px;
  border-radius: 10px;
  font-size: 13.5px;
  color: var(--text);
}
a.app-row:hover {
  background: var(--fill);
}
.app-row.on {
  background: var(--fill-2);
  font-weight: 600;
}
.app-row.quiet {
  color: var(--text-2);
}
@media (max-width: 1023px) {
  .apps-list {
    flex-direction: row;
    overflow-x: auto;
    padding: 6px;
    scrollbar-width: none;
  }
  .app-row {
    flex-shrink: 0;
    max-width: 70vw;
  }
}
/* Cards flow into balanced columns beside the list; one app takes the width. */
.cards {
  column-gap: 24px;
}
@media (min-width: 1500px) {
  .cards:not(.one) {
    columns: 2;
  }
}
.cards > .widget {
  break-inside: avoid;
  margin-bottom: 24px;
}
</style>
