import { createClient, type Client } from '@nimling/nimquery/svelte'
import { configureEdge, csrfHeader, EDGE_MODE_BFF, guardedFetch, handleUnauthenticated } from '@nimling/samna-auth-middleware'
import { operations, type Paths } from './paths.gen'
import type { SamnaUser, StreamEvent } from './types'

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

configureEdge({ endpoint: '', clientSlug: 'quillborne', mode: EDGE_MODE_BFF, bffPath: `${baseURL}auth` })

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

let client: Client<Paths> | null = null

/** The client nimquery generates from the service's spec: every call carries the session cookie, a write carries the middleware's CSRF header, and only a 401 starts the middleware's login. */
export function getApi(): Client<Paths> {
  client ??= createClient<Paths>({
    baseURL: location.origin,
    credentials: 'include',
    operations,
    headers: { Accept: 'application/json' },
    onRequest: ({ init }) => Object.assign(init.headers as Record<string, string>, csrfHeader(init.method ?? 'GET')),
    onResponse: (response) => {
      if (response.status === 401) handleUnauthenticated(location.pathname + location.search)
    }
  })
  return client
}

type Answer = { data: unknown; error: null } | { data: null; error: { status: number | null; message: string } }

/** The data a call answered, or an ApiError with the status the service answered, 0 when it answered nothing. */
export async function getData<T = void>(pending: Promise<Answer>): Promise<T> {
  const { data, error } = await pending
  if (error) throw new ApiError(error.status ?? 0, error.message)
  return data as T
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

/** Follows or leaves a topic on the one stream through the middleware's fetch, not the generated client: the client sends `{topic}` encoded, and the service reads a path param as sent, so `campaign:id` would reach it as `campaign%3Aid`. */
async function putTopicFollow(id: string, topic: string, method: 'PUT' | 'DELETE'): Promise<void> {
  const answer = await guardedFetch(`${baseURL}stream/${id}/topic/${topic}`, { method, headers: { Accept: 'application/json' } })
  if (!answer.ok) throw new ApiError(answer.status, `${method} ${topic} answered ${answer.status}`)
}

function putTopic(held: Stream, topic: string): void {
  putTopicFollow(held.id, topic, 'PUT').catch((error: unknown) => {
    for (const watcher of held.topics.get(topic)?.watchers ?? []) watcher.fail(error)
  })
}

function deleteTopic(held: Stream, topic: string): void {
  if (!held.id) return
  putTopicFollow(held.id, topic, 'DELETE').catch((error: unknown) => console.error(`${topic} was not left:`, error))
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
