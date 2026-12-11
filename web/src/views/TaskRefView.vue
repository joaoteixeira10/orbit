<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { SearchX } from '@lucide/vue'
import { tasksApi } from '@/api/planner'
import { useWorkspacesStore } from '@/stores/workspaces'

// /t/WEB-12: the task a short id names, opened in its list. When two of my
// workspaces have that key, a choice between them.
const route = useRoute()
const router = useRouter()
const wss = useWorkspacesStore()
const { t } = useI18n()

type Hit = Awaited<ReturnType<typeof tasksApi.byRef>>[number]
const hits = ref<Hit[] | null>(null)
const failed = ref('')
function open(h: Hit) {
  void router.replace({ name: 'ws-tasks', params: { ws: h.workspace_id, list: h.list_id }, query: { task: h.id } })
}
watch(
  () => String(route.params.ref ?? ''),
  async (r) => {
    hits.value = null
    failed.value = ''
    try {
      const out = await tasksApi.byRef(r)
      if (out.length === 1) return open(out[0])
      hits.value = out
    } catch (e: any) {
      failed.value = e.message
    }
  },
  { immediate: true },
)
</script>

<template>
  <div class="mx-auto mt-16 max-w-md px-6 sm:mt-24" data-testid="task-ref-page">
    <p v-if="failed" class="text-center text-[14px] text-crit-text">{{ failed }}</p>
    <template v-else-if="hits && !hits.length">
      <SearchX class="mx-auto mb-3 h-10 w-10 text-text-faint" :stroke-width="1.5" />
      <h1 class="title-2 text-center">{{ t('taskRef.none', { ref: String(route.params.ref ?? '').toUpperCase() }) }}</h1>
      <p class="subhead mt-1.5 text-center">{{ t('taskRef.noneHint') }}</p>
    </template>
    <template v-else-if="hits">
      <h1 class="title-2">{{ t('taskRef.several', { ref: hits[0].ref }) }}</h1>
      <ul class="mt-4 space-y-2">
        <li v-for="h in hits" :key="h.id">
          <button type="button" class="card w-full px-4 py-3 text-left" @click="open(h)">
            <span class="block text-[14.5px] font-medium">{{ h.title }}</span>
            <span class="block text-[12.5px] text-text-2">{{ wss.byId(h.workspace_id)?.name }}</span>
          </button>
        </li>
      </ul>
    </template>
  </div>
</template>
