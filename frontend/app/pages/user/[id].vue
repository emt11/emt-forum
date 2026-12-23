<script setup lang="ts">
import { Settings2, Ban, SquarePen } from '@lucide/vue'
import type { Models } from '~/types/forum'
definePageMeta({ key: route => route.path, validate: route => /^\d+$/.test(String(route.params.id)) })
const id = Number(useRoute().params.id)
const store = useForumStore()
const { api, reactTo } = useApi()
const { data, refresh, error } = await useAsyncData(
  'profile-' + id,
  () => api<Models['Profile']>('/users/' + id),
  { deep: true, watch: [() => store.user?.id] },
)
const own = computed(() => store.user?.id === id)
useSeoMeta({ title: () => data.value?.user.displayName || '用户主页' })
async function block() {
  if (!store.requireUser() || !data.value) return
  if (
    !data.value.blocked &&
    !confirm('确定屏蔽这位用户？你们将互相取消关注，对方的帖子和评论将从你的动态中隐藏。')
  )
    return
  try {
    await reactTo('block', id, !data.value.blocked)
    await refresh()
  } catch (err) {
    store.notify(errorText(err))
  }
}
</script>
<template>
  <SiteHeader />
  <main class="page-wrap profile">
    <template v-if="data && !error">
      <section class="panel profile-card">
        <img class="banner" :src="store.dark ? '/art/night.webp' : '/art/day.webp'" alt="" />
        <div class="member">
          <div class="flex gap-3 items-center">
            <img class="avatar" :src="data.user.avatar" alt="" />
            <NuxtLink v-if="own" class="btn small ml-auto" to="/settings"
              ><Settings2 :size="15" />账号设置</NuxtLink
            >
            <div v-else class="flex items-center gap-4 ml-auto">
              <FollowButton
                v-if="!data.blocked"
                v-model="data.following"
                :user-id="id"
                @update:model-value="
                  v => {
                    if (data) data.followers += v ? 1 : -1
                  }
                "
              />
              <button class="action" @click="block">
                <Ban :size="14" />{{ data.blocked ? '取消屏蔽' : '屏蔽' }}
              </button>
            </div>
          </div>
          <h1>
            {{ data.user.displayName }} <span v-if="data.user.role === 'admin'" class="chip">管理员</span>
            <span v-if="data.user.role === 'demo'" class="chip" data-color="green">示例作者</span>
          </h1>
          <p class="muted text-sm">@{{ data.user.username }}</p>
          <p v-if="data.user.bio" class="bio">{{ data.user.bio }}</p>
          <p class="muted text-sm mt-3">
            {{ data.posts }} 篇公开文章　·　{{ data.followers }} 位关注者　·　{{
              data.user.createdAt.slice(0, 10)
            }}
            加入
          </p>
        </div>
      </section>
      <h2 class="text-xl my-5 flex justify-between items-center">
        公开文章
        <NuxtLink v-if="own" class="btn small primary" to="/editor"><SquarePen :size="16" />写帖子</NuxtLink>
      </h2>
      <div v-if="data.blocked" class="empty-state panel">已屏蔽该用户</div>
      <PostFeed v-else :author="id" />
    </template>
    <div v-else class="panel empty-state">
      <p>该用户不存在或暂时无法访问。</p>
      <NuxtLink to="/" class="btn">返回首页</NuxtLink>
    </div>
  </main>
</template>
<style scoped>
.profile {
  max-width: 1010px;
}
.profile-card {
  overflow: hidden;
}
.banner {
  width: 100%;
  height: clamp(130px, 15vw, 210px);
  object-fit: cover;
  object-position: center 57%;
}
.member {
  padding: 0 32px 26px;
  overflow-wrap: anywhere;
}
.member .avatar {
  --d: 82px;
  margin-top: -37px;
  border: 4px solid var(--paper);
}
.member h1 {
  font-size: 23px;
  margin: 14px 0 4px;
}
.member .chip {
  vertical-align: middle;
}
.bio {
  margin: 14px 0;
  white-space: pre-wrap;
}
@media (max-width: 740px) {
  .member {
    padding: 0 16px 19px;
  }
  .member .avatar {
    --d: 70px;
    margin-top: -28px;
  }
}
</style>
