<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { Settings } from '@lucide/vue'
import { Button } from '@/components/shadcn/button'
import AppCard from '@/components/AppCard.vue'
import { useAuthStore } from '@/stores/auth'
import { loadMyApps, myApps } from '@/lib/connectedApps'

// Connected apps: a place of one's own (with Today, Calendar, Quick Notes…)
// holding the cards of every app the person connected, whether or not they
// also show on Today. Personal: no workspace, nobody else sees them.
const { t } = useI18n()
const router = useRouter()
const auth = useAuthStore()

const withCard = computed(() => (myApps.value ?? []).filter((a) => a.card_url))
const notifOnly = computed(() => (myApps.value ?? []).filter((a) => !a.card_url))
onMounted(() => {
  if (auth.features.connected_apps === false) void router.replace({ name: 'home' })
  else void loadMyApps()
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
    <template v-else>
      <div class="cards">
        <AppCard v-for="a in withCard" :key="a.id" :app="a" />
      </div>
      <p v-if="notifOnly.length" class="text-[13px] text-text-3" data-testid="connected-notif-only">{{ t('connected.page.notifOnly', { names: notifOnly.map((a) => a.name).join(', ') }) }}</p>
    </template>
  </div>
</template>

<style scoped>
.apps-view {
  padding: 32px clamp(16px, 4vw, 48px) 96px;
}
/* Cards flow into balanced columns, as on Today. */
.cards {
  column-gap: 24px;
}
@media (min-width: 1024px) {
  .cards {
    columns: 2;
  }
}
@media (min-width: 1800px) {
  .cards {
    columns: 3;
  }
}
.cards > .widget {
  break-inside: avoid;
  margin-bottom: 24px;
}
</style>
