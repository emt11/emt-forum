<script setup lang="ts">
import {
  BookMarked,
  Clock3,
  Star,
  NotebookText,
  FilePenLine,
  LockKeyhole,
  Users,
  Inbox,
  Gamepad2,
  Upload,
  Search,
  X,
  FolderOpen,
} from '@lucide/vue'
const route = useRoute()
const store = useForumStore()
const sections = [
  { scope: 'notes', name: '公共文库', icon: BookMarked },
  { scope: 'mine', name: '我的文档', icon: NotebookText },
  { scope: 'drafts', name: '草稿箱', icon: FilePenLine },
  { scope: 'private', name: '私密笔记', icon: LockKeyhole },
  { scope: 'shared', name: '我分享的', icon: Users },
  { scope: 'inbox', name: '与我分享', icon: Inbox },
  { scope: 'mygames', name: '游戏记录', icon: Gamepad2 },
  { scope: 'bookmarks', name: '我的收藏', icon: Star },
  { scope: 'history', name: '浏览历史', icon: Clock3 },
]
const current = computed(() => sections.find(s => s.scope === route.query.scope) || sections[0]!)
const scope = computed(() => current.value.scope)
const hasFolder = computed(() => !['history', 'inbox', 'notes'].includes(scope.value))
const q = ref('')
const term = ref('')
const folder = ref('')
const currentFolder = ref('')
function search() {
  term.value = q.value.trim()
  currentFolder.value = folder.value.trim()
}
function clear() {
  q.value = ''
  folder.value = ''
  search()
}
watch(scope, clear)
useSeoMeta({ title: () => current.value.name, robots: 'noindex' })
</script>
<template>
  <SiteHeader />
  <main class="page-wrap shelves">
    <aside class="panel books">
      <h1>文库</h1>
      <nav aria-label="文库分类">
        <NuxtLink
          v-for="s in sections"
          :key="s.scope"
          :class="{ active: s.scope === scope }"
          :to="{ path: '/library', query: s.scope === 'notes' ? {} : { scope: s.scope } }"
        >
          <component :is="s.icon" :size="18" />{{ s.name }}
        </NuxtLink>
      </nav>
      <NuxtLink class="btn soft w-full mt-5 desktop-only" to="/editor?import=1"
        ><Upload :size="17" />导入 MD</NuxtLink
      >
    </aside>
    <div class="min-w-0">
      <ArtHeading
        v-if="scope === 'notes'"
        title="公共文库"
        subtitle="收录公开的学习笔记、技术文章与攻略。"
        image="desk"
      />
      <h1 v-else class="page-title"><component :is="current.icon" />{{ current.name }}</h1>
      <template v-if="scope === 'notes' || store.user">
        <form class="find" @submit.prevent="search">
          <input
            v-model="q"
            class="control"
            placeholder="在这里搜索标题、正文或标签"
            type="search"
            maxlength="120"
            aria-label="文库搜索"
          />
          <label v-if="hasFolder" class="folder"
            ><FolderOpen :size="16" /><input
              v-model="folder"
              class="control"
              placeholder="文件夹名"
              aria-label="文件夹名"
              maxlength="60"
          /></label>
          <button class="btn primary" type="submit" aria-label="搜索文库"><Search :size="17" /></button>
          <button
            v-if="term || currentFolder"
            class="icon-btn"
            type="button"
            aria-label="重置"
            @click="clear"
          >
            <X :size="17" />
          </button>
        </form>
        <BrowsePosts inline :key="scope" :scope="scope" :q="term" :folder="currentFolder" />
      </template>
      <MemberGate v-else :title="'登录后查看' + current.name" />
    </div>
  </main>
</template>
<style scoped>
.shelves {
  display: grid;
  grid-template-columns: 225px minmax(0, 1fr);
  gap: 26px;
  align-items: start;
}
.books {
  padding: 23px 17px;
  position: sticky;
  top: 20px;
}
.books h1 {
  font-size: 22px;
  padding: 0 13px 18px;
}
.books nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.books nav a {
  display: flex;
  gap: 11px;
  align-items: center;
  height: 45px;
  padding: 0 14px;
  border-radius: 8px;
  font-size: 15px;
  white-space: nowrap;
}
.books nav a.active {
  color: var(--prime);
  background: var(--focus);
  font-weight: 600;
}
.find {
  display: flex;
  gap: 10px;
  align-items: center;
  margin-bottom: 18px;
}
.folder {
  display: flex;
  flex: 0 0 min(30%, 195px);
  min-width: 0;
  position: relative;
}
.folder svg {
  position: absolute;
  top: 13px;
  left: 11px;
  color: var(--mute);
}
.folder input {
  padding-left: 34px;
}
@media (max-width: 1050px) {
  .shelves {
    display: flex;
    flex-direction: column;
    gap: 22px;
  }
  .shelves > * {
    width: 100%;
  }
  .books {
    padding: 6px;
    position: static;
  }
  .books h1 {
    display: none;
  }
  .books nav {
    flex-direction: row;
    overflow-x: auto;
    scrollbar-width: thin;
  }
  .books nav a {
    height: 39px;
    font-size: 14px;
    padding: 0 10px;
    gap: 6px;
  }
}
@media (max-width: 600px) {
  .find {
    gap: 6px;
  }
  .find .btn {
    min-height: 42px;
    padding: 0 11px;
  }
  .find input {
    font-size: 14px;
  }
  .folder svg {
    display: none;
  }
  .folder input {
    padding-left: 10px;
  }
  .shelves :deep(.feed-panel) {
    margin-inline: -10px;
  }
}
</style>
