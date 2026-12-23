<script setup lang="ts">
import { Bell, Search, Moon, Sun, PenLine, House, LayoutGrid, Plus, BookMarked, UserRound } from '@lucide/vue'
const props = defineProps<{ active?: number; reader?: boolean; preview?: boolean }>()
const store = useForumStore()
const route = useRoute()
const nav = [
  { label: '首页', href: '/', icon: House },
  { label: '分区', href: '/categories', icon: LayoutGrid },
  { label: '文库', href: '/library', icon: BookMarked },
  { label: '关注', href: '/following', icon: UserRound },
]
const dark = computed(() => (props.reader ? store.paper === 'dark' : store.dark))
const selected = computed(() => props.active ?? nav.findIndex(n => n.href === route.path))
function openMobileProfile() {
  if (store.requireUser()) navigateTo('/settings')
}
function notifications() {
  if (store.requireUser()) navigateTo('/notifications')
}
function search() {
  store.searchOpen = true
}
</script>
<template>
  <header class="site-header" :class="{ 'reading-header': reader, 'preview-header': preview }">
    <div class="shell">
      <BrandMark />
      <nav aria-label="主导航" class="site-nav tabs">
        <NuxtLink v-for="(n, i) in nav" :key="n.href" :to="n.href" :class="{ active: i === selected }">{{
          n.label
        }}</NuxtLink>
      </nav>
      <button type="button" class="search-trigger" aria-label="搜索" @click="search">
        <Search :size="18" /><span>搜索帖子、笔记或用户</span><kbd>/</kbd>
      </button>
      <div class="header-tools">
        <button
          class="icon-btn"
          :aria-label="dark ? '切换日间模式' : '切换夜间模式'"
          @click="store.switchTheme"
        >
          <Sun v-if="dark" :size="22" /><Moon v-else :size="22" />
        </button>
        <button class="icon-btn relative" aria-label="消息通知" @click="notifications">
          <Bell :size="21" /><span v-if="store.unread" class="dot" :title="store.unread + ' 条未读'" />
        </button>
        <UserMenu />
        <NuxtLink class="btn primary write" to="/editor"><PenLine :size="17" />写帖子</NuxtLink>
      </div>
    </div>
  </header>
  <nav v-if="!reader && !preview" class="dock mobile-only" aria-label="移动导航">
    <NuxtLink to="/" :class="{ active: selected === 0 }"><House />首页</NuxtLink>
    <NuxtLink to="/categories" :class="{ active: selected === 1 }"><LayoutGrid />分区</NuxtLink>
    <NuxtLink to="/editor" aria-label="写帖子"
      ><span class="plus"><Plus :size="24" /></span
    ></NuxtLink>
    <NuxtLink to="/library" :class="{ active: selected === 2 }"><BookMarked />文库</NuxtLink>
    <button :class="{ active: route.path === '/settings' }" @click="openMobileProfile">
      <UserRound />我的
    </button>
  </nav>
</template>
<style scoped>
.site-header {
  height: var(--hdr);
  background: var(--nav);
  position: relative;
  z-index: 20;
}
.reading-header {
  border-bottom: 1px solid var(--axis);
}
.shell {
  width: min(1328px, 100% - var(--rail) * 2);
  margin: auto;
  height: 100%;
  display: flex;
  align-items: center;
}
.site-nav {
  margin: 0 auto 0 clamp(26px, 3.2vw, 50px);
  height: 100%;
  gap: clamp(24px, 3.125vw, 48px);
  border-bottom: 0;
}
.site-nav a {
  width: 36px;
  justify-content: center;
  font-size: 16.7px;
}
.site-nav a.active:after {
  bottom: 0;
}
.search-trigger {
  margin-left: 20px;
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 14px;
  color: var(--mute);
  height: 38px;
  padding: 0 15px 0 13px;
  border-radius: 20px;
  background: var(--soft);
  width: clamp(210px, 22vw, 324px);
}
.search-trigger kbd {
  margin-left: auto;
  background: var(--nav);
  border: 1px solid var(--axis);
  width: 22px;
  height: 22px;
  line-height: 20px;
  border-radius: 5px;
  font-family: var(--mono);
  font-size: 13.5px;
}
.header-tools {
  display: flex;
  align-items: center;
  gap: 19px;
  margin-left: 26px;
}
.header-tools :deep(.profile-trigger) {
  margin-left: 3px;
}
.write {
  width: 118px;
  margin-left: 9px;
}
.dot {
  position: absolute;
  top: 4px;
  right: 5px;
  width: 10px;
  height: 10px;
  border-radius: 100%;
  background: #e87b63;
  border: 1.5px solid var(--nav);
}
@media (max-width: 1200px) {
  .shell {
    width: calc(100% - 56px);
  }
  .site-nav {
    gap: 24px;
    margin-left: 34px;
  }
  .header-tools {
    margin-left: 16px;
    gap: 14px;
  }
  .write {
    width: 100px;
    margin-left: 0;
  }
}
@media (max-width: 1030px) {
  .search-trigger {
    background: transparent;
    color: var(--txt);
    width: 34px;
    justify-content: center;
    padding: 0;
  }
  .search-trigger :is(kbd, span) {
    display: none;
  }
  .header-tools {
    gap: 9px;
    margin-left: 9px;
  }
  .site-nav {
    gap: 20px;
    margin-left: 26px;
  }
}
@media (max-width: 855px) {
  .write {
    display: none;
  }
  .shell {
    width: calc(100% - 36px);
  }
}
@media (max-width: 740px) {
  .site-header {
    height: var(--hdr);
  }
  .reading-header,
  .site-nav {
    display: none;
  }
  .shell {
    width: calc(100% - 32px);
  }
  .header-tools {
    gap: 10px;
    margin-left: 10px;
  }
  .header-tools .icon-btn :deep(svg) {
    width: 19px;
    height: 19px;
  }
  .search-trigger {
    margin-left: auto;
  }
  .search-trigger :deep(svg) {
    width: 19px;
    height: 19px;
  }
  .header-tools :deep(.profile-trigger) {
    margin-left: 6px;
  }
  .dock {
    position: fixed;
    left: 0;
    right: 0;
    bottom: 0;
    height: var(--bottom);
    padding-bottom: env(safe-area-inset-bottom);
    border-top: 1px solid var(--line);
    justify-content: space-around;
    align-items: center;
    background: var(--nav);
    color: var(--mute);
    z-index: 30;
  }
  .dock :is(a, button) {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    gap: 5px;
    height: 100%;
    flex-direction: column;
    font-size: 12px;
  }
  .dock .lucide {
    width: 21px;
    height: 21px;
  }
  .dock .active {
    color: var(--prime);
    font-weight: 600;
  }
  .plus {
    width: 42px;
    height: 42px;
    display: grid;
    place-items: center;
    background: var(--accent);
    color: var(--on);
    border-radius: 14px;
  }
  .plus .lucide {
    width: 24px;
    height: 24px;
  }
}
@media (max-width: 370px) {
  .header-tools {
    gap: 3px;
    margin-left: 3px;
  }
  .shell {
    width: calc(100% - 24px);
  }
}
</style>
