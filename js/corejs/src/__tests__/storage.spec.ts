import { describe, expect, it } from 'vitest'
import { createStorage } from '../storage'

describe('$storage', () => {
  it('reads and writes the storage', () => {
    const m = new Map<string, string>()
    const s = createStorage(() => ({
      getItem: (k: string) => m.get(k) ?? null,
      setItem: (k: string, v: string) => void m.set(k, v),
      removeItem: (k: string) => void m.delete(k)
    }) as any)
    expect(s.get('a')).toBeNull()
    s.set('a', 'v')
    expect(s.get('a')).toBe('v')
    s.remove('a')
    expect(s.get('a')).toBeNull()
  })
  it('never fails: storage blocked', () => {
    const s = createStorage(() => {
      throw new Error('blocked')
    })
    expect(s.get('a')).toBeNull()
    expect(() => s.set('a', 'v')).not.toThrow()
    expect(() => s.remove('a')).not.toThrow()
  })
})
