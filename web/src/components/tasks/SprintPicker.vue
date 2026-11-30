<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Timer } from '@lucide/vue'
import { BACKLOG, currentSprint, loadSprints, openSprints, sprintPick, setSprintPick } from '@/lib/sprints'
import { fmtDate, parseDate } from '@/lib/dates'

// Which sprint of a list the Board or Tasks shows: all tasks, the backlog,
// or an open sprint (the one running today marked). "Sprints…" opens the
// sheet. A list without sprints shows only a "Sprints" button (to make one).
const props = defineProps<{ listId: string; editable: boolean }>()
const emit = defineEmits<{ manage: [] }>()
const { t } = useI18n()

watch(
  () => props.listId,
  (id) => void loadSprints(id),
  { immediate: true },
)
const open = computed(() => openSprints(props.listId))
const current = computed(() => currentSprint(props.listId))
const pick = computed(() => sprintPick(props.listId))
function choose(e: Event) {
  const el = e.target as HTMLSelectElement
  if (el.value === '__manage') {
    el.value = pick.value // the choice stays what it was
    emit('manage')
    return
  }
  setSprintPick(props.listId, el.value)
}
const span = (s: { start: string; end: string }) => `${fmtDate(parseDate(s.start))} – ${fmtDate(parseDate(s.end))}`
</script>

<template>
  <label v-if="open.length" class="sprint-pick" :title="t('sprints.pick')">
    <Timer class="h-3.5 w-3.5" aria-hidden="true" />
    <select :value="pick" :aria-label="t('sprints.pick')" data-testid="sprint-pick" @change="choose">
      <option value="">{{ t('sprints.all') }}</option>
      <option :value="BACKLOG">{{ t('sprints.backlog') }}</option>
      <option v-for="s in open" :key="s.id" :value="s.id">{{ s.name }} · {{ span(s) }}{{ s.id === current?.id ? ` · ${t('sprints.now')}` : '' }}</option>
      <option value="__manage">{{ t('sprints.manage') }}</option>
    </select>
  </label>
  <button v-else-if="editable" type="button" class="sprint-pick" :title="t('sprints.title')" data-testid="sprint-manage" @click="emit('manage')">
    <!-- On a narrow phone, the icon only. -->
    <Timer class="h-3.5 w-3.5" aria-hidden="true" /><span class="max-[399px]:sr-only">{{ t('sprints.title') }}</span>
  </button>
</template>

<style scoped>
.sprint-pick {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 8px 0 10px;
  border: 1px solid var(--border-2);
  border-radius: 8px;
  color: var(--text-2);
  font-size: 13px;
  white-space: nowrap;
}
.sprint-pick:focus-within,
.sprint-pick:focus-visible {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px var(--ring);
  outline: none;
}
.sprint-pick select {
  max-width: 220px;
  background: transparent;
  outline: none;
  color: var(--text);
  cursor: pointer;
}
</style>
