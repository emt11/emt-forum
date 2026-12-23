<script setup lang="ts">
import { GripVertical } from '@lucide/vue'
import { readerWidth, fitRail } from '~/utils/navigation'

const props = defineProps<{ grid?: HTMLElement }>()
const emit = defineEmits<{ preview: [width?: number] }>()
const store = useForumStore()
const limit = ref<number>(readerWidth.max)
const pending = ref<number>()
const width = computed(() => fitRail(pending.value ?? store.prefs.tocWidth, limit.value))
const dragging = ref(false)
let pointer: { id: number; start: number; width: number } | undefined
let timer: ReturnType<typeof setTimeout> | undefined
function measure() {
  const grid = props.grid
  if (!grid) return
  const reserve = parseFloat(getComputedStyle(grid).getPropertyValue('--rail-reserve'))
  if (Number.isFinite(reserve)) limit.value = fitRail(grid.clientWidth - reserve)
}
let observer: ResizeObserver | undefined
onMounted(() => {
  observer = new ResizeObserver(measure)
  if (props.grid) observer.observe(props.grid)
  measure()
  window.addEventListener('resize', measure)
})
watch(
  () => props.grid,
  grid => {
    observer?.disconnect()
    if (grid) observer?.observe(grid)
    measure()
  },
)
function show(next: number) {
  pending.value = fitRail(next, limit.value)
  emit('preview', pending.value)
}
function end(save: boolean) {
  clearTimeout(timer)
  pointer = undefined
  dragging.value = false
  if (save && pending.value !== undefined && store.prefs.tocWidth !== pending.value)
    void store.configure({ tocWidth: pending.value })
  pending.value = undefined
  emit('preview')
}
function start(e: PointerEvent) {
  if (e.button !== 0 || !e.isPrimary || pointer) return
  const el = e.currentTarget as HTMLElement
  measure()
  el.focus({ preventScroll: true })
  el.setPointerCapture(e.pointerId)
  clearTimeout(timer)
  pointer = { id: e.pointerId, start: e.clientX, width: width.value }
  dragging.value = true
}
function move(e: PointerEvent) {
  if (pointer?.id !== e.pointerId) return
  show(pointer.width + e.clientX - pointer.start)
}
function finish(e: PointerEvent) {
  if (pointer?.id === e.pointerId) end(e.type === 'pointerup')
}
function reset() {
  end(false)
  if (store.prefs.tocWidth !== readerWidth.initial) void store.configure({ tocWidth: readerWidth.initial })
}
function key(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    end(false)
    return
  }
  if (e.key === 'Enter') {
    reset()
    return
  }
  const step = e.shiftKey ? 36 : 12
  const next: Record<string, number> = {
    ArrowLeft: width.value - step,
    ArrowRight: width.value + step,
    Home: readerWidth.min,
    End: limit.value,
  }
  if (next[e.key] === undefined) return
  e.preventDefault()
  show(next[e.key]!)
  clearTimeout(timer)
  timer = setTimeout(() => end(true), 245)
}
onBeforeUnmount(() => {
  observer?.disconnect()
  window.removeEventListener('resize', measure)
  end(!pointer)
})
</script>
<template>
  <div
    class="divider"
    :class="{ dragging }"
    role="separator"
    aria-orientation="vertical"
    aria-controls="reader-rail"
    aria-label="调整目录宽度"
    :aria-valuemin="readerWidth.min"
    :aria-valuemax="limit"
    :aria-valuenow="width"
    :aria-valuetext="width + ' 像素'"
    tabindex="0"
    title="拖动调整宽度，双击恢复默认。也可用左右键调整，回车键重置。"
    @pointerdown="start"
    @pointermove="move"
    @pointerup="finish"
    @pointercancel="finish"
    @lostpointercapture="finish"
    @dblclick="reset"
    @keydown="key"
  >
    <div class="grip">
      <GripVertical :size="15" /><span v-if="dragging">{{ width }} px</span>
    </div>
  </div>
</template>
<style scoped>
.divider {
  position: absolute;
  top: 0;
  bottom: 0;
  right: -10px;
  z-index: 3;
  width: 20px;
  cursor: col-resize;
  touch-action: none;
  user-select: none;
  color: var(--muter);
  outline-offset: 0;
}
.divider:before {
  content: '';
  position: absolute;
  inset: 0 9px;
  border-radius: 2px;
}
.grip {
  position: sticky;
  top: 40dvh;
  margin: clamp(80px, 22dvh, 250px) auto 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--axis);
  border-radius: 10px;
  width: 16px;
  height: 38px;
  background: var(--bg);
}
.divider:is(:hover, :focus-visible, .dragging) {
  color: var(--reading-accent);
}
.divider:is(:hover, :focus-visible, .dragging):before {
  background: currentColor;
}
.divider:is(:hover, :focus-visible, .dragging) .grip {
  border-color: currentColor;
}
.grip span {
  position: absolute;
  left: 24px;
  border-radius: 5px;
  background: var(--reading-accent);
  color: var(--paper);
  white-space: nowrap;
  font: 500 12px var(--sans);
  padding: 4px 8px;
}
</style>
