import { defineStore } from 'pinia'
import type { Models, User, Preferences } from '~/types/forum'

export const useForumStore = defineStore('forum', () => {
  const { api } = useApi()
  const guestPrefs = useCookie<Record<string, unknown>>('emt_theme', { sameSite: 'lax', maxAge: 31536000 })
  const user = ref<User | null>(null)
  const unread = ref(0)
  const categories = ref<Models['Category'][]>([])
  const time = ref(Date.now())
  const prefs = ref<Preferences>(preferences(guestPrefs.value))
  const preview = ref<Preferences>()
  const current = computed(() => preview.value || prefs.value)
  const systemDark = ref(false)
  const reduceMotion = ref(false)
  const dark = computed(() =>
    current.value.theme === 'auto' ? systemDark.value : current.value.theme === 'dark',
  )
  const paper = computed(() =>
    current.value.paper === 'auto' ? (dark.value ? 'dark' : 'cream') : current.value.paper,
  )
  const scene = computed(() =>
    current.value.scene === 'auto' ? (dark.value ? 'night' : 'day') : current.value.scene,
  )
  const paused = ref(false)
  const auth = ref<'' | 'register' | 'login' | 'recover' | 'password'>('')
  const toast = ref('')
  const online = ref(true)
  const searchOpen = ref(false)
  const backgroundOpen = ref(false)
  const recoveryCode = ref('')
  const admin = computed(() => user.value?.role === 'admin')
  const category = (slug: string) => categories.value.find(c => c.slug === slug)
  const age = (iso: string) => when(iso, time.value)
  let timer: ReturnType<typeof setTimeout>
  let pending: Promise<unknown> = Promise.resolve()

  function notify(message: string) {
    toast.value = message
    clearTimeout(timer)
    timer = setTimeout(() => {
      toast.value = ''
    }, 3800)
  }
  function requireUser() {
    if (user.value) return true
    auth.value = 'login'
    return false
  }
  function adopt(data: Models['Auth'] | Models['Me']) {
    user.value = data.user
    unread.value = 'unread' in data ? data.unread : 0
    prefs.value = preferences(
      data.user && data.settings && Object.keys(data.settings).length ? data.settings : guestPrefs.value,
    )
    if ('recoveryCode' in data) recoveryCode.value = data.recoveryCode || ''
    paused.value = !prefs.value.autoplay
    online.value = true
  }
  async function boot() {
    try {
      const [me, cats] = await Promise.all([
        api<Models['Me']>('/me'),
        api<Models['Category'][]>('/categories'),
      ])
      adopt(me)
      categories.value = cats
    } catch {
      online.value = false
    }
  }
  async function refreshUnread() {
    if (!user.value || document.hidden) return
    try {
      const me = await api<Models['Me']>('/me')
      if (me.user?.id === user.value?.id) unread.value = me.unread
      else if (me.user && user.value) {
        // Let the editor back up unsent changes under their original owner first.
        window.location.reload()
      } else if (!me.user) {
        user.value = null
        unread.value = 0
        notify('登录已过期，请重新登录')
      }
    } catch {
      /* Retry on next focus. */
    }
  }
  function configure(patch: Partial<Preferences>) {
    prefs.value = preferences({ ...prefs.value, ...patch })
    if (!user.value) {
      guestPrefs.value = { ...prefs.value }
      return Promise.resolve()
    }
    const body = { ...prefs.value }
    pending = pending
      .then(() => api('/me/settings', { method: 'PUT', body }))
      .catch(err => notify('设置未能同步，' + errorText(err)))
    return pending
  }
  function switchTheme() {
    const theme = dark.value ? 'light' : 'dark'
    const scene = ['day', 'night'].includes(prefs.value.scene) ? 'auto' : prefs.value.scene
    return configure({ theme, scene, paper: 'auto' })
  }
  async function copy(value: string, success = '已复制') {
    try {
      await navigator.clipboard.writeText(value)
      notify(success)
    } catch {
      window.prompt('请手动复制', value)
    }
  }
  return {
    user,
    unread,
    time,
    categories,
    category,
    prefs,
    preview,
    current,
    dark,
    systemDark,
    reduceMotion,
    paper,
    scene,
    paused,
    auth,
    searchOpen,
    backgroundOpen,
    recoveryCode,
    admin,
    age,
    toast,
    notify,
    requireUser,
    adopt,
    boot,
    online,
    refreshUnread,
    configure,
    switchTheme,
    copy,
  }
})
