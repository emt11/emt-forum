<script setup lang="ts">
import {
  ArrowLeft,
  BookOpen,
  ChevronLeft,
  ChevronRight,
  Eye,
  List,
  Settings2,
  Minimize2,
  PenLine,
  Gamepad2,
  Star,
} from '@lucide/vue'
import type { Post } from '~/types/forum'
import { renderMarkdown } from '~/utils/markdown'

definePageMeta({ key: route => route.path, validate: route => /^\d+$/.test(String(route.params.id)) })
const route = useRoute()
const store = useForumStore()
const { api } = useApi()
const id = Number(route.params.id)
const {
  data: post,
  refresh,
  error,
} = await useAsyncData('post-' + id, () => api<Post>('/posts/' + id), {
  deep: true,
  watch: [() => store.user?.id],
})
const output = computed(() => renderMarkdown(post.value?.content || '', post.value?.attachments))
const focus = ref(false)
const panel = ref<'' | 'toc' | 'settings'>('')
const comments = ref<{ open: (write?: boolean) => void }>()
const progress = ref(0)
const active = ref(output.value.toc[0]?.id || '')
const toc = computed(() => output.value.toc)
const cat = computed(() => store.category(post.value?.category || ''))
const publicPost = computed(() => post.value?.status === 'public')
useSeoMeta({
  title: () => post.value?.title || '阅读文章',
  description: () => (publicPost.value ? post.value?.summary : undefined),
  robots: () => (publicPost.value ? 'index, follow' : 'noindex, nofollow'),
})
function jump(target: string) {
  panel.value = ''
  nextTick(() => {
    document.getElementById(target)?.scrollIntoView({ behavior: store.reduceMotion ? 'instant' : 'smooth' })
    active.value = target
  })
}
function scroll() {
  const max = document.documentElement.scrollHeight - window.innerHeight
  progress.value = max > 0 ? Math.max(0, Math.min(100, (scrollY / max) * 100)) : 100
  let current = toc.value[0]?.id || ''
  for (const item of toc.value) {
    const el = document.getElementById(item.id)
    if (!el || el.getBoundingClientRect().top > Math.max(150, window.innerHeight * 0.34)) break
    current = item.id
  }
  active.value = current
}
function toggle() {
  panel.value = ''
  focus.value = !focus.value
}
function escape(e: KeyboardEvent) {
  if (e.key === 'Escape' && !document.querySelector('[role=dialog]')) focus.value = false
}
function view() {
  if (post.value) api('/posts/' + id + '/view', { method: 'POST' }).catch(() => {})
}
watch(
  () => store.user?.id,
  () => nextTick(view),
)
onMounted(() => {
  scroll()
  view()
  window.addEventListener('scroll', scroll, { passive: true })
  window.addEventListener('resize', scroll)
  window.addEventListener('keydown', escape)
})
onBeforeUnmount(() => {
  window.removeEventListener('scroll', scroll)
  window.removeEventListener('resize', scroll)
  window.removeEventListener('keydown', escape)
})
</script>
<template>
  <div class="reader" :class="{ focused: focus }">
    <SiteHeader v-if="!focus" :active="1" reader />
    <header v-if="!focus" class="mobile-reader mobile-only">
      <NuxtLink to="/" aria-label="返回首页"><ChevronLeft :size="21" />{{ cat?.name || '论坛' }}</NuxtLink>
      <template v-if="post">
        <button class="icon-btn ml-auto" aria-label="文章目录" @click="panel = 'toc'">
          <List :size="19" />
        </button>
        <button class="icon-btn aa" aria-label="阅读设置" @click="panel = 'settings'">Aa</button>
        <PostMenu :post="post" reader @refresh="refresh()" @focus="toggle" />
      </template>
      <div class="progress" :style="{ width: progress + '%' }" />
    </header>
    <button v-else class="btn end-focus" @click="toggle"><Minimize2 :size="16" />退出专注</button>
    <main v-if="post && !error" class="paper-grid">
      <aside v-if="!focus" class="left-rail">
        <div class="sticky-side">
          <NuxtLink to="/" class="back"><ArrowLeft :size="19" />返回首页</NuxtLink>
          <hr />
          <h2><List :size="20" />文章目录</h2>
          <ReadingToc :toc="toc" :active="active" @jump="jump" />
          <hr />
          <h2><Settings2 :size="20" />阅读设置</h2>
          <ReaderTools :id="id" :focus="focus" @focus="toggle" />
          <img src="/art/cat.webp" class="cat" alt="" />
        </div>
      </aside>
      <article class="paper-content" :style="{ '--size': store.prefs.fontSize }">
        <div class="crumb desktop-only">
          <NuxtLink :to="'/categories/' + post.category"><BookOpen :size="19" />{{ cat?.name }}</NuxtLink>
          <template v-if="post.tags?.[0]"
            ><ChevronRight :size="14" />
            <NuxtLink class="tag truncate" :to="{ path: '/search', query: { tag: post.tags[0] } }">{{
              post.tags[0]
            }}</NuxtLink>
          </template>
          <span v-if="post.status !== 'public'" class="chip">{{ statusLabels[post.status] }}</span>
          <PostMenu :post="post" reader @refresh="refresh()" @focus="toggle" />
        </div>
        <h1 :class="{ hang: /^[《「【]/.test(post.title) }"><StoryTitle :title="post.title" /></h1>
        <div class="meta">
          <NuxtLink class="author" :to="'/user/' + post.authorId">
            <img :src="post.author.avatar" alt="" class="avatar" /><span class="truncate">{{
              post.author.displayName
            }}</span>
          </NuxtLink>
          <FollowButton v-model="post.following" :user-id="post.authorId" />
          <time :datetime="post.publishedAt || post.createdAt">{{
            store.age(post.publishedAt || post.createdAt)
          }}</time>
          <span class="views desktop-only"
            ><i /><Eye :size="16" />{{ post.views.toLocaleString('en-US') }} 次阅读</span
          >
        </div>
        <div v-if="post.game" class="game-card">
          <div class="flex gap-3 items-center flex-wrap">
            <Gamepad2 :size="21" /><b>{{ post.game.name }}</b
            ><span>{{ post.game.status }}</span>
            <span>{{ post.game.hours }} 小时</span>
            <span class="ml-auto flex items-center gap-1"
              ><Star :size="15" /> {{ post.game.score }} / 10</span
            >
          </div>
          <div class="flex flex-wrap gap-x-5 text-sm muted mt-2">
            <span>剧情 {{ post.game.story || '—' }}</span
            ><span>画面 {{ post.game.art || '—' }}</span> <span>音乐 {{ post.game.music || '—' }}</span
            ><span>玩法 {{ post.game.play || '—' }}</span>
          </div>
        </div>
        <MarkdownBody :value="output" />
        <div class="article-end">
          <button class="mobile-only pencil" @click="comments?.open(true)">
            <PenLine :size="15" />写评论…
          </button>
          <PostActions :post="post" reader @comments="comments?.open()" />
        </div>
        <div v-if="post.tags?.length" class="article-tags">
          <NuxtLink v-for="tag in post.tags" :key="tag" :to="{ path: '/search', query: { tag } }"
            ># {{ tag }}</NuxtLink
          >
        </div>
      </article>
      <div class="right-rail"><ReaderComments ref="comments" :post="post" /></div>
      <BaseDialog v-if="panel" :title="panel === 'toc' ? '文章目录' : '阅读设置'" @close="panel = ''">
        <ReadingToc v-if="panel === 'toc'" :toc="toc" :active="active" @jump="jump" />
        <ReaderTools v-else :id="id" :focus="focus" @focus="toggle" />
      </BaseDialog>
    </main>
    <main v-else class="empty-state mt-16">
      <img src="/art/cat.webp" alt="" width="160" />
      <h1>暂时无法阅读这篇文章</h1>
      <p>文章可能已移除，或仅对指定读者开放。</p>
      <button v-if="!store.user" class="btn warm" @click="store.auth = 'login'">登录后查看</button>
      <NuxtLink to="/" class="action">返回首页</NuxtLink>
    </main>
  </div>
</template>
<style scoped>
.reader {
  min-height: 100dvh;
  background: var(--bg);
}
.paper-grid {
  width: min(1396px, 100% - 76px);
  margin: 35px auto 62px;
  display: grid;
  grid-template-columns: 193px minmax(0, 1fr) 327px;
  column-gap: 43px;
  align-items: start;
}
.left-rail,
.right-rail {
  min-height: calc(100dvh - 165px);
  position: relative;
  min-width: 0;
}
.left-rail {
  padding-right: 35px;
  border-right: 1px solid var(--axis);
  align-self: stretch;
}
.sticky-side {
  position: sticky;
  top: 32px;
}
.right-rail {
  padding: 0 10px 0 36px;
  border-left: 1px solid var(--axis);
}
.back,
.left-rail h2 {
  display: flex;
  align-items: center;
  gap: 10px;
}
.back {
  font-size: 15.5px;
  font-weight: 500;
  height: 22px;
  width: fit-content;
}
.left-rail h2 {
  font: 700 17.5px/25px var(--serif);
  margin-bottom: 22px;
}
.left-rail hr {
  margin: 28px 0 26px;
  border-color: var(--axis);
}
.left-rail :deep(.toc) + hr {
  margin-top: 25px;
}
.left-rail :deep(.toc) {
  margin-top: -5px;
}
.left-rail .cat {
  width: 177px;
  max-width: none;
  margin: clamp(32px, 11.6dvh, 123px) 0 0 -10px;
}
[data-theme='dark'] .cat {
  opacity: 0.8;
}
.paper-content {
  min-width: 0;
}
.crumb {
  display: flex;
  align-items: center;
  gap: 13px;
  height: 22px;
  color: var(--mute);
  font: 400 15px var(--latin);
}
.crumb a:first-child {
  display: flex;
  gap: 10px;
  align-items: center;
  font: 500 15.4px var(--sans);
  color: var(--reading-accent);
  white-space: nowrap;
}
.crumb :deep(.more) {
  margin-left: auto;
  margin-right: -7px;
}
h1 {
  font: 700 35.4px/1.44 var(--serif);
  margin: 11px 0 16px;
  overflow-wrap: anywhere;
  text-wrap: balance;
}
h1.hang {
  text-indent: -0.45em;
}
.meta {
  display: flex;
  align-items: center;
  gap: 16px;
  height: 34px;
  color: var(--mute);
  font-size: 14px;
  margin-bottom: 24px;
}
.author {
  display: flex;
  align-items: center;
  gap: 13px;
  font-size: 16px;
  font-weight: 500;
  min-width: 0;
  --d: 34px;
  color: var(--ink);
}
.meta time {
  margin-left: 6px;
  white-space: nowrap;
}
.views {
  display: flex;
  align-items: center;
  gap: 8px;
  white-space: nowrap;
}
.views i {
  width: 3px;
  height: 3px;
  margin: 0 8px 0 4px;
  background: var(--muter);
  border-radius: 50%;
}
.game-card {
  padding: 18px 20px;
  margin-bottom: 20px;
  background: var(--spoiler);
  border-radius: 10px;
}
.paper-content :deep(.prose) {
  --base: calc(var(--size) * 1px + 0.4px);
}
@media (min-width: 741px) {
  .paper-content :deep(.prose > .picture:first-child + h2) {
    margin-top: 0.84em;
  }
}
.article-end {
  display: flex;
  align-items: center;
  margin-top: 24px;
}
.article-tags {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
  font-size: 14px;
  color: var(--mute);
  margin-top: 30px;
  margin-bottom: 12px;
}
.focused .left-rail,
.focused .right-rail,
.focused .crumb {
  display: none;
}
.focused .paper-grid {
  display: block;
  max-width: 790px;
  margin-top: 75px;
}
.end-focus {
  position: fixed;
  top: 16px;
  right: 20px;
  z-index: 20;
  box-shadow: var(--shadow);
}
@media (max-width: 1430px) {
  .paper-grid {
    width: calc(100% - 76px);
    grid-template-columns: 181px minmax(0, 1fr) 300px;
    gap: 31px;
  }
  .left-rail {
    padding-right: 23px;
  }
  .right-rail {
    padding: 0 0 0 25px;
  }
  h1 {
    font-size: clamp(28px, 2.47vw, 35px);
  }
}
@media (max-width: 1180px) {
  .paper-grid {
    grid-template-columns: 182px minmax(0, 1fr);
    max-width: 1024px;
  }
  .right-rail {
    grid-column: 2;
    border: 0;
    border-top: 1px solid var(--axis);
    padding: 30px 0;
    min-height: 0;
  }
  .left-rail {
    grid-row: 1 / 3;
  }
  h1 {
    font-size: 31px;
  }
}
@media (max-width: 900px) {
  .paper-grid {
    width: calc(100% - 44px);
    gap: 20px;
  }
  .meta {
    gap: 10px;
  }
  .views i {
    display: none;
  }
}
@media (max-width: 740px) {
  .left-rail,
  .right-rail {
    display: none;
  }
  .mobile-reader {
    position: sticky;
    top: 0;
    z-index: 20;
    background: var(--bg);
    height: 60px;
    border-bottom: 1px solid var(--line);
    align-items: center;
    padding: 0 9px 0 15px;
    gap: 12px;
  }
  .mobile-reader a {
    display: flex;
    align-items: center;
    gap: 12px;
    font-size: 15.5px;
    font-weight: 500;
  }
  .aa {
    font: 500 18px var(--serif);
  }
  .progress {
    position: absolute;
    height: 2px;
    left: 0;
    bottom: -1px;
    background: var(--reading-accent);
  }
  .paper-grid {
    width: calc(100% - 38px);
    display: block;
    margin: 24px auto calc(var(--bottom) + 32px);
  }
  h1 {
    font-size: clamp(22px, 5.92vw, 29px);
    line-height: 1.44;
    margin: 0 0 17px;
  }
  .paper-content :deep(.seg-break) {
    display: block;
  }
  .paper-content :deep(.seg-vertical) {
    display: none;
  }
  .meta {
    height: 29px;
    gap: 10px;
    margin-bottom: 21px;
  }
  .author {
    --d: 28px;
    font-size: 14px;
    gap: 10px;
  }
  .meta time {
    font-size: 12.5px;
    margin-left: 7px;
  }
  .meta :deep(.follow) {
    order: 2;
    margin-left: auto;
    min-width: 65px;
  }
  .paper-content :deep(.prose) {
    --base: calc(var(--size) * 1px - 1.6px);
  }
  .article-end {
    position: fixed;
    bottom: 0;
    left: 0;
    right: 0;
    height: var(--bottom);
    padding: 0 19px env(safe-area-inset-bottom) 16px;
    background: var(--paper);
    border-top: 1px solid var(--line);
    gap: 19px;
    z-index: 15;
  }
  .pencil {
    width: min(35vw, 145px);
    padding: 0 12px;
    height: 37px;
    gap: 8px;
    align-items: center;
    color: var(--mute);
    background: var(--soft);
    font-size: 14px;
    border-radius: 20px;
  }
  .focused .article-end {
    display: none;
  }
}
@media (max-width: 365px) {
  .article-end {
    gap: 10px;
    padding-inline: 12px;
  }
  .pencil {
    width: 29vw;
    padding: 0 6px;
    justify-content: center;
  }
  .pencil svg {
    display: none;
  }
}
</style>
