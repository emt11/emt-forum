<script setup lang="ts">
import type { NuxtError } from '#app'
defineProps<{ error: NuxtError }>()
</script>
<template>
  <main class="empty-state mx-auto max-w-lg mt-24">
    <img src="/art/cat.webp" alt="" width="155" />
    <h1>{{ error.statusCode === 404 ? '这里没有可阅读的内容' : '页面暂时无法打开' }}</h1>
    <p>{{ error.statusCode === 404 ? '文章可能已移除，或仅对指定读者开放。' : '请稍后重新加载。' }}</p>
    <button class="btn primary" @click="clearError({ redirect: '/' })">返回首页</button>
  </main>
</template>
