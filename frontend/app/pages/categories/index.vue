<script setup lang="ts">
import {
  BookOpen,
  Gamepad2,
  Coffee,
  Code2,
  MessagesSquare,
  Map,
  Bell,
  Sparkles,
  ArrowUpRight,
} from '@lucide/vue'
const store = useForumStore()
const icons = {
  notes: BookOpen,
  games: Gamepad2,
  life: Coffee,
  tech: Code2,
  galgame: Sparkles,
  guides: Map,
  news: Bell,
} as Record<string, typeof BookOpen>
const { api } = useApi()
const { data } = await useAsyncData('category-counts', () => api<typeof store.categories>('/categories'))
useSeoMeta({ title: '分区' })
</script>
<template>
  <SiteHeader />
  <main class="page-wrap">
    <ArtHeading title="论坛分区" subtitle="按话题浏览文章与讨论。" />
    <div class="category-grid">
      <NuxtLink
        v-for="c in data || store.categories"
        :key="c.slug"
        :to="'/categories/' + c.slug"
        class="category-card panel"
      >
        <div class="flex items-center gap-4">
          <span class="chip" :data-color="c.color"
            ><component :is="icons[c.slug] || MessagesSquare" :size="22"
          /></span>
          <h2>{{ c.name }}</h2>
          <ArrowUpRight class="muted ml-auto" :size="18" />
        </div>
        <p>{{ c.description }}</p>
        <div class="hint">{{ c.count || 0 }} 篇文章 {{ c.adminOnly ? ' · 仅管理员发帖' : '' }}</div>
      </NuxtLink>
    </div>
  </main>
</template>
<style scoped>
.category-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 20px;
}
.category-card {
  padding: 22px 25px;
  display: flex;
  flex-direction: column;
  gap: 13px;
}
.category-card:hover {
  border-color: var(--accent);
}
.category-card h2 {
  font-size: 19px;
}
.category-card p {
  font-size: 15px;
  flex: 1;
  color: var(--txt);
  line-height: 1.7;
}
.chip {
  min-width: 41px;
  height: 41px;
  border-radius: 11px;
  justify-content: center;
}
@media (max-width: 990px) {
  .category-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 600px) {
  .category-grid {
    grid-template-columns: 1fr;
    gap: 12px;
  }
  .category-card {
    padding: 17px 19px;
    gap: 8px;
  }
}
</style>
