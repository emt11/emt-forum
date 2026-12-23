<script setup lang="ts">
import { FileUp, Upload, FileText, X } from '@lucide/vue'
defineProps<{ busy: boolean; replace: boolean; error: string }>()
const emit = defineEmits<{ close: []; submit: [files: File[]] }>()
const input = ref<HTMLInputElement>()
const selected = ref<File[]>([])
const dragging = ref(false)
function pick(files?: FileList | null) {
  dragging.value = false
  if (!files) return
  const list = Array.from(files)
  selected.value = [...selected.value.filter(f => !list.some(item => item.name === f.name)), ...list]
  if (input.value) input.value.value = ''
}
</script>
<template>
  <BaseDialog title="导入文档" :width="540" :locked="busy" @close="emit('close')">
    <template #icon><FileUp class="accent" :size="22" /></template>
    <div class="stack">
      <button
        class="upload"
        :class="{ dragging }"
        @click="input?.click()"
        @dragover.prevent="dragging = true"
        @dragleave="dragging = false"
        @drop.prevent="pick($event.dataTransfer?.files)"
      >
        <Upload :size="24" />点击选择或拖入文件
        <span class="hint">一篇 Markdown 和它的图片，或一个 ZIP 压缩包</span>
      </button>
      <input
        ref="input"
        type="file"
        multiple
        accept=".md,.markdown,.zip,.jpg,.jpeg,.png,.webp,.gif"
        hidden
        @change="pick(input?.files)"
      />
      <p class="hint">
        ZIP 中保留原始目录结构，例如 <code>笔记.md</code> 和 <code>images/风景.png</code>。正文请使用 UTF-8
        编码。最多 100 张图片，图文合计不超过 80 MB。
      </p>
      <div v-if="selected.length" class="max-h-40 overflow-auto">
        <div v-for="(file, i) in selected" :key="file.name" class="flex items-center gap-2 py-1 text-sm">
          <FileText :size="16" class="accent" /><span class="truncate">{{ file.name }}</span>
          <span class="ml-auto muted shrink-0">{{ fileSize(file.size) }}</span>
          <button aria-label="移除文件" class="icon-btn" @click="selected.splice(i, 1)">
            <X :size="15" />
          </button>
        </div>
      </div>
      <p v-if="replace" class="danger text-sm">
        导入后会替换编辑器中的标题、正文和附件。需要保留当前内容时，请先下载。
      </p>
      <p v-if="error" class="danger text-sm" role="alert">{{ error }}</p>
      <div class="flex gap-3 justify-end">
        <button class="btn" :disabled="busy" @click="emit('close')">取消</button>
        <button class="btn primary" :disabled="busy || !selected.length" @click="emit('submit', selected)">
          {{ busy ? '正在导入…' : replace ? '确认替换' : '导入文档' }}
        </button>
      </div>
    </div>
  </BaseDialog>
</template>
<style scoped>
.upload {
  display: flex;
  align-items: center;
  flex-direction: column;
  gap: 10px;
  padding: 28px 16px;
  border: 1px dashed var(--accent);
  border-radius: 11px;
  background: var(--soft);
  color: var(--prime);
  font-size: 16px;
  font-weight: 500;
}
.upload.dragging,
.upload:hover {
  background: var(--focus);
}
</style>
