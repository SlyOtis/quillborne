import type { ReturnObject, SamnaUser, StreamEvent } from './types'

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

export const baseURL = '/api/'

export interface ApiOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: unknown
  headers?: Record<string, string>
}

export type QueryValue = string | number | boolean | undefined | null

let session: SamnaUser | null = null

export function getSession(): SamnaUser | null {
  return session
}

export function putSession(user: SamnaUser | null): void {
  session = user
}

export function getSessionId(): string {
  if (!session) throw new ApiError(401, 'User not authenticated')
  return session.user_id
}

function getCookie(name: string): string | null {
  const match = document.cookie.split('; ').find((row) => row.startsWith(`${name}=`))
  return match ? decodeURIComponent(match.slice(name.length + 1)) : null
}

export function getCsrfHeaders(): Record<string, string> {
  const csrf = getCookie('sauth_csrf_token')
  return csrf ? { 'SAuth-CSRF-Token': csrf } : {}
}

export function path(base: string, params?: Record<string, QueryValue>): string {
  if (!params) return base
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === null || value === '') continue
    search.set(key, String(value))
  }
  const query = search.toString()
  return query ? `${base}?${query}` : base
}

export async function request(url: string, options: ApiOptions = {}): Promise<Response> {
  const { method = 'GET', body, headers = {} } = options
  const isFormData = body instanceof FormData

  const config: RequestInit = {
    method,
    credentials: 'include',
    headers: {
      ...(method === 'GET' ? {} : getCsrfHeaders()),
      Accept: 'application/json',
      ...(isFormData || body === undefined ? {} : { 'Content-Type': 'application/json' }),
      ...headers
    }
  }
  if (body !== undefined && method !== 'GET') {
    config.body = isFormData || typeof body === 'string' ? (body as BodyInit) : JSON.stringify(body)
  }

  const response = await fetch(url.startsWith('/') ? url : `${baseURL}${url}`, config).catch(() => {
    throw new ApiError(0, 'Network error')
  })

  if (!response.ok) {
    const detail = await response
      .clone()
      .json()
      .then((held: ReturnObject<unknown>) => held.error?.message ?? '')
      .catch(() => '')
    throw new ApiError(response.status, detail || `${method} ${url} answered ${response.status}`)
  }

  return response
}

export async function unwrap<T>(url: string, options?: ApiOptions): Promise<T> {
  const response = await request(url, options)
  const json = (await response.json().catch(() => null)) as ReturnObject<T> | null
  return (json?.data ?? null) as T
}

interface Watcher {
  kind: string
  refresh: () => void
  fail: (error: unknown) => void
}

interface Topic {
  watchers: Set<Watcher>
  heard: Map<string, StreamEvent[]>
}

interface Stream {
  source: EventSource
  id: string
  topics: Map<string, Topic>
}

let stream: Stream | null = null

function getSource(): Stream {
  if (stream) return stream

  const source = new EventSource(`${baseURL}stream`, { withCredentials: true })
  const held: Stream = { source, id: '', topics: new Map() }

  source.addEventListener('message', (message) => {
    const event = JSON.parse((message as MessageEvent<string>).data) as StreamEvent
    if (event.kind === 'stream' && event.topic.startsWith('stream:')) {
      held.id = event.id
      for (const topic of held.topics.keys()) putTopic(held, topic)
      return
    }
    const topic = held.topics.get(event.topic)
    if (!topic) return
    if (event.kind === 'stream' && event.op === 'delete') {
      for (const watcher of topic.watchers) watcher.fail(new ApiError(403, `${event.topic} closed`))
      return
    }
    if (event.kind === 'stream') {
      topic.heard.clear()
      for (const watcher of topic.watchers) watcher.refresh()
      return
    }
    topic.heard.set(event.kind, [...(topic.heard.get(event.kind) ?? []), event])
    for (const watcher of topic.watchers) if (watcher.kind === event.kind) watcher.refresh()
  })
  source.addEventListener('error', () => {
    if (source.readyState !== EventSource.CLOSED) return
    for (const topic of held.topics.values()) for (const watcher of topic.watchers) watcher.fail(new ApiError(0, 'stream closed'))
  })

  stream = held
  return held
}

function putTopic(held: Stream, topic: string): void {
  request(`stream/${held.id}/topic/${topic}`, { method: 'PUT' }).catch((error: unknown) => {
    for (const watcher of held.topics.get(topic)?.watchers ?? []) watcher.fail(error)
  })
}

function deleteTopic(held: Stream, topic: string): void {
  if (!held.id) return
  request(`stream/${held.id}/topic/${topic}`, { method: 'DELETE' }).catch((error: unknown) => console.error(`${topic} was not left:`, error))
}

export function getStream<T>(
  topic: string,
  kind: string,
  load: (heard: StreamEvent[]) => Promise<T>,
  onChange: (value: T) => void,
  onError?: (error: unknown) => void
): () => void {
  let closed = false
  let last = ''
  let running = false
  let again = false

  const held = getSource()
  const watched = held.topics.get(topic) ?? { watchers: new Set<Watcher>(), heard: new Map<string, StreamEvent[]>() }

  const refresh = async () => {
    if (closed) return
    if (running) {
      again = true
      return
    }
    running = true
    try {
      const value = await load(watched.heard.get(kind) ?? [])
      const seen = JSON.stringify(value)
      if (!closed && seen !== last) {
        last = seen
        onChange(value)
      }
    } catch (error) {
      if (!closed) onError?.(error)
    }
    running = false
    if (again) {
      again = false
      void refresh()
    }
  }

  const watcher: Watcher = { kind, refresh: () => void refresh(), fail: (error) => !closed && onError?.(error) }
  if (!held.topics.has(topic)) {
    held.topics.set(topic, watched)
    if (held.id) putTopic(held, topic)
  }
  watched.watchers.add(watcher)
  void refresh()

  return () => {
    closed = true
    watched.watchers.delete(watcher)
    if (watched.watchers.size > 0) return
    held.topics.delete(topic)
    deleteTopic(held, topic)
    if (held.topics.size > 0) return
    held.source.close()
    if (stream === held) stream = null
  }
}
