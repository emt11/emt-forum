<script setup lang="ts">
import { Search } from '@lucide/vue'
const route = useRoute()
const term = computed(() => String(route.query.q || '').trim())
const tag = computed(() => String(route.query.tag || '').trim())
const store = useForumStore()
const find = ref(term.value)
watch(term, v => {
  find.value = v
})
function submit() {
  if (find.value.trim()) navigateTo({ path: '/search', query: { q: find.value.trim() } })
}
useSeoMeta({ title: () => (tag.value ? '#' + tag.value : '搜索 · ' + term.value) })
</script>
<template>
  <SiteHeader />
  <main class="page-wrap">
    <form class="searchbar" @submit.prevent="submit">
      <input
        v-model="find"
        class="control"
        type="search"
        maxlength="120"
        placeholder="搜索帖子、笔记或用户"
        aria-label="搜索内容"
      />
      <button type="submit" class="btn primary"><Search :size="16" />搜索</button>
    </form>
    <h1 class="page-title">{{ tag ? '# ' + tag : '搜索结果' }}</h1>
    <div class="results">
      <PostFeed :q="term" :tag="tag" />
      <aside v-if="term" class="panel p-6">
        <h2 class="text-lg mb-5">相关用户</h2>
        <PersonList :q="term" compact />
      </aside>
      <aside v-else class="panel p-6">
        <h2 class="text-lg mb-5">分区</h2>
        <div class="flex flex-wrap gap-3">
          <NuxtLink
            v-for="c in store.categories"
            :key="c.slug"
            class="chip"
            :data-color="c.color"
            :to="'/categories/' + c.slug"
            >{{ c.name }}</NuxtLink
          >
        </div>
      </aside>
    </div>
  </main>
</template>
<style scoped>
.searchbar {
  display: flex;
  gap: 12px;
  margin-bottom: 28px;
  max-width: 640px;
}
.results {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  align-items: start;
  gap: 22px;
}
@media (max-width: 1000px) {
  .results {
    display: flex;
    flex-direction: column-reverse;
  }
  .results > * {
    width: 100%;
  }
  .results aside {
    max-height: 256px;
    overflow: auto;
  }
}
</style>
