<script setup lang="ts">
// A page's sections in groups — one look for Settings, Admin and Owner.
// variant "side": the list beside the page on wide screens. variant "row":
// the same as a row of buttons where the side list is hidden (phones, and
// for the table-heavy admin pages anything narrower than xl). The row shows
// the groups (Settings, one group on screen at a time) or the items (Admin,
// one item at a time).
import { computed, type Component } from 'vue'

export interface SectionItem {
  id: string
  label: string
  icon?: Component
  count?: number
}
export interface SectionGroup {
  id: string
  title: string
  items: SectionItem[]
}

const props = withDefaults(
  defineProps<{ groups: SectionGroup[]; active: string; variant?: 'side' | 'row'; wide?: boolean; row?: 'groups' | 'items'; label?: string }>(),
  { variant: 'side', wide: false, row: 'items' },
)
const emit = defineEmits<{ select: [id: string] }>()
const activeGroup = computed(() => props.groups.find((g) => g.items.some((i) => i.id === props.active)))
const items = computed(() => props.groups.flatMap((g) => g.items))
</script>

<template>
  <nav v-if="variant === 'side'" class="sticky top-0 hidden w-48 shrink-0 flex-col gap-4 self-start" :class="wide ? 'xl:flex' : 'md:flex'" :aria-label="label" data-testid="section-nav">
    <div v-for="grp in groups" :key="grp.id">
      <!-- A group of one needs no heading over its only item. -->
      <div v-if="grp.items.length > 1 || grp.items[0]?.label !== grp.title" class="mb-1.5 px-2 text-[12px] font-medium text-text-2">{{ grp.title }}</div>
      <div class="flex flex-col gap-1">
        <button
          v-for="it in grp.items"
          type="button"
          :key="it.id"
          class="flex items-center gap-2.5 rounded-lg border px-3 py-2 text-left text-[13px] transition"
          :class="active === it.id ? 'border-border-2 bg-surface text-text' : 'border-transparent text-text-2 hover:bg-surface-2 hover:text-text'"
          :aria-current="active === it.id ? 'page' : undefined"
          :data-testid="`section-${it.id}`"
          @click="emit('select', it.id)"
        >
          <component :is="it.icon" v-if="it.icon" class="h-[18px] w-[18px] shrink-0" />
          <span class="min-w-0 flex-1">{{ it.label }}</span>
          <span v-if="it.count !== undefined" class="text-[11px] tabular-nums text-text-3">{{ it.count }}</span>
        </button>
      </div>
    </div>
  </nav>
  <div v-else class="seg mb-4 flex w-full overflow-x-auto" :class="wide ? 'xl:hidden' : 'md:hidden'" role="navigation" :aria-label="label" data-testid="section-row">
    <template v-if="row === 'groups'">
      <button v-for="grp in groups" :key="grp.id" type="button" class="shrink-0" :class="{ on: activeGroup?.id === grp.id }" @click="emit('select', grp.id)">{{ grp.title }}</button>
    </template>
    <template v-else>
      <button v-for="it in items" :key="it.id" type="button" class="shrink-0" :class="{ on: active === it.id }" :data-testid="`section-row-${it.id}`" @click="emit('select', it.id)">{{ it.label }}</button>
    </template>
  </div>
</template>
