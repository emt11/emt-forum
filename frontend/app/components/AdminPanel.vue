<script setup lang="ts">
import type { Models } from '~/types/forum'
import { PenLine, Trash2, Plus, Search, Check } from '@lucide/vue'
const store = useForumStore()
const { api } = useApi()
const selected = ref(0)
const tabs = ['举报处理', '用户管理', '分区管理']
const term = ref('')
const query = ref('')
const { data, refresh, error } = await useAsyncData(
  'admin-' + store.user?.id,
  () => api<Models['Admin']>('/admin', { query: { q: query.value } }),
  { watch: [query] },
)
const editor = ref<Models['Category']>()
const isNew = ref(false)
const colors = [
  ['blue', '蓝色'],
  ['purple', '紫色'],
  ['green', '绿色'],
  ['orange', '橙色'],
]
const busy = ref(false)
async function action(path: string, body: object = {}, method: 'DELETE' | 'PUT' = 'PUT') {
  if (busy.value) return
  busy.value = true
  try {
    await api('/admin/' + path, { method, body })
    editor.value = undefined
    if (path.startsWith('categories/')) store.categories = await api<Models['Category'][]>('/categories')
    else await refresh()
    store.notify('更改已保存')
  } catch (err) {
    store.notify(errorText(err))
  } finally {
    busy.value = false
  }
}
function category(c?: Models['Category']) {
  isNew.value = !c
  editor.value = c
    ? { ...c }
    : {
        slug: '',
        name: '',
        color: 'blue',
        position: store.categories.length + 1,
        description: '',
        adminOnly: false,
      }
}
function remove(c: Models['Category']) {
  if (confirm('确认删除分区「' + c.name + '」？')) action('categories/' + c.slug, {}, 'DELETE')
}
function ban(u: Models['User']) {
  if (confirm((u.banned ? '解除封禁' : '封禁') + '用户 @' + u.username + '？'))
    action('users/' + u.id, { banned: !u.banned })
}
</script>
<template>
  <section class="panel dashboard">
    <nav class="tabs">
      <button v-for="(tab, i) in tabs" :key="tab" :class="{ active: selected === i }" @click="selected = i">
        {{ tab }}
      </button>
    </nav>
    <p v-if="error" class="danger py-6">{{ errorText(error) }}</p>
    <template v-else-if="selected === 0">
      <div v-if="!data?.reports.length" class="empty-state">目前没有举报</div>
      <div v-for="r in data?.reports" :key="r.id" class="item">
        <div class="min-w-0 grow">
          <NuxtLink class="accent" :to="'/post/' + r.postId + (r.commentId ? '#comments' : '')"
            >文章 #{{ r.postId }} {{ r.commentId ? ' · 评论 #' + r.commentId : '' }}</NuxtLink
          >
          <p class="py-2 break-words">{{ r.reason }}</p>
          <small class="muted">举报人 #{{ r.reporterId }} · {{ store.age(r.createdAt) }}</small>
        </div>
        <span v-if="r.resolved" class="chip" data-color="green">已处理</span>
        <button v-else class="btn small" @click="action('reports/' + r.id)">
          <Check :size="15" />标记已处理
        </button>
      </div>
    </template>
    <template v-else-if="selected === 1">
      <form class="flex gap-2 mt-5 max-w-md" @submit.prevent="query = term">
        <input v-model.trim="term" placeholder="按用户名或昵称查找" class="control" /><button
          type="submit"
          class="btn soft"
        >
          <Search :size="15" />查找
        </button>
      </form>
      <div v-for="u in data?.users" :key="u.id" class="item">
        <NuxtLink :to="'/user/' + u.id" class="flex items-center gap-3 min-w-0 grow">
          <img :src="u.avatar" alt="" class="avatar" />
          <span class="truncate"
            >{{ u.displayName }} <small class="muted">@{{ u.username }}</small></span
          >
        </NuxtLink>
        <span v-if="u.role === 'admin'" class="chip">管理员</span>
        <button v-else class="btn small" @click="ban(u)">{{ u.banned ? '解除封禁' : '封禁' }}</button>
      </div>
    </template>
    <template v-else>
      <button class="btn small soft mt-5" @click="category()"><Plus :size="15" />新增分区</button>
      <div v-for="c in store.categories" :key="c.slug" class="item">
        <span class="chip" :data-color="c.color">{{ c.name }}</span>
        <span class="truncate grow muted text-sm">{{ c.slug }}</span>
        <button class="icon-btn" :aria-label="'编辑' + c.name" @click="category(c)">
          <PenLine :size="17" />
        </button>
        <button
          class="icon-btn danger"
          :aria-label="'删除' + c.name"
          :disabled="['notes', 'games', 'news', 'tech', 'guides'].includes(c.slug)"
          @click="remove(c)"
        >
          <Trash2 :size="17" />
        </button>
      </div>
    </template>
  </section>
  <BaseDialog v-if="editor" :title="isNew ? '新增分区' : '编辑分区'" @close="editor = undefined">
    <form class="stack" @submit.prevent="action('categories/' + editor.slug, editor)">
      <label class="field"
        >名称<input v-model.trim="editor.name" class="control" maxlength="20" required
      /></label>
      <label class="field"
        >英文标识<input
          v-model="editor.slug"
          required
          :disabled="!isNew"
          pattern="[a-z][a-z0-9_\-]{1,29}"
          class="control"
          placeholder="以小写字母开头，2 至 30 个字符"
      /></label>
      <label class="field"
        >描述<textarea v-model="editor.description" maxlength="120" rows="3" class="control"></textarea>
      </label>
      <div class="grid grid-cols-2 gap-3">
        <label class="field"
          >配色<select v-model="editor.color" class="control">
            <option v-for="[v, name] in colors" :key="v" :value="v">{{ name }}</option>
          </select></label
        >
        <label class="field"
          >排序<input v-model.number="editor.position" required min="0" type="number" class="control"
        /></label>
      </div>
      <label class="flex gap-2 text-sm"
        ><input v-model="editor.adminOnly" type="checkbox" />仅限管理员发帖</label
      >
      <button type="submit" class="btn primary" :disabled="busy">保存分区</button>
    </form>
  </BaseDialog>
</template>
<style scoped>
.dashboard {
  padding: 12px 25px 20px;
}
.item {
  display: flex;
  gap: 16px;
  align-items: center;
  padding: 18px 0;
  font-size: 15px;
}
.item + .item {
  border-top: 1px solid var(--line);
}
@media (max-width: 600px) {
  .dashboard {
    padding-inline: 14px;
  }
  .item {
    gap: 10px;
  }
  .tabs {
    gap: 15px;
  }
}
</style>
