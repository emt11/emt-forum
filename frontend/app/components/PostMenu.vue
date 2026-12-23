<script setup lang="ts">
import { DropdownMenuItem as Item } from 'reka-ui'
import {
  Ellipsis,
  Pin,
  Flag,
  Link,
  PenLine,
  Star,
  Trash2,
  UserMinus,
  Download,
  FolderPlus,
  History,
  Focus,
  ArrowDownToLine,
} from '@lucide/vue'
import type { Post } from '~/types/forum'
const props = defineProps<{ post: Post; history?: boolean; reader?: boolean }>()
const emit = defineEmits<{ refresh: []; focus: [] }>()
const store = useForumStore()
const { api, reactTo } = useApi()
const reporting = ref(false)
const own = computed(() => store.user?.id === props.post.authorId)
async function run(fn: () => Promise<unknown>, msg: string) {
  if (!store.requireUser()) return
  try {
    await fn()
    store.notify(msg)
    emit('refresh')
  } catch (err) {
    store.notify(errorText(err))
  }
}
function remove() {
  if (!confirm('删除这篇文章？删除后正文和历史版本将无法再打开。')) return
  run(async () => {
    await api('/posts/' + props.post.id, { method: 'DELETE' })
    if (props.reader) await navigateTo('/')
  }, '文章已删除')
}
function hide() {
  if (confirm('屏蔽这位用户？你们也将互相取消关注。'))
    run(() => reactTo('block', props.post.authorId, true), '已屏蔽这位用户')
}
function folder() {
  if (!store.requireUser()) return
  const name = prompt('输入收藏夹名称，留空使用默认收藏夹')
  if (name === null) return
  run(() => reactTo('bookmark', props.post.id, true, name.trim()), '已保存到收藏夹')
}
function moderate(k: 'pinned' | 'featured') {
  const p = props.post
  run(
    () =>
      api('/admin/posts/' + p.id, {
        method: 'PUT',
        body: { pinned: p.pinned, featured: p.featured, [k]: !p[k] },
      }),
    '已更新帖子设置',
  )
}
function copy() {
  store.copy(location.origin + '/post/' + props.post.id, '文章链接已复制')
}
</script>
<template>
  <DropMenu>
    <template #trigger
      ><button class="icon-btn more" aria-label="更多操作"><Ellipsis :size="reader ? 21 : 18" /></button
    ></template>
    <Item v-if="reader" @select="emit('focus')"><Focus :size="16" />专注阅读</Item>
    <Item v-if="own" as-child
      ><NuxtLink :to="'/editor?id=' + post.id"><PenLine :size="16" />编辑文章</NuxtLink></Item
    >
    <Item @select="copy"><Link :size="16" />复制链接</Item>
    <Item @select="folder"><FolderPlus :size="16" />收藏到文件夹</Item>
    <Item as-child
      ><a :href="'/api/posts/' + post.id + '/download'" download
        ><Download :size="16" />下载 MD + 图片</a
      ></Item
    >
    <Item as-child
      ><a :href="'/api/posts/' + post.id + '/download?format=md'" download
        ><ArrowDownToLine :size="16" />仅下载 MD</a
      ></Item
    >
    <Item v-if="history" @select="run(() => reactTo('history', post.id, false), '已移除浏览记录')"
      ><History :size="16" />移除浏览记录</Item
    >
    <template v-if="store.admin && post.status === 'public'">
      <hr />
      <Item @select="moderate('pinned')"><Pin :size="16" />{{ post.pinned ? '取消置顶' : '置顶帖子' }}</Item>
      <Item @select="moderate('featured')"
        ><Star :size="16" />{{ post.featured ? '取消精华' : '设为精华' }}</Item
      >
    </template>
    <template v-if="!own">
      <hr />
      <Item @select="store.requireUser() && (reporting = true)"><Flag :size="16" />举报帖子</Item>
      <Item @select="store.requireUser() && hide()"><UserMinus :size="16" />屏蔽作者</Item>
    </template>
    <Item v-if="own || store.admin" class="danger" @select="remove"><Trash2 :size="16" />删除文章</Item>
  </DropMenu>
  <ReportDialog v-if="reporting" :post-id="post.id" @close="reporting = false" />
</template>
