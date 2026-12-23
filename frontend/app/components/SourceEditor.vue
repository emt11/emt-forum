<script setup lang="ts">
import { EditorState, EditorSelection, Prec } from '@codemirror/state'
import {
  EditorView,
  drawSelection,
  highlightActiveLine,
  highlightActiveLineGutter,
  keymap,
  lineNumbers,
  placeholder,
} from '@codemirror/view'
import { defaultKeymap, history, historyKeymap, indentWithTab, redo, undo } from '@codemirror/commands'
import { searchKeymap, highlightSelectionMatches } from '@codemirror/search'
import { markdown, markdownLanguage } from '@codemirror/lang-markdown'
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language'
import { tags as t } from '@lezer/highlight'
import { markup, type Command } from '~/utils/writing'

const model = defineModel<string>({ required: true })
const props = defineProps<{ template?: boolean }>()
const emit = defineEmits<{ files: [files: File[]]; save: []; scroll: [fraction: number] }>()
const root = ref<HTMLElement>()
let view: EditorView | undefined
let syncUntil = 0
const ink = HighlightStyle.define([
  {
    tag: [t.heading, t.heading1, t.heading2, t.heading3, t.heading4],
    fontWeight: '700',
    fontSize: '1.08em',
    color: 'var(--accent-ink)',
  },
  { tag: [t.processingInstruction, t.link], color: 'var(--accent-ink)' },
  { tag: [t.url], color: 'var(--success)' },
  { tag: [t.monospace], color: 'var(--purple)' },
  { tag: [t.quote, t.comment], color: 'var(--mute)' },
  { tag: t.strong, fontWeight: '700' },
  { tag: t.emphasis, fontStyle: 'italic' },
  { tag: t.strikethrough, textDecoration: 'line-through' },
])
function onScroll() {
  if (!view || performance.now() < syncUntil) return
  const el = view.scrollDOM
  emit('scroll', el.scrollTop / Math.max(1, el.scrollHeight - el.clientHeight))
}
function scrollTo(fraction: number) {
  if (!view) return
  syncUntil = performance.now() + 60
  const el = view.scrollDOM
  el.scrollTop = (el.scrollHeight - el.clientHeight) * fraction
}
onMounted(async () => {
  await nextTick()
  if (!root.value) return
  const state = EditorState.create({
    doc: model.value,
    selection: props.template ? { anchor: model.value.split('\n').slice(0, 5).join('\n').length } : undefined,
    extensions: [
      lineNumbers(),
      highlightActiveLineGutter(),
      highlightActiveLine(),
      drawSelection(),
      history(),
      highlightSelectionMatches(),
      markdown({ base: markdownLanguage }),
      syntaxHighlighting(ink),
      EditorView.lineWrapping,
      EditorState.tabSize.of(2),
      placeholder('用 Markdown 写下第一行…'),
      EditorView.contentAttributes.of({ 'aria-label': 'Markdown 正文', spellcheck: 'false' }),
      keymap.of([...historyKeymap, ...defaultKeymap, ...searchKeymap, indentWithTab]),
      Prec.high(
        keymap.of([
          {
            key: 'Mod-s',
            run: () => {
              emit('save')
              return true
            },
          },
          {
            key: 'Mod-b',
            run: () => {
              format('bold')
              return true
            },
          },
          {
            key: 'Mod-i',
            run: () => {
              format('italic')
              return true
            },
          },
          {
            key: 'Mod-k',
            run: () => {
              format('link')
              return true
            },
          },
        ]),
      ),
      EditorView.domEventHandlers({
        paste(event) {
          const files = Array.from(event.clipboardData?.files || [])
          if (files.length) {
            event.preventDefault()
            emit('files', files)
            return true
          }
          return false
        },
        drop(event, v) {
          const files = Array.from(event.dataTransfer?.files || [])
          if (!files.length) return false
          event.preventDefault()
          event.stopPropagation()
          const at = v.posAtCoords({ x: event.clientX, y: event.clientY })
          if (at !== null) v.dispatch({ selection: { anchor: at } })
          emit('files', files)
          return true
        },
      }),
      EditorView.updateListener.of(update => {
        if (update.docChanged) model.value = update.state.doc.toString()
      }),
    ],
  })
  view = new EditorView({ state, parent: root.value })
  view.scrollDOM.addEventListener('scroll', onScroll, { passive: true })
})
onBeforeUnmount(() => {
  view?.scrollDOM.removeEventListener('scroll', onScroll)
  view?.destroy()
  view = undefined
})
watch(model, s => {
  if (view && view.state.doc.toString() !== s) {
    view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: s }, selection: { anchor: 0 } })
  }
})
function replace(text: string, start = text.length, end = start) {
  if (!view) return
  const { from, to } = view.state.selection.main
  view.dispatch({
    changes: { from, to, insert: text },
    selection: EditorSelection.range(from + start, from + end),
    scrollIntoView: true,
    userEvent: 'input',
  })
  view.focus()
}
function format(command: Command) {
  if (!view) return
  if (command === 'undo' || command === 'redo') {
    ;(command === 'undo' ? undo : redo)(view)
    view.focus()
    return
  }
  const { from, to } = view.state.selection.main
  const selection = view.state.sliceDoc(from, to)
  const m = markup(command, selection)
  const line = view.state.doc.lineAt(from)
  const startLine = !['bold', 'italic', 'link', 'strike', 'inline'].includes(command)
  const pre = startLine && line.from !== from ? '\n' : ''
  const post = startLine && view.state.doc.lineAt(to).to !== to ? '\n' : ''
  replace(pre + m.text + post, pre.length + m.start, pre.length + m.end)
}
function insertImage(text: string) {
  if (!view) return
  const { from, to } = view.state.selection.main
  const before = from > 0 && view.state.sliceDoc(from - 1, from) !== '\n' ? '\n\n' : ''
  const after = to < view.state.doc.length && view.state.sliceDoc(to, to + 1) === '\n' ? '\n' : '\n\n'
  replace(before + text + after)
}
defineExpose({ format, insertImage, scrollTo })
</script>
<template><div ref="root" class="source" /></template>
<style scoped>
.source {
  flex: 1;
  min-height: 0;
  overflow: hidden;
  --purple: #87488b;
}
[data-theme='dark'] .source {
  --purple: #d8a2e7;
}
.source :deep(.cm-editor) {
  height: 100%;
  outline: none;
  color: var(--txt);
}
.source :deep(.cm-scroller) {
  overflow: auto;
  font:
    400 16.6px/35px var(--mono),
    var(--sans);
  scrollbar-width: thin;
}
.source :deep(.cm-content) {
  padding: 28px 0 54px;
  caret-color: var(--prime);
}
.source :deep(.cm-line) {
  padding-left: 24px;
  padding-right: 20px;
}
.source :deep(.cm-gutters) {
  border-right: none;
  color: var(--muter);
  background: var(--paper);
  font: 400 14.2px/35px var(--mono);
}
.source :deep(.cm-lineNumbers .cm-gutterElement) {
  min-width: 56px;
  padding-right: 6px;
}
.source :deep(.cm-activeLine),
.source :deep(.cm-activeLineGutter) {
  background: var(--pale);
  color: var(--accent-ink);
}
.source :deep(.cm-activeLineGutter) {
  box-shadow: inset 3px 0 var(--accent);
}
.source :deep(.cm-cursor) {
  border-left: 1.5px solid var(--prime);
}
.source :deep(.cm-selectionBackground) {
  background: color-mix(in srgb, var(--accent) 22%, transparent) !important;
}
.source :deep(.cm-placeholder) {
  color: var(--muter);
}
.source :deep(.cm-panels) {
  background: var(--soft);
  color: var(--txt);
}
.source :deep(.cm-panel input) {
  color: var(--ink);
  background: var(--paper);
}
.source :deep(.cm-panels button) {
  color: var(--txt);
  background: var(--paper);
  border-color: var(--axis);
}
@media (max-width: 740px) {
  .source :deep(.cm-content) {
    padding-block: 14px 45px;
  }
  .source :deep(.cm-line) {
    padding-inline: 10px;
  }
  .source :deep(.cm-scroller) {
    font-size: 15px;
    line-height: 29px;
  }
  .source :deep(.cm-gutters) {
    font-size: 12px;
    line-height: 29px;
  }
  .source :deep(.cm-lineNumbers .cm-gutterElement) {
    min-width: 32px;
    padding-right: 4px;
  }
}
</style>
