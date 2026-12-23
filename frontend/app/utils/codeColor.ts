import { createHighlighterCore } from 'shiki/core'
import { createJavaScriptRegexEngine } from 'shiki/engine/javascript'

const languages = {
  javascript: () => import('shiki/dist/langs/javascript.mjs'),
  typescript: () => import('shiki/dist/langs/typescript.mjs'),
  python: () => import('shiki/dist/langs/python.mjs'),
  rust: () => import('shiki/dist/langs/rust.mjs'),
  cpp: () => import('shiki/dist/langs/cpp.mjs'),
  c: () => import('shiki/dist/langs/c.mjs'),
  java: () => import('shiki/dist/langs/java.mjs'),
  sql: () => import('shiki/dist/langs/sql.mjs'),
  go: () => import('shiki/dist/langs/go.mjs'),
  shellscript: () => import('shiki/dist/langs/shellscript.mjs'),
  json: () => import('shiki/dist/langs/json.mjs'),
  yaml: () => import('shiki/dist/langs/yaml.mjs'),
  html: () => import('shiki/dist/langs/html.mjs'),
  css: () => import('shiki/dist/langs/css.mjs'),
  vue: () => import('shiki/dist/langs/vue.mjs'),
  csharp: () => import('shiki/dist/langs/csharp.mjs'),
}
const alias: Record<string, string> = {
  js: 'javascript',
  ts: 'typescript',
  py: 'python',
  rs: 'rust',
  bash: 'shellscript',
  sh: 'shellscript',
  shell: 'shellscript',
  'c++': 'cpp',
  'c#': 'csharp',
  yml: 'yaml',
  golang: 'go',
}
const highlighter = createHighlighterCore({
  engine: createJavaScriptRegexEngine(),
  themes: [import('shiki/dist/themes/github-light.mjs'), import('shiki/dist/themes/github-dark.mjs')],
  langs: [],
})

export async function highlight(lang: string, code: string) {
  if (Object.hasOwn(alias, lang)) lang = alias[lang]!
  if (!Object.hasOwn(languages, lang) || code.length > 80000) return ''
  const shiki = await highlighter
  if (!shiki.getLoadedLanguages().includes(lang))
    await shiki.loadLanguage(languages[lang as keyof typeof languages]())
  return shiki.codeToHtml(code, { lang, themes: { light: 'github-light', dark: 'github-dark' } })
}
