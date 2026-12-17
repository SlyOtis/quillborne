import { deleteResourceUpdates, getResourceUpdatesStream, postResourceUpdate, putResourceUpdates } from './api'
import type { Owner } from './api/types'
import * as Y from 'yjs'

/** How long a run of local edits is gathered before it is written. */
const SETTLE_MS = 1200

/** How many stored updates a document carries before they are folded into one. */
const FOLD_AT = 40

export interface Session {
  /** The shared document every peer converges on. */
  ydoc: Y.Doc
  /** Settles once the updates already stored have been applied, so the document is bound to a peer only after it holds them. */
  ready: Promise<void>
  /** Writes whatever is still gathered and stops listening. */
  leave: () => Promise<void>
  /** Writes whatever is gathered, then folds the stored updates into the document as it stands, so text taken out of it is kept nowhere. */
  fold: () => Promise<void>
}

function toBase64(bytes: Uint8Array): string {
  let binary = ''
  for (let index = 0; index < bytes.length; index += 8192) {
    binary += String.fromCharCode(...bytes.subarray(index, index + 8192))
  }
  return btoa(binary)
}

function fromBase64(written: string): Uint8Array {
  const binary = atob(written)
  const bytes = new Uint8Array(binary.length)
  for (let index = 0; index < binary.length; index += 1) bytes[index] = binary.charCodeAt(index)
  return bytes
}

/**
 * Joins the shared document a resource is written in. Every peer appends its own
 * updates under the resource and applies what the others append, so the block
 * text converges without anyone's keystrokes overwriting anyone else's.
 *
 * The service carries the updates under the resource, read by everyone who reads
 * it. A run of edits is gathered for SETTLE_MS before it is written, so a
 * sentence costs one update rather than one per key.
 */
export function joinDoc(_owner: Owner, _kind: string, id: string): Session {
  const ydoc = new Y.Doc()
  let settle: () => void = () => undefined
  const ready = new Promise<void>((resolve) => (settle = resolve))

  let gathered: Uint8Array[] = []
  let timer: ReturnType<typeof setTimeout> | null = null
  let seen = new Set<string>()
  let live = true

  ydoc.on('update', (update: Uint8Array, origin: unknown) => {
    if (origin === 'remote') return
    gathered.push(update)
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => void flush(), SETTLE_MS)
  })

  async function flush() {
    if (timer) {
      clearTimeout(timer)
      timer = null
    }
    if (gathered.length === 0 || !live) return

    const held = Y.mergeUpdates(gathered)
    gathered = []

    const written = await postResourceUpdate(id, toBase64(held))
    seen.add(written.id)
  }

  const stop = getResourceUpdatesStream(id, (updates) => {
  const held: Uint8Array[] = []

    updates.forEach((entry) => {
      if (seen.has(entry.id)) return
      seen.add(entry.id)
      if (typeof entry.body === 'string') held.push(fromBase64(entry.body))
    })

    if (held.length > 0) Y.applyUpdate(ydoc, Y.mergeUpdates(held), 'remote')
    settle()

      if (updates.length > FOLD_AT) void fold()
  })

  async function fold() {
    const settled = new Y.Doc()
    Y.applyUpdate(settled, Y.encodeStateAsUpdate(ydoc))
    const merged = Y.encodeStateAsUpdate(settled)
    settled.destroy()
    const written = await putResourceUpdates(id, toBase64(merged))
    seen = new Set([written.id])
  }

  return {
    ydoc,
    ready,
    async fold() {
      await flush()
      await fold()
    },
    async leave() {
      live = false
      stop()
      if (timer) clearTimeout(timer)
      if (gathered.length > 0) {
        live = true
        await flush()
        live = false
      }
      ydoc.destroy()
    }
  }
}

/** Drops every stored update, which a resource does when it is removed. */
export async function dropDoc(_owner: Owner, _kind: string, id: string): Promise<void> {
  await deleteResourceUpdates(id).catch(() => undefined)
}
