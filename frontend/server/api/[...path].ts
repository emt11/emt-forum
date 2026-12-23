// Standalone Nuxt dev/start. In Compose Caddy sends /api directly to Gin.
export default defineEventHandler((event) => {
  const { pathname, search } = getRequestURL(event)
  if (!pathname.startsWith('/api/')) throw createError({ statusCode: 404 })
  return proxyRequest(event, useRuntimeConfig(event).apiInternal + pathname + search, { streamRequest: true })
})
