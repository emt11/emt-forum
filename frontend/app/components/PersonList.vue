<script setup lang="ts">
import type { User } from '~/types/forum'
import { ChevronRight } from '@lucide/vue'
const props = defineProps<{ q?: string; scope?: 'following' | 'blocked'; compact?: boolean }>()
const store = useForumStore()
const { api, reactTo } = useApi()
const query = computed(() => ({ q: props.q, scope: props.scope }))
const {
  data: users,
  error,
  refresh,
} = await useAsyncData('people-' + useId(), () => api<User[]>('/people', { query: query.value }), {
  watch: [query, () => store.user?.id],
})
async function remove(id: number) {
  try {
    await reactTo(props.scope === 'blocked' ? 'block' : 'follow', id, false)
    await refresh()
    store.notify(props.scope === 'blocked' ? '已取消屏蔽' : '已取消关注')
  } catch (err) {
    store.notify(errorText(err))
  }
}
</script>
<template>
  <section class="people" :class="{ compact }">
    <p v-if="error" class="hint">{{ errorText(error) }}</p>
    <p v-else-if="!users?.length" class="hint">
      {{
        scope === 'blocked'
          ? '没有屏蔽的用户'
          : scope === 'following'
            ? '还没有关注任何人'
            : '没有找到匹配的用户'
      }}
    </p>
    <div v-for="u in users" :key="u.id" class="person">
      <NuxtLink class="flex items-center gap-3 min-w-0 grow" :to="'/user/' + u.id">
        <img :src="u.avatar" class="avatar" alt="" /><span class="min-w-0">
          <strong class="block truncate font-medium">{{ u.displayName }}</strong>
          <small class="muted truncate block">@{{ u.username }}</small>
        </span>
        <ChevronRight v-if="!scope" class="ml-auto muted" :size="16" />
      </NuxtLink>
      <button v-if="scope" class="action" @click="remove(u.id)">
        {{ scope === 'blocked' ? '取消屏蔽' : '取消关注' }}
      </button>
    </div>
  </section>
</template>
<style scoped>
.people {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(245px, 1fr));
  gap: 14px;
}
.people.compact {
  display: flex;
  flex-direction: column;
}
.person {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 13px 16px;
  border: 1px solid var(--line);
  border-radius: 10px;
  min-width: 0;
}
.compact .person {
  padding: 6px 0;
  border: 0;
}
.person small {
  font-family: var(--latin);
}
.person strong {
  font-size: 15px;
}
</style>
