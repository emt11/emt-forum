<script setup lang="ts">
import { ChevronDown, ChevronRight, Folder, FolderOpen, Folders, Tags, X, Layers } from '@lucide/vue'
import type { FeedFilters, Models } from '~/types/forum'
import { topicTree, topicCrumbs, type TopicNode } from '~/utils/navigation'

const props = defineProps<{
  category?: string
  scope?: string
  q?: string
  folder?: string
  inline?: boolean
}>()
const route = useRoute()
const store = useForumStore()
const { api } = useApi()
const tag = computed(() => String(route.query.tag || '').trim())
const path = computed(() => String(route.query.topicPath || '').trim())
const crumbs = computed(() => topicCrumbs(path.value))
const filters = ref<FeedFilters>({})
const query = computed(() => ({
  ...filters.value,
  category: props.category || filters.value.category,
  scope: props.scope,
  q: props.q || undefined,
  folder: props.folder || undefined,
  tag: tag.value || undefined,
  topicPath: path.value || undefined,
}))
const { data, error, refresh } = await useAsyncData(
  'catalog-' + useId(),
  (_app, { signal }) => api<Models['Catalog']>('/catalog', { query: query.value, signal }),
  { watch: [query, () => store.user?.id] },
)
const tree = computed(() => topicTree(data.value?.paths || []))
const total = computed(() => (data.value?.paths || []).reduce((n, item) => n + item.count, 0))
const changes = ref(new Map<string, boolean>())
const expanded = ref(false)
const more = ref(false)
const search = ref('')
const selected = computed(() => Boolean(tag.value || path.value))
const showPanel = computed(
  () => selected.value || tree.value.length || data.value?.tags?.length || error.value,
)
const visibleTags = computed(() => {
  const all = data.value?.tags || []
  if (!more.value) return all.slice(0, 10)
  return all.filter(t => t.name.toLowerCase().includes(search.value.trim().toLowerCase()))
})
const rows = computed(() => {
  const list: { node: TopicNode; depth: number; open: boolean; ancestor: boolean }[] = []
  function walk(branches: TopicNode[], depth: number) {
    for (const node of branches) {
      const ancestor = path.value.startsWith(node.path + '/')
      const open = changes.value.get(node.path) ?? (depth === 0 || ancestor || node.path === path.value)
      list.push({ node, depth, open, ancestor })
      if (open) walk(node.children, depth + 1)
    }
  }
  walk(tree.value, 0)
  return list
})
watch(path, () => {
  for (const part of crumbs.value) changes.value.set(part.path, true)
  search.value = ''
  more.value = false
})
function toggleTags() {
  more.value = !more.value
  search.value = ''
}
function to(topicPath: string, tag: string) {
  return {
    path: route.path,
    query: { ...route.query, topicPath: topicPath || undefined, tag: tag || undefined },
  }
}
</script>
<template>
  <div class="browse" :class="{ embedded: inline, solo: !showPanel, expanded }">
    <aside v-if="showPanel" class="catalog panel" aria-label="分类与标签">
      <button type="button" class="toggle" :aria-expanded="expanded" @click="expanded = !expanded">
        <Folders :size="17" />分类与标签<ChevronDown class="ml-auto" :size="17" />
      </button>
      <div class="catalog-body">
        <div v-if="error" class="hint">
          目录暂时无法加载 <button class="accent" @click="refresh()">重试</button>
        </div>
        <nav v-if="tree.length" class="topics" aria-label="分级目录">
          <h2><Folders :size="17" />分级目录</h2>
          <NuxtLink class="node all" :class="{ chosen: !path }" :to="to('', tag)" @click="expanded = false"
            ><Layers :size="15" />全部文章 <small>{{ total }}</small></NuxtLink
          >
          <div
            v-for="{ node, depth, open, ancestor } in rows"
            :key="node.path"
            class="node"
            :style="{ '--depth': depth }"
            :class="{ chosen: path === node.path, ancestor }"
          >
            <button
              v-if="node.children.length"
              type="button"
              class="disclose"
              :aria-expanded="open"
              :aria-label="(open ? '折叠 ' : '展开 ') + node.name"
              @click="changes.set(node.path, !open)"
            >
              <ChevronRight :size="14" />
            </button>
            <span v-else class="dot" />
            <NuxtLink
              :to="to(node.path, tag)"
              :aria-current="path === node.path ? 'page' : undefined"
              :title="node.path"
              @click="expanded = false"
            >
              <component :is="open ? FolderOpen : Folder" v-if="node.children.length" :size="15" />
              <span>{{ node.name }}</span><small>{{ node.count }}</small>
            </NuxtLink>
          </div>
        </nav>
        <nav v-if="data?.tags?.length" class="tag-list" aria-label="标签筛选">
          <h2>
            <Tags :size="17" />标签
            <button
              v-if="data.tags.length > 10"
              class="more"
              type="button"
              :aria-expanded="more"
              @click="toggleTags"
            >
              {{ more ? '收起' : '全部 ' + data.tags.length }}
            </button>
          </h2>
          <input
            v-if="more"
            v-model="search"
            type="search"
            class="control"
            aria-label="查找标签"
            placeholder="查找标签"
            maxlength="30"
          />
          <div class="cloud">
            <NuxtLink
              v-for="item in visibleTags"
              :key="item.name"
              :to="to(path, item.name === tag ? '' : item.name)"
              :class="{ chosen: tag === item.name }"
              :aria-current="tag === item.name ? 'true' : undefined"
              @click="expanded = false"
            >
              <span>#{{ item.name }}</span
              ><small>{{ item.count }}</small>
            </NuxtLink>
            <span v-if="!visibleTags.length" class="hint">没有匹配的标签</span>
          </div>
        </nav>
        <p v-if="!error && !tree.length && !data?.tags?.length" class="hint">当前条件下没有分类或标签</p>
      </div>
    </aside>
    <section class="min-w-0">
      <div v-if="selected" class="selection" aria-label="当前筛选">
        <nav v-if="path" aria-label="分类路径">
          <template v-for="(part, i) in crumbs" :key="part.path">
            <ChevronRight v-if="i" :size="13" />
            <NuxtLink :to="to(part.path, tag)">{{ part.name }}</NuxtLink>
          </template>
          <NuxtLink :to="to('', tag)" class="clear" aria-label="清除分类"><X :size="15" /></NuxtLink>
        </nav>
        <NuxtLink v-if="tag" :to="to(path, '')" class="selected-tag" aria-label="清除标签"
          ><span>#{{ tag }}</span
          ><X :size="14"
        /></NuxtLink>
        <NuxtLink v-if="tag && path" class="reset" :to="to('', '')">全部清除</NuxtLink>
      </div>
      <PostFeed
        :scope="scope"
        :category="category"
        :q="q"
        :folder="folder"
        :tag="tag"
        :topic-path="path"
        @tag="navigateTo(to(path, $event))"
        @filters="filters = $event"
        @refresh="refresh()"
      />
    </section>
  </div>
</template>
<style scoped>
.browse {
  display: grid;
  grid-template-columns: 268px minmax(0, 1fr);
  gap: 23px;
  align-items: start;
}
.browse.solo,
.browse.embedded {
  grid-template-columns: minmax(0, 1fr);
  gap: 15px;
}
.catalog {
  position: sticky;
  top: 18px;
  max-height: calc(100dvh - 38px);
  overflow: auto;
  scrollbar-width: thin;
  scrollbar-color: var(--axis) transparent;
}
.catalog-body {
  padding: 19px 15px;
}
.toggle {
  display: none;
  align-items: center;
  width: 100%;
  padding: 13px 17px;
  gap: 8px;
  font-size: 15px;
  font-weight: 600;
}
.toggle[aria-expanded='true'] svg:last-child {
  transform: rotate(180deg);
}
h2,
.node,
.node a,
.disclose,
.dot,
.selection,
.selection nav,
.selected-tag,
.cloud,
.cloud a {
  display: flex;
  align-items: center;
  min-width: 0;
}
h2 {
  gap: 9px;
  font-size: 16px;
  font-weight: 600;
  margin: 0 5px 13px;
}
h2 svg,
.toggle svg:first-child {
  color: var(--prime);
}
.node {
  border-radius: 7px;
  padding: 0 10px 0 calc(3px + var(--depth, 0) * 15px);
  color: var(--txt);
  font-size: 14.5px;
}
.node a,
.node.all {
  gap: 7px;
  min-height: 37px;
  flex: 1;
  padding-block: 6px;
  line-height: 1.45;
  overflow-wrap: anywhere;
}
.node.all {
  padding-left: 10px;
  gap: 10px;
}
.node svg,
.cloud small,
.node small,
.selected-tag svg,
.selection svg {
  flex: none;
}
.node small,
.cloud small {
  margin-left: auto;
  font: 400 12px var(--latin);
  color: var(--mute);
}
.node:hover,
.cloud a:hover {
  background: var(--soft);
  color: var(--prime);
}
.node.ancestor {
  color: var(--prime);
}
.node.chosen,
.cloud a.chosen {
  background: var(--focus);
  color: var(--accent-ink);
  font-weight: 600;
}
.disclose,
.dot {
  width: 26px;
  min-height: 34px;
  justify-content: center;
  flex: none;
}
.disclose svg {
  transition: transform 0.12s;
}
.disclose:hover {
  color: var(--prime);
}
.disclose[aria-expanded='true'] svg {
  transform: rotate(90deg);
}
.dot:before {
  content: '';
  width: 4px;
  height: 4px;
  background: currentColor;
  border-radius: 50%;
  opacity: 0.55;
}
.topics + .tag-list {
  border-top: 1px solid var(--line);
  margin-top: 18px;
  padding-top: 18px;
}
.tag-list input {
  min-height: 35px;
  margin-bottom: 10px;
  font-size: 14px;
}
.more,
.reset {
  margin-left: auto;
  color: var(--prime);
  font-size: 13px;
  font-weight: 500;
  white-space: nowrap;
}
.cloud {
  flex-wrap: wrap;
  gap: 8px;
}
.cloud a,
.selected-tag {
  border-radius: 6px;
  background: var(--soft);
  padding: 5px 8px;
  line-height: 1.4;
  font-size: 13px;
  gap: 7px;
  overflow-wrap: anywhere;
  color: var(--txt);
}
.selection {
  flex-wrap: wrap;
  gap: 8px 13px;
  margin: 2px 2px 15px;
  font-size: 14px;
}
.selection nav {
  gap: 6px;
  flex-wrap: wrap;
  overflow-wrap: anywhere;
}
.selection nav a:hover,
.selection nav a:nth-last-child(2) {
  color: var(--prime);
}
.selection svg {
  color: var(--mute);
}
.clear {
  padding: 4px;
}
.selected-tag {
  background: var(--focus);
  color: var(--accent-ink);
}
.embedded .catalog {
  position: static;
  max-height: none;
}
.embedded .toggle {
  display: flex;
}
.embedded:not(.expanded) .catalog-body {
  display: none;
}
.embedded .catalog-body {
  padding-top: 5px;
}
@media (min-width: 741px) {
  .embedded .catalog-body {
    display: flex;
    align-items: flex-start;
    gap: 20px;
  }
  .embedded .topics {
    flex: 0 0 43%;
    max-height: 345px;
    overflow: auto;
  }
  .embedded .topics + .tag-list {
    margin: 0;
    border: 0;
    padding: 0;
  }
}
@media (max-width: 1020px) {
  .browse {
    grid-template-columns: minmax(0, 1fr);
    gap: 15px;
  }
  .catalog {
    position: static;
    max-height: none;
  }
  .toggle {
    display: flex;
  }
  .browse:not(.expanded) .catalog-body {
    display: none;
  }
  .catalog-body {
    padding-top: 5px;
  }
  .node a,
  .node.all,
  .disclose {
    min-height: 41px;
  }
}
</style>
