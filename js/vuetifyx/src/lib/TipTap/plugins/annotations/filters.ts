// The filter bar of the annotations of vx-tiptap-editor (go-rvq/rvq#30):
// the items of the bar of a listing (rvq vuetifyx Filter) — author, kind,
// period, text, replies, place, mine; the state the tabs of the panel
// (states, statePairs) —, and what they keep of the
// annotations (filterData's pairs, key.modifier = value: the semantics of
// a listing's, applied here).
import type {Annotation, AnnotationsConfig} from './extension'

/** Words are the words of the items of the bar. */
export type Words = (key: string) => string

/** AuthorPicker, when the application gives it, chooses the authors by the
 * listing of a model (the filter's RecordPickerItem config) — else they are
 * a choice among the authors there are. */
export type AuthorPicker = Record<string, any>

const option = (value: string, text: string) => ({value, text})

/** The states of the tabs of the panel: one, or all. */
export const states = ['open', 'resolved', 'rejected', 'all'] as const
export type State = typeof states[number]

/** statePairs are the conditions of the tab of state st (all: none). */
export function statePairs(st: State): Pair[] {
  return st === 'all' ? [] : [['status.in', st]]
}

/** filterItems are the items of the bar for config (its authors, its
 * kinds); the state is the panel's tabs'. */
export function filterItems(config: AnnotationsConfig, t: Words, picker?: AuthorPicker): any[] {
  const authors = new Map<string, string>()
  for (const a of config.items) authors.set(a.author.id, a.author.name)
  const kinds = [...new Set(config.items.map((a) => a.kind))]
  const base = {folded: false, modifier: '', valueIs: '', valuesAre: [] as string[], selected: false}
  return [
    picker
      ? {...base, key: 'author', label: t('annotFilterAuthor'), itemType: 'RecordPickerItem', modifier: 'in', config: picker,
        options: [...authors].map(([v, n]) => option(v, n))}
      : {...base, key: 'author', label: t('annotFilterAuthor'), itemType: 'MultipleSelectItem', modifier: 'in',
        options: [...authors].map(([v, n]) => option(v, n))},
    {...base, key: 'kind', label: t('annotFilterKind'), itemType: 'MultipleSelectItem', modifier: 'in',
      options: kinds.map((k) => option(k, t(({note: 'annotNote', highlight: 'annotHighlight', underline: 'annotUnderline',
        strike: 'annotStrike', insert: 'annotInsert', replace: 'annotReplace'} as any)[k] || k)))},
    {...base, key: 'created', label: t('annotFilterPeriod'), itemType: 'DateRangeItem', modifier: 'between'},
    {...base, key: 'text', label: t('annotFilterText'), itemType: 'StringItem', modifier: 'contains'},
    {...base, key: 'replies', label: t('annotFilterReplies'), itemType: 'SelectItem', modifier: 'equals',
      options: [option('with', t('annotWithReplies')), option('without', t('annotWithoutReplies'))]},
    {...base, key: 'place', label: t('annotFilterPlace'), itemType: 'SelectItem', modifier: 'equals',
      options: [option('placed', t('annotPlaced')), option('loose', t('annotLooseShort'))]},
    {...base, key: 'mine', label: t('annotFilterMine'), itemType: 'SelectItem', modifier: 'equals',
      options: [option('yes', t('annotMineOnly'))]}
  ]
}

/** Pair is a condition of the bar: key.modifier, its value (filterData's). */
export type Pair = [string, string]

/** Context is what a condition needs besides an annotation: placed, it is
 * found in the text; me, who reads. */
export interface Context {
  placed: boolean
  me: string
}

// day is the date of an instant, YYYY-MM-DD
const day = (s?: string) => (s || '').slice(0, 10)

/** matches says the annotation a keeps every condition of pairs. */
export function matches(a: Annotation, pairs: Pair[], c: Context): boolean {
  for (const [k, v] of pairs) {
    const [key, mod] = k.split('.') as [string, string | undefined]
    const list = String(v).split(',').filter(Boolean)
    const among = (x: string) => mod === 'notIn' ? !list.includes(x) : list.includes(x)
    switch (key) {
      case 'status':
        if (!among(a.status)) return false
        break
      case 'author':
        if (!among(a.author.id)) return false
        break
      case 'kind':
        if (!among(a.kind)) return false
        break
      case 'created': {
        const d = day(a.createdAt)
        if (!d || (mod === 'gte' && d < day(v)) || (mod === 'lte' && d > day(v)) || (mod === 'gt' && d <= day(v)) ||
          (mod === 'lt' && d >= day(v))) return false
        break
      }
      case 'text': {
        const hay = ((a.text || '') + '\n' + (a.anchor?.quote || '') + '\n' + (a.suggestion || '')).toLocaleLowerCase()
        const needle = String(v).toLocaleLowerCase()
        if (mod === 'ilike' ? !hay.includes(needle) : (a.text || '').toLocaleLowerCase() !== needle) return false
        break
      }
      case 'replies':
        if ((v === 'with') !== (a.replies || 0) > 0) return false
        break
      case 'place':
        if ((v === 'placed') !== c.placed) return false
        break
      case 'mine':
        if (v === 'yes' && a.author.id !== c.me) return false
        break
    }
  }
  return true
}
