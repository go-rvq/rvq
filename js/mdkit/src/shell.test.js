import { describe, expect, it } from 'bun:test'
import { actionsAt, primaryOf } from './shell.js'

// The actions of a form's window by where they go: the foot's start and end
// (end by default), the header's; the main one, enabled, Ctrl+Enter's.
describe('actionsAt', () => {
  const p = { actions: [{ id: 'guide', at: 'header' }, { id: 'remove', at: 'start' }, { id: 'cancel' }, { id: 'apply', primary: true }] }
  it('by where they go', () => {
    expect(actionsAt(p, 'header').map((a) => a.id)).toEqual(['guide'])
    expect(actionsAt(p, 'start').map((a) => a.id)).toEqual(['remove'])
    expect(actionsAt(p, 'end').map((a) => a.id)).toEqual(['cancel', 'apply'])
    expect(actionsAt(null, 'end')).toEqual([])
  })
  it('the main one, enabled', () => {
    expect(primaryOf(p).id).toBe('apply')
    expect(primaryOf({ actions: [{ id: 'apply', primary: true, disabled: true }] })).toBe(null)
    expect(primaryOf(null)).toBe(null)
  })
})
