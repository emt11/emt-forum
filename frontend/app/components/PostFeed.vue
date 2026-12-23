<script setup lang="ts">
import { SlidersHorizontal, LayoutList, Rows3, ChevronLeft, ChevronRight, Pin, X } from '@lucide/vue'
import type { FeedFilters, Models } from '~/types/forum'

const props = defineProps<{
  home?: boolean
  scope?: string
  category?: string
  q?: string
  author?: number
  tag?: string
  topicPath?: string
  folder?: string
  initialSort?: string
}>()
const emit = defineEmits<{ tag: [value: string]; filters: [values: FeedFilters]; refresh: [] }>()
const store = useForumStore()
const { api } = useApi()
const sort = ref(props.initialSort || '')
const page = ref(1)
const top = ref<HTMLElement>()
const tabs = [
  { id: '', label: '推荐' },
  { id: 'latest', label: '最新' },
  { id: 'hot', label: '热门' },
  { id: 'featured', label: '精华' },
]
const filtering = ref(false)
const defaults = () => ({ days: '', category: '', hasImages: false, tag: '', unanswered: false })
const filters = ref(defaults())
const draft = ref(defaults())
const filtered = computed(() => Object.values(filters.value).some(Boolean))
const constraints = computed<FeedFilters>(() => ({
  category: props.category || filters.value.category || undefined,
  sort: filters.value.unanswered ? 'unanswered' : sort.value || undefined,
  hasImages: filters.value.hasImages || undefined,
  days: filters.value.days || undefined,
}))
watch(constraints, values => emit('filters', values))
const params = computed(() => ({
  ...constraints.value,
  scope: props.scope,
  q: props.q || undefined,
  author: props.author,
  topicPath: props.topicPath || undefined,
  tag: props.tag || filters.value.tag || undefined,
  folder: props.folder || undefined,
  page: page.value,
  limit: props.home && !store.prefs.compact ? 3 : 12,
}))
const uid = computed(() => store.user?.id)
const key = 'feed-' + useId()
const { data, status, error, refresh } = await useAsyncData(
  key,
  (_app, { signal }) => api<Models['Page']>('/posts', { query: params.value, signal }),
  { watch: [params, uid], deep: true },
)
const pages = computed(() => Math.ceil((data.value?.total || 0) / params.value.limit))
const guide = computed(() =>
  props.home && store.prefs.compact && sort.value === 'latest' && page.value === 1 && !filtered.value
    ? data.value?.items.find(p => p.pinned || p.category === 'guides')
    : undefined,
)
const rows = computed(() => data.value?.items.filter(p => p !== guide.value))
watch(
  () => [
    props.q,
    props.tag,
    props.topicPath,
    props.folder,
    props.scope,
    props.author,
    props.category,
    store.prefs.compact,
  ],
  () => {
    page.value = 1
  },
)
watch(
  () => props.initialSort,
  v => {
    sort.value = v || ''
    page.value = 1
  },
)
watch(pages, n => {
  if (page.value > n && n > 0) page.value = n
})
function selectTab(id: string) {
  sort.value = id
  page.value = 1
  filters.value.unanswered = false
}
function openFilters() {
  draft.value = { ...filters.value }
  filtering.value = true
}
function changePage(step: number) {
  page.value += step
  top.value?.scrollIntoView({ block: 'start' })
}
function apply(reset = false) {
  const values = reset ? defaults() : { ...draft.value }
  // Catalog pages keep the tag in the URL, including tags typed in this dialog.
  if (props.tag !== undefined && values.tag) {
    emit('tag', values.tag.replace(/^#/, '').trim())
    values.tag = ''
  }
  filters.value = values
  filtering.value = false
  page.value = 1
}
function refreshPosts() {
  emit('refresh')
  refresh()
}
</script>
<template>
  <section ref="top" class="feed" aria-label="帖子列表">
    <div class="panel feed-panel" :aria-busy="status === 'pending'">
      <div class="tabs feed-head">
        <button v-for="t in tabs" :key="t.id" :class="{ active: sort === t.id }" @click="selectTab(t.id)">
          {{ t.label }}
        </button>
        <div class="feed-tools">
          <button :class="{ selected: filtered }" aria-label="筛选" @click="openFilters">
            <SlidersHorizontal :size="16" /><span class="desktop-only">筛选</span>
          </button>
          <i />
          <button
            :aria-label="store.prefs.compact ? '切换图文列表' : '切换紧凑列表'"
            class="accent"
            @click="store.configure({ compact: !store.prefs.compact })"
          >
            <Rows3 v-if="store.prefs.compact" :size="19" /><LayoutList v-else :size="19" />
          </button>
        </div>
      </div>
      <button v-if="filtered" class="filter-info" @click="apply(true)">
        已筛选 {{ data?.total || 0 }} 篇 <X :size="15" />清除
      </button>
      <NuxtLink v-if="guide" :to="'/post/' + guide.id" class="guide"
        ><Pin :size="16" class="accent" /><b>{{ guide.pinned ? '置顶' : '指南' }}</b>
        <span class="truncate">{{ guide.title }}</span><ChevronRight :size="15" class="ml-auto"
      /></NuxtLink>
      <div v-if="error" class="empty-state">
        <p>{{ errorText(error) }}</p>
        <button class="btn" @click="refresh()">重试</button>
      </div>
      <div v-else-if="rows?.length" class="feed-rows">
        <PostRow
          v-for="item in rows"
          :key="item.id"
          :post="item"
          :compact="store.prefs.compact"
          :scope="scope"
          @refresh="refreshPosts"
        />
      </div>
      <div v-else-if="!guide" class="empty-state">
        <img src="/art/cat.webp" alt="" width="115" />
        <span>{{
          status === 'pending' ? '正在加载…' : filtered ? '没有符合条件的帖子' : '这里还没有文章'
        }}</span>
        <button v-if="filtered" class="btn" @click="apply(true)">清除筛选</button>
        <NuxtLink v-else class="btn soft" to="/editor">写一篇新文章</NuxtLink>
      </div>
    </div>
    <nav v-if="pages > 1" aria-label="分页" class="pages">
      <button class="btn small" :disabled="page === 1" @click="changePage(-1)">
        <ChevronLeft :size="15" />上一页
      </button>
      <span>{{ page }} / {{ pages }}</span>
      <button class="btn small" :disabled="page >= pages" @click="changePage(1)">
        下一页<ChevronRight :size="15" />
      </button>
    </nav>
    <BaseDialog v-if="filtering" title="筛选帖子" @close="filtering = false">
      <form class="stack" @submit.prevent="apply()">
        <label v-if="!category" class="field"
          >分区<select v-model="draft.category" class="control">
            <option value="">全部分区</option>
            <option v-for="c in store.categories" :key="c.slug" :value="c.slug">{{ c.name }}</option>
          </select></label
        >
        <label class="field"
          >时间范围<select v-model="draft.days" class="control">
            <option value="">全部时间</option>
            <option value="1">最近一天</option>
            <option value="7">最近一周</option>
            <option value="30">最近一月</option>
            <option value="365">最近一年</option>
          </select></label
        >
        <label v-if="!tag" class="field"
          >标签<input v-model.trim="draft.tag" class="control" maxlength="30" placeholder="例如 Galgame"
        /></label>
        <label class="flex gap-3 text-sm"
          ><input v-model="draft.hasImages" type="checkbox" />只看含图片的帖子</label
        >
        <label class="flex gap-3 text-sm"
          ><input v-model="draft.unanswered" type="checkbox" />只看尚无回复的帖子</label
        >
        <div class="flex justify-end gap-3">
          <button type="button" class="btn" @click="apply(true)">重置</button
          ><button class="btn primary" type="submit">应用筛选</button>
        </div>
      </form>
    </BaseDialog>
  </section>
</template>
<style scoped>
.feed {
  min-width: 0;
}
.feed-panel {
  overflow: hidden;
}
.feed-head {
  height: 60px;
  align-items: stretch;
  padding: 0 27px 0 28px;
  gap: clamp(25px, 3vw, 46px);
}
.feed-head > button {
  font-size: 17.4px;
  justify-content: center;
}
.feed-tools {
  display: flex;
  align-items: center;
  gap: 17px;
  margin-left: auto;
  color: var(--mute);
  font-size: 14.4px;
}
.feed-tools button {
  display: flex;
  gap: 8px;
  align-items: center;
  height: 38px;
}
.feed-tools .selected {
  color: var(--prime);
  font-weight: 600;
}
.feed-tools i {
  width: 1px;
  height: 18px;
  background: var(--axis);
}
.feed-tools button:last-child {
  padding-left: 3px;
}
.feed-rows {
  margin: 0 28px;
}
.filter-info,
.guide {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 13px 28px;
  color: var(--txt);
  background: var(--pale);
  font-size: 14px;
  width: 100%;
}
.guide b {
  color: var(--prime);
  font-weight: 500;
  white-space: nowrap;
}
.pages {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 18px;
  padding: 36px 0 16px;
  font-size: 14px;
  color: var(--mute);
  font-family: var(--latin);
}
@media (max-width: 1080px) {
  .feed-head {
    gap: 26px;
  }
  .feed-tools {
    gap: 12px;
  }
}
@media (max-width: 740px) {
  .feed-head {
    height: 50px;
    padding: 0 20px 0 19px;
    gap: clamp(16px, 8.2vw, 34px);
  }
  .feed-head > button {
    font-size: 15.7px;
  }
  .feed-tools {
    gap: 25px;
  }
  .feed-tools i {
    display: none;
  }
  .feed-tools button:last-child {
    padding: 0;
  }
  .feed-tools button {
    width: 17px;
    justify-content: center;
  }
  .feed-rows {
    margin: 0 18px;
  }
  .filter-info,
  .guide {
    padding: 13px 18px;
  }
  .pages {
    padding: 22px 0;
  }
}
@media (max-width: 380px) {
  .feed-head {
    padding-inline: 15px;
    gap: clamp(11px, 5.5vw, 22px);
  }
  .feed-tools {
    gap: 16px;
  }
}
</style>
