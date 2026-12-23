<script setup lang="ts">
import { CheckCheck, Bell } from '@lucide/vue'
import type { Models } from '~/types/forum'
const store = useForumStore()
const { api } = useApi()
const { data, error, refresh } = await useAsyncData(
  'messages-' + store.user?.id,
  () => api<Models['Notification'][]>('/notifications'),
  { deep: true },
)
async function read() {
  try {
    await api('/notifications/read', { method: 'POST' })
    store.unread = 0
    data.value?.forEach(n => (n.seen = true))
  } catch (err) {
    store.notify(errorText(err))
  }
}
</script>
<template>
  <h1 class="page-title">
    <Bell :size="24" />消息通知
    <button class="action ml-auto" :disabled="!store.unread" @click="read">
      <CheckCheck :size="16" />全部已读
    </button>
  </h1>
  <div class="panel messages">
    <button v-if="error" class="action" @click="refresh()">加载失败，点击重试</button>
    <p v-if="!error && !data?.length" class="empty-state">还没有收到消息</p>
    <NuxtLink
      v-for="n in data"
      :key="n.id"
      :to="n.postId ? '/post/' + n.postId : '/user/' + n.actorId"
      class="message"
    >
      <img :src="n.actor.avatar" class="avatar" alt="" />
      <span
        ><b>{{ n.actor.displayName }}</b> {{ n.message }}</span
      >
      <time>{{ store.age(n.createdAt) }}</time><i :class="{ new: !n.seen }" />
    </NuxtLink>
  </div>
</template>
<style scoped>
.messages {
  padding: 0 24px;
}
.message {
  display: flex;
  align-items: center;
  gap: 14px;
  font-size: 15px;
  padding: 21px 0;
}
.message + .message {
  border-top: 1px solid var(--line);
}
.message b {
  color: var(--ink);
  font-weight: 600;
  margin-right: 4px;
}
.message time {
  font-size: 13px;
  color: var(--mute);
  white-space: nowrap;
  margin-left: auto;
}
.message i {
  height: 8px;
  width: 8px;
  border-radius: 50%;
  flex: none;
}
.new {
  background: var(--rise);
}
@media (max-width: 600px) {
  .messages {
    padding: 0 14px;
  }
  .message {
    gap: 8px;
    font-size: 14px;
  }
}
</style>
