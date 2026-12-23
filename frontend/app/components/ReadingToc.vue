<script setup lang="ts">
import { EyeOff } from '@lucide/vue'
import type { Heading } from '~/utils/markdown'
defineProps<{ toc: Heading[]; active: string }>()
const emit = defineEmits<{ jump: [id: string] }>()
</script>
<template>
  <nav v-if="toc.length" class="toc" aria-label="文章章节">
    <button
      v-for="h in toc"
      :key="h.id"
      :class="{ current: active === h.id, child: h.level > 2 }"
      :title="h.title"
      @click="emit('jump', h.id)"
    >
      <span class="truncate">{{ h.title }}</span><EyeOff v-if="h.spoiler" :size="15" />
    </button>
  </nav>
  <p v-else class="hint my-4">这篇文章没有小标题</p>
</template>
<style scoped>
.toc {
  position: relative;
  display: flex;
  flex-direction: column;
  max-height: 34dvh;
  margin-left: 4px;
  overflow-y: auto;
  scrollbar-width: thin;
  padding-left: 2px;
}
.toc:before {
  position: absolute;
  content: '';
  top: 9px;
  bottom: 9px;
  left: 1px;
  width: 1px;
  background: var(--axis);
}
.toc button {
  position: relative;
  text-align: left;
  align-items: center;
  display: flex;
  min-height: 45px;
  flex: none;
  color: var(--mute);
  gap: 7px;
  padding-left: 17px;
  font-size: 15.5px;
}
.toc button.child {
  padding-left: 29px;
  font-size: 14px;
}
.toc button.current,
.toc button:hover {
  color: var(--reading-accent);
  font-weight: 500;
}
.toc .current:before {
  position: absolute;
  content: '';
  width: 3px;
  height: 33px;
  border-radius: 2px;
  top: 6px;
  left: -2px;
  background: currentColor;
}
</style>
