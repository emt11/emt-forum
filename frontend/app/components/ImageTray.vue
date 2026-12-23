<script setup lang="ts">
import {
  Paperclip,
  Plus,
  Ellipsis,
  Trash2,
  FileImage,
  Link,
  CircleCheck,
  Images,
  ChevronUp,
  ChevronDown,
} from '@lucide/vue'
import { DropdownMenuItem as Item } from 'reka-ui'
import type { Attachment, Media } from '~/types/forum'
import { artURL, fileLeaf } from '~/utils/writing'
const attachments = defineModel<Attachment[]>({ required: true })
const props = defineProps<{ busy: boolean; missing: string[] }>()
const emit = defineEmits<{ upload: []; insert: [file: Attachment]; use: [file: Media] }>()
const store = useForumStore()
const { api } = useApi()
const library = ref(false)
const images = ref<Media[]>([])
const collapsed = ref(false)
const page = ref(1)
const loading = ref(false)
function detach(file: Attachment) {
  if (!confirm('从这篇文档移除「' + file.path + '」？正文中的引用会保留，之后可以重新上传。')) return
  attachments.value = attachments.value.filter(f => f.path !== file.path)
}
async function browse(n = 1) {
  if (!store.requireUser()) return
  library.value = true
  loading.value = true
  try {
    images.value = await api<Media[]>('/media', { query: { page: n } })
    page.value = n
  } catch (err) {
    store.notify(errorText(err))
  } finally {
    loading.value = false
  }
}
function startUpload() {
  library.value = false
  emit('upload')
}
function choose(m: Media) {
  emit('use', m)
  library.value = false
}
</script>
<template>
  <section class="tray" :class="{ collapsed }">
    <div class="tray-head">
      <button class="label" :aria-expanded="!collapsed" @click="collapsed = !collapsed">
        <Paperclip :size="18" />图片附件<span>{{ attachments.length }}</span>
        <ChevronUp v-if="collapsed" :size="15" /><ChevronDown v-else :size="15" class="arrow" />
      </button>
      <button class="icon-btn muted ml-auto library" title="我的图片" aria-label="我的图片" @click="browse()">
        <Images :size="17" />
      </button>
      <button class="btn small add" :disabled="busy" @click="emit('upload')">
        <Plus :size="15" />{{ busy ? '上传中…' : '上传图片' }}
      </button>
    </div>
    <div v-if="!collapsed && (attachments.length || props.missing.length)" class="tray-files">
      <p v-if="props.missing.length" class="text-sm danger mb-2 break-all">
        缺少 {{ props.missing.slice(0, 4).join('、') }}，可上传同名图片补齐。
      </p>
      <div v-for="file in attachments" :key="file.path" class="attached">
        <button class="file-pic" aria-label="再次插入图片" @click="emit('insert', file)">
          <img :src="artURL(file, true)" :alt="fileLeaf(file.path)" />
        </button>
        <div class="min-w-0">
          <p class="truncate" :title="file.path">{{ fileLeaf(file.path) }}</p>
          <div class="info">
            {{ fileSize(file.size) }}<i /><span
              ><CircleCheck :size="15" />{{ file.id === 'template-alley' ? '示例图片' : '已上传' }}</span
            >
          </div>
        </div>
        <DropMenu>
          <template #trigger
            ><button class="icon-btn muted ml-auto" aria-label="附件操作"><Ellipsis :size="20" /></button
          ></template>
          <Item @select="emit('insert', file)"><FileImage :size="16" />在光标处插入</Item>
          <Item @select="store.copy(file.path)"><Link :size="16" />复制相对路径</Item>
          <Item class="danger" @select="detach(file)"><Trash2 :size="16" />从文档移除</Item>
        </DropMenu>
      </div>
    </div>
  </section>
  <BaseDialog v-if="library" title="我的图片" :width="630" @close="library = false">
    <p class="hint mb-4">点选一张图片即可插入。复用的图片可被所有关联文档的读者查看。</p>
    <div v-if="images.length" class="gallery">
      <button v-for="m in images" :key="m.id" class="min-w-0" @click="choose(m)">
        <img
          :src="mediaURL(m.id, true)"
          :alt="m.name"
          loading="lazy"
          class="rounded-lg aspect-video object-cover w-full"
        />
        <span class="truncate text-sm block mt-1">{{ m.name }}</span>
      </button>
    </div>
    <p v-else class="muted text-sm py-5">{{ loading ? '正在加载…' : '还没有上传图片' }}</p>
    <div class="flex mt-5 gap-3">
      <button v-if="page > 1" class="action" @click="browse(page - 1)">上一页</button>
      <button v-if="images.length === 100" class="action" @click="browse(page + 1)">下一页</button>
      <button class="btn soft ml-auto" @click="startUpload">上传图片</button>
    </div>
  </BaseDialog>
</template>
<style scoped>
.tray {
  margin: 0 30px 0 27px;
  border-top: 1px solid var(--line);
  padding-bottom: 11px;
  flex: none;
}
.tray-head {
  height: 67px;
  display: flex;
  align-items: center;
  gap: 8px;
}
.label {
  display: flex;
  align-items: center;
  gap: 11px;
  font-size: 16.5px;
  color: var(--ink);
  font-weight: 700;
}
.label span {
  min-width: 24px;
  background: var(--soft);
  color: var(--mute);
  line-height: 22px;
  font: 500 13px/22px var(--latin);
  border-radius: 5px;
}
.arrow {
  opacity: 0;
}
.label:hover .arrow {
  opacity: 1;
}
.add {
  color: var(--prime);
  border-color: color-mix(in srgb, var(--axis) 80%, var(--accent));
  gap: 5px;
  min-height: 34px;
  min-width: 113px;
}
.tray-files {
  max-height: clamp(64px, 10vh, 78px);
  overflow: auto;
  scrollbar-width: thin;
}
.attached {
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 0 0 18px;
  font-size: 16px;
  font-weight: 500;
}
.file-pic {
  width: 117px;
  height: 60px;
  border-radius: 5px;
  overflow: hidden;
  flex: none;
}
.file-pic img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.info {
  display: flex;
  color: var(--mute);
  font: 400 14px var(--latin);
  margin-top: 8px;
  gap: 13px;
  white-space: nowrap;
  align-items: center;
}
.info i {
  display: block;
  height: 3px;
  width: 3px;
  border-radius: 100%;
  background: var(--muter);
}
.info span {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--success);
}
.gallery {
  display: grid;
  gap: 15px;
  grid-template-columns: repeat(auto-fill, minmax(126px, 1fr));
  max-height: 55vh;
  overflow: auto;
}
.tray.collapsed {
  padding-bottom: 0;
}
.collapsed .tray-head {
  height: 52px;
}
@media (max-height: 850px), (max-width: 840px) {
  .tray {
    margin-inline: 15px;
    padding-bottom: 2px;
  }
  .tray-head {
    height: 51px;
  }
  .file-pic {
    width: 76px;
    height: 44px;
  }
  .attached {
    padding-bottom: 10px;
    gap: 12px;
    font-size: 14px;
  }
  .info {
    font-size: 12px;
    margin-top: 3px;
  }
  .tray-files {
    max-height: 56px;
  }
  .label {
    font-size: 14px;
    gap: 6px;
  }
  .add {
    min-width: 0;
    min-height: 32px;
  }
  .arrow {
    opacity: 1;
  }
}
@media (max-width: 360px) {
  .label svg:first-child {
    display: none;
  }
  .tray-head {
    gap: 3px;
  }
}
</style>
