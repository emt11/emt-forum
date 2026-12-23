import { describe, expect, it } from 'vitest'
import { renderMarkdown, localPath } from '../../app/utils/markdown'
import { preferences, when } from '../../app/utils/display'
import { attachment, imageSyntax, markup, tutorial, toDoc, words } from '../../app/utils/writing'
import type { Media } from '../../app/types/forum'

describe('Markdown rendering', () => {
  it('makes a stable outline without revealing spoiler headings', () => {
    const md = [
      '# 海边',
      '## 清晨 *海风*',
      '',
      ':::spoiler 关于结局',
      '## 隐藏标题',
      '她回来了。',
      ':::',
      '',
      '## 放学',
    ].join('\n')
    const { html, toc } = renderMarkdown(md)
    expect(toc.map(t => t.title)).toEqual(['海边', '清晨 海风', '关于结局', '放学'])
    expect(toc[2]!.spoiler).toBe(true)
    expect(html).toContain('<details class="spoiler" id="section-3">')
    expect(html).toContain('<h2 id="section-4">')
    expect(html).not.toContain('<details open')
  })
  it('escapes user input, including code, link and spoiler titles', () => {
    const { html } = renderMarkdown(
      '<script>alert(1)</script>\n\n[link](javascript:foo)\n\n:::spoiler <img src=x onerror=y>\n<img>\n:::\n\n```js\n</code><script>\n```',
    )
    expect(html).not.toMatch(/<script|<img |href="javascript:/)
    expect(html).toContain('&lt;img')
    expect(html).toContain('&lt;script&gt;')
  })
  it('treats fenced spoiler samples as code and leaves an unclosed spoiler readable', () => {
    const { html, toc } = renderMarkdown('```md\n:::spoiler 测试\n## 标题\n:::\n```\n\n:::spoiler 没有关上')
    expect(html).not.toContain('<details')
    expect(toc).toHaveLength(0)
  })
  it('maps image references with escaped paths, spaces and non-ASCII characters', () => {
    const path = 'images/海 风(1).webp'
    const { html, missing } = renderMarkdown(imageSyntax(path) + '\n\n![缺失](./images/no.png)', [
      { id: 'abc', path, mime: 'image/webp', size: 1 },
    ])
    expect(html).toContain('src="/api/media/abc"')
    expect(missing).toEqual(['images/no.png'])
    expect(localPath('../test.jpg')).toBe('')
    expect(localPath('images/a/../b.jpg?size=90')).toBe('images/b.jpg')
    expect(localPath('%2fapi/media/123')).toBe('')
    expect(localPath('//example.com/i.jpg')).toBe('')
  })
  it('keeps remote images separate from local bundles and does not use raw internal URLs', () => {
    const { html, missing } = renderMarkdown('![](/api/media/123)\n\n![](https://example.org/海.jpg)')
    expect(html).not.toContain('src="/api/media/123"')
    expect(html).toContain('referrerpolicy="no-referrer"')
    expect(missing).toEqual(['/api/media/123'])
  })
  it('supports tasks, tables, math, Mermaid and syntax-highlightable fences', () => {
    const md =
      '- [x] 已完成\n- [ ] 以后再做\n\n|A|B|\n|-|-|\n|1|2|\n\n$x^2 + y^2$\n\n```mermaid\nflowchart LR\n A-->B\n```\n\n```go\npackage main\n```'
    const { html } = renderMarkdown(md)
    for (const s of [
      'type="checkbox" disabled checked',
      '<table>',
      'class="katex"',
      'data-lang="mermaid"',
      'data-lang="go"',
    ])
      expect(html).toContain(s)
  })
})

describe('editing and preferences', () => {
  const media: Media = {
    id: 'photo',
    name: 'a.png',
    kind: 'image',
    state: 'ready',
    mime: 'image/png',
    size: 42,
    preview: false,
    createdAt: '2026-11-01',
  }
  it('avoids collisions and restores missing files at the same paths', () => {
    const a = attachment(media, [])
    expect(a.path).toBe('images/a.png')
    expect(attachment(media, [a]).path).toBe('images/a-2.png')
    expect(attachment(media, [], ['notes/img/a.png']).path).toBe('notes/img/a.png')
    expect(attachment(media, [], ['../a.png']).path).toBe('images/a.png')
  })
  it('formats a selection and keeps metadata copies independent', () => {
    expect(markup('bold', '游戏').text).toBe('**游戏**')
    expect(markup('ordered', 'a\nb').text).toBe('1. a\n2. b')
    expect(words('a、b c，a')).toEqual(['a', 'b', 'c'])
    const a = tutorial()
    const b = toDoc(a)
    b.attachments[0]!.path = 'moved'
    expect(a.attachments[0]!.path).toBe('images/alley.webp')
    expect(renderMarkdown(a.content, a.attachments).missing).toHaveLength(0)
  })
  it('rejects invalid themes and clamps slider settings from saved data', () => {
    const p = preferences({
      theme: 'broken',
      scene: 'custom',
      customId: 'bad',
      brightness: 250,
      fontSize: -5,
      blur: 'x',
    })
    expect(p).toMatchObject({ theme: 'light', scene: 'auto', brightness: 100, fontSize: 14, blur: 0 })
    expect(when('2026-05-03T08:00:00Z', Date.parse('2026-05-03T08:24:00Z'))).toEqual('24 分钟前')
  })
})
