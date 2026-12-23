<script setup lang="ts">
import { Settings2 } from '@lucide/vue'
useSeoMeta({ title: '账号设置', robots: 'noindex' })
</script>
<template>
  <SiteHeader />
  <main class="page-wrap" style="max-width: 930px">
    <h1 class="page-title"><Settings2 />账号设置</h1>
    <MemberGate><AccountPanel /></MemberGate>
  </main>
</template>
