<script setup lang="ts">
import { UsersRound } from '@lucide/vue'
const people = ref(false)
useSeoMeta({ title: '关注', robots: 'noindex' })
</script>
<template>
  <SiteHeader />
  <main class="page-wrap" style="max-width: 1030px">
    <h1 class="page-title">
      <UsersRound :size="25" />我的关注
      <div class="segmented ml-auto">
        <button :class="{ active: !people }" @click="people = false">文章</button
        ><button :class="{ active: people }" @click="people = true">关注列表</button>
      </div>
    </h1>
    <MemberGate title="登录后查看关注的作者和新文章">
      <div v-if="people" class="panel p-5"><PersonList scope="following" /></div>
      <PostFeed v-else scope="following" initial-sort="latest" />
    </MemberGate>
  </main>
</template>
