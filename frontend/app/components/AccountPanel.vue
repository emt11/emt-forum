<script setup lang="ts">
import {
  Images,
  KeyRound,
  LogOut,
  Check,
  Shield,
  ChevronRight,
  UserRound,
  UsersRound,
  Files,
  Trash2,
  FolderOpen,
} from '@lucide/vue'
import type { Media, User } from '~/types/forum'
const store = useForumStore()
const { api } = useApi()
const profile = ref({
  displayName: store.user!.displayName,
  avatar: store.user!.avatar,
  bio: store.user!.bio,
})
const busy = ref(false)
const blocked = ref(false)
const media = ref(false)
const my = ref<Media[]>([])
const page = ref(1)
const selected = ref<Media>()
async function save() {
  busy.value = true
  try {
    store.user = await api<User>('/me', { method: 'PATCH', body: profile.value })
    store.notify('个人资料已保存')
  } catch (err) {
    store.notify(errorText(err))
  } finally {
    busy.value = false
  }
}
async function library(p = 1) {
  try {
    my.value = await api<Media[]>('/media', { query: { page: p } })
    page.value = p
    media.value = true
  } catch (err) {
    store.notify(errorText(err))
  }
}
async function remove(m: Media) {
  if (!confirm('将永久删除图片「' + m.name + '」，确认继续？')) return
  try {
    await api('/media/' + m.id, { method: 'DELETE' })
    await library(my.value.length === 1 && page.value > 1 ? page.value - 1 : page.value)
    store.notify('图片已删除')
  } catch (err) {
    store.notify(errorText(err))
  }
}
async function logout() {
  try {
    await api('/logout', { method: 'POST' })
    window.location.assign('/')
  } catch (err) {
    store.notify(errorText(err))
  }
}
</script>
<template>
  <div v-if="store.user" class="settings">
    <section class="panel p-6">
      <h2 class="text-lg mb-5 font-bold">个人资料</h2>
      <form class="stack" @submit.prevent="save">
        <div class="field">
          头像
          <div class="flex gap-3 mt-2">
            <button
              v-for="i in 4"
              :key="i"
              type="button"
              :aria-label="'头像 ' + i"
              class="choice"
              :class="{ on: profile.avatar === '/art/avatar-' + (i - 1) + '.webp' }"
              @click="profile.avatar = '/art/avatar-' + (i - 1) + '.webp'"
            >
              <img :src="'/art/avatar-' + (i - 1) + '.webp'" class="avatar" alt="" /><Check
                v-if="profile.avatar === '/art/avatar-' + (i - 1) + '.webp'"
                :size="16"
              />
            </button>
          </div>
        </div>
        <label class="field"
          >用户名<input class="control muted" disabled :value="store.user.username"
        /></label>
        <label class="field"
          >昵称<input v-model.trim="profile.displayName" class="control" maxlength="24" required
        /></label>
        <label class="field"
          >个人简介<textarea
            v-model="profile.bio"
            rows="4"
            maxlength="280"
            class="control"
            placeholder="写一段关于自己的话…"
          ></textarea>
        </label>
        <button class="btn primary self-start" type="submit" :disabled="busy">保存资料</button>
      </form>
    </section>
    <aside class="panel options">
      <NuxtLink :to="'/user/' + store.user.id"><UserRound />我的主页<ChevronRight /></NuxtLink>
      <NuxtLink to="/following"><UsersRound />我的关注<ChevronRight /></NuxtLink>
      <NuxtLink to="/library?scope=mine"><FolderOpen />我的文档<ChevronRight /></NuxtLink>
      <button @click="store.backgroundOpen = true"><Images />背景与主题<ChevronRight /></button>
      <button @click="library()"><Files />图片管理<ChevronRight /></button>
      <button @click="blocked = true"><Shield />屏蔽列表<ChevronRight /></button>
      <button @click="store.auth = 'password'"><KeyRound />修改密码<ChevronRight /></button>
      <NuxtLink v-if="store.admin" to="/admin"><Shield />管理论坛<ChevronRight /></NuxtLink>
      <button class="danger" @click="logout"><LogOut />退出登录</button>
    </aside>
  </div>
  <BaseDialog v-if="blocked" title="屏蔽列表" @close="blocked = false"
    ><PersonList scope="blocked" compact
  /></BaseDialog>
  <BaseDialog v-if="media" title="图片管理" :width="590" @close="media = false">
    <p class="hint mb-4">仅可删除未被文章、历史版本或评论使用的图片。</p>
    <p v-if="!my.length" class="muted text-sm py-6">还没有图片</p>
    <div v-for="m in my" :key="m.id" class="asset">
      <button class="flex gap-3 items-center min-w-0 text-left" @click="selected = m">
        <img :src="mediaURL(m.id, true)" class="w-16 h-12 object-cover rounded-md" loading="lazy" alt="" />
        <span class="truncate"
          >{{ m.name }} <small class="block muted">{{ fileSize(m.size) }}</small></span
        >
      </button>
      <button class="icon-btn danger" aria-label="删除图片" @click="remove(m)"><Trash2 :size="16" /></button>
    </div>
    <button v-if="page > 1" class="btn" @click="library(page - 1)">上一页</button>
    <button v-if="my.length === 100" class="btn" @click="library(page + 1)">下一页</button>
  </BaseDialog>
  <BaseDialog v-if="selected" :title="selected.name" :width="720" @close="selected = undefined">
    <img :src="mediaURL(selected.id)" :alt="selected.name" class="mx-auto max-h-[70dvh] object-contain" />
  </BaseDialog>
</template>
<style scoped>
.settings {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 310px;
  gap: 22px;
  align-items: start;
}
.choice {
  position: relative;
  border-radius: 100%;
  --d: 54px;
}
.choice.on {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}
.choice svg {
  position: absolute;
  right: 0;
  bottom: 0;
  padding: 2px;
  color: var(--on);
  background: var(--accent);
  border-radius: 50%;
}
.options {
  padding: 11px 20px;
}
.options > * {
  display: flex;
  align-items: center;
  width: 100%;
  gap: 12px;
  min-height: 52px;
  font-size: 15px;
}
.options > * + * {
  border-top: 1px solid var(--line);
}
.options svg {
  width: 18px;
}
.options svg:nth-child(2) {
  width: 15px;
  color: var(--muter);
  margin-left: auto;
}
.asset {
  display: flex;
  gap: 10px;
  justify-content: space-between;
  align-items: center;
  font-size: 15px;
  margin-bottom: 15px;
}
@media (max-width: 800px) {
  .settings {
    grid-template-columns: 1fr;
  }
  .choice {
    --d: 48px;
  }
}
</style>
