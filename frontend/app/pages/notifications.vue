<script setup lang="ts">
useSeoMeta({ title: '消息通知', robots: 'noindex' })
</script>
<template>
  <SiteHeader />
  <main class="page-wrap" style="max-width: 850px">
    <MemberGate title="登录后查看消息"><MessageList /></MemberGate>
  </main>
</template>
