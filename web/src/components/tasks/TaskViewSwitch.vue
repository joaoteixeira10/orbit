<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChartGantt, ChartPie, Columns3, List } from '@lucide/vue'
import { usePrefsStore, type TaskView } from '@/stores/prefs'
import { useTasksStore } from '@/stores/tasks'
import { TASK_VIEW_ROUTE, viewsFor } from '@/lib/taskViews'
import { Button } from '@/components/shadcn/button'

// Tasks' views, as one place: List, Board, Timeline — and Charts beside them.
// The view chosen for a list is kept on the account (prefs.taskViews), so
// opening that list again opens it so, on any device.
const props = defineProps<{ ws: string; listKey: string; current: TaskView | 'charts' }>()
const router = useRouter()
const prefs = usePrefsStore()
const tasks = useTasksStore()
const { t } = useI18n()

const VIEWS: { v: TaskView; icon: unknown }[] = [
  { v: 'list', icon: List },
  { v: 'board', icon: Columns3 },
  { v: 'timeline', icon: ChartGantt },
]
// A task list (archived ones too) has every view; a smart list, as it allows.
const allowed = computed(() => viewsFor(props.listKey, tasks.allListsOf(props.ws).some((l) => l.id === props.listKey)))

function go(v: TaskView) {
  if (v === props.current || !allowed.value.includes(v)) return
  void prefs.setTaskView(props.listKey || 'all', v)
  void router.push({ name: TASK_VIEW_ROUTE[v], params: { ws: props.ws, list: props.listKey } })
}
function charts() {
  if (props.current !== 'charts') void router.push({ name: 'ws-charts', params: { ws: props.ws, list: props.listKey } })
}
</script>

<template>
  <div class="flex shrink-0 items-center gap-1.5" data-testid="task-views">
    <div class="seg" role="group" :aria-label="t('taskViews.label')">
      <button
        v-for="x in VIEWS"
        :key="x.v"
        type="button"
        class="inline-flex items-center gap-1.5"
        :class="{ on: current === x.v }"
        :aria-pressed="current === x.v"
        :disabled="!allowed.includes(x.v)"
        :title="allowed.includes(x.v) ? t(`taskViews.${x.v}`) : t('taskViews.onlyList')"
        :data-testid="`task-view-${x.v}`"
        @click="go(x.v)"
      >
        <component :is="x.icon" class="h-3.5 w-3.5" /><span class="max-[520px]:sr-only">{{ t(`taskViews.${x.v}`) }}</span>
      </button>
    </div>
    <Button :variant="current === 'charts' ? 'default' : 'secondary'" size="sm" :aria-pressed="current === 'charts'" :title="t('taskViews.charts')" data-testid="task-view-charts" @click="charts">
      <ChartPie class="h-3.5 w-3.5" /><span class="max-[520px]:sr-only">{{ t('taskViews.charts') }}</span>
    </Button>
  </div>
</template>

<style scoped>
.seg button:disabled {
  opacity: 0.4;
}
</style>
