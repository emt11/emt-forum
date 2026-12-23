<script setup lang="ts">
import {
  Check,
  Images,
  X,
  Pause,
  Play,
  ChevronRight,
  ChevronLeft,
  CloudUpload,
  RotateCcw,
  Moon,
  Sun,
  Trash2,
} from '@lucide/vue'
import { DialogRoot, DialogPortal, DialogTitle, DialogContent } from 'reka-ui'
import type { Media, Preferences } from '~/types/forum'

const store = useForumStore()
const { api, upload } = useApi()
const backupPause = store.paused
const p = ref<Preferences>({ ...store.prefs })
store.preview = p.value
const tab = ref(p.value.scene === 'custom' ? 2 : p.value.motion ? 0 : 1)
const choices = computed(() => (tab.value === 0 ? scenes.slice(0, 3) : scenes))
const name = computed(() => scenes.find(s => s.id === store.scene)?.title || store.current.customName)
const themes = [
  { id: 'auto', label: '跟随系统' },
  { id: 'light', label: '日间' },
  { id: 'dark', label: '夜间' },
] as const
const uploads = ref<Media[]>([])
const input = ref<HTMLInputElement>()
const progress = ref('')
const error = ref('')
const dragging = ref(false)
let retry: ReturnType<typeof setTimeout>
let disposed = false
onUnmounted(() => {
  disposed = true
  clearTimeout(retry)
  store.preview = undefined
})

function close(save: boolean) {
  if (save) {
    store.configure(p.value)
    if (!p.value.autoplay) store.paused = true
  } else store.paused = backupPause
  store.backgroundOpen = false
}
function setTheme(theme: Preferences['theme']) {
  p.value.theme = theme
  p.value.paper = 'auto'
}
function reset() {
  Object.assign(p.value, initialPreferences(), { compact: p.value.compact, fontSize: p.value.fontSize })
  tab.value = 0
  store.paused = store.reduceMotion
}
function preset(id: Preferences['scene']) {
  p.value.scene = id
  p.value.motion = tab.value === 0
  store.paused = store.reduceMotion || !p.value.autoplay
}
function move(step: number) {
  if (tab.value === 2) tab.value = 0
  const i = choices.value.findIndex(s => s.id === store.scene)
  preset(choices.value[(Math.max(0, i) + step + choices.value.length) % choices.value.length]!.id)
}
function selectFile(m: Media) {
  if (m.state !== 'ready') return
  const video = m.mime.startsWith('video/') || m.mime === 'image/gif'
  Object.assign(p.value, { customId: m.id, customName: m.name, video, motion: video, scene: 'custom' })
  store.paused = store.reduceMotion || !p.value.autoplay
}
async function refresh() {
  if (!store.user || disposed) return
  clearTimeout(retry)
  try {
    uploads.value = await api<Media[]>('/media?kind=background')
    if (!disposed && uploads.value.some(f => f.state === 'processing')) retry = setTimeout(refresh, 2500)
  } catch (err) {
    error.value = errorText(err)
  }
}
watch(
  [tab, () => store.user?.id],
  () => {
    if (tab.value === 2) refresh()
  },
  { immediate: true },
)
async function add(file?: File) {
  dragging.value = false
  if (!file || progress.value || !store.requireUser()) return
  progress.value = '正在上传…'
  error.value = ''
  try {
    const m = await upload(file, 'background')
    if (disposed) return
    tab.value = 2
    await refresh()
    if (m.state === 'ready') selectFile(m)
    else store.notify('正在生成静音循环视频，处理完成后即可选择')
  } catch (err) {
    error.value = errorText(err)
  } finally {
    progress.value = ''
    if (input.value) input.value.value = ''
  }
}
async function remove(file: Media) {
  if (!confirm('确定从我的上传中删除「' + file.name + '」？')) return
  try {
    await api('/media/' + file.id, { method: 'DELETE' })
    const clear = { scene: 'auto' as const, motion: true, customId: '', customName: '', video: false }
    if (p.value.customId === file.id) Object.assign(p.value, clear)
    if (store.prefs.customId === file.id) await store.configure(clear)
    await refresh()
  } catch (err) {
    error.value = errorText(err)
  }
}
</script>
<template>
  <DialogRoot :open="true" @update:open="v => !v && close(false)">
    <DialogPortal>
      <DialogContent
        class="studio"
        :aria-describedby="undefined"
        @escape-key-down="
          e => {
            if (store.auth) e.preventDefault()
          }
        "
      >
        <div inert><SiteHeader :active="0" preview /></div>
        <div class="stage"><Scenery full /></div>
        <div class="carousel">
          <button
            v-if="p.motion"
            :aria-label="store.paused ? '播放预览' : '暂停预览'"
            @click="store.paused = !store.paused"
          >
            <Play v-if="store.paused" :size="16" fill="currentColor" /><Pause
              v-else
              :size="16"
              fill="currentColor"
            />
          </button>
          <span class="truncate">{{ name }}</span>
          <button aria-label="上一张" @click="move(-1)"><ChevronLeft :size="18" /></button>
          <button aria-label="下一张" @click="move(1)"><ChevronRight :size="18" /></button>
        </div>
        <section class="choices">
          <div class="flex items-center justify-between">
            <DialogTitle class="flex items-center gap-3"
              ><Images :size="24" class="accent" />背景设置</DialogTitle
            >
            <button class="icon-btn muted" aria-label="关闭背景设置" @click="close(false)">
              <X :size="20" />
            </button>
          </div>
          <div class="tabs">
            <button
              v-for="(t, i) in ['动态背景', '静态图片', '我的上传']"
              :key="t"
              :class="{ active: tab === i }"
              @click="tab = i"
            >
              {{ t }}
            </button>
          </div>
          <div v-if="tab !== 2" class="presets">
            <button
              v-for="s in choices"
              :key="s.id"
              class="choice"
              :class="{ active: s.id === store.scene && p.motion === (tab === 0) }"
              @click="preset(s.id)"
            >
              <img
                :src="'/art/' + s.id + '.webp'"
                alt=""
                :style="{ objectPosition: s.id === 'classroom' ? '30% center' : '91% center' }"
              />
              <span class="tick"><Check :size="14" /></span
              ><span v-if="tab === 0" class="mini"><Play :size="9" fill="currentColor" /></span>
              {{ s.title }}
            </button>
          </div>
          <div v-else-if="uploads.length" class="presets">
            <div v-for="m in uploads" :key="m.id" class="relative min-w-0">
              <button
                class="choice"
                :disabled="m.state !== 'ready'"
                :class="{ active: store.scene === 'custom' && m.id === p.customId }"
                @click="selectFile(m)"
              >
                <img v-if="m.state === 'ready'" :src="mediaURL(m.id, true)" alt="" />
                <span v-else class="pending">{{ m.state === 'processing' ? '转码中…' : '处理失败' }}</span>
                <span class="truncate block">{{ m.name }}</span>
              </button>
              <button class="trash" :aria-label="'删除 ' + m.name" @click="remove(m)">
                <Trash2 :size="15" />
              </button>
            </div>
          </div>
          <p v-else class="muted py-7 text-sm">
            {{ store.user ? '还没有上传背景。' : '登录后可以上传自己的背景。' }}
          </p>
          <button
            class="upload-zone"
            :class="{ dragging }"
            :disabled="!!progress"
            @click="store.requireUser() && input?.click()"
            @dragover.prevent="dragging = true"
            @dragleave="dragging = false"
            @drop.prevent="add($event.dataTransfer?.files[0])"
          >
            <CloudUpload :size="29" class="accent" />
            <span class="text-left"
              ><b>{{ progress || (tab === 0 ? '上传自己的动态背景' : '上传自己的背景') }}</b>
              <span class="hint block mt-1"
                >点击选择或拖入
                {{ tab === 0 ? 'MP4、WebM、GIF' : tab === 1 ? 'JPG、PNG、WebP' : '图片或视频' }}</span
              >
            </span>
          </button>
          <input
            ref="input"
            type="file"
            hidden
            :accept="
              tab === 0
                ? 'video/mp4,video/webm,image/gif'
                : tab === 1
                  ? 'image/jpeg,image/png,image/webp'
                  : 'image/jpeg,image/png,image/webp,image/gif,video/mp4,video/webm'
            "
            @change="add(input?.files?.[0])"
          />
          <p v-if="error" role="alert" class="danger mt-3 text-sm">{{ error }}</p>
          <hr />
          <div class="line theme">
            <span>界面主题</span>
            <div class="segmented">
              <button
                v-for="t in themes"
                :key="t.id"
                :class="{ active: p.theme === t.id }"
                @click="setTheme(t.id)"
              >
                <Moon v-if="t.id === 'dark'" :size="15" /><Sun v-if="t.id === 'light'" :size="15" />{{
                  t.label
                }}
              </button>
            </div>
          </div>
          <label class="line"
            ><span>背景亮度</span
            ><input
              v-model.number="p.brightness"
              aria-label="背景亮度"
              type="range"
              min="30"
              max="100"
              :style="{ '--pos': (p.brightness - 30) / 0.7 + '%' }"
            /><output>{{ p.brightness }}%</output></label
          >
          <label class="line"
            ><span>背景模糊</span
            ><input
              v-model.number="p.blur"
              aria-label="背景模糊"
              type="range"
              min="0"
              max="20"
              :style="{ '--pos': p.blur * 5 + '%' }"
            /><output>{{ p.blur }} px</output></label
          >
          <hr class="tight" />
          <div class="line">
            <span>自动播放</span
            ><SwitchButton
              v-model="p.autoplay"
              label="自动播放"
              @update:model-value="v => (store.paused = !v)"
            />
          </div>
          <div class="line">
            <span>写作时暂停</span><SwitchButton v-model="p.pauseEditing" label="写作时暂停" />
          </div>
          <hr class="last" />
          <footer>
            <button class="action mr-auto" @click="reset"><RotateCcw :size="17" />恢复默认</button>
            <button class="btn" @click="close(false)">取消</button>
            <button class="btn primary" @click="close(true)">应用背景</button>
          </footer>
        </section>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
<style scoped>
.studio {
  position: fixed;
  z-index: 80;
  inset: 0;
  outline: none;
  background: var(--bg);
}
.stage {
  position: absolute;
  inset: var(--hdr) 0 0;
}
.carousel {
  position: absolute;
  bottom: 43px;
  left: 56px;
  height: 47px;
  display: flex;
  align-items: center;
  color: white;
  padding: 0 9px 0 5px;
  background: #111d2fd9;
  border: 1px solid #ffffff48;
  border-radius: 28px;
  font-weight: 500;
}
.carousel span {
  width: 119px;
  padding-left: 18px;
  border-left: 1px solid #ffffff42;
  line-height: 20px;
  margin-left: 8px;
}
.carousel button {
  width: 34px;
  height: 38px;
  display: grid;
  place-items: center;
}
.choices {
  overscroll-behavior: contain;
  position: absolute;
  right: 3vw;
  width: min(530px, 54vw);
  top: calc(var(--hdr) + clamp(18px, 3.58vh, 38px));
  max-height: calc(100dvh - var(--hdr) - clamp(36px, 7.25vh, 77px));
  overflow: auto;
  padding: 29px 31px 25px;
  background: color-mix(in srgb, var(--nav) 98%, transparent);
  border: 1px solid color-mix(in srgb, var(--axis) 86%, transparent);
  border-radius: 17px;
  box-shadow: 0 12px 36px #060c2324;
  scrollbar-width: thin;
}
h2 {
  font-size: 23px;
}
.tabs {
  margin-top: 14px;
  gap: 44px;
  border-color: var(--axis);
}
.tabs button {
  font-size: 16.5px;
  min-height: 60px;
  color: var(--mute);
}
.tabs button.active {
  color: var(--prime);
}
.presets {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  padding: 29px 0 27px;
  gap: 18px 14px;
}
.choice {
  position: relative;
  font-weight: 500;
  width: 100%;
  color: var(--txt);
  font-size: 15px;
}
.choice img,
.pending {
  width: 100%;
  aspect-ratio: 146/95;
  object-fit: cover;
  border-radius: 7px;
  margin-bottom: 11px;
  background: var(--soft);
}
.pending {
  display: grid;
  place-items: center;
}
.choice.active {
  color: var(--prime);
}
.choice.active img {
  outline: 2px solid var(--prime);
  outline-offset: 2px;
}
.tick,
.mini,
.trash {
  position: absolute;
  display: grid;
  place-items: center;
  border-radius: 50%;
  background: #0d182ebd;
  color: white;
}
.tick {
  display: none;
  width: 20px;
  height: 20px;
  top: 6px;
  right: 6px;
  background: var(--accent);
  color: var(--on);
}
.active .tick {
  display: grid;
}
.mini {
  width: 19px;
  height: 19px;
  bottom: 41px;
  left: 8px;
}
.trash {
  top: 6px;
  right: 6px;
  height: 28px;
  width: 28px;
}
.upload-zone {
  width: 100%;
  border: 1.5px dashed color-mix(in srgb, var(--muter) 75%, transparent);
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 16px;
  background: color-mix(in srgb, var(--soft) 75%, transparent);
  min-height: 97px;
  border-radius: 9px;
}
.upload-zone b {
  font-weight: 600;
  color: var(--ink);
  font-size: 16.5px;
}
.upload-zone:hover,
.upload-zone.dragging {
  background: var(--focus);
  border-color: var(--prime);
}
hr {
  margin: 32px 0 16px;
  border-color: var(--axis);
}
hr.tight {
  margin: 9px 0 13px;
}
hr.last {
  margin: 15px 0 25px;
}
.line {
  display: flex;
  justify-content: space-between;
  align-items: center;
  min-height: 60px;
  font-weight: 500;
}
.line.theme {
  min-height: 61px;
  margin-bottom: 4px;
}
.line > span {
  min-width: 104px;
}
.segmented {
  width: 300px;
  font-size: 15px;
}
.segmented button {
  min-height: 34px;
}
output {
  width: 66px;
  font: 500 15px var(--latin);
  text-align: right;
}
input[type='range'] {
  flex: 1;
  appearance: none;
  background: linear-gradient(to right, var(--accent) var(--pos), var(--axis) var(--pos));
  height: 4px;
  border-radius: 4px;
}
input[type='range']::-webkit-slider-thumb {
  appearance: none;
  width: 14px;
  height: 14px;
  border-radius: 50%;
  border: 1px solid var(--nav);
  background: var(--accent);
}
footer {
  display: flex;
  gap: 14px;
  align-items: center;
}
footer button {
  font-size: 15px;
}
footer .btn {
  min-height: 42px;
  padding: 0 25px;
}
footer .primary {
  min-width: 119px;
}
/* Keep Apply and Cancel within reach on shorter screens and long upload lists. */
@media (max-height: 1020px), (max-width: 1060px) {
  .choices {
    padding-bottom: 0;
  }
  footer {
    position: sticky;
    z-index: 2;
    background: var(--nav);
    bottom: 0;
    padding: 14px 0 18px;
    border-top: 1px solid var(--axis);
  }
  hr.last {
    margin: 10px 0 0;
    border: 0;
  }
}
@media (min-width: 741px) and (max-height: 965px) {
  .choices {
    padding: 20px 25px 0;
    top: calc(var(--hdr) + 18px);
    max-height: calc(100dvh - var(--hdr) - 36px);
  }
  .tabs {
    margin-top: 8px;
  }
  .tabs button {
    min-height: 46px;
  }
  .presets {
    padding: 18px 0 19px;
  }
  .choice img,
  .pending {
    margin-bottom: 6px;
    max-height: clamp(65px, 10dvh, 96px);
  }
  .mini {
    bottom: 36px;
  }
  .upload-zone {
    min-height: clamp(70px, 9dvh, 82px);
  }
  hr {
    margin: 18px 0 7px;
  }
  hr.tight {
    margin: 6px 0;
  }
  .line,
  .line.theme {
    min-height: clamp(44px, 5.8dvh, 56px);
  }
  h2 {
    font-size: 21px;
  }
  footer .btn {
    min-height: 38px;
  }
}
@media (max-width: 1060px) {
  .choices {
    width: min(530px, 67vw);
    padding: 22px 22px 0;
  }
  .carousel {
    left: 17px;
  }
}
@media (max-width: 740px) {
  .choices {
    border-radius: 19px 19px 0 0;
    inset: auto 0 0;
    width: 100%;
    max-height: 70dvh;
    padding: 18px 20px 0;
  }
  .carousel {
    height: 35px;
    bottom: calc(70dvh + 12px);
    font-size: 13px;
  }
  .carousel span {
    width: 94px;
    padding-left: 12px;
  }
  .carousel button {
    width: 28px;
  }
  .tabs {
    margin-top: 8px;
    gap: 23px;
  }
  .tabs button {
    min-height: 47px;
    font-size: 15px;
  }
  .line {
    min-height: 46px;
    font-size: 14px;
  }
  .line > span {
    min-width: 76px;
  }
  .segmented {
    font-size: 13px;
    max-width: 245px;
  }
  .segmented button {
    padding: 0 6px;
    gap: 4px;
  }
  .segmented .lucide {
    display: none;
  }
  .presets {
    padding: 21px 0;
    gap: 12px;
  }
  .choice {
    font-size: 13px;
  }
  .choice img {
    margin-bottom: 6px;
  }
  .mini {
    bottom: 31px;
    left: 4px;
  }
  footer {
    gap: 8px;
    padding: 13px 0 calc(13px + env(safe-area-inset-bottom));
  }
  footer button {
    font-size: 14px;
  }
  footer .btn {
    padding: 0 12px;
  }
  footer .primary {
    min-width: 0;
  }
  hr {
    margin: 19px 0 8px;
  }
  .stage {
    bottom: 66dvh;
  }
  .scene.full.classroom img {
    object-position: 50% 50%;
  }
}
</style>
