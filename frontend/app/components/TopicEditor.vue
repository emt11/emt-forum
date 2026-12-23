<script setup lang="ts">
import { ChevronRight, X } from '@lucide/vue'
import type { Models } from '~/types/forum'
import { tagWords, topicCrumbs } from '~/utils/navigation'

const props = defineProps<{ category: string }>()
const path = defineModel<string>('path', { default: '' })
const tags = defineModel<string[]>('tags', { required: true })
const { api } = useApi()
const catalog = ref<Models['Catalog']>()
const levels = ref([0, 1, 2].map(i => path.value.split('/')[i] || ''))
const hints = ['计算机图形学', 'GAMES101', '光栅化']
const names = ['一级分类', '二级分类', '三级分类']
const entry = ref('')
const field = ref<HTMLInputElement>()
const error = ref('')
const prefix = useId()
watch(
  () => props.category,
  async category => {
    catalog.value = undefined
    try {
      const data = await api<Models['Catalog']>('/catalog', { query: { category } })
      if (category === props.category) catalog.value = data
    } catch {
      /* Suggestions are optional. */
    }
  },
  { immediate: true },
)
function options(level: number) {
  const parent = levels.value
    .slice(0, level)
    .map(x => x.trim())
    .join('/')
  const found = new Set<string>()
  for (const bucket of catalog.value?.paths || []) {
    const parts = topicCrumbs(bucket.name)
    if (parts[level] && (!level || parts[level - 1]?.path === parent)) found.add(parts[level]!.name)
  }
  return [...found]
}
function update(level: number, value: string) {
  levels.value[level] = value
  if (!value.trim()) levels.value.fill('', level + 1)
  path.value = levels.value
    .map(v => v.trim())
    .filter(Boolean)
    .join('/')
}
const suggestions = computed(() => {
  const q = entry.value.trim().replace(/^#/, '').toLowerCase()
  return (catalog.value?.tags || [])
    .filter(t => !tags.value.includes(t.name) && t.name.toLowerCase().includes(q))
    .slice(0, 5)
})
function add(incoming: string[]) {
  const next = [...new Set([...tags.value, ...incoming])]
  if (next.length > 10 || next.some(tag => Array.from(tag).length > 30)) {
    error.value = '最多添加 10 个标签，每个标签限 30 字'
    field.value?.focus()
    return false
  }
  tags.value = next
  error.value = ''
  entry.value = ''
  return true
}
function commit() {
  return add(tagWords(entry.value))
}
function key(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229) return
  if (e.key === 'Enter' || [',', '，', '、'].includes(e.key)) {
    e.preventDefault()
    commit()
  } else if (e.key === 'Backspace' && !entry.value) {
    tags.value = tags.value.slice(0, -1)
    error.value = ''
  }
}
function remove(tag: string) {
  tags.value = tags.value.filter(t => t !== tag)
  error.value = ''
}
defineExpose({ commit })
</script>
<template>
  <div class="field">
    <div class="flex items-center gap-2">分类路径 <span class="hint">可选，随文章一起显示</span></div>
    <div class="levels">
      <template v-for="(name, i) in names" :key="name">
        <ChevronRight v-if="i" :size="15" class="muted" />
        <label>
          <span>{{ name }}</span>
          <input
            class="control"
            :value="levels[i]"
            :disabled="i > 0 && !levels[i - 1]?.trim()"
            :placeholder="hints[i]"
            maxlength="40"
            pattern="[^/]+"
            title="每格填写一个分类名称，不含斜杠"
            :list="prefix + 'level-' + i"
            @input="update(i, ($event.target as HTMLInputElement).value)"
          />
          <datalist :id="prefix + 'level-' + i">
            <option v-for="value in options(i)" :key="value" :value="value" />
          </datalist>
        </label>
      </template>
    </div>
  </div>
  <div class="field">
    <label :for="prefix + 'tag'" class="flex items-center justify-between"
      >标签 <span class="hint">{{ tags.length }} / 10</span></label
    >
    <div class="tag-input control" @click.self="field?.focus()">
      <button
        v-for="tag in tags"
        :key="tag"
        type="button"
        :aria-label="'移除标签 ' + tag"
        @click="remove(tag)"
      >
        #{{ tag }}<X :size="13" />
      </button>
      <input
        :id="prefix + 'tag'"
        ref="field"
        v-model="entry"
        aria-label="标签"
        placeholder="输入标签，回车或逗号添加"
        @keydown="key"
        @input="error = ''"
      />
    </div>
    <p v-if="error" role="alert" class="danger">{{ error }}</p>
    <div v-if="suggestions.length && tags.length < 10" class="suggestions">
      <button
        v-for="item in suggestions"
        :key="item.name"
        type="button"
        :title="'添加标签 ' + item.name"
        @click="add([item.name])"
      >
        #{{ item.name }}
      </button>
    </div>
  </div>
</template>
<style scoped>
.levels {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr) auto minmax(0, 1fr);
  gap: 5px;
  align-items: center;
}
.levels svg {
  margin-top: 21px;
}
.levels label {
  display: grid;
  gap: 4px;
  font-size: 12px;
  color: var(--mute);
  min-width: 0;
}
.levels input {
  min-width: 0;
  color: var(--ink);
  padding: 7px 9px;
}
.levels input:disabled {
  background: var(--soft);
  opacity: 0.62;
}
.tag-input,
.suggestions,
.tag-input button {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
.tag-input {
  padding: 6px 8px;
  cursor: text;
}
.tag-input:focus-within {
  border-color: var(--prime);
}
.tag-input button {
  background: var(--focus);
  color: var(--accent-ink);
  border-radius: 5px;
  font-size: 13px;
  padding: 4px 7px;
  overflow-wrap: anywhere;
}
.tag-input input {
  background: transparent;
  outline: none;
  flex: 1 1 185px;
  min-width: 0;
  line-height: 28px;
}
.suggestions {
  gap: 4px 12px;
  color: var(--mute);
  font-size: 13px;
}
.suggestions button {
  overflow-wrap: anywhere;
}
.suggestions button:hover {
  color: var(--prime);
}
@media (max-width: 520px) {
  .levels {
    grid-template-columns: 1fr;
    gap: 6px;
  }
  .levels label {
    grid-template-columns: 54px minmax(0, 1fr);
    align-items: center;
  }
  .levels svg {
    display: none;
  }
}
</style>
