import { fitRail, readerWidth } from './navigation'
import type { Doc, Preferences } from '~/types/forum'

export function errorText(err: unknown): string {
  const e = err as { data?: { error?: string }; statusCode?: number; status?: number }
  return (
    e?.data?.error ||
    ((e?.statusCode || e?.status) === 413 ? '文件太大了，请减小后重试' : '请求失败，请检查网络后重试')
  )
}
export function when(iso: string, now: number) {
  const m = Math.floor((now - Date.parse(iso)) / 60000)
  if (m < 1) return '刚刚'
  if (m < 60) return m + ' 分钟前'
  if (m < 1440) return Math.floor(m / 60) + ' 小时前'
  if (m < 2880) return '昨天'
  if (m < 10080) return Math.floor(m / 1440) + ' 天前'
  return iso.slice(0, 10)
}
export function fileSize(n: number) {
  if (n < 1024) return n + ' B'
  if (n < 1048576) return Math.ceil(n / 1024) + ' KB'
  return (n / 1048576).toFixed(1) + ' MB'
}
export function mediaURL(id: string, preview = false) {
  return '/api/media/' + encodeURIComponent(id) + (preview ? '?preview=1' : '')
}
export const statusLabels = { public: '公开', private: '仅自己可见', draft: '草稿', shared: '指定读者' }
export const emptyDoc = (): Doc => ({
  title: '',
  content: '',
  summary: '',
  status: 'draft',
  folder: '',
  topicPath: '',
  category: 'notes',
  tags: [],
  readers: [],
  attachments: [],
})
export const initialPreferences = (): Preferences => ({
  theme: 'light',
  scene: 'auto',
  customId: '',
  customName: '',
  video: false,
  motion: true,
  brightness: 100,
  blur: 0,
  autoplay: true,
  pauseEditing: true,
  compact: false,
  paper: 'auto',
  fontSize: 18,
  tocWidth: readerWidth.initial,
})
export function preferences(source?: Record<string, unknown>): Preferences {
  const p = initialPreferences()
  if (!source || typeof source !== 'object') return p
  for (const [k, v] of Object.entries(p)) {
    if (Object.hasOwn(source, k) && typeof source[k] === typeof v) Object.assign(p, { [k]: source[k] })
  }
  if (!['light', 'auto', 'dark'].includes(p.theme)) p.theme = 'light'
  if (!['auto', 'white', 'cream', 'mint', 'dark'].includes(p.paper)) p.paper = 'auto'
  if (!['auto', 'day', 'night', 'classroom', 'ride', 'custom'].includes(p.scene)) p.scene = 'auto'
  if (!/^[a-f\d-]{36}$/.test(p.customId)) {
    p.customId = ''
    if (p.scene === 'custom') p.scene = 'auto'
  }
  p.customName = p.customName.slice(0, 160)
  p.brightness = Math.max(30, Math.min(100, p.brightness))
  p.blur = Math.max(0, Math.min(20, p.blur))
  p.fontSize = Math.max(14, Math.min(26, p.fontSize))
  p.tocWidth = fitRail(p.tocWidth)
  return p
}
export const scenes = [
  { id: 'day', title: '海风站 · 昼' },
  { id: 'classroom', title: '放学以后' },
  { id: 'night', title: '海风站 · 夜' },
  { id: 'ride', title: '海边的电车' },
] as const

export function saveFile(blob: Blob, name: string) {
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = name.replace(/[\\/:*?"<>|]/g, '-')
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 5000)
}
