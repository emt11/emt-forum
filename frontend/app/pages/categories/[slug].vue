<script setup lang="ts">
import { PenLine } from '@lucide/vue'
const route = useRoute()
const store = useForumStore()
const cat = computed(() => store.category(String(route.params.slug)))
const art: Record<string, string> = {
  games: 'ride',
  notes: 'desk',
  life: 'classroom',
  tech: 'alley',
  galgame: 'ride',
}
useSeoMeta({ title: () => cat.value?.name, description: () => cat.value?.description })
</script>
<template>
  <SiteHeader :active="1" />
  <main v-if="cat" class="page-wrap">
    <ArtHeading :title="cat.name" :subtitle="cat.description" :image="art[cat.slug]" back="/categories">
      <NuxtLink
        v-if="!cat.adminOnly || store.admin"
        class="btn soft small"
        :to="{
          path: '/editor',
          query: { category: cat.slug, topicPath: route.query.topicPath, tag: route.query.tag },
        }"
      >
        <PenLine :size="15" />在此分区发帖
      </NuxtLink>
    </ArtHeading>
    <BrowsePosts :key="cat.slug" :category="cat.slug" />
  </main>
  <main v-else class="page-wrap panel empty-state">
    该分区不存在<NuxtLink class="btn soft" to="/categories">返回分区</NuxtLink>
  </main>
</template>
