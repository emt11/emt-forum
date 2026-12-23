<script setup lang="ts">
import { Plus, Check } from '@lucide/vue'
const props = defineProps<{ userId: number }>()
const state = defineModel<boolean>({ required: true })
const store = useForumStore()
const { reactTo } = useApi()
const busy = ref(false)
async function toggle() {
  if (busy.value || !store.requireUser()) return
  busy.value = true
  try {
    await reactTo('follow', props.userId, !state.value)
    state.value = !state.value
  } catch (err) {
    store.notify(errorText(err))
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <button v-if="store.user?.id !== userId" class="follow" :disabled="busy" @click="toggle">
    <Check v-if="state" :size="14" /><Plus v-else :size="14" />{{ state ? '已关注' : '关注' }}
  </button>
</template>
<style scoped>
.follow {
  display: inline-flex;
  justify-content: center;
  align-items: center;
  gap: 4px;
  font-size: 13.3px;
  height: 29px;
  border: 1px solid color-mix(in srgb, currentColor 53%, transparent);
  color: var(--prime);
  border-radius: 6px;
  font-weight: 500;
  min-width: 69px;
  padding: 0 10px;
  white-space: nowrap;
}
.follow:hover {
  background: var(--soft);
  border-color: currentColor;
}
:root:not([data-paper='none']) .follow {
  color: var(--reading-accent);
}
</style>
