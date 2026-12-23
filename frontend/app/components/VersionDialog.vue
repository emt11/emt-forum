<script setup lang="ts">
import type { Models, Doc } from '~/types/forum'
import { History, ChevronLeft } from '@lucide/vue'
const props = defineProps<{ id: number }>()
const emit = defineEmits<{ close: []; restore: [snapshot: Doc] }>()
const { api } = useApi()
const versions = ref<Models['PostVersion'][]>([])
const selected = ref<Models['PostVersion']>()
const error = ref('')
const busy = ref(false)
async function load(revision?: number) {
  error.value = ''
  busy.value = true
  try {
    const path = '/posts/' + props.id + '/versions'
    if (revision) selected.value = await api<Models['PostVersion']>(path, { query: { revision } })
    else versions.value = await api<Models['PostVersion'][]>(path)
  } catch (err) {
    error.value = errorText(err)
  } finally {
    busy.value = false
  }
}
onMounted(() => load())
</script>
<template>
  <BaseDialog
    :title="selected ? '版本 ' + selected.revision : '历史版本'"
    :width="650"
    @close="emit('close')"
  >
    <template #icon><History :size="22" class="accent" /></template>
    <p v-if="error" class="danger mb-2">{{ error }}</p>
    <p v-if="busy" class="muted my-6">读取中…</p>
    <div v-else-if="selected" class="stack">
      <h3>{{ selected.snapshot.title }}</h3>
      <div class="sample">
        <MarkdownBody
          :value="renderMarkdown(selected.snapshot.content, selected.snapshot.attachments)"
          preview
        />
      </div>
      <p class="hint">恢复会将旧版本放入编辑器。当前的可见范围保持不变。</p>
      <div class="flex justify-between">
        <button class="btn" @click="selected = undefined"><ChevronLeft :size="15" />返回</button>
        <button class="btn primary" @click="emit('restore', selected.snapshot)">恢复到编辑器</button>
      </div>
    </div>
    <div v-else class="stack">
      <p class="hint">每篇文档保留最近 50 个版本。点开版本可以查看当时的图文。</p>
      <button
        v-for="v in versions"
        :key="v.revision"
        class="flex justify-between items-center text-sm"
        @click="load(v.revision)"
      >
        <span>版本 {{ v.revision }}</span
        ><span class="muted">{{ new Date(v.createdAt).toLocaleString('zh-CN') }}</span>
      </button>
    </div>
  </BaseDialog>
</template>
<style scoped>
.sample {
  background: var(--soft);
  border-radius: 10px;
  padding: 18px;
  max-height: 50dvh;
  overflow: auto;
}
</style>
