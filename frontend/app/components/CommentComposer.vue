<script setup lang="ts">
import { Smile, Image as Photo, X } from '@lucide/vue'
import type { Reply } from '~/types/forum'
const props = defineProps<{ id: number; parent?: Reply }>()
const emit = defineEmits<{ sent: [reply: Reply]; cancel: [] }>()
const store = useForumStore()
const { api, upload } = useApi()
const body = ref('')
const image = ref<string>()
const emoji = ref(false)
const busy = ref(false)
const input = ref<HTMLInputElement>()
const area = ref<HTMLTextAreaElement>()
const symbols = ['☀️', '🥰', '✨', '🎮', '🌸', '🍵', '🎐', '🐈', '👍', '😭', '🎉', '🤔']
async function send() {
  if (busy.value || !store.requireUser()) return
  if (!body.value.trim() && !image.value) return area.value?.focus()
  busy.value = true
  try {
    const reply = await api<Reply>(`/posts/${props.id}/comments`, {
      method: 'POST',
      body: { body: body.value, parentId: props.parent?.id, image: image.value },
    })
    emit('sent', reply)
    body.value = ''
    image.value = undefined
    emoji.value = false
    store.notify('评论已发送')
  } catch (e) {
    store.notify(errorText(e))
  } finally {
    busy.value = false
  }
}
async function select(file?: File) {
  if (!file || busy.value || !store.requireUser()) return
  busy.value = true
  try {
    image.value = (await upload(file)).id
  } catch (e) {
    store.notify(errorText(e))
  } finally {
    busy.value = false
    if (input.value) input.value.value = ''
  }
}
function paste(e: ClipboardEvent) {
  const f = e.clipboardData?.files[0]
  if (f?.type.startsWith('image/')) {
    e.preventDefault()
    select(f)
  }
}
function addEmoji(symbol: string) {
  body.value += symbol
  emoji.value = false
  focus()
}
function focus() {
  area.value?.focus()
}
defineExpose({ focus })
</script>
<template>
  <form
    class="composer"
    @submit.prevent="send"
    @drop.prevent="select($event.dataTransfer?.files[0])"
    @dragover.prevent
  >
    <div v-if="parent" class="flex items-center mb-2 gap-2 reply-who">
      <span class="truncate">回复 {{ parent.author.displayName }}</span>
      <button type="button" aria-label="取消回复" @click="emit('cancel')"><X :size="15" /></button>
    </div>
    <textarea
      ref="area"
      v-model="body"
      aria-label="评论内容"
      placeholder="写下你的评论…"
      maxlength="4000"
      @paste="paste"
      @keydown.ctrl.enter.prevent="send"
      @keydown.meta.enter.prevent="send"
    />
    <button
      v-if="image"
      type="button"
      class="flex items-center mb-2 gap-2"
      aria-label="移除图片"
      @click="image = undefined"
    >
      <img :src="mediaURL(image)" alt="评论配图" class="w-16 h-14 rounded object-cover" /><X :size="16" />
    </button>
    <div v-if="emoji" class="grid grid-cols-6 gap-2 mb-3">
      <button v-for="sym in symbols" :key="sym" type="button" @click="addEmoji(sym)">
        {{ sym }}
      </button>
    </div>
    <div class="flex items-center gap-5 muted">
      <button type="button" aria-label="表情" @click="emoji = !emoji"><Smile :size="19" /></button>
      <button type="button" aria-label="添加评论图片" @click="store.requireUser() && input?.click()">
        <Photo :size="18" />
      </button>
      <input
        ref="input"
        type="file"
        hidden
        accept="image/jpeg,image/png,image/webp,image/gif"
        @change="select(input?.files?.[0])"
      />
      <button class="btn warm ml-auto send" type="submit" :disabled="busy">
        {{ busy ? '请稍候…' : '发送' }}
      </button>
    </div>
  </form>
</template>
<style scoped>
.composer {
  border-radius: 10px;
  padding: 18px 16px 17px 18px;
  background: var(--paper);
  border: 1px solid var(--axis);
}
.composer:focus-within {
  border-color: var(--reading-accent);
}
.reply-who {
  font-size: 14px;
  color: var(--reading-accent);
}
.composer textarea {
  display: block;
  width: 100%;
  min-height: var(--composer-height, 133px);
  resize: none;
  font-size: 15px;
  outline: none;
  line-height: 1.75;
  color: var(--txt);
}
.send {
  font-size: 14.6px;
  min-width: 75px;
  min-height: 35px;
  border-radius: 7px;
}
</style>
