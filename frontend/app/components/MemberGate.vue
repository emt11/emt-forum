<script setup lang="ts">
const store = useForumStore()
defineProps<{ title?: string }>()
</script>
<template>
  <slot v-if="store.user" />
  <section v-else class="panel empty-state">
    <img src="/art/cat.webp" alt="" width="145" />
    <h2>{{ title || '登录后查看' }}</h2>
    <div class="flex gap-3">
      <button class="btn primary" @click="store.auth = 'login'">登录</button>
      <button class="btn" @click="store.auth = 'register'">注册账号</button>
    </div>
  </section>
</template>
