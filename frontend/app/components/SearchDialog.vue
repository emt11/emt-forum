<script setup lang="ts">
import { Search, ArrowUpRight, TrendingUp } from '@lucide/vue'
import type { Models } from '~/types/forum'
const store = useForumStore()
const { api } = useApi()
const route = useRoute()
const term = ref(String(route.query.q || ''))
const topics = ref<Models['Topic'][]>([])
onMounted(async () => {
  try {
    topics.value = (await api<Models['Home']>('/home')).trending
  } catch {
    /* Search remains available offline. */
  }
})
function submit() {
  if (!term.value.trim()) return
  store.searchOpen = false
  navigateTo({ path: '/search', query: { q: term.value.trim() } })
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
        placeholder="搜索帖子、笔记或用户"
        maxlength="120"
        required
      />
      <button type="submit" class="btn primary"><Search :size="17" />搜索</button>
    </form>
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
