<script setup lang="ts">
import { Bookmark, Heart, MessageCircle, Share2 } from '@lucide/vue'
import type { Post } from '~/types/forum'
const props = defineProps<{ post: Post; reader?: boolean; history?: boolean }>()
const emit = defineEmits<{ refresh: []; comments: []; saved: [] }>()
const store = useForumStore()
const { reactTo } = useApi()
const busy = ref(false)
async function toggle(kind: 'like' | 'bookmark') {
  if (!store.requireUser() || busy.value) return
  const p = props.post
  const field = kind === 'like' ? 'liked' : 'bookmarked'
  const counter = kind === 'like' ? 'likes' : 'bookmarks'
  busy.value = true
  try {
    const active = !p[field]
    await reactTo(kind, p.id, active)
    p[field] = active
    p[counter] = Math.max(0, p[counter] + (active ? 1 : -1))
    if (kind === 'bookmark') {
      store.notify(active ? '已保存到我的收藏' : '已取消收藏')
      emit('saved')
    }
  } catch (err) {
    store.notify(errorText(err))
  } finally {
    busy.value = false
  }
}
function share() {
  store.copy(location.origin + '/post/' + props.post.id, '链接已复制')
}
</script>
<template>
  <div class="post-actions" :class="{ reading: reader }">
    <button
      class="action"
      :class="{ 'is-on': post.liked }"
      :aria-label="post.liked ? '取消点赞' : '点赞'"
      :aria-pressed="post.liked"
      @click="toggle('like')"
    >
      <Heart :size="17" :fill="post.liked ? 'currentColor' : 'none'" /><span>{{ post.likes }}</span>
    </button>
    <button v-if="reader" class="action" aria-label="查看评论" @click="emit('comments')">
      <MessageCircle :size="17" />{{ post.replies }}
    </button>
    <NuxtLink v-else class="action" :to="'/post/' + post.id + '#comments'" aria-label="查看评论"
      ><MessageCircle :size="17" />{{ post.replies }}</NuxtLink
    >
    <button
      class="action"
      :class="{ 'is-on': post.bookmarked }"
      :aria-label="post.bookmarked ? '取消收藏' : '收藏'"
      :aria-pressed="post.bookmarked"
      @click="toggle('bookmark')"
    >
      <Bookmark :size="17" :fill="post.bookmarked ? 'currentColor' : 'none'" />{{ post.bookmarks }}
    </button>
    <button v-if="reader" class="action" aria-label="分享" @click="share">
      <Share2 :size="16" /><span class="desktop-only">分享</span>
    </button>
    <PostMenu v-else :post="post" :history="history" @refresh="emit('refresh')" />
  </div>
</template>
<style scoped>
.post-actions {
  display: flex;
  align-items: center;
  height: 24px;
  color: var(--muter);
}
.post-actions .action {
  font: 400 14px var(--latin);
  min-width: 71px;
  justify-content: flex-start;
  height: 32px;
  gap: 7px;
}
.post-actions .action:first-child {
  min-width: 78px;
}
.post-actions :deep(.more) {
  margin-left: -7px;
}
.post-actions.reading {
  gap: 36px;
  height: 34px;
}
.reading .action {
  min-width: 0 !important;
  color: var(--mute);
}
@media (min-width: 741px) {
  .reading .action:not(:last-child) {
    width: 46px;
  }
}
.reading .action:hover,
.reading .action.is-on {
  color: var(--reading-accent);
}
@media (max-width: 740px) {
  .post-actions .action {
    min-width: 62px;
  }
  .post-actions .action:first-child {
    min-width: 70px;
  }
  .post-actions :deep(.more) {
    margin-left: auto;
    margin-right: -6px;
  }
  .post-actions.reading {
    flex: 1;
    justify-content: space-between;
    gap: 8px;
  }
}
</style>
