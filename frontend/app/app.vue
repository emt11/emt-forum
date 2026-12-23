<script setup lang="ts">
const store = useForumStore()
const route = useRoute()
if (import.meta.server) useResponseHeader('Cache-Control').value = 'private, no-store'
await callOnce('forum', store.boot)
const isReader = computed(() => route.path.startsWith('/post/') && !store.backgroundOpen)
useHead({
  titleTemplate: title => (title ? title + ' · EMT Forum' : 'EMT Forum'),
  htmlAttrs: {
    'data-theme': () => ((isReader.value ? store.paper === 'dark' : store.dark) ? 'dark' : 'light'),
    'data-paper': () => (isReader.value ? store.paper : 'none'),
  },
})
onMounted(() => {
  const dark = matchMedia('(prefers-color-scheme: dark)')
  const reduced = matchMedia('(prefers-reduced-motion: reduce)')
  function applyMedia() {
    store.systemDark = dark.matches
    store.reduceMotion =
      reduced.matches ||
      Boolean((navigator as Navigator & { connection?: { saveData: boolean } }).connection?.saveData)
    if (store.reduceMotion) store.paused = true
  }
  function search(e: KeyboardEvent) {
    const target = e.target as HTMLElement
    if (
      e.key !== '/' ||
      e.metaKey ||
      e.ctrlKey ||
      e.altKey ||
      target?.isContentEditable ||
      /INPUT|TEXTAREA|SELECT/.test(target?.tagName) ||
      document.querySelector('[role="dialog"]')
    )
      return
    e.preventDefault()
    store.searchOpen = true
  }
  applyMedia()
  dark.addEventListener('change', applyMedia)
  reduced.addEventListener('change', applyMedia)
  window.addEventListener('keydown', search)
  window.addEventListener('focus', store.refreshUnread)
  const tick = setInterval(() => {
    store.time = Date.now()
    store.refreshUnread()
  }, 60000)
  onBeforeUnmount(() => {
    clearInterval(tick)
    dark.removeEventListener('change', applyMedia)
    reduced.removeEventListener('change', applyMedia)
    window.removeEventListener('keydown', search)
    window.removeEventListener('focus', store.refreshUnread)
  })
})
</script>

<template>
  <NuxtLoadingIndicator color="var(--accent)" :height="2" />
  <button v-if="!store.online" class="offline" @click="reloadNuxtApp({ force: true })">
    无法连接论坛，点此重新加载
  </button>
  <NuxtPage />
  <LazyAuthDialog v-if="store.auth || store.recoveryCode" />
  <LazySearchDialog v-if="store.searchOpen" />
  <LazySceneDialog v-if="store.backgroundOpen" />
  <Transition name="toast">
    <div v-if="store.toast" role="status" class="notice">{{ store.toast }}</div>
  </Transition>
</template>
