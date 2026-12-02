<script setup lang="ts">
// SHARED — from ../blueprint/shared/dev-themes (copied by blueprint/sync-themes.sh).
// Orbit's copy now shows its card through EggCard.vue (Orbit's window look,
// keys, confetti): see PORTING.md before syncing over it.
import { ref, onMounted, onUnmounted } from 'vue'
import EggCard from '@/components/EggCard.vue'

// Developer easter egg: the Konami code (↑↑↓↓←→←→ B A) reveals a little card.
const ARROWS = ['ArrowUp', 'ArrowUp', 'ArrowDown', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'ArrowLeft', 'ArrowRight']
const ENDINGS: [string, string][] = [
  ['b', 'a'],
  ['j', 't'],
]
const SEQS = ENDINGS.map((end) => [...ARROWS, ...end])
const open = ref(false)
const pos = SEQS.map(() => 0)
// the ending typed, as the card shows the keys
const last = ref<[string, string]>(['B', 'A'])

function onKey(e: KeyboardEvent) {
  if (open.value && e.key === 'Escape') {
    open.value = false
    return
  }
  const key = e.key.length === 1 ? e.key.toLowerCase() : e.key
  for (let i = 0; i < SEQS.length; i++) {
    const seq = SEQS[i]
    if (key === seq[pos[i]]) {
      pos[i]++
      if (pos[i] === seq.length) {
        pos.fill(0)
        last.value = [ENDINGS[i][0].toUpperCase(), ENDINGS[i][1].toUpperCase()]
        open.value = true
        return
      }
    } else {
      pos[i] = key === seq[0] ? 1 : 0
    }
  }
}

onMounted(() => document.addEventListener('keydown', onKey))
onUnmounted(() => document.removeEventListener('keydown', onKey))
</script>

<template>
  <EggCard :open="open" name="João Teixeira" quote="Build your own" github="joaoteixeira10" :last="last" @close="open = false" />
</template>
