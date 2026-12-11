<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Overlay from '@/components/ui/Overlay.vue'
import { Switch } from '@/components/shadcn/switch'
import { TASK_KEYS, keysOn, setKeysOn, shortcutsOpen, said, touchOnly } from '@/lib/taskKeys'

// The ? sheet: every keyboard shortcut, and the switch that turns the
// single-key ones off. Also the live region that reads out what a shortcut
// did. Mounted once by the app shell.
const { t } = useI18n()
const mac = /Mac|iPhone|iPad/.test(navigator.platform)
const mod = mac ? '⌘' : 'Ctrl'
const alt = mac ? '⌥' : 'Alt'
const phone = touchOnly()

const everywhere = computed(() => [
  { label: t('keys.palette'), keys: [mod, 'K'] },
  { label: t('keys.sidebar'), keys: [mod, '\\'] },
  { label: t('keys.quickNote'), keys: [alt, 'N'] },
  { label: t('keys.close'), keys: ['Esc'] },
  { label: t('keys.help'), keys: ['?'] },
])
</script>

<template>
  <Overlay :open="shortcutsOpen" :title="t('keys.title')" size="md" @close="shortcutsOpen = false">
    <div class="space-y-5 px-5 pb-5" data-testid="shortcuts-sheet">
      <p v-if="phone" class="text-[13px] text-text-2">{{ t('keys.phone') }}</p>
      <label v-else class="flex items-start gap-3">
        <span class="min-w-0 flex-1">
          <span class="block text-[14px] font-medium">{{ t('keys.on') }}</span>
          <span class="block text-[12.5px] text-text-2">{{ t('keys.onHint') }}</span>
        </span>
        <Switch :model-value="keysOn" data-testid="shortcuts-on" @update:model-value="(v: boolean) => setKeysOn(v)" />
      </label>

      <section>
        <h3 class="cap mb-1.5">{{ t('keys.everywhere') }}</h3>
        <dl class="keys">
          <div v-for="k in everywhere" :key="k.label">
            <dt>{{ k.label }}</dt>
            <dd><kbd v-for="x in k.keys" :key="x">{{ x }}</kbd></dd>
          </div>
        </dl>
      </section>

      <section :class="{ off: !keysOn }">
        <h3 class="cap mb-1">{{ t('keys.tasks') }}</h3>
        <p class="mb-1.5 text-[12.5px] text-text-2">{{ t('keys.tasksHint') }}</p>
        <dl class="keys">
          <div v-for="k in TASK_KEYS" :key="k.action">
            <dt>{{ t(`keys.act.${k.action}`) }}</dt>
            <dd>
              <kbd v-for="x in k.keys" :key="x">{{ x }}</kbd>
              <template v-if="k.alt">
                <span class="or">{{ t('keys.or') }}</span>
                <kbd v-for="x in k.alt" :key="x">{{ x }}</kbd>
              </template>
            </dd>
          </div>
        </dl>
      </section>
    </div>
  </Overlay>
  <p class="sr-only" aria-live="polite" data-testid="shortcut-said">{{ said }}</p>
</template>

<style scoped>
.keys > div {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 5px 0;
  border-bottom: 1px solid var(--border);
  font-size: 13.5px;
}
.keys > div:last-child {
  border-bottom: 0;
}
.keys dt {
  flex: 1;
  min-width: 0;
}
.keys dd {
  display: flex;
  align-items: center;
  gap: 4px;
}
kbd {
  min-width: 22px;
  border-radius: 6px;
  background: var(--fill);
  padding: 1px 6px;
  text-align: center;
  font-family: inherit;
  font-size: 12px;
  color: var(--text-2);
}
.or {
  font-size: 12px;
  color: var(--text-3);
}
.off dl {
  opacity: 0.5;
}
</style>
