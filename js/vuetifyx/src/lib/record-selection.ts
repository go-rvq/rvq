// The choice of records by the listing of their model (rvq helper
// RecordSelection, as data): the listing opened to choose under its parents
// — several (many: marked, its tab of the marked put in order when
// orderable), or one (its item replaced: the others fixed) —, the ones
// chosen marked; what it gives back goes to window.__vxSelects[uid] (the
// AdvancedSelect's applyChosen). The select of a form (open-selection-func)
// and a filter (RecordPickerItem) open it the same.

export interface RecordSelectionParams {
  event: string
  config: string
  many: string
  orderable: string
  selected: string
  disabled: string
  replacing: string
}

export interface RecordSelection {
  // the listing of the model and its event that opens it to choose
  url: string
  event: string
  // the event of the records chosen, and what it is given back (the model,
  // its parents)
  chosenEvent: string
  config: Record<string, any>
  many?: boolean
  orderable?: boolean
  params: RecordSelectionParams
}

export interface OpenSelection {
  uid: string
  selected: string[]
  replace: number
}

// openRecordSelection opens sel by plaid (the builder of the page: plaid()).
export function openRecordSelection(plaid: any, sel: RecordSelection, o: OpenSelection) {
  const cfg = Object.assign({}, sel.config, { u: o.uid, r: o.replace })
  const one = o.replace >= 0 || !sel.many
  const others = o.replace >= 0 ? o.selected.filter((_, i) => i !== o.replace) : []
  const replaced = o.replace >= 0 ? String(o.selected[o.replace] ?? '') : ''
  const p = sel.params
  // its URL: the selection's, or the one plaid has (the select's searcher)
  const b = sel.url ? plaid.url(sel.url) : plaid
  return b
    .eventFunc(sel.event)
    .query(p.event, sel.chosenEvent)
    .query(p.config, JSON.stringify(cfg))
    .query(p.many, one ? '' : '1')
    .query(p.orderable, sel.orderable && !one ? '1' : '')
    .query(p.selected, o.replace >= 0 ? replaced : o.selected.join(','))
    .query(p.disabled, others.join(','))
    .query(p.replacing, replaced)
    .go()
}
