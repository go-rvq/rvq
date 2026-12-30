// A table collapsed in the editor (go-rvq/rvq#37): a Sheet — or any table —
// marked so (data-collapsed: the table builder's "Collapse in the editor") is
// drawn in the rich text editor as a card, its rows not (no DOM of its
// cells: a large table, a chart, keeps the text light) — its title, its size,
// its formulas, its data fixed, the start of its header —; Open in the
// builder, Show here (for this edit only: vxShown, an attribute never
// written), Do not collapse. Whole in the builder, on the page, and in an
// editor not editable or annotating only (the review: what is read).
//
// It is the table's View (tiptap's Table option): the card, or tiptap's
// TableView as before.
import {TableView} from '@tiptap/extension-table'
import type {Node as PMNode} from '@tiptap/pm/model'
import {NodeSelection} from '@tiptap/pm/state'
import type {EditorView, NodeView} from '@tiptap/pm/view'

export interface CollapsedWords {
  table: string
  sheet: string
  rowsCols: string // "{rows} × {cols}"
  formulas: string // "{n} formulas"
  pinned: string
  open: string
  show: string
  uncollapse: string
}

/** collapsed says the table is drawn as a card: collapsed, not shown for
 * this edit, in an editor that draws no table whole (whole: one only read,
 * or annotating only — told by the editor: tiptap's is editable its first
 * tick, when the views are made); all (a comparison): every table. */
export function isCollapsed(node: PMNode, whole: boolean, all = false): boolean {
  return !node.attrs.vxShown && (all || (node.attrs.sheetCollapsed != null && !whole))
}

/** tableSummary is what a card says of a table: its size, its formulas, its
 * name, fixed, the start of its header. */
export function tableSummary(node: PMNode) {
  let cols = 0
  const first = node.firstChild
  first?.forEach((cell) => { cols += cell.attrs.colspan || 1 })
  let formulas = 0
  node.descendants((n) => {
    if (n.attrs && n.attrs.sheetFormula) formulas++
    return true
  })
  const head: string[] = []
  first?.forEach((cell) => { if (head.length < 4) head.push(cell.textContent.trim()) })
  return {rows: node.childCount, cols, formulas, name: node.attrs.sheetName || '', pinned: node.attrs.sheetPinned != null,
    head: head.filter((h) => h)}
}

/** tableView is the View of the tables of an editor: the card of one
 * collapsed, else tiptap's TableView. */
export function tableView(opts: { whole: boolean, all?: boolean, words: () => CollapsedWords, open: (view: EditorView, pos: number) => void }) {
  return class SheetTableView {
    constructor(node: PMNode, cellMinWidth: number, view: EditorView, attrs?: Record<string, any>) {
      if (!isCollapsed(node, opts.whole, opts.all)) return new TableView(node, cellMinWidth, view, attrs) as any
      return new CollapsedCard(node, view, opts) as any
    }
  }
}

class CollapsedCard implements NodeView {
  dom: HTMLElement
  private node: PMNode

  constructor(node: PMNode, private view: EditorView, private opts: { whole: boolean, all?: boolean, words: () => CollapsedWords, open: (view: EditorView, pos: number) => void }) {
    this.node = node
    this.dom = document.createElement('div')
    this.dom.className = 'vx-collapsed-table'
    this.dom.contentEditable = 'false'
    this.dom.setAttribute('data-collapsed-table', '')
    this.draw()
  }

  // at is where the table is (its start), found by its node
  private at(): number | null {
    let found: number | null = null
    this.view.state.doc.descendants((n, p) => {
      if (found != null) return false
      if (n === this.node) {
        found = p
        return false
      }
      return true
    })
    return found
  }

  private draw() {
    const w = this.opts.words()
    const s = tableSummary(this.node)
    const sheet = s.formulas > 0
    const title = (sheet ? w.sheet : w.table) + (s.name ? ' ' + s.name : '')
    const parts = [w.rowsCols.replace('{rows}', String(s.rows)).replace('{cols}', String(s.cols))]
    if (s.formulas) parts.push(w.formulas.replace('{n}', String(s.formulas)))
    if (s.pinned) parts.push('📌 ' + w.pinned)
    this.dom.replaceChildren()
    const icon = document.createElement('span')
    icon.className = 'vx-collapsed-table__icon mdi ' + (sheet ? 'mdi-function-variant' : 'mdi-table')
    const body = document.createElement('div')
    body.className = 'vx-collapsed-table__body'
    const t = document.createElement('div')
    t.className = 'vx-collapsed-table__title'
    t.textContent = title
    const sum = document.createElement('div')
    sum.className = 'vx-collapsed-table__summary'
    sum.setAttribute('data-collapsed-summary', '')
    sum.textContent = parts.join(' · ') + (s.head.length ? ' — ' + s.head.join(', ') + (s.cols > s.head.length ? ', …' : '') : '')
    body.append(t, sum)
    const actions = document.createElement('div')
    actions.className = 'vx-collapsed-table__actions'
    const btn = (key: string, label: string, onClick: () => void) => {
      const b = document.createElement('button')
      b.type = 'button'
      b.className = 'vx-collapsed-table__btn'
      b.textContent = label
      b.setAttribute('data-collapsed-' + key, '')
      b.addEventListener('mousedown', (e) => e.preventDefault())
      b.addEventListener('click', (e) => {
        e.preventDefault()
        e.stopPropagation()
        onClick()
      })
      return b
    }
    // (in a comparison: the side only read opens nothing)
    if (!this.opts.all || !this.opts.whole) {
      actions.append(btn('open', w.open, () => {
        const pos = this.at()
        if (pos != null) this.opts.open(this.view, pos)
      }))
    }
    actions.append(btn('show', w.show, () => this.setAttrs({vxShown: true})))
    if (!this.opts.all) actions.append(btn('uncollapse', w.uncollapse, () => this.setAttrs({sheetCollapsed: null})))
    this.dom.append(icon, body, actions)
  }

  private setAttrs(attrs: Record<string, any>) {
    const pos = this.at()
    if (pos == null) return
    this.view.dispatch(this.view.state.tr.setNodeMarkup(pos, undefined, {...this.node.attrs, ...attrs}))
  }

  update(node: PMNode) {
    if (node.type !== this.node.type || !isCollapsed(node, this.opts.whole, this.opts.all)) return false
    this.node = node
    this.draw()
    return true
  }

  // the card is the editor's own: its events not the text's
  stopEvent(e: Event) { return (e.target as HTMLElement)?.closest?.('.vx-collapsed-table__actions') != null }
  ignoreMutation() { return true }

  // selected as a whole (moved, copied, deleted)
  selectNode() { this.dom.classList.add('vx-collapsed-table--selected') }
  deselectNode() { this.dom.classList.remove('vx-collapsed-table--selected') }
}

/** selectTable puts a NodeSelection on the table at pos. */
export function selectTable(view: EditorView, pos: number) {
  view.dispatch(view.state.tr.setSelection(NodeSelection.create(view.state.doc, pos)))
}
