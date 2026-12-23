<script setup lang="ts">
import { MessageCircle, Pin } from '@lucide/vue'
import type { Post } from '~/types/forum'
const props = defineProps<{ post: Post; compact?: boolean; scope?: string }>()
const emit = defineEmits<{ refresh: [] }>()
const store = useForumStore()
const destination = computed(() =>
  props.post.status === 'draft' ? '/editor?id=' + props.post.id : '/post/' + props.post.id,
)
const category = computed(() => store.category(props.post.category))
const stamp = computed(() =>
  props.post.status !== 'public' ? props.post.updatedAt : props.post.publishedAt || props.post.createdAt,
)
</script>
<template>
  <article class="entry" :class="{ compact, illustrated: !compact && post.attachments?.length }">
    <div class="byline">
      <NuxtLink :to="'/user/' + post.authorId" class="identity">
        <img :src="post.author.avatar" alt="" class="avatar" /><span class="truncate">{{
          post.author.displayName
        }}</span>
      </NuxtLink>
      <NuxtLink class="chip" :data-color="category?.color" :to="'/categories/' + post.category">{{
        category?.name || post.category
      }}</NuxtLink>
      <span v-if="post.status !== 'public'" class="chip" data-color="orange">{{
        statusLabels[post.status]
      }}</span>
      <time :datetime="stamp" :title="stamp.slice(0, 10)">{{ store.age(stamp) }}</time>
      <span v-if="post.tags?.length && post.status === 'public'" class="row-tags">
        <NuxtLink
          v-for="tag in post.tags.slice(0, 3)"
          :key="tag"
          class="truncate"
          :to="{ path: '/search', query: { tag } }"
          :title="tag"
          >#{{ tag }}</NuxtLink
        >
      </span>
      <NuxtLink v-if="compact" class="action compact-count" :to="'/post/' + post.id + '#comments'"
        ><MessageCircle :size="15" />{{ post.replies }}</NuxtLink
      >
    </div>
    <h2 class="entry-title" :class="{ hang: /^[《「【]/.test(post.title) }">
      <NuxtLink :to="destination">
        <Pin v-if="post.pinned" class="inline accent mr-1" :size="17" /><StoryTitle :title="post.title" />
      </NuxtLink>
    </h2>
    <NuxtLink v-if="!compact" :to="destination" class="summary truncate">{{
      post.summary || '继续编辑这篇文档'
    }}</NuxtLink>
    <div v-if="post.game && scope === 'mygames'" class="game-line">
      {{ post.game.name }} · {{ post.game.status }} · {{ post.game.hours }} 小时 · {{ post.game.score }}/10
    </div>
    <PostActions
      v-if="!compact"
      class="actions"
      :post="post"
      :history="scope === 'history'"
      @refresh="emit('refresh')"
      @saved="scope === 'bookmarks' && emit('refresh')"
    />
    <NuxtLink
      v-if="!compact && post.attachments?.[0]"
      class="thumb"
      :to="destination"
      tabindex="-1"
      :aria-label="post.title"
    >
      <img
        :src="mediaURL(post.attachments[0].id, true)"
        :alt="post.attachments[0].path"
        :style="{ objectPosition: post.category === 'games' ? '73% center' : 'center' }"
      />
    </NuxtLink>
  </article>
</template>
<style scoped>
.entry {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  min-height: 175.5px;
  align-content: center;
  position: relative;
  grid-template-areas: 'meta' 'title' 'desc' 'actions';
  grid-template-rows: 26px auto 26px 24px;
  row-gap: 7px;
}
.entry.illustrated {
  grid-template-columns: minmax(0, 1fr) min(28%, 231px);
  column-gap: 24px;
  grid-template-areas: 'meta pic' 'title pic' 'desc pic' 'actions pic';
}
.entry + .entry {
  border-top: 1px solid var(--line);
}
.byline,
.identity {
  display: flex;
  align-items: center;
  min-width: 0;
}
.byline {
  grid-area: meta;
  gap: 14px;
  font-size: 14.4px;
  color: var(--txt);
  font-weight: 500;
  --d: 26px;
}
.identity {
  gap: 10px;
  flex-shrink: 0;
  max-width: 30%;
}
.byline time {
  color: var(--mute);
  font-size: 13.7px;
  font-weight: 400;
  display: flex;
  align-items: center;
  gap: 10px;
  white-space: nowrap;
}
.row-tags {
  display: flex;
  align-items: center;
  gap: 9px;
  color: var(--mute);
  margin-left: auto;
  font: 400 13px var(--sans);
  max-width: 43%;
  min-width: 0;
}
.row-tags a:hover {
  color: var(--prime);
}
.compact .row-tags {
  margin-left: 0;
}
@media (max-width: 1230px) {
  .row-tags a:nth-child(3) {
    display: none;
  }
}
@media (max-width: 1100px) {
  .row-tags a:nth-child(2) {
    display: none;
  }
  .row-tags {
    max-width: 26%;
  }
}
@media (max-width: 740px) {
  .row-tags {
    display: none;
  }
}
.byline time::before {
  content: '';
  display: block;
  width: 3px;
  height: 3px;
  border-radius: 100%;
  background: var(--muter);
  margin-left: -3px;
}
.entry-title {
  grid-area: title;
  font-size: 21.5px;
  line-height: 1.43;
  margin: 1px 0 0;
  overflow-wrap: anywhere;
  text-wrap: pretty;
}
.entry-title a {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.hang {
  text-indent: -0.42em;
}
.hang a {
  padding-left: 0.42em;
  margin-left: -0.42em;
}
.summary {
  grid-area: desc;
  font-size: 15.6px;
  color: var(--mute);
  align-self: center;
  margin-top: -4px;
}
.actions {
  grid-area: actions;
  margin-top: 2px;
}
@media (min-width: 741px) {
  .entry:not(.compact) {
    padding-top: 3px;
  }
  .entry:not(.compact) .thumb {
    margin-top: -3px;
  }
}
.game-line {
  font-size: 14px;
  color: var(--prime);
  padding-bottom: 8px;
}
.thumb {
  display: block;
  grid-area: pic;
  align-self: center;
  height: 126px;
  border-radius: 8px;
  overflow: hidden;
  background: var(--soft);
}
.thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}
.thumb:hover img {
  transform: scale(1.036);
}
.entry.compact {
  min-height: 104px;
  padding: 17px 0;
  grid-template-areas: 'title' 'meta';
  grid-template-rows: auto auto;
  row-gap: 11px;
}
.compact .entry-title {
  font-size: 18px;
}
.compact-count {
  margin-left: auto;
  font-family: var(--latin);
}
@media (min-width: 741px) and (max-width: 1150px) {
  .entry-title {
    font-size: 19px;
  }
  .entry.illustrated {
    column-gap: 16px;
  }
  .thumb {
    height: 115px;
  }
}
@media (max-width: 740px) {
  .entry,
  .entry.illustrated {
    min-height: 187.5px;
    grid-template-areas: 'meta' 'title' 'actions';
    grid-template-rows: 26px minmax(82px, auto) 26px;
    row-gap: 6px;
    column-gap: 14px;
  }
  .entry.illustrated {
    grid-template-columns: minmax(0, 1fr) 35.7%;
    grid-template-areas: 'meta meta' 'title pic' 'actions actions';
  }
  .summary {
    display: none;
  }
  .entry-title {
    font-size: 17px;
    line-height: 1.56;
    align-self: center;
    margin-top: -4px;
  }
  .entry-title a {
    -webkit-line-clamp: 3;
    text-wrap: balance;
  }
  .illustrated :deep(.seg-break) {
    display: block;
  }
  .illustrated :deep(.seg-vertical) {
    display: none;
  }
  .byline {
    font-size: 13.5px;
    gap: 11px;
  }
  .byline time {
    margin-left: auto;
    font-size: 12.3px;
  }
  .byline time::before {
    display: none;
  }
  .thumb {
    height: 82px;
    border-radius: 6px;
  }
  .thumb img {
    object-position: 66% center !important;
  }
  .entry.compact {
    min-height: 103px;
    grid-template-rows: auto 23px;
    row-gap: 12px;
  }
  .compact .entry-title {
    font-size: 16px;
    letter-spacing: -0.01em;
    margin-top: 0;
    line-height: 1.5;
  }
  .compact .byline {
    --d: 22px;
    font-size: 13.2px;
  }
  .compact time {
    margin-left: 1px;
  }
  .compact-count {
    font-size: 13px;
  }
  .game-line {
    font-size: 13px;
  }
}
</style>
