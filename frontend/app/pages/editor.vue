<script setup lang="ts">
import {
  ArrowLeft,
  ChevronDown,
  Send,
  Download,
  FileUp,
  CloudCheck,
  CloudAlert,
  LoaderCircle,
  BookOpen,
  LockKeyhole,
  Globe2,
  Users,
  Eye,
  CodeXml,
  Copy,
  History,
  Image as Photo,
  Plus,
  Package,
  FileText,
  GripVertical,
  Save,
  Ellipsis,
} from '@lucide/vue'
import { DropdownMenuItem as Item } from 'reka-ui'
import type { Doc, Media, Attachment } from '~/types/forum'
import { attachment, imageSyntax, emptyBuffer, type Command } from '~/utils/writing'
import { renderMarkdown } from '~/utils/markdown'

const store = useForumStore()
const route = useRoute()
const { upload } = useApi()
const {
  postId,
  template,
  doc,
  ready,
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
} = useWriter()
useSeoMeta({ title: () => doc.value.title || '写文章', robots: 'noindex, nofollow' })

const mode = ref<'edit' | 'split' | 'preview'>('split')
const full = ref(false)
const sync = ref(true)
const importing = ref(false)
const publishing = ref(false)
const versions = ref(false)
const fileBusy = ref(false)
const publishBusy = ref(false)
const importError = ref('')
const pendingImport = ref(route.query.import === '1')
const input = ref<HTMLInputElement>()
const source = ref<{
  format: (cmd: Command) => void
  insertImage: (text: string) => void
  scrollTo: (fraction: number) => void
}>()
const preview = ref<HTMLElement>()
const split = ref(49.75)
const panes = ref<HTMLElement>()
const warning = ref('')
const mobile = ref(false)
const rendered = shallowRef(renderMarkdown(doc.value.content, doc.value.attachments))
let renderTimer: ReturnType<typeof setTimeout>
let delaySync = 0
function render() {
  clearTimeout(renderTimer)
  rendered.value = renderMarkdown(doc.value.content, doc.value.attachments)
}
watch(
  () => [doc.value.content, doc.value.attachments],
  () => {
    clearTimeout(renderTimer)
    renderTimer = setTimeout(render, doc.value.content.length > 100000 ? 450 : 90)
  },
  { deep: true },
)
function syncPreview(percent: number) {
  if (mode.value !== 'split' || !sync.value || !preview.value) return
  delaySync = performance.now() + 80
  const el = preview.value
  el.scrollTop = (el.scrollHeight - el.clientHeight) * percent
}
function syncSource() {
  if (mode.value !== 'split' || !sync.value || !preview.value || performance.now() < delaySync) return
  const el = preview.value
  source.value?.scrollTo(el.scrollTop / Math.max(1, el.scrollHeight - el.clientHeight))
}
function resize(e: PointerEvent) {
  const el = panes.value
  if (!el || !(e.currentTarget as HTMLElement).hasPointerCapture(e.pointerId)) return
  const rect = el.getBoundingClientRect()
  split.value = Math.max(30, Math.min(70, ((e.clientX - rect.left) / rect.width) * 100))
}
function format(cmd: Command) {
  if (mode.value === 'preview') mode.value = 'edit'
  nextTick(() => source.value?.format(cmd))
}
function insert(file: Attachment) {
  if (mode.value === 'preview') mode.value = 'edit'
  nextTick(() => source.value?.insertImage(imageSyntax(file.path)))
}
function attach(m: Media) {
  const f =
    doc.value.attachments.find(a => a.id === m.id) ||
    attachment(m, doc.value.attachments, rendered.value.missing)
  if (!doc.value.attachments.includes(f)) doc.value.attachments.push(f)
  if (rendered.value.missing.includes(f.path)) store.notify('已补齐图片 ' + f.path)
  else insert(f)
}
function askImage() {
  if (store.requireUser()) input.value?.click()
}
async function addImages(files: File[]) {
  if (!files.length || fileBusy.value || !store.requireUser()) return
  if (files.some(f => /\.(zip|markdown|md)$/i.test(f.name))) {
    if (emptyBuffer(doc.value)) return importSelection(files)
    importing.value = true
    importError.value = '当前文档已有内容，请重新选择文件并确认替换。'
    return
  }
  fileBusy.value = true
  try {
    for (const file of files) {
      if (doc.value.attachments.length >= 100) {
        store.notify('每篇最多 100 张图片')
        break
      }
      attach(await upload(file))
      await nextTick()
    }
  } catch (err) {
    store.notify(errorText(err))
  } finally {
    fileBusy.value = false
    if (input.value) input.value.value = ''
  }
}
function openImport() {
  pendingImport.value = true
  if (!store.requireUser()) return
  pendingImport.value = false
  importError.value = ''
  importing.value = true
}
watch([() => store.user?.id, () => store.recoveryCode, () => store.auth], () => {
  if (pendingImport.value && store.user && !store.recoveryCode && !store.auth) openImport()
})
async function importSelection(files: File[]) {
  importError.value = ''
  fileBusy.value = true
  try {
    const data = await importFiles(files)
    if (!data) return
    importing.value = false
    render()
    store.notify(data.missing.length ? '已导入，缺少 ' + data.missing.length + ' 张图片' : '文档与附件已导入')
  } catch (err) {
    importError.value = errorText(err)
    importing.value = true
  } finally {
    fileBusy.value = false
  }
}
function publish() {
  if (!store.requireUser()) return
  if (!doc.value.content.trim()) {
    store.notify('请先写一点正文')
    return
  }
  render()
  warning.value = ''
  publishing.value = true
}
async function confirm(next: Doc) {
  if (publishBusy.value) return
  publishBusy.value = true
  try {
    const goal = next.status
    doc.value = { ...next, status: original.value }
    const saved = await save(goal)
    if (!saved) {
      warning.value = error.value || '暂时无法保存，请稍后重试'
      return
    }
    publishing.value = false
    store.notify(goal === 'public' ? '文章已发布' : '文章已保存')
    await navigateTo('/post/' + saved.id, { replace: true })
  } finally {
    publishBusy.value = false
  }
}
async function historyOpen() {
  if (!store.requireUser()) return
  if (!postId.value) await save()
  if (!postId.value) {
    store.notify(error.value || '首次保存后可查看历史版本')
    return
  }
  versions.value = true
}
function saveCopy() {
  if (cached.value) saveFile(new Blob([cached.value.doc.content]), '本机副本.md')
}
function keydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && !document.querySelector('[role=dialog]')) full.value = false
  if ((e.ctrlKey || e.metaKey) && e.key === 's') {
    e.preventDefault()
    if (!document.querySelector('[role=dialog]')) manualSave()
  }
}
onMounted(() => {
  const narrow = matchMedia('(max-width:840px)')
  function update() {
    mobile.value = narrow.matches
    if (narrow.matches) {
      if (mode.value === 'split') mode.value = 'edit'
      full.value = false
    }
  }
  update()
  narrow.addEventListener('change', update)
  document.addEventListener('keydown', keydown)
  if (pendingImport.value) openImport()
  onBeforeUnmount(() => {
    clearTimeout(renderTimer)
    narrow.removeEventListener('change', update)
    document.removeEventListener('keydown', keydown)
  })
})
</script>
<template>
  <div class="writer" :class="{ full }">
    <div class="editor-art"><Scenery editing /></div>
    <header class="editor-head">
      <div class="head-first">
        <BrandMark class="desktop-only" />
        <i class="desktop-only" />
        <NuxtLink to="/" class="back"
          ><ArrowLeft :size="19" /><span class="desktop-only">返回论坛</span
          ><span class="mobile-only">论坛</span></NuxtLink
        >
      </div>
      <button
        class="save-state"
        :class="{ danger: error }"
        :title="error || '保存 (Ctrl+S)'"
        @click="manualSave"
      >
        <CloudAlert v-if="error" :size="19" /><LoaderCircle
          v-else-if="saving"
          class="animate-spin"
          :size="19"
        /><CloudCheck v-else :size="20" />{{ label }}
      </button>
      <div class="head-actions">
        <button class="btn desktop-only import" :disabled="!ready" @click="openImport">
          <FileUp :size="17" />导入文档
        </button>
        <DropMenu>
          <template #trigger>
            <button class="btn export desktop-only" :disabled="!ready">
              <Download :size="16" />下载 MD + 图片<ChevronDown :size="14" />
            </button>
          </template>
          <Item @select="download(false)"><Package :size="16" />MD + 图片（ZIP）</Item>
          <Item @select="download(true)"><FileText :size="16" />仅下载 Markdown</Item>
        </DropMenu>
        <DropMenu>
          <template #trigger
            ><button class="icon-btn mobile-only" aria-label="文档操作"><Ellipsis :size="20" /></button
          ></template>
          <Item @select="manualSave"><Save :size="16" />保存</Item>
          <Item @select="openImport"><FileUp :size="16" />导入文档</Item>
          <Item @select="askImage"><Photo :size="16" />插入图片</Item>
          <Item @select="download(false)"><Package :size="16" />下载 MD + 图片</Item>
          <Item @select="download(true)"><FileText :size="16" />仅下载 MD</Item>
          <Item @select="historyOpen"><History :size="16" />历史版本</Item>
        </DropMenu>
        <button class="btn primary publish" :disabled="!ready || fileBusy || conflict" @click="publish">
          <Send :size="17" />{{ original === 'draft' ? '发布' : '更新' }}
        </button>
        <UserMenu v-if="!mobile" editor />
      </div>
    </header>
    <main v-if="ready" class="workbench panel">
      <div v-if="error" class="warning">
        <span>{{ error }}</span><button v-if="!conflict" @click="manualSave">重试</button>
        <button @click="download(false)">下载副本</button>
      </div>
      <div class="title-row">
        <input
          v-model="doc.title"
          maxlength="120"
          aria-label="文章标题"
          placeholder="请输入文章标题"
          class="document-title"
        />
        <button class="privacy desktop-only" @click="publish">
          <Globe2 v-if="original === 'public'" :size="15" /><Users
            v-else-if="original === 'shared'"
            :size="15"
          /><LockKeyhole v-else :size="15" />
          {{ original === 'draft' ? '仅自己可见' : statusLabels[original] }}
        </button>
        <DropMenu>
          <template #trigger>
            <button class="btn soft category" aria-label="选择分区">
              <BookOpen :size="16" />{{ store.category(doc.category)?.name || '选择分区'
              }}<ChevronDown :size="13" />
            </button>
          </template>
          <Item
            v-for="c in store.categories.filter(c => !c.adminOnly || store.admin)"
            :key="c.slug"
            @select="doc.category = c.slug"
            >{{ c.name }}</Item
          >
        </DropMenu>
      </div>
      <EditorToolbar v-model="mode" :full="full" @format="format" @image="askImage" @expand="full = !full" />
      <div
        ref="panes"
        class="panes"
        :class="mode"
        :style="{ '--split': split + '%' }"
        @dragover.prevent
        @drop.prevent="addImages(Array.from($event.dataTransfer?.files || []))"
      >
        <section v-show="mode !== 'preview'" class="source-pane">
          <div class="pane-head">
            <CodeXml :size="20" class="accent" />Markdown
            <button
              class="icon-btn muted ml-auto"
              aria-label="复制 Markdown"
              @click="store.copy(doc.content, '已复制 Markdown')"
            >
              <Copy :size="16" />
            </button>
          </div>
          <SourceEditor
            ref="source"
            v-model="doc.content"
            :template="template"
            @files="addImages"
            @save="manualSave"
            @scroll="syncPreview"
          />
          <ImageTray
            v-model="doc.attachments"
            :busy="fileBusy"
            :missing="rendered.missing"
            @upload="askImage"
            @insert="insert"
            @use="attach"
          />
        </section>
        <button
          v-if="mode === 'split'"
          aria-label="拖动调整分屏比例"
          class="divider"
          title="双击重置"
          @dblclick="split = 49.75"
          @pointerdown="($event.currentTarget as HTMLElement).setPointerCapture($event.pointerId)"
          @pointermove="resize"
          @keydown.left.prevent="split = Math.max(30, split - 3)"
          @keydown.right.prevent="split = Math.min(70, split + 3)"
        >
          <GripVertical :size="12" />
        </button>
        <section v-show="mode !== 'edit'" class="preview-pane">
          <div class="pane-head">
            <Eye :size="18" class="accent" />实时预览
            <label v-if="mode === 'split'" class="ml-auto flex items-center gap-5 muted text-sm font-normal">
              同步滚动<SwitchButton v-model="sync" label="同步滚动" />
            </label>
          </div>
          <div ref="preview" class="preview-scroll" @scroll.passive="syncSource">
            <MarkdownBody v-if="doc.content" :value="rendered" preview />
            <p v-else class="muted text-sm">正文将在这里实时预览。</p>
          </div>
        </section>
      </div>
      <footer class="writer-footer">
        <button class="action" @click="askImage"><Photo :size="15" /> 可直接粘贴或拖入图片</button>
        <button class="action ml-auto" @click="historyOpen"><History :size="15" />历史版本</button>
        <i /> <span class="numerals">UTF-8</span>
      </footer>
      <input
        ref="input"
        type="file"
        multiple
        hidden
        accept="image/jpeg,image/png,image/webp,image/gif"
        @change="addImages(Array.from(input?.files || []))"
      />
    </main>
    <main v-else class="panel workbench empty-state">
      <p>{{ error || (postId && !store.user ? '登录后继续编辑自己的文档' : '正在准备编辑器…') }}</p>
      <button v-if="error || !store.user" class="btn primary" @click="initialize">
        {{ store.user ? '重试' : '登录' }}
      </button>
    </main>
    <ImportDialog
      v-if="importing"
      :busy="fileBusy"
      :replace="!emptyBuffer(doc)"
      :error="importError"
      @close="importing = false"
      @submit="importSelection"
    />
    <PublishDialog
      v-if="publishing"
      :busy="publishBusy"
      :error="warning"
      :doc="doc"
      :missing="rendered.missing"
      @close="publishing = false"
      @confirm="confirm"
    />
    <VersionDialog
      v-if="versions"
      :id="postId"
      @close="versions = false"
      @restore="
        snapshot => {
          restore(snapshot)
          versions = false
          store.notify('版本已恢复到编辑器')
        }
      "
    />
    <BaseDialog v-if="cached" title="发现未同步的修改" locked>
      <div class="stack">
        <p class="text-sm">
          本机还保留着「{{
            cached.doc.title
          }}」的修改，服务器上已有新版本。可先下载本机正文，再选择保留哪一版。
        </p>
        <button class="btn" @click="saveCopy">下载本机正文</button>
        <div class="flex justify-between gap-2">
          <button class="btn" @click="ignoreCached">使用服务器版本</button>
          <button class="btn primary" @click="restore(cached.doc)">恢复本机修改</button>
        </div>
      </div>
    </BaseDialog>
  </div>
</template>
<style scoped>
.writer {
  position: relative;
  display: flex;
  flex-direction: column;
  height: 100dvh;
  min-height: 540px;
  overflow: hidden;
  --pad: clamp(22px, 3.52vw, 82px);
}
.editor-art {
  position: absolute;
  inset: -54px 0 auto;
  height: clamp(390px, 33.34vw, 600px);
}
.editor-art:after {
  content: '';
  position: absolute;
  inset: 124px 0 -1px;
  background: linear-gradient(color-mix(in srgb, var(--bg) 42%, transparent), var(--bg));
}
.editor-head {
  position: relative;
  z-index: 5;
  display: flex;
  align-items: center;
  gap: 38px;
  padding: 0 var(--pad);
  background: var(--nav);
  height: var(--hdr);
  flex: none;
}
.head-first,
.head-actions,
.back,
.save-state,
.privacy {
  display: flex;
  align-items: center;
  gap: 10px;
  white-space: nowrap;
}
.head-first {
  gap: 26px;
}
.head-first i,
.writer-footer i {
  width: 1px;
  height: 28px;
  background: var(--axis);
  margin-left: 4px;
}
.back {
  font-size: 15.7px;
  font-weight: 500;
}
.back svg {
  color: var(--mute);
}
.save-state {
  margin-left: auto;
  font-size: 14.8px;
  color: var(--mute);
  gap: 8px;
}
.save-state.danger {
  color: var(--danger);
}
.head-actions {
  gap: 13px;
}
.head-actions .btn {
  min-height: 39px;
  font-size: 14.6px;
  border-radius: 7px;
}
.import {
  width: 127px;
}
.export {
  width: 171px;
}
.publish {
  width: 103px;
  font-size: 15px !important;
}
.head-actions :deep(.profile-trigger) {
  margin-left: 14px;
}
.workbench {
  margin: 31px var(--pad) 32px;
  position: relative;
  z-index: 1;
  border-radius: 14px;
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.title-row {
  height: 90px;
  display: flex;
  align-items: center;
  gap: 40px;
  padding: 0 33px 0 31px;
  flex: none;
}
.document-title {
  font-weight: 700;
  height: 56px;
  font-size: 29px;
  line-height: 1.4;
  color: var(--ink);
  flex: 1;
  outline: none;
}
.privacy {
  font-size: 14px;
  color: var(--mute);
  gap: 8px;
}
.category {
  min-width: 127px;
  min-height: 36px;
  font-size: 14.5px;
  padding: 0 10px;
  border-radius: 7px;
}
.panes {
  flex: 1;
  min-height: 0;
  position: relative;
  display: flex;
}
.source-pane,
.preview-pane {
  min-width: 0;
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
}
.split .source-pane {
  flex: 0 0 var(--split);
}
.pane-head {
  display: flex;
  height: 48px;
  flex: none;
  background: color-mix(in srgb, var(--soft) 60%, var(--paper));
  padding: 0 17px 0 31px;
  align-items: center;
  gap: 9px;
  color: var(--txt);
  font: 500 15.8px var(--latin);
  border-bottom: 1px solid var(--line);
}
.preview-pane .pane-head {
  padding: 0 38px;
  font: 500 15.2px var(--sans);
}
.preview-scroll {
  flex: 1;
  min-height: 0;
  padding: 30px clamp(24px, 2.8vw, 43px) 64px;
  overflow: auto;
  scrollbar-width: thin;
  scrollbar-color: var(--axis) transparent;
}
.preview .preview-scroll :deep(.prose),
.edit :deep(.source > .cm-editor) {
  max-width: 940px;
  margin: auto;
}
.divider {
  position: absolute;
  z-index: 3;
  left: calc(var(--split) - 5px);
  height: 100%;
  width: 11px;
  cursor: col-resize;
  touch-action: none;
  display: grid;
  place-items: center;
}
.divider:before {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: 5px;
  width: 1px;
  background: var(--axis);
}
.divider svg {
  z-index: 1;
  height: 39px;
  width: 10px;
  border: 1px solid var(--axis);
  border-radius: 5px;
  background: var(--paper);
  color: var(--muter);
}
.divider:hover svg {
  border-color: var(--accent);
}
.writer-footer {
  border-top: 1px solid var(--line);
  height: 47px;
  flex: none;
  display: flex;
  align-items: center;
  padding: 0 34px 0 31px;
  color: var(--mute);
  gap: 18px;
  font-size: 13.5px;
}
.writer-footer .action {
  font-size: 13.5px;
  gap: 8px;
}
.writer-footer i {
  height: 16px;
  margin: 0;
}
.full .workbench {
  margin: 0;
  border-radius: 0;
}
.full .editor-head {
  display: none;
}
.warning {
  padding: 10px 22px;
  font-size: 14px;
  color: var(--danger);
  background: var(--soft);
  display: flex;
  gap: 16px;
  align-items: center;
  flex-wrap: wrap;
}
.warning button {
  color: var(--prime);
}
@media (max-width: 1210px) {
  .writer {
    --pad: 25px;
  }
  .editor-head {
    gap: 18px;
  }
  .head-first {
    gap: 16px;
  }
  .head-actions {
    gap: 10px;
  }
  .head-actions :deep(.profile-trigger) {
    margin-left: 0;
  }
  .head-actions .btn {
    width: auto;
    padding-inline: 13px;
  }
  .title-row {
    gap: 24px;
    padding-inline: 24px;
  }
  .document-title {
    font-size: 24px;
  }
}
@media (max-height: 860px), (max-width: 1000px) {
  .writer {
    --hdr: 60px;
    --pad: 18px;
  }
  .workbench {
    margin-block: 16px;
  }
  .title-row {
    height: 68px;
  }
  .document-title {
    font-size: 22px;
  }
  .pane-head {
    height: 41px;
  }
  .writer-footer {
    height: 37px;
  }
}
@media (max-width: 1040px) {
  .head-first :deep(.brand),
  .head-first i {
    display: none;
  }
}
@media (max-width: 840px) {
  .writer {
    --pad: 13px;
    --hdr: 55px;
    min-height: 420px;
  }
  .workbench {
    border-radius: 0;
    margin: 0;
    border: 0;
  }
  .editor-head {
    gap: 8px;
    border-bottom: 1px solid var(--line);
  }
  .head-actions .desktop-only,
  .privacy,
  .editor-art,
  .writer-footer,
  .pane-head,
  .preview-pane .pane-head {
    display: none !important;
  }
  .head-actions .mobile-only {
    display: flex !important;
  }
  .back {
    gap: 5px;
    font-size: 14px;
  }
  .save-state {
    font-size: 12px;
    gap: 3px;
  }
  .save-state svg {
    width: 16px;
  }
  .head-actions {
    gap: 6px;
  }
  .head-actions .publish {
    height: 34px;
    min-height: 34px;
    font-size: 14px !important;
    padding: 0 11px;
    gap: 5px;
  }
  .title-row {
    height: 63px;
    gap: 12px;
    padding: 0 14px;
  }
  .document-title {
    font-size: 19px;
    text-overflow: ellipsis;
  }
  .category {
    min-width: auto;
    font-size: 13px;
    min-height: 31px;
    gap: 4px;
    padding: 0 7px;
  }
  .category svg:first-child {
    display: none;
  }
  .preview-scroll {
    padding: 20px 18px 54px;
  }
  .writer {
    padding-bottom: env(safe-area-inset-bottom);
    background: var(--paper);
  }
}
@media (max-width: 370px) {
  .save-state svg,
  .publish svg {
    display: none;
  }
}
</style>
