import MarkdownIt, { type Env, type Token } from 'markdown-it'
import { katex } from '@mdit/plugin-katex'
import type { Attachment } from '../types/forum'

export type Heading = {
  id: string
  title: string
  level: number
  spoiler: boolean
  chapters?: { title: string; href: string }[]
}
export type Rendered = { html: string; toc: Heading[]; missing: string[] }
interface RenderState extends Env {
  toc: Heading[]
  images: Map<string, string>
  missing: Set<string>
}
const md = new MarkdownIt({ html: false, breaks: true, linkify: true, maxNesting: 32 })
md.use(katex, {
  trust: false,
  throwOnError: false,
  errorColor: '#be4c36',
  strict: 'ignore',
  maxExpand: 500,
  maxSize: 24,
  mathFence: true,
})
const escape = md.utils.escapeHtml

// Run through the block parser so examples inside code fences stay examples.
md.block.ruler.before(
  'fence',
  'spoiler',
  (state, start, end, silent) => {
    if (state.sCount[start]! - state.blkIndent >= 4) return false
    const line = (n: number) => state.src.slice(state.bMarks[n]! + state.tShift[n]!, state.eMarks[n]!)
    const open = line(start).match(/^:::spoiler(?:\s+(.*))?\s*$/i)
    if (!open || state.parentType === 'spoiler') return false
    let last = start + 1
    let fence = ''
    for (; last < end; last++) {
      const s = line(last)
      const mark = s.match(/^([~`]{3,})/)?.[1]
      if (!fence && mark) fence = mark
      else if (fence && mark?.startsWith(fence)) fence = ''
      else if (!fence && s.trim() === ':::') break
    }
    if (last === end) return false
    if (silent) return true
    const begin = state.push('spoiler_open', 'details', 1)
    begin.info = open[1]?.trim() || '剧情提示'
    begin.map = [start, last + 1]
    const parent = state.parentType
    const limit = state.lineMax
    state.parentType = 'spoiler'
    state.lineMax = last
    state.md.block.tokenize(state, start + 1, last)
    state.push('spoiler_close', 'details', -1)
    state.parentType = parent
    state.lineMax = limit
    state.line = last + 1
    return true
  },
  { alt: ['paragraph', 'reference', 'blockquote', 'list'] },
)

// Course indexes often have a heading followed by a list of other posts.
// Recognize only a flat list of plain, local post links. Keep these separate
// from headings so section IDs and scroll tracking never depend on the list.
function chapterList(tokens: Token[], start: number): Heading['chapters'] {
  const list = tokens[start]
  if (!list || list.level !== 0 || !['bullet_list_open', 'ordered_list_open'].includes(list.type)) return
  const chapters: NonNullable<Heading['chapters']> = []
  for (let i = start + 1; i < tokens.length; i += 5) {
    const item = tokens[i]!
    if (item.level === 0 && item.tag === list.tag && item.nesting === -1)
      return chapters.length ? chapters : undefined
    if (
      item.type !== 'list_item_open' ||
      tokens[i + 1]?.type !== 'paragraph_open' ||
      tokens[i + 2]?.type !== 'inline' ||
      tokens[i + 3]?.type !== 'paragraph_close' ||
      tokens[i + 4]?.type !== 'list_item_close'
    )
      return
    const parts = tokens[i + 2]!.children
    if (
      parts?.length !== 3 ||
      parts[0]?.type !== 'link_open' ||
      parts[1]?.type !== 'text' ||
      parts[2]?.type !== 'link_close'
    )
      return
    const href = parts[0].attrGet('href')
    const title = parts[1].content.trim()
    if (typeof href !== 'string' || !/^\/post\/[1-9]\d*$/.test(href) || !title) return
    chapters.push({ title, href })
  }
}

md.core.ruler.after('inline', 'outline', state => {
  const env = state.env as RenderState
  let inside = false
  state.tokens.forEach((token, i, tokens) => {
    if (token.type === 'spoiler_close') inside = false
    if (!inside && (token.type === 'heading_open' || token.type === 'spoiler_open')) {
      const spoiler = token.type === 'spoiler_open'
      const title = spoiler ? token.info : plain(tokens[i + 1]?.children || []) || '未命名章节'
      const id = 'section-' + (env.toc.length + 1)
      token.attrSet('id', id)
      const heading: Heading = { id, title, spoiler, level: spoiler ? 2 : Number(token.tag[1]) }
      if (!spoiler && token.level === 0) {
        const chapters = chapterList(tokens, i + 3)
        if (chapters) heading.chapters = chapters
      }
      env.toc.push(heading)
      if (spoiler) inside = true
    }
    if (
      token.type === 'paragraph_open' &&
      tokens[i + 1]?.children?.length === 1 &&
      tokens[i + 1]?.children?.[0]?.type === 'image'
    ) {
      token.attrSet('class', 'picture')
    }
    if (
      token.type === 'inline' &&
      tokens[i - 2]?.type === 'list_item_open' &&
      token.children?.[0]?.type === 'text' &&
      /^\[[xX ]\] /.test(token.children[0].content)
    ) {
      const text = token.children[0]
      const checkbox = new state.Token('task', 'input', 0)
      checkbox.info = text.content[1] === ' ' ? '' : 'checked'
      text.content = text.content.slice(4)
      token.children.unshift(checkbox)
      tokens[i - 2]!.attrSet('class', 'task-item')
    }
  })
})

function plain(tokens: Token[]): string {
  return tokens.map(t => (t.children?.length ? plain(t.children) : t.content)).join('')
}
md.renderer.rules.task = (tokens, i) => `<input type="checkbox" disabled ${tokens[i]!.info}> `
md.renderer.rules.spoiler_open = (tokens, i) => {
  const t = tokens[i]!
  return `<details class="spoiler" id="${t.attrGet('id')}"><summary><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M2 2l20 20M10 4.3a11 11 0 0 1 12 7.7 15 15 0 0 1-3 4M6.3 6.3A14 14 0 0 0 2 12a11 11 0 0 0 15.7 5.7M10 10a3 3 0 0 0 4 4"/></svg><b>${escape(t.info)}</b><span>含剧透</span><em></em></summary><div class="spoiler-body">`
}
md.renderer.rules.spoiler_close = () => '</div></details>\n'
md.renderer.rules.link_open = (tokens, i, options, _env, renderer) => {
  const t = tokens[i]!
  if (/^(https?:)?\/\//i.test(String(t.attrGet('href') || ''))) {
    t.attrSet('target', '_blank')
    t.attrSet('rel', 'noopener noreferrer nofollow ugc')
  }
  return renderer.renderToken(tokens, i, options)
}
export function localPath(raw: string): string {
  let path: string
  try {
    path = decodeURIComponent(raw.split(/[?#]/)[0]!).replaceAll('\\', '/')
  } catch {
    return ''
  }
  if (path.startsWith('/') || path.includes(':')) return ''
  const parts: string[] = []
  for (const part of path.split('/')) {
    if (part === '..') {
      if (!parts.length) return ''
      parts.pop()
    } else if (part && part !== '.') parts.push(part)
  }
  return parts.join('/')
}
md.renderer.rules.image = (tokens, i, _options, env) => {
  const t = tokens[i]!
  const raw = String(t.attrGet('src') || '')
  const path = localPath(raw)
  const render = env as RenderState
  const url = render.images.get(path) || (/^https?:\/\//i.test(raw) ? raw : '')
  if (!url) {
    render.missing.add(path || raw)
    return `<span class="missing-img">缺少图片 · ${escape(path || raw || t.content)}</span>`
  }
  return `<img src="${escape(url)}" alt="${escape(plain(t.children || []))}" referrerpolicy="no-referrer" loading="lazy" decoding="async">`
}
md.renderer.rules.fence = (tokens, i) => {
  const token = tokens[i]!
  const lang = /^[a-z0-9_+#.-]{1,24}/i.exec(token.info.trim())?.[0]?.toLowerCase() || 'text'
  return `<div class="code-frame" data-lang="${lang}"><div class="code-bar"><span>${lang}</span><button type="button" data-copy>复制代码</button></div><pre><code>${escape(token.content)}</code></pre></div>`
}

// User Markdown never supplies HTML. Each call gets fresh attachment and heading tables.
export function renderMarkdown(content: string, attachments: Attachment[] = []): Rendered {
  const images = new Map<string, string>()
  for (const f of attachments) {
    const url = f.id === 'template-alley' ? '/art/alley.webp' : '/api/media/' + encodeURIComponent(f.id)
    images.set(f.path, url)
  }
  const env: RenderState = { toc: [], missing: new Set<string>(), images }
  return { html: md.render(content, env), toc: env.toc, missing: [...env.missing] }
}
