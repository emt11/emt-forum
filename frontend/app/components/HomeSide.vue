<script setup lang="ts">
import {
  ArrowUpRight,
  ChevronRight,
  FileText,
  MessageCircle,
  NotebookPen,
  PenLine,
  TrendingUp,
  Upload,
} from '@lucide/vue'
import type { Models } from '~/types/forum'
const store = useForumStore()
const { api } = useApi()
const { data } = await useAsyncData('home-tools', () => api<Models['Home']>('/home'), {
  watch: [() => store.user?.id],
})
const localTitle = ref('')
onMounted(() => {
  try {
    localTitle.value = JSON.parse(localStorage.getItem('emt:guest:new') || 'null')?.doc?.title || ''
  } catch {
    /* storage unavailable */
  }
})
const hasLocal = computed(() => !store.user && !!localTitle.value)
const lastURL = computed(() =>
  data.value?.last ? '/editor?id=' + data.value.last.id : hasLocal.value ? '/editor' : '/editor?template=ue5',
)
</script>
<template>
  <aside class="sidebar">
    <div class="panel creator">
      <div class="titlebar">
        <h2><NotebookPen :size="20" class="accent" />创作中心</h2>
        <NuxtLink :to="hasLocal ? '/editor' : '/library?scope=drafts'" class="action"
          >草稿箱&ensp;{{ data?.drafts || (hasLocal ? 1 : 0) }}<ChevronRight :size="15"
        /></NuxtLink>
      </div>
      <div class="buttons">
        <NuxtLink class="btn primary" to="/editor"><PenLine :size="18" />写文章</NuxtLink>
        <NuxtLink class="btn soft" to="/editor?import=1"><Upload :size="17" />导入 MD</NuxtLink>
      </div>
      <hr />
      <p class="hint">{{ data?.last || hasLocal ? '上次编辑' : '试写示例' }}</p>
      <NuxtLink class="recent" :to="lastURL">
        <FileText :size="17" class="accent" /><span class="truncate">{{
          data?.last?.title || (hasLocal ? localTitle : 'UE5 场景笔记 03 · 雨后石板路')
        }}</span>
        <ArrowUpRight :size="17" class="muted ml-auto" />
      </NuxtLink>
    </div>
    <div class="panel hot">
      <div class="titlebar">
        <h2><TrendingUp :size="20" style="color: var(--hot)" />本周热议</h2>
        <NuxtLink class="action" to="/?sort=hot">更多<ChevronRight :size="15" /></NuxtLink>
      </div>
      <ol>
        <li v-for="(t, i) in data?.trending" :key="t.id">
          <NuxtLink :to="'/post/' + t.id" :title="t.title">
            <b>0{{ i + 1 }}</b
            ><span class="truncate">{{ t.title }}</span
            ><MessageCircle :size="14" /><small>{{ t.count }}</small>
          </NuxtLink>
        </li>
      </ol>
      <p v-if="!data?.trending?.length" class="hint text-center my-10">还没有讨论，等你来开个头。</p>
    </div>
  </aside>
</template>
<style scoped>
.sidebar {
  display: flex;
  flex-direction: column;
  gap: 19px;
  min-width: 0;
}
.sidebar .panel {
  padding: 0 24px;
}
.creator {
  min-height: 220px;
}
.titlebar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 66px;
}
.titlebar h2,
.recent {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 18.5px;
}
.titlebar .action {
  gap: 6px;
  font-size: 13.5px;
}
.buttons {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.buttons .btn {
  height: 43px;
  font-size: 15.6px;
  padding: 0 8px;
}
hr {
  margin: 22px 0 12px;
}
.recent {
  font-weight: 500;
  font-size: 15.1px;
  gap: 7px;
  margin-top: 7px;
}
.hot {
  min-height: 350px;
}
.hot .titlebar {
  height: 64px;
  border-bottom: 1px solid var(--line);
}
.hot ol {
  padding-top: 2px;
}
.hot li > a {
  display: flex;
  align-items: center;
  height: 52px;
  gap: 13px;
  font-size: 15.4px;
  font-weight: 500;
}
.hot b {
  width: 21px;
  font: 500 15.4px var(--mono);
  color: var(--muter);
  flex: none;
}
.hot li:nth-child(1) b {
  color: var(--hot);
}
.hot li:nth-child(2) b {
  color: #c48452;
}
.hot li:nth-child(3) b {
  color: #ac885f;
}
[data-theme='dark'] .hot li:nth-child(2) b {
  color: #dbab82;
}
[data-theme='dark'] .hot li:nth-child(3) b {
  color: #d4b693;
}
.hot small {
  min-width: 15px;
  text-align: right;
  color: var(--mute);
  font: 400 13.6px var(--latin);
}
.hot .lucide-message-circle {
  margin-left: auto;
  color: var(--muter);
}
@media (max-width: 1190px) {
  .sidebar .panel {
    padding: 0 18px;
  }
  .hot li > a {
    font-size: 14.5px;
    gap: 9px;
  }
}
@media (max-width: 980px) {
  .sidebar {
    display: none;
  }
}
</style>
