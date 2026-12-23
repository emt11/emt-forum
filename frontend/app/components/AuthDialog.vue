<script setup lang="ts">
import { Copy, KeyRound, UserRound } from '@lucide/vue'
import type { Models } from '~/types/forum'

const store = useForumStore()
const { api } = useApi()
const username = ref('')
const password = ref('')
const code = ref('')
const old = ref('')
const error = ref('')
const busy = ref(false)
const titles = {
  login: '登录',
  register: '注册',
  recover: '找回密码',
  password: '修改密码',
  '': '保存恢复码',
}
const changing = computed(() => store.auth === 'password')
watch(
  () => store.auth,
  () => {
    error.value = ''
    password.value = ''
    old.value = ''
    code.value = ''
  },
)
async function submit() {
  if (busy.value || !store.auth) return
  error.value = ''
  busy.value = true
  try {
    const data = await api<Models['Auth']>(changing.value ? '/me/password' : '/' + store.auth, {
      method: 'POST',
      body: {
        username: username.value.trim(),
        password: password.value,
        code: code.value.trim(),
        old: old.value,
      },
    })
    store.adopt(data)
    store.auth = ''
    if (!data.recoveryCode) store.notify('欢迎回来，' + data.user.displayName)
    await store.refreshUnread()
  } catch (err) {
    error.value = errorText(err)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <BaseDialog :title="titles[store.auth]" :locked="!!store.recoveryCode || busy" @close="store.auth = ''">
    <template #icon
      ><KeyRound v-if="store.recoveryCode" :size="22" class="accent" /><UserRound
        v-else
        :size="22"
        class="accent"
    /></template>
    <div v-if="store.recoveryCode" class="stack">
      <p class="text-sm">
        请将恢复码保存在安全的地方。它只显示这一次，忘记密码时可凭用户名和恢复码重设密码。
      </p>
      <button
        class="recovery"
        aria-label="复制恢复码"
        @click="store.copy(store.recoveryCode, '恢复码已复制')"
      >
        <code>{{ store.recoveryCode }}</code><Copy :size="18" />
      </button>
      <button class="btn primary" @click="store.recoveryCode = ''">已妥善保存</button>
    </div>
    <form v-else class="stack" @submit.prevent="submit">
      <label v-if="!changing" class="field"
        >用户名
        <input
          v-model="username"
          class="control"
          required
          autocomplete="username"
          maxlength="24"
          placeholder="用户名"
        />
        <span v-if="store.auth === 'register'" class="hint"
          >2 至 24 个汉字、英文字母、数字、短横线或下划线。</span
        >
      </label>
      <label v-if="store.auth === 'recover'" class="field"
        >恢复码<input
          v-model="code"
          class="control"
          required
          autocomplete="off"
          placeholder="上次保存的恢复码"
      /></label>
      <label v-if="changing" class="field"
        >当前密码<input
          v-model="old"
          class="control"
          type="password"
          required
          autocomplete="current-password"
      /></label>
      <label class="field"
        >{{ ['recover', 'password'].includes(store.auth) ? '新密码' : '密码' }}
        <input
          v-model="password"
          class="control"
          type="password"
          required
          :autocomplete="store.auth === 'login' ? 'current-password' : 'new-password'"
          placeholder="8 至 72 字节"
        />
      </label>
      <p v-if="error" class="text-sm danger" role="alert">{{ error }}</p>
      <button type="submit" :disabled="busy" class="btn primary">
        {{ busy ? '请稍候…' : titles[store.auth] }}
      </button>
      <div v-if="!changing" class="flex justify-between text-sm">
        <button v-if="store.auth !== 'login'" type="button" class="accent" @click="store.auth = 'login'">
          返回登录
        </button>
        <template v-else>
          <button type="button" class="accent" @click="store.auth = 'register'">注册新账号</button>
          <button type="button" class="muted" @click="store.auth = 'recover'">忘记密码</button>
        </template>
      </div>
    </form>
  </BaseDialog>
</template>
<style scoped>
.recovery {
  display: flex;
  align-items: center;
  gap: 10px;
  justify-content: space-between;
  background: var(--soft);
  color: var(--prime);
  padding: 14px;
  border-radius: 9px;
  font-size: 15px;
  word-break: break-all;
}
</style>
