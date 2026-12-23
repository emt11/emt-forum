<script setup lang="ts">
import { Shield } from '@lucide/vue'
const store = useForumStore()
useSeoMeta({ title: '管理论坛', robots: 'noindex,nofollow' })
</script>
<template>
  <SiteHeader />
  <main class="page-wrap" style="max-width: 930px">
    <h1 class="page-title"><Shield />管理论坛</h1>
    <MemberGate>
      <AdminPanel v-if="store.admin" />
      <div v-else class="panel empty-state">
        仅管理员可访问<NuxtLink to="/" class="btn">返回首页</NuxtLink>
      </div>
    </MemberGate>
  </main>
</template>
