<script setup lang="ts">
import { ChevronDown, ChevronRight } from '@lucide/vue'
import type { Post, Reply } from '~/types/forum'

const props = defineProps<{ post: Post }>()
const store = useForumStore()
const { api } = useApi()
const {
  data: rows,
  refresh,
  error,
} = await useAsyncData('comments-' + props.post.id, () => api<Reply[]>(`/posts/${props.post.id}/comments`), {
  deep: true,
  watch: [() => store.user?.id],
})
const all = ref(false)
const latest = ref(false)
const parent = ref<Reply>()
const report = ref<number>()
const entry = ref<{ focus: () => void }>()
const small = ref<{ focus: () => void }>()
const route = useRoute()
const open = async (write = false) => {
  all.value = true
  await nextTick()
  if (write) entry.value?.focus()
}
function closeThread() {
  all.value = false
  parent.value = undefined
}
function reply(r: Reply) {
  parent.value = r
  nextTick(() => (all.value ? entry : small).value?.focus())
}
function sent(r: Reply) {
  parent.value = undefined
  rows.value?.push(r)
  props.post.replies++
  latest.value = true
  if (!all.value && r.parentId) open()
}
async function removed() {
  props.post.replies = Math.max(0, props.post.replies - 1)
  parent.value = undefined
  await refresh()
}
onMounted(() => {
  if (route.hash === '#comments') open()
})
defineExpose({ open })
</script>
<template>
  <aside class="comments-pane">
    <div class="comments-head">
      <h2>
        评论 <span>{{ post.replies }}</span>
      </h2>
      <button class="action" aria-label="切换评论排序" @click="latest = !latest">
        {{ latest ? '最新' : '最热' }}<ChevronDown :size="14" />
      </button>
    </div>
    <button v-if="error" class="action py-6" @click="refresh()">加载失败，点击重试</button>
    <CommentList
      v-else
      :rows="rows || []"
      :post="post"
      :latest="latest"
      @reply="reply"
      @removed="removed"
      @report="report = $event"
    />
    <button v-if="post.replies" class="all" @click="open()">
      查看全部 {{ post.replies }} 条评论 <ChevronRight :size="15" />
    </button>
    <CommentComposer ref="small" :id="post.id" :parent="parent" @sent="sent" @cancel="parent = undefined" />
  </aside>
  <BaseDialog v-if="all" :title="'全部评论 · ' + post.replies" :width="640" @close="closeThread">
    <div class="flex justify-end">
      <button class="action" @click="latest = !latest">
        {{ latest ? '最新' : '最热' }}<ChevronDown :size="14" />
      </button>
    </div>
    <div class="max-h-[48dvh] overflow-auto pr-2 mb-4" style="scrollbar-width: thin">
      <CommentList
        :rows="rows || []"
        :post="post"
        :latest="latest"
        all
        @reply="reply"
        @removed="removed"
        @report="report = $event"
      />
    </div>
    <CommentComposer
      ref="entry"
      :id="post.id"
      :parent="parent"
      style="--composer-height: 66px"
      @sent="sent"
      @cancel="parent = undefined"
    />
  </BaseDialog>
  <ReportDialog v-if="report" :post-id="post.id" :comment-id="report" @close="report = undefined" />
</template>
<style scoped>
.comments-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 50px;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--axis);
}
.comments-head h2 {
  font: 700 23px/1.35 var(--serif);
  display: flex;
  align-items: center;
  gap: 11px;
}
.comments-head span {
  font: 500 17px var(--latin);
  color: var(--mute);
  padding-top: 2px;
}
.comments-head button {
  font-size: 14.5px;
  gap: 6px;
}
.all {
  display: flex;
  width: 100%;
  justify-content: center;
  align-items: center;
  gap: 8px;
  color: var(--reading-accent);
  font-size: 14.5px;
  font-weight: 500;
  padding: 24px 0 55px;
}
</style>
