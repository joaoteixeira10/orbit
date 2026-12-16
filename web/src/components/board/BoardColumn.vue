<script setup lang="ts">
import { ref, computed, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { MoreHorizontal, Plus, X, Pencil, CircleCheck, Circle, Archive, ArchiveRestore, Trash2 } from '@lucide/vue'
import Popover from '@/components/ui/Popover.vue'
import BoardCard from './BoardCard.vue'
import ColorDots from './ColorDots.vue'
import { useSortable, type SortMove } from '@/lib/sortable'
import { vFlip } from '@/lib/motion'
import { useTasksStore } from '@/stores/tasks'
import { useToastStore } from '@/stores/toast'
import type { Column, Member, Task } from '@/api/planner'
import { Button } from '@/components/shadcn/button'
import { Input } from '@/components/shadcn/input'

// One column of the board: its header (colour, name, count and a ⋯ menu to
// change the column), its cards — a drop target shared with every other
// column (group "board-cards") — and an inline composer to add cards.
// Changes to the column itself are emitted; the board saves the list. The
// header is also what the column is dragged by (the board's own sortable);
// with the keyboard on it, Shift and an arrow move it.
const props = defineProps<{
  ws: string
  listId: string
  column: Column
  last?: boolean // the only open (or done) column in use: it can't go
  cards: Task[]
  color: string // the list's colour
  members: Record<string, Member>
  readonly: boolean
  sprintId?: string // a card added here goes in this sprint
}>()
const emit = defineEmits<{
  open: [id: string]
  move: [m: SortMove]
  dragging: [on: boolean]
  rename: [name: string]
  recolor: [color: string]
  toggleDone: []
  shift: [by: -1 | 1]
  archive: [on: boolean]
  remove: []
  limit: [n: number]
}>()
const tasks = useTasksStore()
const toast = useToastStore()
const { t } = useI18n()

const dot = computed(() => props.column.color || (props.column.done ? 'var(--ok)' : 'var(--text-faint)'))
function progress(id: string) {
  const subs = tasks.subtasksOf(props.ws, id)
  return { done: subs.filter((s) => s.done).length, total: subs.length }
}

// ---- Drag and drop ----
const cardsEl = ref<HTMLElement | null>(null)
let lastDrag = 0
let dragged = false
useSortable(cardsEl, (m) => emit('move', m), {
  group: 'board-cards',
  draggable: '.board-card',
  disabled: props.readonly,
  // The floating copy (not the browser's drag image) so it can tilt, and
  // so mouse and touch behave the same.
  forceFallback: true,
  fallbackOnBody: true,
  fallbackTolerance: 4,
  // Touch: a long press picks a card up; a swipe still scrolls the board.
  delay: 220,
  delayOnTouchOnly: true,
  touchStartThreshold: 6,
  scrollSensitivity: 70,
  scrollSpeed: 16,
  bubbleScroll: true,
  onStart: () => {
    dragged = true
    emit('dragging', true)
  },
  // Also fires after a plain click (the card is "chosen" on mouse down).
  onUnchoose: () => {
    if (!dragged) return
    dragged = false
    lastDrag = Date.now()
    emit('dragging', false)
  },
})
function open(id: string) {
  // The click that ends a drag isn't a tap on the card.
  if (Date.now() - lastDrag < 250) return
  emit('open', id)
}

// ---- Header: rename in place and the ⋯ menu ----
const menuBtn = ref<HTMLElement | null>(null)
const menu = ref(false)
const renaming = ref(false)
const nameDraft = ref('')
const nameInput = ref<HTMLInputElement | null>(null)
async function startRename() {
  if (props.readonly) return
  menu.value = false
  nameDraft.value = props.column.name
  renaming.value = true
  await nextTick()
  nameInput.value?.select()
}
function commitRename() {
  if (!renaming.value) return
  renaming.value = false
  const v = nameDraft.value.trim()
  if (v && v !== props.column.name) emit('rename', v)
}
// The column's limit: shown with the count, red when it's passed.
const over = computed(() => !!props.column.limit && props.cards.length > props.column.limit)
const limitDraft = ref('')
function setLimit() {
  const n = Math.max(0, Math.min(999, Math.round(Number(limitDraft.value) || 0)))
  menu.value = false
  if (n !== (props.column.limit ?? 0)) emit('limit', n)
}
function act(fn: () => void) {
  menu.value = false
  fn()
}

// ---- Add a card ----
const adding = ref(false)
const draft = ref('')
const busy = ref(false)
const composer = ref<HTMLTextAreaElement | null>(null)
const scroller = ref<HTMLElement | null>(null)
async function startAdd() {
  adding.value = true
  await nextTick()
  composer.value?.focus()
  scroller.value?.scrollTo({ top: scroller.value.scrollHeight, behavior: 'smooth' })
}
function stopAdd() {
  adding.value = false
  draft.value = ''
}
async function addCard() {
  const title = draft.value.trim()
  if (!title || busy.value) return
  busy.value = true
  try {
    await tasks.create(props.ws, { title, list_id: props.listId, column_id: props.column.id, ...(props.sprintId ? { sprint_id: props.sprintId } : {}) })
    draft.value = ''
    await nextTick()
    scroller.value?.scrollTo({ top: scroller.value.scrollHeight, behavior: 'smooth' })
  } catch (e: any) {
    toast.error(e.message)
  } finally {
    busy.value = false
    composer.value?.focus()
  }
}
defineExpose({ startAdd, id: props.column.id })
function onComposerBlur() {
  if (!draft.value.trim()) stopAdd()
}
</script>

<template>
  <section class="col" :class="{ archived: column.archived }" :aria-label="column.name">
    <header
      class="col-head"
      :class="{ movable: !readonly }"
      :role="readonly ? undefined : 'group'"
      :tabindex="readonly ? undefined : 0"
      :aria-label="readonly ? undefined : t('board.moveColumn', { name: column.name })"
      @keydown.shift.left.self.prevent.stop="!readonly && emit('shift', -1)"
      @keydown.shift.right.self.prevent.stop="!readonly && emit('shift', 1)"
    >
      <span class="h-2.5 w-2.5 shrink-0 rounded-full" :style="{ background: dot }" />
      <input
        v-if="renaming"
        ref="nameInput"
        v-model="nameDraft"
        class="min-w-0 flex-1 rounded-md bg-surface px-1.5 py-0.5 text-[14px] font-semibold outline-hidden shadow-[0_0_0_3px_var(--ring)]"
        maxlength="60"
        :aria-label="t('board.columnName')"
        @blur="commitRename"
        @keydown.enter.prevent="commitRename"
        @keydown.esc.stop="renaming = false"
      />
      <h2 v-else class="col-name" :title="column.name" @dblclick="startRename">{{ column.name }}</h2>
      <span v-if="column.done && !renaming" class="grid shrink-0 place-items-center text-ok" :title="t('board.doneColumn')"><CircleCheck class="h-3.5 w-3.5" /></span>
      <span v-if="column.archived && !renaming" class="grid shrink-0 place-items-center text-text-3" :title="t('board.archivedColumn')"><Archive class="h-3.5 w-3.5" /></span>
      <span v-if="!renaming" class="count" :class="{ over }" :title="column.limit ? t('board.limitOf', { n: column.limit }) : ''" data-testid="column-count">{{ cards.length }}<template v-if="column.limit">/{{ column.limit }}</template></span>
      <Button variant="ghost" size="icon"
        v-if="!readonly"
        ref="menuBtn"
        class="text-text-2 ml-auto h-7 w-7"
        :class="{ on: menu }"
        :aria-label="t('board.columnMenu')"
        :title="t('board.columnMenu')"
        aria-haspopup="menu"
        :aria-expanded="menu"
        @click="menu = !menu"
      >
        <MoreHorizontal class="h-[18px] w-[18px]" />
      </Button>
    </header>

    <div ref="scroller" class="col-body" :class="{ composing: adding }">
      <div class="relative">
        <div ref="cardsEl" v-flip class="cards" :data-group="column.id" data-task-group>
          <BoardCard
            v-for="c in cards"
            :key="c.id"
            :task="c"
            :color="color"
            :done="column.done || c.done"
            :subtasks="progress(c.id)"
            :assignees="c.assignee_ids.map((id) => members[id]).filter(Boolean)"
            @click="open(c.id)"
            @keydown.enter.prevent="emit('open', c.id)"
            @keydown.space.prevent="emit('open', c.id)"
          />
        </div>
        <p v-if="!cards.length && !adding" class="empty">{{ readonly ? t('board.noCards') : t('board.dropHere') }}</p>
      </div>

      <div v-if="adding" class="composer card">
        <textarea
          ref="composer"
          v-model="draft"
          rows="2"
          class="w-full resize-none bg-transparent text-[14px] leading-snug outline-hidden placeholder:text-text-faint"
          :placeholder="t('board.cardPlaceholder')"
          :aria-label="t('board.addCard')"
          maxlength="500"
          @keydown.enter.exact.prevent="addCard"
          @keydown.esc.stop.prevent="stopAdd"
          @blur="onComposerBlur"
        />
        <div class="mt-1.5 flex items-center gap-1.5">
          <Button size="sm" :disabled="!draft.trim() || busy" @mousedown.prevent @click="addCard">{{ t('common.add') }}</Button>
          <Button variant="ghost" size="icon" class="text-text-2 h-7 w-7" :aria-label="t('common.close')" @mousedown.prevent @click="stopAdd"><X class="h-4 w-4" /></Button>
          <span class="footnote ml-auto hidden truncate sm:inline">{{ t('board.cardHint') }}</span>
        </div>
      </div>
    </div>

    <button v-if="!readonly && !adding && !column.archived" class="add-card" @click="startAdd"><Plus class="h-4 w-4" />{{ t('board.addCard') }}</button>

    <Popover v-if="menu" :anchor="menuBtn" placement="bottom-end" :width="236" @close="menu = false">
      <button class="menu-item" @click="startRename"><Pencil class="h-4 w-4 text-text-2" />{{ t('common.rename') }}</button>
      <button v-if="!column.archived" class="menu-item" @click="act(() => emit('toggleDone'))">
        <component :is="column.done ? Circle : CircleCheck" class="h-4 w-4 text-text-2" />{{ column.done ? t('board.markOpen') : t('board.markDone') }}
      </button>
      <form v-if="!column.archived" class="flex items-center gap-2 px-2.5 py-1.5" @submit.prevent="setLimit">
        <span class="text-[13px] text-text-2">{{ t('board.limit') }}</span>
        <Input v-model="limitDraft" class="ml-auto w-16! py-1! text-[13px]" type="number" min="0" max="999" :placeholder="t('board.noLimit')" :aria-label="t('board.limit')" data-testid="column-limit" @focus="limitDraft = column.limit ? String(column.limit) : ''" @keydown.enter.prevent="setLimit" />
      </form>
      <div class="menu-sep" />
      <p class="cap px-2.5 pb-0.5 pt-1">{{ t('board.colour') }}</p>
      <ColorDots :model-value="column.color ?? ''" @update:model-value="(v) => act(() => emit('recolor', v))" />
      <div class="menu-sep" />
      <button class="menu-item disabled:opacity-40" :disabled="last" :title="last ? t('lists.needOpenDone') : column.archived ? undefined : t('board.archiveHint')" data-testid="column-archive" @click="act(() => emit('archive', !column.archived))">
        <component :is="column.archived ? ArchiveRestore : Archive" class="h-4 w-4 text-text-2" />{{ column.archived ? t('board.restoreColumn') : t('board.archiveColumn') }}
      </button>
      <button class="menu-item danger disabled:opacity-40" :disabled="last" :title="last ? t('lists.needOpenDone') : undefined" @click="act(() => emit('remove'))">
        <Trash2 class="h-4 w-4" />{{ t('board.deleteColumn') }}
      </button>
    </Popover>
  </section>
</template>

<style scoped>
.col {
  display: flex;
  flex: none;
  flex-direction: column;
  width: 288px;
  max-height: 100%;
  border-radius: 12px;
  background: var(--fill-2);
  scroll-snap-align: start;
}
html.dark .col {
  background: rgba(118, 118, 128, 0.12);
}
@media (max-width: 639px) {
  .col {
    width: 85vw;
    max-width: 360px;
  }
}
.col-head {
  display: flex;
  align-items: center;
  gap: 7px;
  min-height: 44px;
  padding: 8px 8px 4px 13px;
}
.col-head.movable {
  cursor: grab;
  border-radius: 12px;
  /* A long press picks the column up, not the text. */
  user-select: none;
  -webkit-user-select: none;
  -webkit-touch-callout: none;
}
.col-head.movable input {
  cursor: text;
  user-select: text;
  -webkit-user-select: text;
}
.col-head:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}
/* An archived column, shown for now: there, but set back. */
.col.archived {
  outline: 1.5px dashed var(--border-2);
  outline-offset: -1.5px;
}
.col.archived .col-body,
.col.archived .col-name {
  opacity: 0.65;
}
/* Dragged: a dashed slot where it would go, the column itself under the
   pointer (as the cards: BoardCard.vue). */
.col.sortable-ghost {
  background: var(--fill-2);
  outline: 1.5px dashed var(--border-2);
  outline-offset: -1.5px;
}
.col.sortable-ghost > * {
  visibility: hidden;
}
.col.sortable-drag,
.col.sortable-fallback,
html.dark .col.sortable-fallback {
  opacity: 1 !important;
  rotate: 1.2deg;
  background: var(--surface);
  box-shadow: 0 0 0 1px var(--border), 0 18px 40px rgba(0, 0, 0, 0.18), 0 4px 10px rgba(0, 0, 0, 0.1);
  cursor: grabbing;
  transition: none;
}
.col-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
  font-weight: 600;
  letter-spacing: -0.01em;
}
.count {
  font-size: 12.5px;
  font-variant-numeric: tabular-nums;
  color: var(--text-3);
}
.count.over {
  padding: 0 6px;
  border-radius: 6px;
  background: color-mix(in srgb, #ff3b30 14%, transparent);
  color: var(--crit-text);
  font-weight: 600;
}
.col-body {
  min-height: 0;
  flex: 1;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 4px 8px 4px;
}
.col-body.composing {
  padding-bottom: 10px;
}
.cards {
  display: flex;
  flex-direction: column;
  gap: 8px;
  /* Room to drop into an empty column. */
  min-height: 52px;
  padding-bottom: 2px;
}
.empty {
  pointer-events: none;
  position: absolute;
  inset: 0 0 2px;
  display: grid;
  place-items: center;
  border-radius: 12px;
  border: 1.5px dashed var(--border);
  font-size: 12.5px;
  color: var(--text-3);
}
.cards:has(.sortable-ghost) + .empty {
  display: none;
}
.composer {
  margin-top: 8px;
  padding: 9px 10px 8px 12px;
}
.composer textarea {
  field-sizing: content;
  min-height: 2.8em;
  max-height: 10em;
}
.add-card {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 2px 8px 8px;
  padding: 7px 6px;
  border-radius: 8px;
  font-size: 13.5px;
  font-weight: 500;
  color: var(--text-2);
  transition: background var(--speed) var(--ease), color var(--speed) var(--ease);
}
.add-card:hover {
  background: var(--surface-hover);
  color: var(--text);
}
</style>
