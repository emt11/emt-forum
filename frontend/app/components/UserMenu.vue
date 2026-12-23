<script setup lang="ts">
import { DropdownMenuItem as Item } from 'reka-ui'
import {
  Images,
  UserRound,
  Settings,
  LogOut,
  Shield,
  Clock3,
  Bookmark,
  NotebookPen,
  UserRoundPlus,
  SquarePen,
  FileUp,
} from '@lucide/vue'
defineProps<{ editor?: boolean }>()
const store = useForumStore()
const { api } = useApi()
async function logout() {
  try {
    await api('/logout', { method: 'POST' })
    window.location.assign('/')
  } catch (e) {
    store.notify(errorText(e))
  }
}
</script>
<template>
  <DropMenu>
    <template #trigger>
      <button class="profile-trigger" :aria-label="store.user ? '个人菜单' : '登录或注册'">
        <img :src="store.user?.avatar || '/art/avatar-0.webp'" class="avatar" alt="" />
      </button>
    </template>
    <template v-if="store.user">
      <Item as-child>
        <NuxtLink :to="'/user/' + store.user.id">
          <img :src="store.user.avatar" alt="" class="avatar" style="--d: 30px" />
          <span class="flex flex-col max-w-44 truncate"
            ><strong class="truncate">{{ store.user.displayName }}</strong
            ><small class="muted truncate">@{{ store.user.username }}</small></span
          >
        </NuxtLink>
      </Item>
      <hr />
      <Item as-child
        ><NuxtLink to="/library?scope=mine"><NotebookPen :size="16" />我的文档</NuxtLink></Item
      >
      <Item as-child
        ><NuxtLink to="/library?scope=bookmarks"><Bookmark :size="16" />我的收藏</NuxtLink></Item
      >
      <Item as-child
        ><NuxtLink to="/library?scope=history"><Clock3 :size="16" />浏览历史</NuxtLink></Item
      >
      <Item as-child
        ><NuxtLink to="/settings"><Settings :size="16" />账号设置</NuxtLink></Item
      >
      <Item v-if="store.admin" as-child
        ><NuxtLink to="/admin"><Shield :size="16" />管理论坛</NuxtLink></Item
      >
    </template>
    <template v-else>
      <Item @select="store.auth = 'login'"><UserRound :size="16" />登录</Item>
      <Item @select="store.auth = 'register'"><UserRoundPlus :size="16" />注册账号</Item>
    </template>
    <template v-if="!editor">
      <hr />
      <Item as-child
        ><NuxtLink to="/editor"><SquarePen :size="16" />写文章</NuxtLink></Item
      >
      <Item as-child
        ><NuxtLink to="/editor?import=1"><FileUp :size="16" />导入 MD</NuxtLink></Item
      >
    </template>
    <Item @select="store.backgroundOpen = true"><Images :size="16" />背景设置</Item>
    <Item v-if="store.user" class="danger" @select="logout"><LogOut :size="16" />退出登录</Item>
  </DropMenu>
</template>
<style scoped>
.profile-trigger {
  display: flex;
  flex-shrink: 0;
  --d: 37px;
  border-radius: 50%;
}
.profile-trigger:hover {
  box-shadow: 0 0 0 3px var(--focus);
}
@media (max-width: 740px) {
  .profile-trigger {
    --d: 31px;
  }
}
</style>
