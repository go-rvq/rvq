// What a card of a rich text says — a table (a Sheet), a reference to data, a
// diagram, tabs, buttons, a picture… — compared property by property: each a
// file of the diff browser, those of one item (a tab, a button) in its folder.
import {statusOf, type DiffFile} from './files'
import {diffKeys} from './diff'

/** ConfigWords are the labels of the properties. */
export interface ConfigWords {
  cells: string
  row: string
  align: string
  title: string
  description: string
  color: string
  iconLeft: string
  iconRight: string
  newTab: string
  group: string
  link: string
  tab: string
  content: string
  reference: string
  columns: string
  rows: string
  size: string
  source: string
  layout: string
  widths: string
  merged: string
  formulas: string
  name: string
  columnNames: string
  pinned: string
  collapsed: string
  names: Record<string, string>
}

export interface Prop {
  file: DiffFile
  /** set writes its text in the current's node; none, it is only read */
  set?: (text: string) => void
  /** kind is the input it is written with; none, its text */
  kind?: PropKind
}

export type PropKind = 'text' | 'icon' | 'color' | 'align' | 'bool' | 'number' | 'size' | 'formulas'

export interface Pair {
  /** the places of the two cards in their lists */
  a: number
  b: number
}

/** Card is a node of settings in a text: put writes another in its place. */
export interface Card {
  node: any
  put(node: any): void
}

// what tells a card from the others of its type
const nameOf = (n: any): string => n.type === 'dataRef' ? n.attrs.kind + ':' + n.attrs.ref : n.attrs?.sheetName || n.table?.name || n.attrs?.src || n.attrs?.href || ''

/** pairsOf are the cards (their nodes) of a change that are the same one in
 * both texts: of its name, else in their order. */
export function pairsOf(a: any[], b: any[]): Pair[] {
  const out: Pair[] = []
  const left = a.map((n, i) => ({n, i})), used = new Set<number>()
  const match = (same: (x: any, y: any) => boolean) => {
    b.forEach((n, i) => {
      if (out.some((p) => p.b === i)) return
      const x = left.find((x) => !used.has(x.i) && x.n.type === n.type && same(x.n, n))
      if (!x) return
      used.add(x.i)
      out.push({a: x.i, b: i})
    })
  }
  match((x, y) => !!nameOf(x) && nameOf(x) === nameOf(y))
  match(() => true)
  return out.sort((x, y) => x.b - y.b)
}

const textOf = (n: any): string => n?.text ?? (n?.content || []).map(textOf).join(n?.type === 'paragraph' ? '' : '\n')
const said = (v: any): string => v == null || v === false ? '' : typeof v === 'object' ? JSON.stringify(v, null, 2) : String(v)

/** cellName is the place of a cell as a sheet says it: B3. */
export function cellName(r: number, c: number): string {
  let s = ''
  for (let n = c + 1; n > 0; n = Math.floor((n - 1) / 26)) s = String.fromCharCode(65 + (n - 1) % 26) + s
  return s + (r + 1)
}

/** configOf are the properties that are not the same in the node a (the old)
 * and b — b's JSON, written by their set. */
export function configOf(a: any, b: any, w: ConfigWords, folder = ''): Prop[] {
  const out: Prop[] = []
  const add = (path: string[], va: any, vb: any, set?: (text: string) => void, language = '', kind?: PropKind) => {
    const o = said(va), n = said(vb)
    if (o === n) return
    const file: DiffFile = {
      path: [...(folder ? [folder] : []), ...path].map((p) => p.replace(/\//g, '∕')).join('/'),
      status: statusOf(o, n), language, old: o, new: n
    }
    while (out.some((p) => p.file.path === file.path)) file.path += ' ·'
    if (set) file.editKey = file.path
    out.push({file, set, kind: set && kind})
  }
  const attr = (label: string, name: string, kind?: PropKind, parse: (s: string) => any = (s) => s || null) =>
    add([label], a.attrs[name], b.attrs[name], (s) => { b.attrs[name] = parse(s) }, '', kind)

  switch (b.type) {
    case 'table': {
      attr(w.name, 'sheetName', 'text')
      attr(w.columnNames, 'sheetCols', 'text')
      attr(w.formulas, 'sheetFormulas', 'formulas')
      attr(w.layout, 'mdkitLayout')
      // (attributes with no value: there or not)
      const flag = (label: string, name: string) => add([label], a.attrs[name] != null, b.attrs[name] != null)
      flag(w.collapsed, 'sheetCollapsed')
      add([w.pinned], a.attrs.sheetPinned == null ? '' : a.attrs.sheetPinned || 'true', b.attrs.sheetPinned == null ? '' : b.attrs.sheetPinned || 'true')
      cells(a, b, w, add)
      break
    }
    case 'mdTable':
      sourceTable(a.table, b.table, w, add)
      break
    case 'dataRef':
      add([w.reference], a.attrs.kind + ':' + a.attrs.ref, b.attrs.kind + ':' + b.attrs.ref, (s) => {
        const m = /^(sheet|chart):(.+)$/.exec(s.trim())
        if (m) Object.assign(b.attrs, {kind: m[1], ref: m[2]})
      })
      attr(w.title, 'caption', 'text', (s) => s)
      attr(w.columns, 'columns', 'text', (s) => s.replace(/\s*,\s*/g, ','))
      add([w.rows], a.attrs.maxRows || '', b.attrs.maxRows || '', (s) => { b.attrs.maxRows = parseInt(s, 10) || 0 }, '', 'number')
      attr(w.size, 'size', 'size', (s) => (['s', 'm', 'l'].includes(s) ? s : ''))
      break
    case 'mdkitDiagram':
      add([w.source], a.attrs.source, b.attrs.source, (s) => { b.attrs.source = s })
      break
    case 'mdkitTabs':
    case 'mdkitButtons':
      widget(a.attrs.value, b, w, add)
      break
    default:
      for (const k of new Set([...Object.keys(a.attrs || {}), ...Object.keys(b.attrs || {})])) {
        const v = b.attrs[k] ?? a.attrs[k]
        add([w.names[k] || k], a.attrs[k], b.attrs[k], typeof v === 'string' ? (s) => { b.attrs[k] = s || null } : undefined)
      }
  }
  return out
}

type Add = (path: string[], va: any, vb: any, set?: (text: string) => void, language?: string, kind?: PropKind) => void

// widget compares the tabs, the buttons: the same item is the one of its
// title, else the one in its place among those that changed.
function widget(a: any, node: any, w: ConfigWords, add: Add) {
  const b = node.attrs.value, tabs = node.type === 'mdkitTabs'
  const bool = (s: string) => s === 'true'
  add([w.align], a.align, b.align, (s) => { b.align = s || 'start' }, '', 'align')
  if (!tabs) add([w.group], a.group, b.group, (s) => { b.group = bool(s) }, '', 'bool')
  const folder = (it: any, i: number) => (tabs ? w.tab : w.link) + ' ' + (i + 1) + (it.title ? ' · ' + it.title : '')
  const key = (it: any) => it.title || it.href || ''
  inPairs(a.items || [], b.items || [], key, (x, y, i) => {
    if (!x || !y) {
      // of one side only: whole
      const it = x || y
      const all = Object.entries(it).filter(([k, v]) => v && k !== 'body').map(([k, v]) => (w.names[k] || k) + ': ' + v)
      const text = [...all, ...(it.body ? ['', it.body] : [])].join('\n')
      add([folder(it, i)], x ? text : '', y ? text : '')
      return
    }
    const at = folder(y, i)
    const prop = (label: string, name: string, kind?: PropKind, language = '') =>
      add([at, label], x[name], y[name], (s) => { y[name] = typeof y[name] === 'boolean' ? bool(s) : s }, language, kind)
    prop(w.title, 'title', 'text')
    if (!tabs) {
      prop(w.link, 'href', 'text')
      prop(w.reference, 'target', 'text')
      prop(w.description, 'description', 'text')
      prop(w.newTab, 'newTab', 'bool')
    }
    prop(w.color, 'color', 'color')
    prop(w.iconLeft, 'iconLeft', 'icon')
    prop(w.iconRight, 'iconRight', 'icon')
    if (tabs) prop(w.content, 'body', undefined, node.markdown ? 'markdown' : 'html')
  })
}

// inPairs gives the items of two lists together: those of the same key, and
// those between them in their order; i, the place of one of the current (of the
// old, when it is only there).
function inPairs(a: any[], b: any[], key: (x: any) => string, f: (x: any, y: any, i: number) => void) {
  let i = 0, j = 0
  const same = (to: number) => { while (i < to) f(a[i++], b[j], j++) }
  for (const c of diffKeys(a.map(key), b.map(key))) {
    same(c.fromA)
    while (i < c.toA || j < c.toB) {
      if (i < c.toA && j < c.toB) f(a[i++], b[j], j++)
      else if (i < c.toA) f(a[i], null, i++)
      else f(null, b[j], j++)
    }
  }
  same(a.length)
}

// sourceTable compares two tables of Markdown (rvq mdkit's table model).
function sourceTable(a: any, b: any, w: ConfigWords, add: Add) {
  const list = (v: any[]) => ((v || []).some((x) => x) ? v.join(',') : '')
  add([w.name], a.name, b.name, (s) => { b.name = s.trim() }, '', 'text')
  add([w.columnNames], list(a.colNames), list(b.colNames), (s) => { b.colNames = s.split(',').map((x) => x.trim()) }, '', 'text')
  add([w.formulas], a.formulas, b.formulas, (s) => { b.formulas = s === 'gad' ? 'gad' : 'sheet' }, '', 'formulas')
  add([w.align], list(a.aligns), list(b.aligns))
  add([w.widths], list(a.widths), list(b.widths))
  add([w.layout], a.fluid === false ? a.position : '', b.fluid === false ? b.position : '')
  add([w.pinned], a.pinned, b.pinned)
  add([w.collapsed], a.collapsed, b.collapsed, (s) => { b.collapsed = s === 'true' }, '', 'bool')
  add([w.merged], a.merges?.length ? a.merges : '', b.merges?.length ? b.merges : '')
  inPairs(a.cells.map((c: string[], r: number) => ({c, r})), b.cells.map((c: string[], r: number) => ({c, r})), (x) => JSON.stringify(x.c), (x, y, i) => {
    if (!x || !y) {
      const text = (x || y).c.join('\t')
      add([w.cells, w.row + ' ' + (i + 1)], x ? text : '', y ? text : '')
      return
    }
    for (let c = 0; c < Math.max(x.c.length, y.c.length); c++) {
      add([w.cells, cellName(i, c)], x.c[c], y.c[c], c < y.c.length ? (s) => { b.cells[y.r][c] = s } : undefined)
    }
  })
}

function cells(a: any, b: any, w: ConfigWords, add: Add) {
  const value = (c: any): string => (c?.attrs?.sheetFormula ? '' + c.attrs.sheetFormula : textOf(c))
  // a cell of one text, with no mark: written by hand
  const plain = (c: any) => !c.attrs?.sheetFormula && (c.content || []).length <= 1 &&
    (c.content || []).every((p: any) => p.type === 'paragraph' && (p.content || []).length <= 1 && (p.content || []).every((t: any) => t.type === 'text' && !t.marks))
  // a row is the same one by its cells' texts; one changed, by its place
  inPairs(a.content || [], b.content || [], (r) => JSON.stringify(r), (x, y, i) => {
    if (!x || !y) {
      const text = ((x || y).content || []).map(value).join('\t')
      add([w.cells, w.row + ' ' + (i + 1)], x ? text : '', y ? text : '')
      return
    }
    const n = Math.max(x.content?.length || 0, y.content?.length || 0)
    for (let c = 0; c < n; c++) {
      const cx = x.content?.[c], cy = y.content?.[c]
      if (JSON.stringify(cx) === JSON.stringify(cy)) continue
      const at = [w.cells, cellName(i, c)]
      const vx = cx ? value(cx) : '', vy = cy ? value(cy) : ''
      // its look alone (its place, its width, its marks)
      if (vx === vy) add(at, cx, cy)
      else {
        add(at, vx, vy, cx && cy && plain(cx) && plain(cy) ? (s) => {
          cy.content = [{type: 'paragraph', attrs: cy.content?.[0]?.attrs, ...(s ? {content: [{type: 'text', text: s}]} : {})}]
        } : undefined)
      }
    }
  })
}
