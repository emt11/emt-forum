<script setup lang="ts">
import { Ellipsis, Heart, Trash2, Flag } from '@lucide/vue'
import { DropdownMenuItem as Item } from 'reka-ui'
import type { Reply, Post } from '~/types/forum'

const props = defineProps<{ rows: Reply[]; post: Post; all?: boolean; latest: boolean }>()
const emit = defineEmits<{ reply: [comment: Reply]; removed: []; report: [id: number] }>()
const store = useForumStore()
const { api, reactTo } = useApi()
const working = new Set<number>()
const photo = ref<string>()
const groups = computed(() => {
  const index = new Map<number, Reply[]>()
  const roots = new Map<number, number>()
  // The API returns parents first. Keep deeper discussions as a chronological thread.
  for (const r of props.rows) {
    const root = (r.parentId && roots.get(r.parentId)) || r.id
    if (!index.has(root)) index.set(root, [])
    roots.set(r.id, root)
    index.get(root)!.push(r)
  }
  const groups = Array.from(index.values()).filter(g => g.some(c => !c.deleted))
  groups.sort((a, b) =>
    props.latest ? b[0]!.id - a[0]!.id : b[0]!.likes - a[0]!.likes || a[0]!.id - b[0]!.id,
  )
  return props.all ? groups : groups.slice(0, 2).map(g => g.slice(0, 2))
})
async function cheer(r: Reply) {
  if (working.has(r.id) || !store.requireUser()) return
  working.add(r.id)
  try {
    await reactTo('cheer', r.id, !r.liked)
    r.liked = !r.liked
    r.likes += r.liked ? 1 : -1
  } catch (err) {
    store.notify(errorText(err))
  } finally {
    working.delete(r.id)
  }
}
async function remove(r: Reply) {
  if (!confirm('删除这条评论？')) return
  try {
    await api('/comments/' + r.id, { method: 'DELETE' })
    emit('removed')
  } catch (err) {
    store.notify(errorText(err))
  }
}
</script>
<template>
  <div :class="{ full: all }">
    <div v-for="g in groups" :key="g[0]!.id" class="thread">
      <div v-for="(r, i) in g" :key="r.id" class="comment" :class="{ nested: i > 0 }">
        <p v-if="r.deleted" class="muted text-sm">该评论已删除</p>
        <template v-else>
          <div class="who">
            <NuxtLink :to="'/user/' + r.authorId" class="flex gap-2.5 items-center min-w-0">
              <img class="avatar" :src="r.author.avatar" alt="" /><span class="truncate">{{
                r.author.displayName
              }}</span>
            </NuxtLink>
            <span v-if="r.authorId === post.authorId" class="badge">作者</span>
            <time v-if="!i || all" :datetime="r.createdAt">{{ store.age(r.createdAt) }}</time>
          </div>
          <p class="comment-body">{{ r.body }}</p>
          <button v-if="r.image" class="my-2" @click="photo = r.image">
            <img class="rounded-md max-h-44" :src="mediaURL(r.image, true)" alt="查看评论图片" />
          </button>
          <div v-if="!i || all" class="react">
            <button :class="{ liked: r.liked }" aria-label="给评论点赞" @click="cheer(r)">
              <Heart :size="15" :fill="r.liked ? 'currentColor' : 'none'" />{{ r.likes }}
            </button>
            <button @click="store.requireUser() && emit('reply', r)">回复</button>
            <DropMenu>
              <template #trigger
                ><button class="ml-auto" aria-label="评论操作"><Ellipsis :size="17" /></button
              ></template>
              <Item
                v-if="store.admin || store.user?.id === r.authorId || store.user?.id === post.authorId"
                class="danger"
                @select="remove(r)"
                ><Trash2 :size="16" />删除评论</Item
              >
              <Item v-if="post.status === 'public'" @select="store.requireUser() && emit('report', r.id)"
                ><Flag :size="16" />举报评论</Item
              >
              <Item @select="store.copy(r.body)">复制评论</Item>
            </DropMenu>
          </div>
        </template>
      </div>
    </div>
    <div v-if="!groups.length" class="empty-state"><p>还没有评论，来聊两句吧。</p></div>
    <BaseDialog v-if="photo" title="评论图片" :width="900" @close="photo = undefined">
      <img :src="mediaURL(photo)" class="mx-auto max-h-[70dvh]" alt="评论图片" />
    </BaseDialog>
  </div>
</template>
<style scoped>
.thread {
  padding: 22px 0 24px;
  border-bottom: 1px solid var(--line);
}
.thread:has(.nested) {
  padding-bottom: 33px;
}
.who {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 15.4px;
  font-weight: 500;
  color: var(--ink);
  --d: 34px;
}
time {
  font-weight: 400;
  color: var(--mute);
  font-size: 13px;
  margin-left: auto;
  white-space: nowrap;
}
.badge {
  color: var(--reading-accent);
  background: var(--spoiler);
  border-radius: 4px;
  padding: 1px 7px;
  font-size: 12.5px;
  white-space: nowrap;
}
.thread .who a {
  gap: 10px;
}
.thread .comment-body {
  max-width: 14em;
}
.full .thread .comment-body {
  max-width: none;
}
.comment-body {
  font-size: 15.8px;
  line-height: 28px;
  margin-top: 14px;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}
.react {
  display: flex;
  gap: 28px;
  min-height: 23px;
  margin-top: 12px;
  align-items: center;
  color: var(--mute);
  font-size: 13.6px;
}
.react button {
  display: flex;
  gap: 6px;
  align-items: center;
}
.react button:first-child {
  font: 400 13.5px var(--latin);
}
.react button:hover,
.liked {
  color: var(--reading-accent);
}
.nested {
  margin: 21px 0 0 1px;
  border-left: 2px solid color-mix(in srgb, var(--reading-accent) 54%, transparent);
  padding: 0 0 3px 16px;
}
.nested .who {
  font-size: 14.6px;
  --d: 26px;
}
.nested .comment-body {
  font-size: 14.7px;
  line-height: 26px;
  margin-top: 7px;
}
.full .thread {
  padding: 18px 0;
}
.full .nested {
  margin-left: 14px;
}
</style>
