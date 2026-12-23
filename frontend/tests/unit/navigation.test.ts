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
