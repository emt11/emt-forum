<script setup lang="ts">
import { ChevronRight, ChevronsDownUp, ChevronsUpDown, EyeOff, FileText, List } from '@lucide/vue'
import type { Heading } from '~/utils/markdown'
import { outlineRows } from '~/utils/navigation'

const props = defineProps<{ toc: Heading[]; active: string; mobile?: boolean }>()
const emit = defineEmits<{ jump: [id: string] }>()
const nav = ref<HTMLElement>()
const rows = computed(() => outlineRows(props.toc))
const branches = computed(() => rows.value.filter(row => row.branch))
const initialFolds = () => new Set(rows.value.filter(row => row.folded).map(row => row.id))
const closed = ref(initialFolds())
const allClosed = computed(() =>
  branches.value.every(row => row.ancestors.length || closed.value.has(row.id)),
)
const visible = computed(() => rows.value.filter(h => !h.ancestors.some(id => closed.value.has(id))))
const current = computed(() => {
  const h = rows.value.find(row => row.id === props.active)
  return h?.ancestors.find(id => closed.value.has(id)) || props.active
})
function toggle(id: string) {
  if (closed.value.has(id)) closed.value.delete(id)
  else closed.value.add(id)
}
function toggleAll() {
  closed.value = new Set(allClosed.value ? [] : branches.value.map(row => row.id))
}
watch(
  () => props.toc,
  () => {
    closed.value = initialFolds()
  },
)
function reveal() {
  const el = nav.value
  const item = el?.querySelector<HTMLElement>('[aria-current="location"]')
  if (!el || !item || el.matches(':hover, :focus-within')) return
  const outer = el.getBoundingClientRect(),
    rect = item.getBoundingClientRect()
  if (rect.top < outer.top || rect.bottom > outer.bottom) el.scrollTop += rect.top - outer.top - 12
}
watch(current, reveal, { flush: 'post' })
onMounted(reveal)
</script>
<template>
  <div class="reading-toc" :class="{ mobile }">
    <div v-if="!mobile || branches.length" class="toc-head">
      <h2 v-if="!mobile"><List :size="19" />文章目录</h2>
      <button
        v-if="branches.length"
        type="button"
        class="fold-all"
        :title="allClosed ? '全部展开' : '全部折叠'"
        :aria-label="allClosed ? '全部展开' : '全部折叠'"
        @click="toggleAll"
      >
        <ChevronsUpDown v-if="allClosed" :size="15" /><ChevronsDownUp v-else :size="15" />
        {{ allClosed ? '展开' : '折叠' }}
      </button>
    </div>
    <nav v-if="toc.length" ref="nav" class="toc" aria-label="文章章节">
      <template v-for="h in visible" :key="h.id">
        <div
          class="row"
          :class="{ current: current === h.id, child: h.ancestors.length > 0 }"
          :style="{ '--depth': h.ancestors.length }"
        >
          <button
            v-if="h.branch"
            type="button"
            class="twisty"
            :aria-expanded="!closed.has(h.id)"
            :aria-label="(closed.has(h.id) ? '展开' : '折叠') + ' ' + h.title"
            @click="toggle(h.id)"
          >
            <ChevronRight :size="15" />
          </button>
          <span v-else-if="branches.length" class="spacer" />
          <button
            type="button"
            class="jump"
            :title="h.title"
            :aria-current="current === h.id ? 'location' : undefined"
            @click="emit('jump', h.id)"
          >
            <span>{{ h.title }}</span><EyeOff v-if="h.spoiler" :size="15" />
          </button>
        </div>
        <template v-if="h.chapters && !closed.has(h.id)">
          <div
            v-for="(chapter, i) in h.chapters"
            :key="i"
            class="row child"
            :style="{ '--depth': h.ancestors.length + 1 }"
          >
            <NuxtLink class="jump chapter" :to="chapter.href" no-prefetch>
              <FileText :size="13" /><span>{{ chapter.title }}</span>
            </NuxtLink>
          </div>
        </template>
      </template>
    </nav>
    <p v-else class="hint">这篇文章没有小标题</p>
  </div>
</template>
<style scoped>
.toc-head,
h2,
.fold-all,
.row,
.jump,
.twisty {
  display: flex;
  align-items: center;
}
.toc-head {
  gap: 8px;
  margin-bottom: 13px;
}
h2 {
  font: 700 17.5px/25px var(--serif);
  gap: 10px;
}
.fold-all {
  margin-left: auto;
  font: 500 12.5px var(--sans);
  gap: 4px;
  color: var(--mute);
  padding: 5px 3px;
}
.toc {
  margin-left: 4px;
  max-height: clamp(146px, 36dvh, 480px);
  overflow: auto;
  scrollbar-width: thin;
  overscroll-behavior: contain;
  scrollbar-color: var(--axis) transparent;
}
.mobile .toc {
  max-height: 65dvh;
}
.row {
  position: relative;
  min-width: 0;
  padding-left: calc(8px + var(--depth) * 13px);
  color: var(--txt);
}
.row::before {
  position: absolute;
  content: '';
  width: 1px;
  left: 1px;
  top: 0;
  bottom: 0;
  background: var(--axis);
}
.row:first-child::before {
  top: 9px;
}
.row:last-child::before {
  bottom: 9px;
}
.row.child {
  font-size: 14px;
  color: var(--mute);
}
.jump {
  min-width: 0;
  flex: 1;
  text-align: left;
  line-height: 1.55;
  min-height: 39px;
  padding: 7px 6px;
  gap: 5px;
  overflow-wrap: anywhere;
  font-size: 15px;
}
.child .jump {
  min-height: 34px;
  font-size: 14px;
  padding-block: 5px;
}
.chapter {
  gap: 9px;
}
.chapter svg {
  flex: none;
}
.twisty,
.spacer {
  width: 21px;
  flex: none;
}
.twisty {
  height: 33px;
  justify-content: center;
  color: var(--mute);
}
.twisty svg {
  transition: transform 0.14s;
}
.twisty[aria-expanded='true'] svg {
  transform: rotate(90deg);
}
.row.current,
.jump:hover,
.twisty:hover,
.fold-all:hover {
  color: var(--reading-accent);
  font-weight: 600;
}
.row.current::before {
  left: 0;
  width: 3px;
  top: 5px;
  bottom: 5px;
  border-radius: 3px;
  background: currentColor;
}
@media (max-width: 740px) {
  .twisty,
  .spacer {
    width: 28px;
  }
  .twisty,
  .child .jump,
  .jump {
    min-height: 43px;
  }
}
</style>
