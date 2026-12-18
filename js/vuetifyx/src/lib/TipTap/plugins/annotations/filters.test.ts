import {describe, expect, it} from 'vitest'
import {filterData} from '@/lib/Filter/FilterData'
import {filterItems, statePairs, states, matches} from './filters'
import type {Annotation} from './extension'

const ann = (o: Partial<Annotation>): Annotation => ({
  id: 'a', kind: 'note', status: 'open', text: '', replies: 0, createdAt: '2026-12-05T10:00:00Z',
  anchor: {from: 1, to: 1, quote: '', prefix: '', suffix: ''},
  author: {id: 'ana', name: 'Ana', color: '#fff'}, ...o
} as Annotation)

// The bar of the annotations: its items (the state open applied at first;
// the authors and kinds there are; a picker of the application's for the
// authors), and what each keeps — as a listing's filter would.
describe('annotation filters', () => {
  const items = [
    ann({id: '1', author: {id: 'ana', name: 'Ana', color: ''}, kind: 'note', text: 'Datar a obra.'}),
    ann({id: '2', author: {id: 'bob', name: 'Bob', color: ''}, kind: 'highlight', status: 'resolved', replies: 2,
      anchor: {from: 1, to: 5, quote: 'antigo', prefix: '', suffix: ''}, createdAt: '2026-12-09T08:00:00Z'})
  ]
  const config = {items, user: {id: 'ana', name: 'Ana', color: ''}, can: {}}
  const t = (k: string) => k

  it('its items: no state (the tabs\'), none applied, the authors and kinds there are', () => {
    const f = filterItems(config, t)
    expect(f.map((i) => i.key)).toEqual(['author', 'kind', 'created', 'text', 'replies', 'place', 'mine'])
    expect(filterData(f)).toEqual([])
    expect(f[0].options.map((o: any) => o.value)).toEqual(['ana', 'bob'])
    expect(f[0].itemType).toBe('MultipleSelectItem')
    expect(filterItems(config, t, {url: '/users'})[0].itemType).toBe('RecordPickerItem')
  })

  it('the conditions of the tabs of state', () => {
    expect(statePairs('open')).toEqual([['status.in', 'open']])
    expect(statePairs('all')).toEqual([])
    expect(states).toEqual(['open', 'resolved', 'rejected', 'all'])
  })

  it('keeps what each condition says', () => {
    const keep = (pairs: any[], placed = true) => items.filter((a) => matches(a, pairs, {placed, me: 'ana'})).map((a) => a.id)
    expect(keep([['status.in', 'open']])).toEqual(['1'])
    expect(keep([['author.in', 'bob,ana']])).toEqual(['1', '2'])
    expect(keep([['kind.in', 'highlight']])).toEqual(['2'])
    expect(keep([['created.gte', '2026-12-06'], ['created.lte', '2026-12-31']])).toEqual(['2'])
    expect(keep([['text.ilike', 'ANTIGO']])).toEqual(['2'])
    expect(keep([['text.ilike', 'datar']])).toEqual(['1'])
    expect(keep([['replies', 'with']])).toEqual(['2'])
    expect(keep([['replies', 'without']])).toEqual(['1'])
    expect(keep([['place', 'loose']], false)).toEqual(['1', '2'])
    expect(keep([['place', 'loose']], true)).toEqual([])
    expect(keep([['mine', 'yes']])).toEqual(['1'])
    expect(keep([])).toEqual(['1', '2'])
  })
})
