<script setup lang="ts">
const route = useRoute()
useSeoMeta({ description: 'EMT Forum · 记录学习笔记，分享游戏体验，和同好聊聊日常。' })
const sort = computed(() =>
  ['hot', 'latest', 'featured'].includes(String(route.query.sort)) ? String(route.query.sort) : '',
)
</script>
<template>
  <div class="home">
    <SiteHeader />
    <SceneHero />
    <main class="board">
      <PostFeed home :initial-sort="sort" />
      <HomeSide />
    </main>
  </div>
</template>
<style scoped>
.board {
  position: relative;
  width: min(1280px, 100% - var(--rail) * 2);
  margin: 0 auto 42px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) clamp(300px, 28%, 358px);
  gap: 22px;
  align-items: start;
}
@media (max-width: 1200px) {
  .board {
    width: calc(100% - 56px);
    gap: 18px;
  }
}
@media (max-width: 980px) {
  .board {
    grid-template-columns: 1fr;
    width: calc(100% - 38px);
  }
}
@media (max-width: 740px) {
  .board {
    width: 100%;
    margin: 0 auto var(--bottom);
  }
  .board :deep(.feed-panel) {
    border: 0;
    border-radius: 0;
    box-shadow: none;
  }
}
</style>
