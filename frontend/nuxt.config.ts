import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  compatibilityDate: '2026-05-01',
  devtools: { enabled: false },
  modules: ['@pinia/nuxt'],
  css: ['~/assets/base.css'],
  runtimeConfig: { apiInternal: 'http://127.0.0.1:8711' },
  app: {
    head: {
      htmlAttrs: { lang: 'zh-CN' },
      viewport: 'width=device-width, initial-scale=1, viewport-fit=cover',
      link: [{ rel: 'icon', href: '/plane.svg', type: 'image/svg+xml' }],
    },
  },
  vite: {
    plugins: [tailwindcss()],
    optimizeDeps: {
      include: [
        '@lucide/vue',
        'reka-ui',
        'fflate',
        'markdown-it',
        '@mdit/plugin-katex',
        'dompurify',
        '@codemirror/state',
        '@codemirror/view',
        '@codemirror/lang-markdown',
        '@codemirror/commands',
        '@codemirror/language',
        '@codemirror/search',
        '@lezer/highlight',
      ],
    },
  },
  typescript: { strict: true },
  routeRules: { '/art/**': { headers: { 'cache-control': 'public, max-age=604800' } } },
})
