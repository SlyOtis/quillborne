import { describe, expect, it } from 'vitest'
import { ACCESS_ALL, ACCESS_OWNER, ACCESS_READ, ACCESS_WRITE, type AccessClaim } from './api/generated_auth'
import { holds } from './access'

const reach = (access: number) => ({ access }) as AccessClaim

describe('the verb a map tool needs', () => {
  it('lets the one who holds every bit use every tool and a reader only read', () => {
    expect(['read', 'write', 'owner'].every((verb) => holds(reach(ACCESS_ALL), verb))).toBe(true)
    expect(holds(reach(ACCESS_READ), 'read')).toBe(true)
    expect(holds(reach(ACCESS_READ), 'write')).toBe(false)
    expect(holds(reach(ACCESS_READ | ACCESS_WRITE), 'write')).toBe(true)
    expect(holds(reach(ACCESS_READ | ACCESS_WRITE), 'owner')).toBe(false)
    expect(holds(reach(ACCESS_OWNER), 'owner')).toBe(true)
  })

  it('grants nothing to a row read without its access or to a verb it does not know', () => {
    expect(holds(undefined, 'read')).toBe(false)
    expect(holds(null, 'write')).toBe(false)
    expect(holds(reach(ACCESS_ALL), 'execute')).toBe(false)
    expect(holds(reach(ACCESS_ALL), '')).toBe(false)
  })
})
