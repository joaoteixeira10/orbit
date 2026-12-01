<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Copy, KeyRound } from '@lucide/vue'
import Toggle from '@/components/ui/Toggle.vue'
import { api } from '@/lib/api'
import { useToastStore } from '@/stores/toast'
import { Button } from '@/components/shadcn/button'
import { Input } from '@/components/shadcn/input'

// Owner → SSO → Provisioning (SCIM): Okta or Microsoft Entra make, change and
// deactivate accounts and groups here as in their directory. The base URL
// and a token (shown once) go into the identity provider.
const props = defineProps<{ bare?: boolean }>() // bare: inside a window (no card, no title)
const emit = defineEmits<{ changed: [] }>()
interface SCIMConfig {
  enabled: boolean
  has_token: boolean
  default_role: string
  url: string
  token?: string
}
const { t } = useI18n()
const toast = useToastStore()
const cfg = ref<SCIMConfig | null>(null)
const shown = ref('') // a new token, once
const busy = ref(false)

onMounted(async () => {
  try {
    cfg.value = await api<SCIMConfig>('/scim-config')
  } catch (e: any) {
    toast.error(e.message)
  }
})

async function save(newToken = false) {
  const c = cfg.value
  if (!c) return
  busy.value = true
  try {
    const r = await api<SCIMConfig>('/scim-config', { method: 'PUT', body: JSON.stringify({ enabled: c.enabled, default_role: c.default_role, new_token: newToken }) })
    cfg.value = { ...r, token: undefined }
    if (r.token) shown.value = r.token
    toast.success(t('scim.saved'))
    emit('changed')
  } catch (e: any) {
    toast.error(e.message)
  } finally {
    busy.value = false
  }
}
async function copy(s: string) {
  await navigator.clipboard?.writeText(s).catch(() => {})
  toast.info(t('scim.copied'))
}
</script>

<template>
  <div v-if="cfg" class="flex flex-col gap-3" :class="{ 'card p-5': !props.bare }" data-testid="scim-settings">
    <div class="flex items-center justify-between gap-4">
      <div>
        <h3 v-if="!props.bare" class="text-[14px] font-semibold">{{ t('scim.title') }}</h3>
        <div class="text-[12px] text-text-3">{{ t('scim.hint') }}</div>
      </div>
      <Toggle v-model="cfg.enabled" data-testid="scim-on" @update:model-value="save()" />
    </div>
    <div>
      <label class="label">{{ t('scim.url') }}</label>
      <div class="flex gap-2">
        <Input :model-value="cfg.url" class="font-mono text-[12.5px]" readonly data-testid="scim-url" />
        <Button variant="ghost" type="button" class="shrink-0" :title="t('scim.copy')" :aria-label="t('scim.copy')" @click="copy(cfg.url)"><Copy class="h-4 w-4" /></Button>
      </div>
    </div>
    <div class="grid gap-3 sm:grid-cols-2">
      <div>
        <label class="label">{{ t('scim.defaultRole') }}</label>
        <Input v-model="cfg.default_role" placeholder="none" @change="save()" />
      </div>
      <div>
        <label class="label">{{ t('scim.token') }}</label>
        <Button variant="secondary" type="button" class="w-full" :disabled="busy" data-testid="scim-new-token" @click="save(true)">
          <KeyRound class="h-4 w-4" />{{ cfg.has_token ? t('scim.newToken') : t('scim.makeToken') }}
        </Button>
      </div>
    </div>
    <div v-if="shown" class="rounded-xl bg-warn-bg px-3 py-2 text-[12.5px] text-warn-text" data-testid="scim-token">
      {{ t('scim.once') }}
      <div class="mt-1.5 flex gap-2">
        <code class="min-w-0 flex-1 break-all rounded-sm bg-surface px-2 py-1 font-mono text-[12px] text-text">{{ shown }}</code>
        <Button variant="ghost" type="button" class="shrink-0" :aria-label="t('scim.copy')" @click="copy(shown)"><Copy class="h-4 w-4" /></Button>
      </div>
    </div>
    <p class="text-[11px] text-text-3">{{ t('scim.rules') }}</p>
  </div>
</template>
