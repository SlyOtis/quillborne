import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

class FakeSource {
  static CLOSED = 2
  static made: FakeSource[] = []
  url: string
  readyState = 0
  closed = false
  handlers = new Map<string, Array<(message: { data: string }) => void>>()

  constructor(url: string) {
    this.url = url
    FakeSource.made.push(this)
  }

  addEventListener(name: string, handler: (message: { data: string }) => void) {
    this.handlers.set(name, [...(this.handlers.get(name) ?? []), handler])
  }

  fire(name: string, data = '{}') {
    for (const handler of this.handlers.get(name) ?? []) handler({ data })
  }

  close() {
    this.closed = true
  }
}

const settle = () => new Promise((resolve) => setTimeout(resolve, 0))

beforeEach(() => {
  FakeSource.made = []
  vi.stubGlobal('EventSource', FakeSource)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('one live stream for every list', () => {
  const calls: string[] = []
  const say = (data: object) => FakeSource.made[0].fire('message', JSON.stringify(data))
  const name = (id: string) => say({ topic: `stream:u:${id}`, kind: 'stream', id, op: 'create' })

  beforeEach(() => {
    calls.length = 0
    vi.stubGlobal('document', { cookie: '' })
    vi.stubGlobal('fetch', async (url: string, init: { method: string }) => {
      calls.push(`${init.method} ${url}`)
      return { ok: true, json: async () => ({ data: null }) }
    })
  })

  it('carries every topic the page follows over one connection', async () => {
    const { getStream } = await import('./core')
    const stops = [
      getStream('profile:u', 'profile', async () => null, () => {}),
      getStream('campaign:a', 'chat', async () => [], () => {}),
      getStream('campaign:a', 'map', async () => [], () => {}),
      getStream('campaign:b', 'chat', async () => [], () => {}),
      getStream('character:c', 'character', async () => null, () => {})
    ]
    expect(FakeSource.made).toHaveLength(1)
    expect(FakeSource.made[0].url).toBe('/api/stream')

    name('s1')
    await settle()
    expect(calls).toEqual(['PUT /api/stream/s1/topic/profile:u', 'PUT /api/stream/s1/topic/campaign:a', 'PUT /api/stream/s1/topic/campaign:b', 'PUT /api/stream/s1/topic/character:c'])

    calls.length = 0
    for (const stop of stops) stop()
    await settle()
    expect(calls).toEqual(['DELETE /api/stream/s1/topic/profile:u', 'DELETE /api/stream/s1/topic/campaign:a', 'DELETE /api/stream/s1/topic/campaign:b', 'DELETE /api/stream/s1/topic/character:c'])
    expect(FakeSource.made[0].closed).toBe(true)
  })

  it('reloads on its own kind of its own topic and when the topic is answered, never on another', async () => {
    const { getStream } = await import('./core')
    let loads = 0
    const seen: number[] = []
    const stop = getStream('campaign:k', 'chat', async () => ++loads, (value) => seen.push(value))
    await settle()
    name('s2')
    say({ topic: 'campaign:k', kind: 'map', id: 'm', op: 'update' })
    say({ topic: 'campaign:x', kind: 'chat', id: 'c', op: 'create' })
    await settle()
    say({ topic: 'campaign:k', kind: 'chat', id: 'c', op: 'create' })
    await settle()
    say({ topic: 'campaign:k', kind: 'stream', id: 's2', op: 'create' })
    await settle()

    expect(seen).toEqual([1, 2, 3])
    stop()
  })

  it('hands a kind watched later every event of it heard since the topic was answered, without a new connection', async () => {
    const { getStream } = await import('./core')
    const stopChat = getStream('campaign:p', 'chat', async () => [], () => {})
    name('s3')
    say({ topic: 'campaign:p', kind: 'stream', id: 's3', op: 'create' })
    say({ topic: 'campaign:p', kind: 'presence', id: 'pip', op: 'create' })
    say({ topic: 'campaign:p', kind: 'presence', id: 'brann', op: 'create' })
    say({ topic: 'campaign:p', kind: 'presence', id: 'pip', op: 'delete' })
    await settle()
    calls.length = 0

    const heard: unknown[] = []
    const stopPresence = getStream('campaign:p', 'presence', async (events) => events.map((event) => `${event.op} ${event.id}`), (value) => heard.push(value))
    await settle()
    expect(heard).toEqual([['create pip', 'create brann', 'delete pip']])
    expect(FakeSource.made).toHaveLength(1)
    expect(calls).toEqual([])

    say({ topic: 'campaign:p', kind: 'stream', id: 's3', op: 'create' })
    await settle()
    expect(heard).toEqual([['create pip', 'create brann', 'delete pip'], []])
    stopChat()
    stopPresence()
  })

  it('hands nothing on when the reload answers the same list', async () => {
    const { getStream } = await import('./core')
    const seen: unknown[] = []
    const stop = getStream('profile:u', 'profile', async () => ({ user_id: 'u' }), (value) => seen.push(value))
    await settle()
    say({ topic: 'profile:u', kind: 'profile', id: 'u', op: 'update' })
    await settle()

    expect(seen).toEqual([{ user_id: 'u' }])
    stop()
  })

  it('tells the list when its topic is refused or the stream closes', async () => {
    const { getStream } = await import('./core')
    const errors: unknown[] = []
    const stop = getStream('resource:r', 'update', async () => [], () => {}, (error) => errors.push(error))
    await settle()
    say({ topic: 'resource:r', kind: 'stream', id: 's4', op: 'delete' })
    expect(errors).toHaveLength(1)
    FakeSource.made[0].readyState = FakeSource.CLOSED
    FakeSource.made[0].fire('error')

    expect(errors).toHaveLength(2)
    stop()
  })
})

describe('a write carries the session csrf token', () => {
  it('sends SAuth-CSRF-Token from the cookie on a write and not on a read', async () => {
    const sent: Array<{ method: string; headers: Record<string, string> }> = []
    vi.stubGlobal('document', { cookie: 'other=1; sauth_csrf_token=tok%3Dvalue' })
    vi.stubGlobal('fetch', async (_url: string, init: { method: string; headers: Record<string, string> }) => {
      sent.push({ method: init.method, headers: init.headers })
      return { ok: true, json: async () => ({ data: null }) }
    })
    const { request, unwrap } = await import('./core')
    await unwrap('thing')
    await unwrap('thing', { method: 'POST', body: { a: 1 } })
    await unwrap('thing', { method: 'PUT', body: { a: 2 } })
    await request('thing', { method: 'DELETE' })
    expect(sent.map((call) => [call.method, call.headers['SAuth-CSRF-Token']])).toEqual([
      ['GET', undefined],
      ['POST', 'tok=value'],
      ['PUT', 'tok=value'],
      ['DELETE', 'tok=value']
    ])
  })

  it('sends no token when the session has no csrf cookie', async () => {
    vi.stubGlobal('document', { cookie: 'other=1' })
    const { getCsrfHeaders } = await import('./core')
    expect(getCsrfHeaders()).toEqual({})
  })
})
