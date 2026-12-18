import { createClient, createQueryClient, type Client } from '@nimling/nimquery/svelte'
import { configureEdge, createPageGuard, csrfHeader, EDGE_MODE_BFF, handleUnauthenticated } from '@nimling/samna-auth-middleware'
import { entities, operations, type EntityTypes, type Paths } from './paths.gen'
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

/** What a read failed with, as the app draws it: the status the service answered, 0 when it answered nothing, null when the failure was not the service's. */
export interface ServiceFailure {
  status: number | null
  message: string
}

/** The failure a thrown error stands for. */
export function getServiceFailure(error: unknown): ServiceFailure {
  return { status: error instanceof ApiError ? error.status : null, message: error instanceof Error ? error.message : String(error) }
}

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

/** The pages guarded by what their reads answered, learned from every read the generated client makes while a page is open; a blocked page is the router's not-found, which lands on `/main`, and a 401 is the login. */
export const pageGuard = createPageGuard({ blockedPath: '/main', signInPath: '/api/auth/login' })

/** The client nimquery generates from the service's spec: every call carries the session cookie, a write carries the middleware's CSRF header, and only a 401 starts the middleware's login; a write that succeeds refetches every read the query cache holds on screen, and every read is counted by the page guard under the page it was made from. */
export function getApi(): Client<Paths> {
  if (client) return client
  const held = createClient<Paths>({
    baseURL: location.origin,
    credentials: 'include',
    operations,
    headers: { Accept: 'application/json' },
    onRequest: ({ init }) => Object.assign(init.headers as Record<string, string>, csrfHeader(init.method ?? 'GET')),
    onResponse: (response) => {
      if (response.status === 401) handleUnauthenticated(location.pathname + location.search)
    }
  })
  client = { ...held, post: getRefetching(held.post), put: getRefetching(held.put), patch: getRefetching(held.patch), delete: getRefetching(held.delete) }
  pageGuard.attach(client)
  return client
}

/** The writes that change no row a read holds: following a stream topic, and a call passed on to Replicate. */
const UNREAD_WRITES: unknown[] = ['/api/stream/{id}/topic/{topic}', '/api/ai/{path}']

/** A write that refetches the reads on screen once it succeeds, as a mutation of the query runtime does. */
function getRefetching<F extends (...args: never[]) => Promise<{ error: unknown }>>(write: F): F {
  return (async (...args: Parameters<F>) => {
    const answer = await write(...args)
    if (!answer.error && !UNREAD_WRITES.includes(args[0])) queries?.invalidate()
    return answer
  }) as F
}

let queries: ReturnType<typeof createQueryClient<Paths, EntityTypes>> | null = null

/** The query cache over the client: a read is shared by every component that asks for it, refetched when it goes stale, after a write the app makes, and when the stream says its rows changed. */
export function getQueries() {
  queries ??= createQueryClient<Paths, EntityTypes>(getApi(), operations, { entities })
  return queries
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

function putTopic(held: Stream, topic: string): void {
  getData(getApi().put('/api/stream/{id}/topic/{topic}', { path: { id: held.id, topic } })).catch((error: unknown) => {
    for (const watcher of held.topics.get(topic)?.watchers ?? []) watcher.fail(error)
  })
}

function deleteTopic(held: Stream, topic: string): void {
  if (!held.id) return
  getData(getApi().delete('/api/stream/{id}/topic/{topic}', { path: { id: held.id, topic } })).catch((error: unknown) => console.error(`${topic} was not left:`, error))
}

/** Puts a watcher on a topic of the one stream, following the topic when it is the first, and answers what takes it off again, leaving the topic and closing the stream with the last. */
function putWatcher(topic: string, watcher: Watcher): { heard: Map<string, StreamEvent[]>; stop: () => void } {
  const held = getSource()
  const watched = held.topics.get(topic) ?? { watchers: new Set<Watcher>(), heard: new Map<string, StreamEvent[]>() }
  if (!held.topics.has(topic)) {
    held.topics.set(topic, watched)
    if (held.id) putTopic(held, topic)
  }
  watched.watchers.add(watcher)

  const stop = () => {
    watched.watchers.delete(watcher)
    if (watched.watchers.size > 0) return
    held.topics.delete(topic)
    deleteTopic(held, topic)
    if (held.topics.size > 0) return
    held.source.close()
    if (stream === held) stream = null
  }
  return { heard: watched.heard, stop }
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
  let heard = new Map<string, StreamEvent[]>()

  const refresh = async () => {
    if (closed) return
    if (running) {
      again = true
      return
    }
    running = true
    try {
      const value = await load(heard.get(kind) ?? [])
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

  const watching = putWatcher(topic, { kind, refresh: () => void refresh(), fail: (error) => !closed && onError?.(error) })
  heard = watching.heard
  void refresh()

  return () => {
    closed = true
    watching.stop()
  }
}

/** Follows a topic on the one stream and refetches every cached read of the path, for these path params, on each event of its kind and when the topic is answered. */
export function getQueryStream(topic: string, kind: string, path: keyof Paths, params: Record<string, string> = {}): () => void {
  const named = Object.keys(params).length > 0 ? ` ${JSON.stringify(Object.fromEntries(Object.entries(params).sort()))}` : ''
  const read = `get ${path}${named}`
  const refresh = () => {
    const queries = getQueries()
    for (const { key } of queries.inspect().queries) if (key === read || key.startsWith(`${read} `)) queries.invalidate(key)
  }
  return putWatcher(topic, { kind, refresh, fail: (error) => console.error(`${topic} is not followed:`, error) }).stop
}
