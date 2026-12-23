import { describe, expect, it } from 'vitest'
import { fitRail, outlineRows, topicCrumbs, topicTree, tagWords } from '../../app/utils/navigation'
import { renderMarkdown } from '../../app/utils/markdown'
import { emptyDoc, preferences } from '../../app/utils/display'
import { toDoc } from '../../app/utils/writing'

describe('reader navigation', () => {
  it('uses a real parent chain for skipped levels and unwinds siblings', () => {
    const { toc } = renderMarkdown(
      '## 总览\n#### 分支\n##### 细节\n### 第二节\n## 参考\n\n:::spoiler 附录\n隐藏\n:::',
    )
    const rows = outlineRows(toc)
    expect(rows.map(r => r.ancestors)).toEqual([
      [],
      ['section-1'],
      ['section-1', 'section-2'],
      ['section-1'],
      [],
      [],
    ])
    expect(rows.map(r => r.branch)).toEqual([true, true, false, false, false, false])
    expect(rows[5]?.spoiler).toBe(true)
  })
  it('clamps a preference to the layout without losing the desktop preference', () => {
    expect(preferences({ tocWidth: 'not a number' }).tocWidth).toBe(276)
    expect(preferences({ tocWidth: 5000 }).tocWidth).toBe(480)
    expect(preferences({ tocWidth: -4 }).tocWidth).toBe(208)
    expect(fitRail(385, 322.7)).toBe(322)
    expect(fitRail(NaN)).toBe(276)
  })
})
describe('catalog', () => {
  it('rolls up child totals without conflating similarly named paths or private folders', () => {
    const t = topicTree([
      { name: 'A/B/C', count: 1 },
      { name: 'A/B', count: 2 },
      { name: 'A/B2', count: 4 },
      { name: 'X/B/C', count: 5 },
      { name: '', count: 3 },
    ])
    expect(t.map(n => [n.name, n.count])).toEqual([
      ['A', 7],
      ['X', 5],
    ])
    expect(t[0]!.children.map(n => n.count)).toEqual([3, 4])
    expect(topicCrumbs('A/B/C').map(c => c.path)).toEqual(['A', 'A/B', 'A/B/C'])
    expect(toDoc({ ...emptyDoc(), folder: 'private' }).topicPath).toBe('')
    expect(toDoc({ ...emptyDoc(), topicPath: 'A/B/C' }).topicPath).toBe('A/B/C')
  })
  it('allows tags with spaces and pasting multiple distinct names', () => {
    expect(tagWords('#游戏 AI，GAMES104、 游戏 AI, #C++\nGPU')).toEqual(['游戏 AI', 'GAMES104', 'C++', 'GPU'])
  })
})

describe('course indexes', () => {
  it('makes grouped post links collapsible without changing real heading anchors', () => {
    const { toc } = renderMarkdown(
      [
        '## 基础',
        '',
        '- [01　导论](/post/1)',
        '- [02　向量](/post/2)',
        '',
        '## 光栅化',
        '',
        '1. [04　光栅化](/post/4)',
        '',
        '### 延伸',
        '',
        '文字',
      ].join('\n'),
    )
    expect(toc.map(h => h.id)).toEqual(['section-1', 'section-2', 'section-3'])
    expect(toc[0]?.chapters).toEqual([
      { title: '01　导论', href: '/post/1' },
      { title: '02　向量', href: '/post/2' },
    ])
    const rows = outlineRows(toc)
    expect(rows.map(h => h.folded)).toEqual([true, false, false])
    expect(rows.map(h => h.branch)).toEqual([true, true, false])
    expect(rows[1]?.chapters?.[0]?.href).toBe('/post/4')
  })
  it('does not promote external URLs, ordinary lists, nested bullets, code or spoilers', () => {
    for (const body of [
      '- [正文](/post/2)\n- 普通内容',
      '- [混合](/post/3)\n- [外部](https://example.org/post/1)',
      '- [外部](//example.org/post/1)',
      '- [其他](/editor)',
      '- [注释](/post/4) 补充',
      '- [标题](/post/1)\n  - [子项](/post/2)',
      '说明\n\n- [标题](/post/3)',
      '~~~\n- [代码](/post/3)\n~~~',
      ':::spoiler 隐藏\n## 结局\n- [结局](/post/2)\n:::',
    ]) {
      const { toc } = renderMarkdown('## 标题\n\n' + body)
      expect(toc.every(h => !h.chapters)).toBe(true)
    }
  })
})
