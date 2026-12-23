import type { Doc, Attachment, Media } from '../types/forum'
import { emptyDoc } from './display'
import { localPath } from './markdown'

export const tutorial = (): Doc => ({
  ...emptyDoc(),
  title: 'UE5 场景笔记 03｜雨后石板路的材质练习',
  category: 'notes',
  content: [
    '## 把雨水留在低处',
    '',
    '先用高度图找出石缝，再用遮罩混合干湿两种材质。',
    '',
    '![雨后的小巷](images/alley.webp)',
    '',
    '## 调整粗糙度',
    '',
    '- 干燥石板：`0.72`',
    '- 积水区域：`0.08`',
    '',
    '> 把镜头放低，看看窗里的灯光落在了哪里。',
    '',
  ].join('\n'),
  tags: ['UE5', '场景美术', '材质'],
  attachments: [{ id: 'template-alley', path: 'images/alley.webp', mime: 'image/webp', size: 172260 }],
})
export function toDoc(p: Doc): Doc {
  return {
    title: p.title,
    content: p.content,
    summary: p.summary,
    category: p.category,
    status: p.status,
    folder: p.folder,
    topicPath: p.topicPath || '',
    readers: p.readers?.slice() || [],
    tags: p.tags?.slice() || [],
    game: p.game ? { ...p.game } : undefined,
    attachments: (p.attachments || []).map(f => ({ ...f })),
  }
}
export const emptyBuffer = (d: Doc) => !(d.title || d.content || d.attachments.length || d.game)
export const artURL = (a: Attachment, preview = false) =>
  a.id === 'template-alley'
    ? '/art/alley.webp'
    : '/api/media/' + encodeURIComponent(a.id) + (preview ? '?preview=1' : '')
export const fileLeaf = (path: string) => path.split('/').pop() || 'image'
const ext: Record<string, string> = {
  'image/jpeg': 'jpg',
  'image/webp': 'webp',
  'image/gif': 'gif',
  'image/png': 'png',
}
export function attachment(m: Media, used: Attachment[], missing: string[] = []): Attachment {
  const base =
    fileLeaf(m.name)
      .replace(/\.[^.]*$/, '')
      .replace(/[\\:*?"<>|\u0000-\u001f/]/g, '-')
      .slice(0, 75) || 'image'
  const suffix = ext[m.mime] || 'png'
  const match = missing.find(path => fileLeaf(path) === m.name && localPath(path) === path)
  const original = 'images/' + base + '.' + suffix
  let path = match || original
  let i = 1
  while (used.some(a => a.path.toLowerCase() === path.toLowerCase()))
    path = 'images/' + base + '-' + ++i + '.' + suffix
  return { id: m.id, mime: m.mime, size: m.size, path }
}
export function imageSyntax(path: string) {
  const url = path
    .split('/')
    .map(p => encodeURIComponent(p).replaceAll('(', '%28').replaceAll(')', '%29'))
    .join('/')
  return (
    '![' +
    fileLeaf(path)
      .replace(/\.[^.]*$/, '')
      .replace(/[\[\]<>\\]/g, '') +
    '](' +
    url +
    ')'
  )
}
export function words(s: string) {
  return [
    ...new Set(
      s
        .split(/[,，\s、]+/)
        .map(x => x.trim())
        .filter(Boolean),
    ),
  ]
}
export type Command =
  | 'undo'
  | 'redo'
  | 'h1'
  | 'h2'
  | 'h3'
  | 'bold'
  | 'italic'
  | 'strike'
  | 'quote'
  | 'list'
  | 'ordered'
  | 'todo'
  | 'code'
  | 'table'
  | 'math'
  | 'link'
  | 'spoiler'
  | 'diagram'
  | 'inline'
export function markup(command: Command, selected: string) {
  const wrappers: Partial<Record<Command, [string, string, string]>> = {
    bold: ['**', '**', '粗体'],
    italic: ['*', '*', '斜体'],
    strike: ['~~', '~~', '删除线'],
    link: ['[', '](https://)', '链接文字'],
    quote: ['> ', '', '引用'],
    list: ['- ', '', '列表项'],
    ordered: ['1. ', '', '列表项'],
    todo: ['- [ ] ', '', '待办事项'],
    inline: ['`', '`', '代码'],
    h1: ['# ', '', '一级标题'],
    h2: ['## ', '', '二级标题'],
    h3: ['### ', '', '三级标题'],
    code: ['```go\n', '\n```', 'fmt.Println("Hello")'],
    math: ['$$\n', '\n$$', 'E = mc^2'],
    spoiler: [':::spoiler 关于结局\n', '\n:::', '剧透内容'],
    diagram: ['```mermaid\n', '\n```', 'flowchart LR\n  A[开始] --> B[完成]'],
    table: ['', '', '| 名称 | 说明 |\n| --- | --- |\n| 内容 | 描述 |'],
  }
  const [prefix, suffix, example] = wrappers[command] || ['', '', '']
  if (selected && ['list', 'ordered', 'quote', 'todo'].includes(command)) {
    const text = selected
      .split('\n')
      .map((s, i) => (command === 'ordered' ? i + 1 + '. ' : prefix) + s)
      .join('\n')
    return { text, start: 0, end: text.length }
  }
  const value = selected || example
  return { text: prefix + value + suffix, start: prefix.length, end: prefix.length + value.length }
}
