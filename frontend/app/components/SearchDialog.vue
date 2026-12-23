<script setup lang="ts">
import { Search, ArrowUpRight, TrendingUp, Tags } from '@lucide/vue'
import type { Models } from '~/types/forum'
const store = useForumStore()
const { api } = useApi()
const route = useRoute()
const term = ref(String(route.query.q || ''))
const topics = ref<Models['Topic'][]>([])
const tags = ref<Models['CatalogEntry'][]>([])
onMounted(async () => {
  try {
    const [home, catalog] = await Promise.all([
      api<Models['Home']>('/home'),
      api<Models['Catalog']>('/catalog'),
    ])
    topics.value = home.trending
    tags.value = catalog.tags.slice(0, 8)
  } catch {
    /* Search remains available offline. */
  }
})
function submit() {
  if (!term.value.trim()) return
  store.searchOpen = false
  const text = term.value.trim()
  navigateTo({
    path: '/search',
    query: text.startsWith('#') ? { tag: text.slice(1).trim() || undefined } : { q: text },
  })
}
</script>
<template>
  <BaseDialog title="搜索论坛" :width="600" @close="store.searchOpen = false">
    <form class="flex gap-2" @submit.prevent="submit">
      <input
        v-model="term"
        autofocus
        class="control"
        aria-label="搜索内容"
        placeholder="搜索帖子、笔记、用户或 #标签"
        maxlength="120"
        required
      />
      <button type="submit" class="btn primary"><Search :size="17" />搜索</button>
    </form>
    <div class="flex items-center justify-between mt-6 mb-3">
      <h3 class="flex items-center gap-2 font-medium"><Tags :size="17" class="accent" />标签</h3>
      <NuxtLink class="action" to="/search" @click="store.searchOpen = false"
        >浏览全部分类与标签<ArrowUpRight :size="15"
      /></NuxtLink>
    </div>
    <div class="quick-tags flex flex-wrap gap-2">
      <NuxtLink
        v-for="t in tags"
        :key="t.name"
        class="chip"
        :to="{ path: '/search', query: { tag: t.name } }"
        @click="store.searchOpen = false"
        >#{{ t.name }}</NuxtLink
      >
    </div>
    <h3 v-if="topics.length" class="flex gap-2 items-center mt-7 mb-2">
      <TrendingUp :size="18" class="accent" />本周热议
    </h3>
    <NuxtLink
      v-for="t in topics"
      :key="t.id"
      :to="'/post/' + t.id"
      class="flex items-center justify-between py-2.5 text-sm"
      @click="store.searchOpen = false"
    >
      <span class="truncate">{{ t.title }}</span><ArrowUpRight class="muted" :size="16" />
    </NuxtLink>
  </BaseDialog>
</template>
<style scoped>
.quick-tags .chip {
  white-space: normal;
  overflow-wrap: anywhere;
  max-width: 100%;
  height: auto;
  padding: 5px 8px;
}
</style>
