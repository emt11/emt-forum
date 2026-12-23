import type { Doc, Post, Models, Media } from '~/types/forum'
import { toDoc, tutorial, artURL, emptyBuffer } from '~/utils/writing'

interface Backup {
  doc: Doc
  revision: number
  updated: number
}

export function useWriter() {
  const route = useRoute()
  const store = useForumStore()
  const { api, upload } = useApi()
  const postId = ref(Number(route.query.id) || 0)
  const template = !postId.value && route.query.template === 'ue5'
  const doc = ref<Doc>(template ? tutorial() : emptyDoc())
  const revision = ref(0)
  const ready = ref(false)
  const dirty = ref(false)
  const localSaved = ref(false)
  const saving = ref(false)
  const error = ref('')
  const conflict = ref(false)
  const original = ref<Doc['status']>('draft')
  const cached = ref<Backup>()
  const owner = ref(store.user?.id || 0)
  const storageKey = computed(
    () => 'emt:' + (owner.value || 'guest') + ':' + (postId.value || (template ? 'sample' : 'new')),
  )
  const label = computed(() => {
    if (!ready.value) return '准备编辑'
    if (saving.value) return '正在保存…'
    if (conflict.value) return '有更新版本'
    if (error.value) return '保存未完成'
    if (localSaved.value)
      return owner.value && original.value !== 'draft' ? '本机已保存 · 未发布' : '已保存到本机'
    if (dirty.value) return '待保存'
    if (postId.value) return '已自动保存'
    return template ? '试写示例' : '新草稿'
  })
  let timer: ReturnType<typeof setTimeout>
  let bufferTimer: ReturnType<typeof setTimeout>
  let queue: Promise<Post | undefined> = Promise.resolve(undefined)
  let serial = 0
  let assigning = false
  let closed = false
  let leaving = false
  let materializing: Promise<Media> | undefined

  function backup() {
    if (!ready.value || !dirty.value || (!postId.value && emptyBuffer(doc.value))) return
    try {
      localStorage.setItem(
        storageKey.value,
        JSON.stringify({ doc: doc.value, revision: revision.value, updated: Date.now() }),
      )
      localSaved.value = true
    } catch {
      localSaved.value = false
      if (!owner.value || original.value !== 'draft') error.value = '浏览器无法保存草稿，请先下载当前版本'
    }
  }
  function discard(key: string) {
    try {
      localStorage.removeItem(key)
    } catch {
      /* The editor also works with storage disabled. */
    }
  }
  function loadLocal() {
    try {
      const item = localStorage.getItem(storageKey.value)
      if (!item) return
      const local: Backup = JSON.parse(item)
      if (!local.doc || typeof local.doc.content !== 'string' || !Array.isArray(local.doc.attachments)) return
      if (postId.value && local.revision !== revision.value) {
        cached.value = local
        return
      }
      doc.value = toDoc(local.doc)
      dirty.value = true
      localSaved.value = true
    } catch {
      /* Ignore malformed data from an old browser version. */
    }
  }
  async function initialize() {
    if (ready.value || closed) return
    error.value = ''
    if (postId.value && !store.requireUser()) return
    owner.value = store.user?.id || 0
    try {
      if (postId.value) {
        const p = await api<Post>('/posts/' + postId.value)
        if (p.authorId !== owner.value) {
          error.value = '只能编辑自己的文章'
          return
        }
        original.value = p.status
        revision.value = p.revision
        doc.value = toDoc(p)
      } else if (route.query.category && store.category(String(route.query.category))) {
        doc.value.category = String(route.query.category)
        if (typeof route.query.topicPath === 'string') doc.value.topicPath = route.query.topicPath
        if (typeof route.query.tag === 'string' && route.query.tag.trim())
          doc.value.tags = [route.query.tag.trim()]
      }
      loadLocal()
      ready.value = true
      if (dirty.value && original.value === 'draft' && owner.value) schedule()
    } catch (err) {
      error.value = errorText(err)
    }
  }
  function schedule() {
    clearTimeout(timer)
    if (original.value === 'draft' && owner.value && !conflict.value && !cached.value && !closed) {
      timer = setTimeout(() => {
        void save()
      }, 1300)
    }
  }
  watch(
    doc,
    () => {
      if (!ready.value || assigning) return
      serial++
      dirty.value = true
      localSaved.value = false
      if (!conflict.value) error.value = ''
      clearTimeout(bufferTimer)
      if (!postId.value && emptyBuffer(doc.value)) {
        discard(storageKey.value)
        clearTimeout(timer)
        dirty.value = false
        return
      }
      bufferTimer = setTimeout(backup, 220)
      schedule()
    },
    { deep: true, flush: 'sync' },
  )
  watch(
    () => store.user?.id,
    userId => {
      if (!ready.value) {
        if (userId) initialize()
        return
      }
      if (!userId || (owner.value && owner.value !== userId)) {
        backup()
        error.value = '登录账号已变更，请重新登录或下载当前内容'
        return
      }
      if (!owner.value && userId) {
        const old = storageKey.value
        owner.value = userId
        if (dirty.value) {
          backup()
          if (localSaved.value) discard(old)
          schedule()
        }
      }
    },
  )
  async function convertExample() {
    const file = doc.value.attachments.find(a => a.id === 'template-alley')
    if (!file || !store.user) return
    if (!materializing) {
      materializing = fetch(artURL(file)).then(async res => {
        if (!res.ok) throw new Error('示例图片不存在')
        return upload(new File([await res.blob()], 'alley.webp', { type: 'image/webp' }))
      })
    }
    try {
      const media = await materializing
      assigning = true
      file.id = media.id
      file.size = media.size
    } catch (err) {
      materializing = undefined
      throw err
    } finally {
      assigning = false
    }
  }
  async function persist(status?: Doc['status']) {
    if (!ready.value || cached.value || conflict.value) return
    if (!status && (!dirty.value || original.value !== 'draft' || (!postId.value && emptyBuffer(doc.value))))
      return
    if (!store.user || store.user.id !== owner.value) {
      backup()
      error.value = '登录账号已变更，请重新登录或下载当前内容'
      return
    }
    saving.value = true
    error.value = ''
    try {
      await convertExample()
      const oldKey = storageKey.value
      const request = serial
      const isNew = !postId.value
      const next = status || 'draft'
      const body = { ...toDoc(doc.value), status: next, revision: revision.value }
      const p = await api<Post>(isNew ? '/posts' : '/posts/' + postId.value, {
        method: isNew ? 'POST' : 'PUT',
        body,
      })
      postId.value = p.id
      revision.value = p.revision
      original.value = next
      assigning = true
      doc.value.status = next
      assigning = false
      discard(oldKey)
      if (request === serial) {
        localSaved.value = false
        dirty.value = false
      } else {
        backup()
        schedule()
      }
      if (isNew && !closed && !leaving && !status)
        await navigateTo({ path: '/editor', query: { id: p.id } }, { replace: true })
      return p
    } catch (err) {
      error.value = errorText(err)
      if ((err as { status?: number }).status === 409) conflict.value = true
      backup()
      return undefined
    } finally {
      saving.value = false
    }
  }
  function save(status?: Doc['status']) {
    clearTimeout(timer)
    if (status && !store.requireUser()) return Promise.resolve(undefined)
    queue = queue.then(() => persist(status))
    return queue
  }
  async function manualSave() {
    backup()
    if (original.value === 'draft' && store.user) await save()
    if (error.value) store.notify(error.value)
    else store.notify(original.value !== 'draft' ? '修改已保存在本机，点击「更新」后生效' : label.value)
  }
  function restore(snapshot: Doc) {
    doc.value = { ...toDoc(snapshot), status: original.value }
    cached.value = undefined
    backup()
    schedule()
  }
  function ignoreCached() {
    cached.value = undefined
    discard(storageKey.value)
  }
  async function download(plain: boolean) {
    const name = (doc.value.title.trim() || '未命名笔记').slice(0, 100)
    const md = new Blob([doc.value.content], { type: 'text/markdown;charset=utf-8' })
    if (plain) return saveFile(md, name + '.md')
    try {
      if (store.user && store.user.id === owner.value) {
        await convertExample()
        const zip = await $fetch<Blob>('/api/export', {
          method: 'POST',
          body: toDoc(doc.value),
          responseType: 'blob',
        })
        saveFile(zip, name + '.zip')
      } else {
        const { zipSync, strToU8 } = await import('fflate')
        const files: Record<string, Uint8Array> = {
          [name.replace(/[\\/:*?"<>|]/g, '-') + '.md']: strToU8(doc.value.content),
        }
        for (const a of doc.value.attachments) {
          if (a.id !== 'template-alley') throw new Error('需要登录')
          const res = await fetch(artURL(a))
          if (!res.ok) throw new Error('示例图片不存在')
          files[a.path] = new Uint8Array(await res.arrayBuffer())
        }
        saveFile(new Blob([new Uint8Array(zipSync(files))], { type: 'application/zip' }), name + '.zip')
      }
    } catch {
      store.notify('无法打包，请检查登录状态和图片，或先下载 MD')
    }
  }
  async function importFiles(files: File[]): Promise<Models['Imported'] | undefined> {
    if (!files.length || !store.requireUser()) return
    const body = new FormData()
    for (const f of files) body.append('files', f)
    const data = await api<Models['Imported']>('/import', { method: 'POST', body })
    doc.value = {
      ...emptyDoc(),
      category: doc.value.category,
      topicPath: doc.value.topicPath,
      tags: doc.value.tags,
      folder: doc.value.folder,
      status: original.value,
      title: data.title,
      content: data.content,
      attachments: data.attachments,
    }
    return data
  }
  function onExit(e: BeforeUnloadEvent) {
    backup()
    if (dirty.value && !localSaved.value) {
      e.preventDefault()
      e.returnValue = ''
    }
  }
  onMounted(() => {
    initialize()
    window.addEventListener('beforeunload', onExit)
    window.addEventListener('pagehide', backup)
  })
  onBeforeRouteLeave(async () => {
    // A first draft can acquire its id while the router is already navigating away.
    // Avoid replacing the intended destination with the editor's new URL.
    leaving = true
    backup()
    if (dirty.value && owner.value && original.value === 'draft' && !conflict.value) await save()
    if (dirty.value && !localSaved.value && !confirm('更改尚未保存，确定离开编辑器？')) {
      leaving = false
      return false
    }
  })
  onBeforeUnmount(() => {
    closed = true
    clearTimeout(timer)
    clearTimeout(bufferTimer)
    window.removeEventListener('beforeunload', onExit)
    window.removeEventListener('pagehide', backup)
  })
  return {
    postId,
    template,
    doc,
    revision,
    ready,
    dirty,
    saving,
    error,
    conflict,
    original,
    cached,
    label,
    save,
    initialize,
    manualSave,
    restore,
    ignoreCached,
    download,
    importFiles,
  }
}
