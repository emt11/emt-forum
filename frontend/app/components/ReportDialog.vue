<script setup lang="ts">
const props = defineProps<{ postId: number; commentId?: number }>()
const emit = defineEmits<{ close: [] }>()
const store = useForumStore()
const { api } = useApi()
const reason = ref('')
const busy = ref(false)
async function submit() {
  busy.value = true
  try {
    await api('/reports', {
      method: 'POST',
      body: { postId: props.postId, commentId: props.commentId, reason: reason.value.trim() },
    })
    store.notify('已提交给管理员')
    emit('close')
  } catch (err) {
    store.notify(errorText(err))
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <BaseDialog :title="commentId ? '举报评论' : '举报帖子'" @close="emit('close')">
    <form class="stack" @submit.prevent="submit">
      <label class="field"
        >举报原因<textarea
          v-model="reason"
          class="control"
          rows="4"
          placeholder="请简要描述问题"
          maxlength="400"
          required
        />
      </label>
      <button class="btn primary" :disabled="busy || !reason.trim()" type="submit">提交举报</button>
    </form>
  </BaseDialog>
</template>
