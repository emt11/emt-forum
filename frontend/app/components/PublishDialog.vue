<script setup lang="ts">
import type { Doc } from '~/types/forum'
import { Send, Gamepad2 } from '@lucide/vue'
import { words, toDoc } from '~/utils/writing'
const props = defineProps<{ doc: Doc; busy: boolean; error: string; missing: string[] }>()
const emit = defineEmits<{ close: []; confirm: [doc: Doc] }>()
const store = useForumStore()
const form = ref<Doc>(toDoc(props.doc))
if (form.value.status === 'draft') form.value.status = 'public'
const topics = ref<{ commit: () => boolean }>()
const readers = ref(form.value.readers?.join('，') || '')
const update = props.doc.status !== 'draft'
const visibility = [
  ['public', '公开发布'],
  ['private', '仅自己可见'],
  ['shared', '指定读者'],
] as const
const scores = [
  ['score', '综合'],
  ['story', '剧情'],
  ['art', '画面'],
  ['music', '音乐'],
  ['play', '玩法'],
] as const
const categories = computed(() => store.categories.filter(c => !c.adminOnly || store.admin))
function game() {
  form.value.game = form.value.game ? undefined : { name: '', status: '游玩中', hours: 0, score: 0 }
}
function confirm() {
  if (!topics.value?.commit()) return
  const value = toDoc(form.value)
  value.readers = value.status === 'shared' ? words(readers.value.toLowerCase().replaceAll('@', '')) : []
  emit('confirm', value)
}
</script>
<template>
  <BaseDialog :title="update ? '更新文章' : '发布文章'" :width="600" :locked="busy" @close="emit('close')">
    <template #icon><Send class="accent" :size="21" /></template>
    <form class="stack" @submit.prevent="confirm">
      <label class="field"
        >标题<input v-model.trim="form.title" class="control" required maxlength="120" placeholder="文章标题"
      /></label>
      <div class="field">
        可见范围
        <div class="segmented visibility">
          <button
            v-for="[key, label] in visibility"
            :key="key"
            type="button"
            :class="{ active: form.status === key }"
            @click="form.status = key"
          >
            {{ label }}
          </button>
        </div>
      </div>
      <label v-if="form.status === 'shared'" class="field"
        >读者用户名
        <input v-model="readers" class="control" required placeholder="用逗号隔开多个用户名，最多 50 人" />
      </label>
      <div class="grid grid-cols-2 gap-4">
        <label class="field"
          >分区<select v-model="form.category" class="control" required>
            <option v-for="c in categories" :key="c.slug" :value="c.slug">{{ c.name }}</option>
          </select></label
        >
        <label class="field"
          >个人文件夹<input v-model="form.folder" class="control" maxlength="60" placeholder="仅自己可见"
        /></label>
      </div>
      <TopicEditor
        ref="topics"
        v-model:path="form.topicPath"
        v-model:tags="form.tags"
        :category="form.category"
      />
      <label class="field"
        >摘要<textarea
          v-model="form.summary"
          class="control"
          rows="2"
          maxlength="240"
          placeholder="留空时自动从正文提取"
        ></textarea>
      </label>
      <button type="button" class="flex gap-2 items-center text-sm accent font-medium" @click="game">
        <Gamepad2 :size="19" />{{ form.game ? '移除游戏记录' : '添加游戏记录与评分' }}
      </button>
      <div v-if="form.game" class="stack">
        <div class="grid grid-cols-2 gap-3">
          <label class="field col-span-2"
            >游戏名<input
              v-model.trim="form.game.name"
              class="control"
              required
              maxlength="100"
              placeholder="游戏名称"
          /></label>
          <label class="field"
            >游玩进度<select v-model="form.game.status" class="control">
              <option v-for="s in ['想玩', '游玩中', '已通关', '搁置']" :key="s">{{ s }}</option>
            </select></label
          >
          <label class="field"
            >时长（小时）<input
              v-model.number="form.game.hours"
              type="number"
              class="control"
              required
              min="0"
              max="999999"
              step="0.1"
          /></label>
        </div>
        <div class="scores">
          <label v-for="[key, label] in scores" :key="key" class="field"
            >{{ label }}
            <input
              v-model.number="form.game[key]"
              class="control"
              type="number"
              :required="key === 'score'"
              placeholder="—"
              min="0"
              max="10"
              step="0.1"
            />
          </label>
        </div>
      </div>
      <p v-if="missing.length" class="danger text-sm break-all">
        缺少 {{ missing.length }} 张图片，建议先补齐。{{ missing.slice(0, 4).join('、') }}
      </p>
      <p v-if="form.attachments.length" class="hint">
        所有附件（包括未插入正文的图片）都会随文章共享给读者。
      </p>
      <p v-if="error" class="danger text-sm" role="alert">{{ error }}</p>
      <div class="flex justify-end gap-3">
        <button type="button" class="btn" :disabled="busy" @click="emit('close')">取消</button>
        <button type="submit" class="btn primary" :disabled="busy">
          {{
            busy
              ? '正在保存…'
              : form.status === 'public'
                ? update
                  ? '确认更新'
                  : '确认发布'
                : form.status === 'private'
                  ? '保存为私密'
                  : '保存并分享'
          }}
        </button>
      </div>
    </form>
  </BaseDialog>
</template>
<style scoped>
.visibility button {
  min-height: 36px;
}
.scores {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 10px;
}
@media (max-width: 520px) {
  .visibility button {
    padding-inline: 4px;
    font-size: 13px;
  }
  .scores {
    grid-template-columns: repeat(3, 1fr);
  }
}
</style>
