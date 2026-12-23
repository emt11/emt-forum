<script setup lang="ts">
import { Check, Maximize2, Minimize2, Download, ChevronDown, FileText, Package } from '@lucide/vue'
import { DropdownMenuItem as Item } from 'reka-ui'
import type { Paper } from '~/types/forum'
defineProps<{ id: number; focus: boolean }>()
const emit = defineEmits<{ focus: [] }>()
const store = useForumStore()
const colors: { id: Paper; label: string; color: string }[] = [
  { id: 'white', label: '纯白', color: '#ffffff' },
  { id: 'cream', label: '暖纸', color: '#f3e5cb' },
  { id: 'mint', label: '豆绿', color: '#d7e5d7' },
  { id: 'dark', label: '夜读', color: '#2e3649' },
]
</script>
<template>
  <div class="reader-tools">
    <div class="size">
      <button
        aria-label="缩小字号"
        :disabled="store.prefs.fontSize <= 14"
        @click="store.configure({ fontSize: store.prefs.fontSize - 1 })"
      >
        A−
      </button>
      <button aria-label="恢复默认字号" class="numerals" @click="store.configure({ fontSize: 18 })">
        {{ store.prefs.fontSize }}
      </button>
      <button
        aria-label="增大字号"
        :disabled="store.prefs.fontSize >= 26"
        @click="store.configure({ fontSize: store.prefs.fontSize + 1 })"
      >
        A+
      </button>
    </div>
    <div class="colors">
      <button
        v-for="c in colors"
        :key="c.id"
        :style="{ background: c.color }"
        :aria-label="c.label"
        :title="c.label"
        :aria-pressed="store.paper === c.id"
        @click="store.configure({ paper: c.id })"
      >
        <Check v-if="store.paper === c.id" :size="15" />
      </button>
    </div>
    <button class="btn w-full focus-btn" @click="emit('focus')">
      <Minimize2 v-if="focus" :size="16" /><Maximize2 v-else :size="16" />{{
        focus ? '退出专注' : '专注阅读'
      }}
    </button>
    <hr />
    <DropMenu align="start">
      <template #trigger>
        <button class="download">
          <Download :size="18" />下载 MD + 图片<ChevronDown :size="15" class="ml-auto" />
        </button>
      </template>
      <Item as-child
        ><a download :href="'/api/posts/' + id + '/download'"><Package :size="17" />MD + 图片（ZIP）</a></Item
      >
      <Item as-child
        ><a download :href="'/api/posts/' + id + '/download?format=md'"
          ><FileText :size="17" />仅下载 Markdown</a
        ></Item
      >
    </DropMenu>
  </div>
</template>
<style scoped>
.size {
  display: flex;
  align-items: center;
  background: var(--paper);
  border: 1px solid var(--axis);
  height: 39px;
  border-radius: 7px;
  font-weight: 500;
}
.size button {
  flex: 1;
  height: 100%;
}
.size .numerals {
  height: 22px;
  flex: 0.85;
  border-inline: 1px solid var(--line);
}
.colors {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 26px 5px 29px;
}
.colors button {
  width: 26px;
  height: 26px;
  border-radius: 50%;
  border: 1px solid #22130030;
  color: var(--reading-accent);
  display: grid;
  place-items: center;
}
.colors button[aria-pressed='true'] {
  outline: 1.5px solid var(--reading-accent);
  outline-offset: 3px;
}
.focus-btn {
  min-height: 42px;
  width: 100%;
}
hr {
  margin: 29px 0 22px;
  border-color: var(--axis);
}
.download {
  display: flex;
  width: 100%;
  align-items: center;
  white-space: nowrap;
  font-size: 14.5px;
  height: 36px;
  font-weight: 500;
  gap: 11px;
  padding-left: 3px;
}
.download:hover,
.size button:hover,
.focus-btn:hover {
  color: var(--reading-accent);
  border-color: var(--reading-accent);
}
</style>
