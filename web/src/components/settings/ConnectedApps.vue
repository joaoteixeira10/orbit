<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plug, Trash2 } from '@lucide/vue'
import { Button } from '@/components/shadcn/button'
import { Input } from '@/components/shadcn/input'
import Toggle from '@/components/ui/Toggle.vue'
import Checkbox from '@/components/ui/Checkbox.vue'
import Confirm from '@/components/ui/Confirm.vue'
import CopyButton from '@/components/ui/CopyButton.vue'
import { useToastStore } from '@/stores/toast'
import { appsApi, myApps, type ConnectedApp } from '@/lib/connectedApps'

// Settings → Connected apps: each app by its name, card address and token
// (sealed on the server), whether its card shows on Home, and its incoming
// address for notifications (shown once, when made).
const { t } = useI18n()
const toast = useToastStore()
const apps = ref<ConnectedApp[]>([])
const shownUrl = ref<Record<string, string>>({}) // incoming addresses just made
async function load() {
  try {
    apps.value = await appsApi.list()
  } catch (e: any) {
    toast.error(e.message)
  }
}
onMounted(load)
// The sidebar's entry and Today follow what's connected here.
watch(apps, (v) => (myApps.value = [...v]), { deep: true })

const adding = ref(false)
const form = ref({ name: '', card_url: '', token: '', incoming: true })
const busy = ref(false)
async function connect() {
  if (!form.value.name.trim() || busy.value) return
  busy.value = true
  try {
    const a = await appsApi.create({ name: form.value.name.trim(), card_url: form.value.card_url.trim(), token: form.value.token, incoming: form.value.incoming })
    if (a.incoming_url) shownUrl.value[a.id] = a.incoming_url
    form.value = { name: '', card_url: '', token: '', incoming: true }
    adding.value = false
    await load()
  } catch (e: any) {
    toast.error(e.message)
  } finally {
    busy.value = false
  }
}
async function setHome(a: ConnectedApp, v: boolean) {
  try {
    Object.assign(a, await appsApi.update(a.id, { show_on_home: v }))
  } catch (e: any) {
    toast.error(e.message)
  }
}
async function newIncoming(a: ConnectedApp) {
  try {
    const r = await appsApi.newIncoming(a.id)
    if (r.incoming_url) shownUrl.value[a.id] = r.incoming_url
    a.incoming = true
  } catch (e: any) {
    toast.error(e.message)
  }
}
async function stopIncoming(a: ConnectedApp) {
  try {
    await appsApi.stopIncoming(a.id)
    a.incoming = false
    delete shownUrl.value[a.id]
  } catch (e: any) {
    toast.error(e.message)
  }
}
const toRemove = ref<ConnectedApp | null>(null)
async function remove() {
  const a = toRemove.value
  toRemove.value = null
  if (!a) return
  try {
    await appsApi.remove(a.id)
    apps.value = apps.value.filter((x) => x.id !== a.id)
  } catch (e: any) {
    toast.error(e.message)
  }
}
</script>

<template>
  <div class="flex flex-col gap-4" data-testid="connected-apps">
    <p class="text-[12.5px] text-text-3">{{ t('connected.intro') }}</p>
    <p v-if="!apps.length && !adding" class="text-[13px] text-text-2">{{ t('connected.none') }}</p>
    <div v-for="a in apps" :key="a.id" class="rounded-xl border border-border p-4">
      <div class="flex items-start gap-3">
        <Plug class="mt-0.5 h-4 w-4 shrink-0 text-text-3" aria-hidden="true" />
        <div class="min-w-0 flex-1">
          <div class="text-[14px] font-semibold">{{ a.name }}</div>
          <div v-if="a.card_url" class="truncate font-mono text-[12px] text-text-3">{{ a.card_url }}</div>
          <div v-if="a.last_error" class="text-[12px] text-crit-text">{{ t('connected.lastError', { error: a.last_error }) }}</div>
        </div>
        <Button variant="ghost" size="sm" class="shrink-0 text-crit-text" :title="t('connected.remove')" @click="toRemove = a"><Trash2 class="h-4 w-4" /></Button>
      </div>
      <div class="mt-3 flex flex-col gap-2 border-t border-line-soft pt-3">
        <label v-if="a.card_url" class="flex items-center justify-between gap-3 text-[13px]">
          {{ t('connected.showOnHome') }}
          <Toggle :model-value="a.show_on_home" :aria-label="t('connected.showOnHome')" @update:model-value="(v: boolean) => setHome(a, v)" />
        </label>
        <div v-if="shownUrl[a.id]" class="rounded-lg bg-surface-2 p-2.5">
          <div class="mb-1 text-[12px] text-text-2">{{ t('connected.incomingUrl') }}</div>
          <div class="flex items-center gap-2"><code class="min-w-0 flex-1 truncate text-[12px]" data-testid="incoming-url">{{ shownUrl[a.id] }}</code><CopyButton :value="shownUrl[a.id]" /></div>
        </div>
        <div class="flex flex-wrap gap-2">
          <Button variant="secondary" size="sm" @click="newIncoming(a)">{{ a.incoming ? t('connected.newIncoming') : t('connected.incoming') }}</Button>
          <Button v-if="a.incoming" variant="ghost" size="sm" @click="stopIncoming(a)">{{ t('connected.stopIncoming') }}</Button>
        </div>
      </div>
    </div>

    <form v-if="adding" class="flex flex-col gap-3 rounded-xl border border-border p-4" @submit.prevent="connect">
      <div>
        <label class="label" for="appName">{{ t('connected.name') }}</label>
        <Input id="appName" v-model="form.name" name="name" :placeholder="t('connected.namePh')" maxlength="60" required autocomplete="off" />
      </div>
      <div>
        <label class="label" for="appCard">{{ t('connected.cardUrl') }}</label>
        <Input id="appCard" v-model="form.card_url" name="card_url" type="url" inputmode="url" placeholder="https://" autocomplete="off" spellcheck="false" />
        <p class="mt-1 text-[11.5px] text-text-3">{{ t('connected.cardUrlHint') }}</p>
      </div>
      <div>
        <label class="label" for="appToken">{{ t('connected.token') }}</label>
        <Input id="appToken" v-model="form.token" name="token" type="password" autocomplete="off" />
        <p class="mt-1 text-[11.5px] text-text-3">{{ t('connected.tokenHint') }}</p>
      </div>
      <Checkbox v-model="form.incoming" class="text-text-2">{{ t('connected.incoming') }}</Checkbox>
      <p class="-mt-1 text-[11.5px] text-text-3">{{ t('connected.incomingHint') }}</p>
      <div class="flex justify-end gap-2">
        <Button variant="ghost" type="button" @click="adding = false">{{ t('common.cancel') }}</Button>
        <Button type="submit" :disabled="busy" data-testid="app-connect">{{ t('connected.connect') }}</Button>
      </div>
    </form>
    <div v-else><Button variant="secondary" data-testid="app-add" @click="adding = true"><Plug class="h-4 w-4" />{{ t('connected.add') }}</Button></div>

    <Confirm :open="!!toRemove" :title="t('connected.removeTitle', { name: toRemove?.name ?? '' })" :message="t('connected.removeBody')" :confirm-label="t('connected.remove')" danger @confirm="remove" @close="toRemove = null" />
  </div>
</template>
