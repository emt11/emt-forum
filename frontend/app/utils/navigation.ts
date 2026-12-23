import type { Heading } from './markdown'
import type { Models } from '../types/forum'

export const readerWidth = { min: 208, initial: 276, max: 480 }
export function fitRail(value: number, max: number = readerWidth.max) {
  return Math.max(
    readerWidth.min,
    Math.min(Math.floor(max), Math.round(Number.isFinite(value) ? value : readerWidth.initial)),
  )
}

// Use the actual preceding heading, even when a document skips levels (H2 → H4).
export function outlineRows(headings: Heading[]) {
  const stack: Heading[] = []
  return headings.map((heading, i) => {
    while (stack.length && stack.at(-1)!.level >= heading.level) stack.pop()
    const ancestors = stack.map(item => item.id)
    stack.push(heading)
    const hasSubheadings = (headings[i + 1]?.level ?? 0) > heading.level
    return {
      ...heading,
      ancestors,
      branch: hasSubheadings || Boolean(heading.chapters?.length),
      folded: !hasSubheadings && Boolean(heading.chapters?.length),
    }
  })
}

export function topicCrumbs(path?: string) {
  const parts = path?.split('/').filter(Boolean) || []
  return parts.map((name, i) => ({ name, path: parts.slice(0, i + 1).join('/') }))
}

export interface TopicNode {
  name: string
  path: string
  count: number
  children: TopicNode[]
}
export function topicTree(buckets: Models['CatalogEntry'][]) {
  const index = new Map<string, TopicNode>()
  const roots: TopicNode[] = []
  for (const { name, count } of buckets) {
    let level = roots
    for (const part of topicCrumbs(name)) {
      let node = index.get(part.path)
      if (!node) {
        node = { ...part, count: 0, children: [] }
        level.push(node)
        index.set(part.path, node)
      }
      node.count += count
      level = node.children
    }
  }
  return roots
}

// Spaces belong to tags such as “游戏 AI”. A comma or Enter finishes a tag.
export function tagWords(input: string) {
  return [
    ...new Set(
      input
        .split(/[,，、\n]/)
        .map(t => t.trim().replace(/^#+\s*/, ''))
        .filter(Boolean),
    ),
  ]
}
