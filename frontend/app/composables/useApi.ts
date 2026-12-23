import type { Media } from '~/types/forum'

interface Options {
  method?: 'GET' | 'POST' | 'DELETE' | 'PUT' | 'PATCH'
  query?: Record<string, unknown>
  body?: FormData | object
  signal?: AbortSignal
}

export function useApi() {
  const baseURL = import.meta.server ? useRuntimeConfig().apiInternal + '/api' : '/api'
  const headers = import.meta.server ? useRequestHeaders(['cookie', 'user-agent']) : undefined
  const pinia = usePinia()
  const api = <T = { ok: boolean }>(path: string, options: Options = {}): Promise<T> => {
    // A second tab can replace the session cookie while this tab is still editing.
    const actor: number | undefined = options.method && options.method !== 'GET'
      ? useForumStore(pinia).user?.id : undefined
    const requestHeaders = actor ? { ...headers, 'X-EMT-Account': String(actor) } : headers
    return $fetch<T>(path, { baseURL, headers: requestHeaders, retry: 0, ...options }) as Promise<T>
  }
  const upload = async (file: File, kind = 'image') => {
    const body = new FormData()
    body.append('file', file)
    return api<Media>('/media', { method: 'POST', body, query: { kind } })
  }
  const reactTo = (kind: string, id: number, active: boolean, folder?: string) =>
    api(`/actions/${kind}/${id}`, { method: 'PUT', body: { active, folder } })
  return { api, upload, reactTo }
}
