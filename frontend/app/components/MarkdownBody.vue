<script setup lang="ts">
import type { Rendered } from '~/utils/markdown'
import 'katex/dist/katex.min.css'
import '~/assets/markdown.css'

const props = defineProps<{ value: Rendered; preview?: boolean }>()
const store = useForumStore()
const root = ref<HTMLElement>()
let serial = 0
async function format() {
  if (!root.value) return
  const id = ++serial
  const frames = root.value.querySelectorAll<HTMLElement>('.code-frame')
  for (const frame of frames) {
    if (id !== serial) return
    const pre = frame.querySelector('pre')
    const code = pre?.textContent
    const lang = frame.dataset.lang
    if (!pre || !lang || lang === 'text' || !code) continue
    try {
      if (lang === 'mermaid') {
        if (code.length > 30000) continue
        const [{ default: mermaid }, { default: purify }] = await Promise.all([
          import('mermaid'),
          import('dompurify'),
        ])
        if (id !== serial) return
        mermaid.initialize({
          startOnLoad: false,
          securityLevel: 'strict',
          theme: store.dark ? 'dark' : 'default',
        })
        const { svg } = await mermaid.render('diagram-' + crypto.randomUUID(), code)
        if (id !== serial || !pre.isConnected) continue
        const image = document.createElement('img')
        image.alt = 'Mermaid 图表'
        image.className = 'diagram'
        const clean = purify.sanitize(svg, { USE_PROFILES: { svg: true, svgFilters: true } })
        image.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(clean)
        pre.hidden = true
        pre.after(image)
      } else {
        const { highlight } = await import('~/utils/codeColor')
        const html = await highlight(lang, code)
        if (html && pre.isConnected && id === serial) pre.outerHTML = html
      }
    } catch {
      /* Preserve the escaped source if a diagram or grammar is invalid. */
    }
  }
}
onMounted(format)
watch(() => props.value.html, format, { flush: 'post' })
onBeforeUnmount(() => {
  serial++
})
const zoom = ref<HTMLImageElement>()
function click(event: MouseEvent) {
  const el = event.target as HTMLElement
  if (el.closest('[data-copy]'))
    store.copy(el.closest('.code-frame')?.querySelector('code')?.textContent || '', '代码已复制')
  if (el.tagName === 'IMG' && !el.closest('a')) zoom.value = el as HTMLImageElement
}
defineExpose({ root })
</script>
<template>
  <div ref="root" class="prose" :class="{ 'live-preview': preview }" @click="click" v-html="value.html" />
  <BaseDialog v-if="zoom" :title="zoom.alt || '查看图片'" :width="1120" @close="zoom = undefined">
    <img
      :src="zoom.src"
      :alt="zoom.alt"
      referrerpolicy="no-referrer"
      class="mx-auto max-h-[75dvh] object-contain rounded-md"
    />
  </BaseDialog>
</template>
