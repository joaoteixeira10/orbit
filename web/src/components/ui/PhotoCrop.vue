<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Minus, Plus, RotateCw, Crosshair } from '@lucide/vue'
import Overlay from '@/components/ui/Overlay.vue'
import { Button } from '@/components/shadcn/button'

// Framing a photo before it's kept: drag it (or the arrow keys) to place it,
// zoom (the slider, the buttons, the wheel, a pinch, + and −), turn it a
// quarter at a time. What's inside the frame is drawn at `size` pixels and
// handed back as a data: URL — a few dozen KB, whatever the photo was.
const props = withDefaults(defineProps<{ file: File | null; shape?: 'circle' | 'square'; size?: number; title?: string }>(), {
  shape: 'circle',
  size: 256,
})
const emit = defineEmits<{ done: [dataUrl: string]; close: [] }>()
const { t } = useI18n()

const FRAME = 280 // the frame on screen (CSS px)
const MAX_ZOOM = 4
const url = ref('')
const img = ref<HTMLImageElement | null>(null)
const nat = ref({ w: 0, h: 0 })
const zoom = ref(1) // 1 = the photo just covers the frame
const turn = ref(0) // quarter turns, 0–3
const pos = ref({ x: 0, y: 0 }) // the photo's centre from the frame's (CSS px)
const failed = ref(false)

watch(
  () => props.file,
  (f) => {
    if (url.value) URL.revokeObjectURL(url.value)
    url.value = f ? URL.createObjectURL(f) : ''
    nat.value = { w: 0, h: 0 }
    zoom.value = 1
    turn.value = 0
    pos.value = { x: 0, y: 0 }
    failed.value = false
  },
  { immediate: true },
)
onUnmounted(() => url.value && URL.revokeObjectURL(url.value))

function loaded(e: Event) {
  const el = e.target as HTMLImageElement
  nat.value = { w: el.naturalWidth, h: el.naturalHeight }
}

// The photo as turned: its width and height on screen.
const turned = computed(() => (turn.value % 2 ? { w: nat.value.h, h: nat.value.w } : nat.value))
const scale = computed(() => (nat.value.w ? Math.max(FRAME / turned.value.w, FRAME / turned.value.h) * zoom.value : 1))
// Never a gap in the frame: the photo's edges stay outside it.
function clamp(p: { x: number; y: number }) {
  const mx = Math.max(0, (turned.value.w * scale.value - FRAME) / 2)
  const my = Math.max(0, (turned.value.h * scale.value - FRAME) / 2)
  return { x: Math.min(mx, Math.max(-mx, p.x)), y: Math.min(my, Math.max(-my, p.y)) }
}
function setZoom(z: number) {
  const before = zoom.value
  zoom.value = Math.min(MAX_ZOOM, Math.max(1, z))
  // keep what's in the middle in the middle
  const k = zoom.value / before
  pos.value = clamp({ x: pos.value.x * k, y: pos.value.y * k })
}
function rotate() {
  turn.value = (turn.value + 1) % 4
  pos.value = clamp({ x: -pos.value.y, y: pos.value.x })
}
function center() {
  pos.value = { x: 0, y: 0 }
}

const photoStyle = computed(() => ({
  width: `${nat.value.w * scale.value}px`,
  height: `${nat.value.h * scale.value}px`,
  transform: `translate(calc(-50% + ${pos.value.x}px), calc(-50% + ${pos.value.y}px)) rotate(${turn.value * 90}deg)`,
}))

// Dragging (one pointer) and pinching (two).
const pointers = new Map<number, { x: number; y: number }>()
let pinch = 0
const dragging = ref(false)
function down(e: PointerEvent) {
  if (e.pointerType === 'mouse' && e.button !== 0) return
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  pointers.set(e.pointerId, { x: e.clientX, y: e.clientY })
  if (pointers.size === 2) pinch = spread()
}
function spread() {
  const [a, b] = [...pointers.values()]
  return Math.hypot(a.x - b.x, a.y - b.y)
}
function move(e: PointerEvent) {
  const was = pointers.get(e.pointerId)
  if (!was) return
  pointers.set(e.pointerId, { x: e.clientX, y: e.clientY })
  if (pointers.size >= 2) {
    const d = spread()
    if (pinch) setZoom((zoom.value * d) / pinch)
    pinch = d
    return
  }
  dragging.value = true
  pos.value = clamp({ x: pos.value.x + e.clientX - was.x, y: pos.value.y + e.clientY - was.y })
}
function up(e: PointerEvent) {
  pointers.delete(e.pointerId)
  pinch = 0
  if (!pointers.size) dragging.value = false
}
function wheel(e: WheelEvent) {
  setZoom(zoom.value * Math.exp(-e.deltaY / 400))
}
function key(e: KeyboardEvent) {
  const step = e.shiftKey ? 40 : 10
  const by: Record<string, [number, number]> = { ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, -step], ArrowDown: [0, step] }
  if (by[e.key]) pos.value = clamp({ x: pos.value.x + by[e.key][0], y: pos.value.y + by[e.key][1] })
  else if (e.key === '+' || e.key === '=') setZoom(zoom.value * 1.1)
  else if (e.key === '-') setZoom(zoom.value / 1.1)
  else return
  e.preventDefault()
}

// What's in the frame, at `size` pixels.
function save() {
  const el = img.value
  if (!el || !nat.value.w) return
  const n = props.size
  const k = n / FRAME
  const cv = document.createElement('canvas')
  cv.width = cv.height = n
  const cx = cv.getContext('2d')!
  cx.imageSmoothingQuality = 'high'
  cx.translate(n / 2 + pos.value.x * k, n / 2 + pos.value.y * k)
  cx.rotate((turn.value * Math.PI) / 2)
  cx.scale(scale.value * k, scale.value * k)
  cx.drawImage(el, -nat.value.w / 2, -nat.value.h / 2)
  // WebP where the browser writes it (transparency kept), PNG otherwise.
  const webp = cv.toDataURL('image/webp', 0.9)
  emit('done', webp.startsWith('data:image/webp') ? webp : cv.toDataURL('image/png'))
}
</script>

<template>
  <Overlay :open="!!file" :title="title || t('photo.title')" @close="emit('close')">
    <div class="flex flex-col items-center gap-4 pb-1">
      <p v-if="failed" class="py-10 text-[13px] text-warn-text">{{ t('photo.unreadable') }}</p>
      <template v-else>
        <div
          class="frame"
          :class="{ dragging }"
          :style="{ width: FRAME + 'px', height: FRAME + 'px' }"
          role="button"
          tabindex="0"
          :aria-label="t('photo.frameLabel')"
          data-testid="photo-frame"
          @pointerdown="down"
          @pointermove="move"
          @pointerup="up"
          @pointercancel="up"
          @lostpointercapture="up"
          @wheel.prevent="wheel"
          @keydown="key"
        >
          <img v-if="url" ref="img" :src="url" alt="" class="photo" :style="photoStyle" draggable="false" @load="loaded" @error="failed = true" />
          <div class="mask" :class="shape" aria-hidden="true" />
        </div>
        <div class="flex w-full max-w-[300px] items-center gap-2">
          <Button variant="ghost" size="icon" :title="t('photo.zoomOut')" :aria-label="t('photo.zoomOut')" :disabled="zoom <= 1" @click="setZoom(zoom / 1.25)"><Minus class="h-4 w-4" /></Button>
          <input
            type="range"
            class="zoom flex-1"
            min="1"
            :max="MAX_ZOOM"
            step="0.01"
            :value="zoom"
            :aria-label="t('photo.zoom')"
            data-testid="photo-zoom"
            @input="setZoom(Number(($event.target as HTMLInputElement).value))"
          />
          <Button variant="ghost" size="icon" :title="t('photo.zoomIn')" :aria-label="t('photo.zoomIn')" :disabled="zoom >= MAX_ZOOM" @click="setZoom(zoom * 1.25)"><Plus class="h-4 w-4" /></Button>
        </div>
        <div class="flex items-center gap-2">
          <Button variant="secondary" size="sm" data-testid="photo-rotate" @click="rotate"><RotateCw class="h-3.5 w-3.5" />{{ t('photo.rotate') }}</Button>
          <Button variant="secondary" size="sm" @click="center"><Crosshair class="h-3.5 w-3.5" />{{ t('photo.center') }}</Button>
        </div>
        <p class="text-center text-[12px] text-text-3">{{ t('photo.hint') }}</p>
      </template>
    </div>
    <template #footer>
      <div class="flex justify-end gap-2">
        <Button variant="ghost" @click="emit('close')">{{ t('common.cancel') }}</Button>
        <Button :disabled="failed || !nat.w" data-testid="photo-save" @click="save">{{ t('photo.use') }}</Button>
      </div>
    </template>
  </Overlay>
</template>

<style scoped>
.frame {
  position: relative;
  flex: none;
  overflow: hidden;
  border-radius: 16px;
  background: var(--surface-2);
  cursor: grab;
  touch-action: none;
  -webkit-user-select: none;
  user-select: none;
}
.frame.dragging {
  cursor: grabbing;
}
.frame:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
}
.photo {
  position: absolute;
  top: 50%;
  left: 50%;
  max-width: none;
  pointer-events: none;
}
/* Outside the frame's shape, dimmed. */
.mask {
  position: absolute;
  inset: 0;
  pointer-events: none;
  box-shadow: 0 0 0 9999px rgb(0 0 0 / 0.5);
}
.mask.circle {
  border-radius: 50%;
}
.mask.square {
  border-radius: 12px;
}
.zoom {
  accent-color: var(--accent);
}
</style>
