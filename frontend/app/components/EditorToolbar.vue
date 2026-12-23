<script setup lang="ts">
import { DropdownMenuItem as Item } from 'reka-ui'
import {
  Undo2,
  Redo2,
  ChevronDown,
  Bold,
  Italic,
  Strikethrough,
  TextQuote,
  List,
  ListOrdered,
  ListTodo,
  CodeXml,
  Table2,
  Link2,
  Image as Photo,
  Maximize2,
  Minimize2,
  MoreHorizontal,
  EyeOff,
  Network,
  Code,
} from '@lucide/vue'
import type { Command } from '~/utils/writing'
const mode = defineModel<'edit' | 'split' | 'preview'>({ required: true })
defineProps<{ full: boolean }>()
const emit = defineEmits<{ format: [cmd: Command]; image: []; expand: [] }>()
const groups = [
  [
    ['undo', '撤销', Undo2],
    ['redo', '重做', Redo2],
  ],
  [
    ['bold', '粗体', Bold],
    ['italic', '斜体', Italic],
    ['strike', '删除线', Strikethrough],
  ],
  [
    ['quote', '引用', TextQuote],
    ['list', '无序列表', List],
    ['ordered', '有序列表', ListOrdered],
    ['todo', '任务列表', ListTodo],
  ],
  [
    ['code', '代码块', CodeXml],
    ['table', '表格', Table2],
    ['math', '数学公式', null],
    ['link', '超链接', Link2],
  ],
] as const
const heads = [
  ['h1', '一级标题'],
  ['h2', '二级标题'],
  ['h3', '三级标题'],
] as const
const modes = [
  ['edit', '编辑'],
  ['split', '分屏'],
  ['preview', '预览'],
] as const
</script>
<template>
  <div class="toolstrip">
    <div class="tools" role="toolbar" aria-label="Markdown 格式" @mousedown.prevent>
      <template v-for="(group, i) in groups" :key="i">
        <i v-if="i" />
        <DropMenu v-if="i === 1" align="start">
          <template #trigger
            ><button class="icon-btn heading" title="标题" aria-label="标题">
              H<ChevronDown :size="13" /></button
          ></template>
          <Item v-for="[cmd, text] in heads" :key="cmd" @select="emit('format', cmd)">{{ text }}</Item>
        </DropMenu>
        <button
          v-for="[cmd, text, icon] in group"
          :key="cmd"
          class="icon-btn"
          :aria-label="text"
          :title="text"
          @click="emit('format', cmd)"
        >
          <component :is="icon" v-if="icon" :size="19.5" /><span v-else class="math">∑</span>
        </button>
      </template>
      <button class="insert" @click="emit('image')"><Photo :size="19" />插入图片</button>
      <DropMenu>
        <template #trigger
          ><button class="icon-btn muted" aria-label="更多格式"><MoreHorizontal :size="18" /></button
        ></template>
        <Item @select="emit('format', 'spoiler')"><EyeOff :size="16" />剧透折叠</Item>
        <Item @select="emit('format', 'diagram')"><Network :size="16" />Mermaid 图表</Item>
        <Item @select="emit('format', 'inline')"><Code :size="16" />行内代码</Item>
      </DropMenu>
    </div>
    <div class="mode segmented">
      <button
        v-for="[key, title] in modes"
        :key="key"
        :class="{ active: mode === key, 'wide-mode': key === 'split' }"
        :aria-pressed="mode === key"
        @click="mode = key"
      >
        {{ title }}
      </button>
    </div>
    <i class="desktop-only" />
    <button
      class="icon-btn desktop-only"
      :aria-label="full ? '退出全屏' : '全屏编辑'"
      @click="emit('expand')"
    >
      <Minimize2 v-if="full" :size="19" /><Maximize2 v-else :size="19" />
    </button>
  </div>
</template>
<style scoped>
.toolstrip {
  height: 58px;
  flex: none;
  display: flex;
  align-items: center;
  border-block: 1px solid var(--line);
  padding: 0 28px 0 22px;
  gap: 15px;
}
.tools {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 9px;
  overflow-x: auto;
  scrollbar-width: thin;
  scrollbar-color: var(--axis) transparent;
}
.tools i,
.toolstrip > i {
  width: 1px;
  height: 19px;
  margin: 0 11px;
  background: var(--axis);
  flex: none;
}
.toolstrip > i {
  margin: 0 0 0 7px;
}
.heading {
  width: 42px;
  font-size: 18px;
  gap: 5px;
}
.lucide-bold {
  stroke-width: 2.5;
}
.insert {
  display: flex;
  align-items: center;
  gap: 9px;
  white-space: nowrap;
  font-size: 15px;
  font-weight: 500;
  color: var(--prime);
  padding: 0 8px;
}
.math {
  font: 500 20px var(--serif);
}
.mode {
  width: 212px;
  flex: none;
  height: 34px;
}
.mode > button {
  min-height: 30px;
}
@media (max-width: 1240px) {
  .tools {
    gap: 3px;
  }
  .tools i {
    margin-inline: 6px;
  }
  .mode {
    width: 183px;
  }
  .toolstrip {
    gap: 8px;
    padding: 0 14px;
  }
}
@media (max-width: 840px) {
  .toolstrip {
    height: 49px;
    padding-inline: 9px;
  }
  .mode {
    width: 112px;
    font-size: 13px;
  }
  .mode button {
    padding-inline: 8px;
  }
  .mode .wide-mode {
    display: none;
  }
  .tools {
    scrollbar-width: none;
  }
}
</style>
