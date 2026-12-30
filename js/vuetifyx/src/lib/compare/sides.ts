// A side of vx-editor-compare: an editor of texts, its blocks (a rich text's)
// or its lines (a source's) told to the comparison, which marks those changed,
// moves them to their pair's height and copies them from side to side.
import type {InjectionKey} from 'vue'
import {Extension, getHTMLFromFragment, type Editor} from '@tiptap/core'
import {Fragment} from '@tiptap/pm/model'
import {Plugin, PluginKey} from '@tiptap/pm/state'
import {Decoration, DecorationSet} from '@tiptap/pm/view'
import {dataLine, dataRef, diagramEdit, diagrams, parseDataLine, tables, widgets} from '@rvq/mdkit'
import type {Card} from './config'
import {diffKeys, type Space} from './diff'

// Mark is a change on a side: its blocks [from, to), and the parts of them.
export interface Mark {
  from: number
  to: number
  words: [number, number][]
  /** off: it is not checked */
  off?: boolean
}

export interface CompareSide {
  /** kind: the sides of a comparison are of one */
  kind: string
  el(): HTMLElement | null
  /** keys are its blocks, equal when they say the same */
  keys(): string[]
  /** top is where the block i starts in the window (i the number of blocks: its end), its spacers counted */
  top(i: number): number
  /** words are the parts of the blocks [from, to), by key, and where each is */
  words(from: number, to: number): {key: string, from: number, to: number}[]
  mark(marks: Mark[], space: Map<number, Space>): void
  /** copy are the blocks [from, to), for the other's paste */
  copy(from: number, to: number): any
  paste(from: number, to: number, content: any): void
  undo(): void
  /** text is what its editor says of a whole made of these blocks (copy) */
  text?(blocks: any[]): any
  /** cards are the nodes of settings (config.ts) in the blocks [from, to) */
  cards?(from: number, to: number): Card[]
  /** titleOf is what a card is called */
  titleOf?(node: any): string
  /** editorProps are the editor's, for the one of an HTML inside a card */
  editorProps?: Record<string, any>
  /** steps is how many changes it can undo */
  steps(): number
}

// CompareSlot is what an editor inside a comparison finds: the side it is.
export interface CompareSlot {
  /** old: the side only read */
  old: boolean
  editable: boolean
  /** lines: an HTML given a block a line */
  lines: boolean
  ready(side: CompareSide | null): void
  /** changed: its text or its size */
  changed(): void
}

export const compareSlotKey: InjectionKey<CompareSlot | null> = Symbol('vx-editor-compare')

// wordsOf cuts a text in words, spaces and signs.
const wordsOf = (s: string) => s.match(/[\p{L}\p{N}_]+|\s+|[^\p{L}\p{N}_\s]/gu) || []

// spaceEl is a spacer: of one side only (gap), it shows
function spaceEl(s: Space) {
  const el = document.createElement('div')
  el.className = 'vx-compare-space' + (s.gap ? ' vx-compare-space--gap' : '')
  el.style.height = s.height + 'px'
  return el
}

const markKey = new PluginKey('vxCompare')

// CompareMarks draws the marks of the comparison on a rich text (tiptapSide).
export const CompareMarks = Extension.create({
  name: 'vxCompareMarks',
  addProseMirrorPlugins() {
    return [new Plugin({
      key: markKey,
      state: {
        init: () => DecorationSet.empty,
        apply: (tr, set) => tr.getMeta(markKey) ?? set.map(tr.mapping, tr.doc)
      },
      props: {
        decorations: (state) => markKey.getState(state)
      }
    })]
  }
})

// jsonOf is a node as its text says it: a table shown for now is no change
function jsonOf(n: any) {
  const o = n.toJSON()
  if (o.attrs && 'vxShown' in o.attrs) delete o.attrs.vxShown
  return o
}

// isCard says a node of a rich text is one of settings: whole, or a table
const isCard = (n: any) => n.type.name === 'table' || (n.isAtom && !n.isText && Object.keys(n.attrs).length > 0)

// rendered are the nodes drawn as the page does, told from the text one
// writes by a frame with their name
const rendered = ['mdkitDiagram', 'mdkitTabs', 'mdkitButtons', 'blockMath', 'linkCard']

export function tiptapSide(editor: () => Editor | undefined, card: Pick<CompareSide, 'titleOf' | 'editorProps'> & {
  /** textOf is what is told of the HTML of the text */
  textOf?: (html: string) => any
} = {}): CompareSide {
  const {textOf, ...rest} = card
  const view = () => editor()!.view
  const doc = () => editor()!.state.doc
  // where the block i starts, in the text
  let starts: number[] = []
  let of: any = null
  const pos = (i: number) => {
    if (of !== doc()) {
      of = doc()
      starts = [0]
      of.forEach((n: any) => starts.push(starts[starts.length - 1] + n.nodeSize))
    }
    return starts[i]
  }
  const keyOf = (n: any) => JSON.stringify(jsonOf(n))
  return {
    ...rest,
    text: textOf && ((blocks) => {
      const {schema} = editor()!.state
      const nodes = blocks.map((n) => schema.nodeFromJSON(n))
      return textOf(getHTMLFromFragment(Fragment.from(nodes.length ? nodes : [schema.nodes.paragraph.create()]), schema))
    }),
    cards: (from, to) => {
      const out: Card[] = []
      doc().nodesBetween(pos(from), pos(to), (n, p) => {
        if (!isCard(n)) return true
        out.push({node: jsonOf(n), put: (json) => {
          const {state} = editor()!
          view().dispatch(state.tr.replaceWith(p, p + n.nodeSize, state.schema.nodeFromJSON(json)))
        }})
        return false
      })
      return out
    },
    kind: 'tiptap',
    el: () => (editor() && !editor()!.isDestroyed ? view().dom as HTMLElement : null),
    keys: () => {
      const out: string[] = []
      doc().forEach((n) => out.push(keyOf(n)))
      return out
    },
    top: (i) => {
      const n = doc().childCount
      const at = (k: number) => (view().nodeDOM(pos(k)) as HTMLElement | null)?.getBoundingClientRect?.()
      if (i < n) return at(i)?.top ?? 0
      return n ? at(n - 1)?.bottom ?? 0 : view().dom.getBoundingClientRect().top
    },
    words: (from, to) => {
      const out: {key: string, from: number, to: number}[] = []
      const start = pos(from), end = pos(to)
      doc().nodesBetween(start, end, (n, p) => {
        if (n.isText) {
          let at = p
          const marks = n.marks.length ? JSON.stringify(n.marks.map((m) => m.toJSON())) : ''
          for (const w of wordsOf(n.text!)) {
            out.push({key: w + marks, from: at, to: at + w.length})
            at += w.length
          }
        } else if (n.isLeaf) out.push({key: keyOf(n), from: p, to: p + n.nodeSize})
        // the end of a block of text: its words are not the next one's
        else if (n.isTextblock) out.push({key: '\n', from: p, to: p})
      })
      return out
    },
    mark: (marks, sp) => {
      const out: Decoration[] = []
      for (const [i, s] of sp) {
        out.push(Decoration.widget(pos(i), () => {
          const el = spaceEl(s)
          el.contentEditable = 'false'
          return el
        }, {side: -1, key: `space-${i}-${s.height}-${s.gap}`, ignoreSelection: true}))
      }
      doc().descendants((n, p) => {
        if (n.type.name === 'table') return false
        if (rendered.includes(n.type.name)) {
          out.push(Decoration.node(p, p + n.nodeSize, {class: 'vx-compare-card', 'data-compare-name': card.titleOf?.(jsonOf(n)) || n.type.name}))
        }
        return !n.isTextblock
      })
      for (const m of marks) {
        for (let i = m.from; i < m.to; i++) {
          const p = pos(i)
          out.push(Decoration.node(p, p + doc().child(i).nodeSize, {class: 'vx-compare-changed' + (m.off ? ' vx-compare-off' : '')}))
        }
        for (const [from, to] of m.words) {
          if (to > from) out.push(Decoration.inline(from, to, {class: 'vx-compare-word'}))
        }
      }
      view().dispatch(editor()!.state.tr.setMeta(markKey, DecorationSet.create(doc(), out)).setMeta('addToHistory', false))
    },
    copy: (from, to) => {
      const out: any[] = []
      for (let i = from; i < to; i++) out.push(jsonOf(doc().child(i)))
      return out
    },
    paste: (from, to, content) => {
      const {state} = editor()!
      const nodes = (content as any[]).map((n) => state.schema.nodeFromJSON(n))
      // never a text of no block
      if (!nodes.length && from === 0 && to === state.doc.childCount) nodes.push(state.schema.nodes.paragraph.create())
      view().dispatch(state.tr.replaceWith(pos(from), pos(to), nodes))
    },
    // (a small editor may have no history)
    undo: () => { editor()!.commands.undo?.() },
    steps: () => (editor()!.can().undo?.() ? 1 : 0)
  }
}

// SourceBlock is a block of settings in a source: its lines [from, to), how
// another is written.
interface SourceBlock {
  from: number
  to: number
  node: any
  write(node: any): string
}

/** sourceBlocks are the tables, data, diagrams, tabs and buttons of a
 * Markdown, in its order. */
export function sourceBlocks(text: string): SourceBlock[] {
  const lines = text.split('\n')
  const starts: number[] = []
  lines.reduce((at, l) => (starts.push(at), at + l.length + 1), 0)
  const lineAt = (o: number) => { let i = 0; while (i + 1 < starts.length && starts[i + 1] <= o) i++; return i }
  const out: SourceBlock[] = []
  for (const d of diagrams(text) as any[]) {
    out.push({from: lineAt(d.from), to: lineAt(d.to) + 1, node: {type: 'mdkitDiagram', attrs: {source: d.source}},
      write: (n) => diagramEdit(text, d.from, d.to, {text: n.attrs.source}, d)!.insert})
  }
  // out of the code: a fence is no table
  let fence = ''
  for (let i = 0; i < lines.length; i++) {
    const own = out.find((b) => i >= b.from && i < b.to)
    if (own) { i = own.to - 1; continue }
    const f = /^ {0,3}(`{3,}|~{3,})/.exec(lines[i])?.[1] || ''
    if (fence) { if (f && f[0] === fence[0] && f.length >= fence.length) fence = ''; continue }
    if (f) { fence = f; continue }
    const w = /^\s*<div data-type="(buttons|tabs)"/.test(lines[i]) ? widgets.blockAt(text, starts[i]) as any : null
    if (w) {
      const tabs = w.kind === 'tabs'
      const to = lineAt(w.to) + 1
      out.push({from: i, to, node: {type: tabs ? 'mdkitTabs' : 'mdkitButtons', attrs: {value: w.value}, markdown: true},
        write: (n) => (tabs ? widgets.tabsMarkdown(n.attrs.value) : widgets.buttonsHTML(n.attrs.value))})
      i = to - 1
      continue
    }
    const ref = parseDataLine(lines[i])
    if (ref) {
      out.push({from: i, to: i + 1, node: {type: 'dataRef', attrs: {...ref}}, write: (n) => dataLine(dataRef(n.attrs) || ref)})
      continue
    }
    const t = (/^\s*\|/.test(lines[i]) || /<table\b/i.test(lines[i])) ? tables.tableAt(lines, i) as any : null
    if (t) {
      out.push({from: t.from, to: t.to + 1, node: {type: 'mdTable', table: tables.normalize(t.table)}, write: (n) => tables.toMarkdown(tables.normalize(n.table))})
      i = t.to
    }
  }
  return out.sort((x, y) => x.from - y.from)
}

// markdownSide is a source's (EasyMDE's CodeMirror): its blocks are its lines.
export function markdownSide(codemirror: () => any, card: Pick<CompareSide, 'titleOf'> = {}): CompareSide {
  let drawn: {clear(): void}[] = []
  let lines: any[] = []
  let framed: any[] = []
  return {
    ...card,
    cards: (from, to) => sourceBlocks(codemirror().getValue()).filter((b) => b.from < to && b.to > from).map((b) => ({
      node: b.node,
      put: (n) => {
        const cm = codemirror()
        cm.replaceRange(b.write(n), {line: b.from, ch: 0}, {line: b.to - 1, ch: cm.getLine(b.to - 1).length})
      }
    })),
    kind: 'markdown',
    text: (blocks) => blocks.join('\n'),
    el: () => codemirror()?.getWrapperElement() ?? null,
    keys: () => codemirror().getValue().split('\n'),
    top: (i) => {
      const cm = codemirror(), n = cm.lineCount()
      // (heightAtLine is over the line's spacer)
      const over = i < n ? (cm.lineInfo(i).widgets || []).reduce((s: number, w: any) => s + (w.node.offsetHeight || 0), 0) : 0
      return cm.heightAtLine(i, 'window') + over
    },
    words: (from, to) => {
      const out: {key: string, from: number, to: number}[] = []
      const cm = codemirror()
      let at = from < cm.lineCount() ? cm.indexFromPos({line: from, ch: 0}) : 0
      for (let i = from; i < to; i++) {
        const text = cm.getLine(i)
        for (const w of wordsOf(text)) {
          out.push({key: w, from: at, to: at + w.length})
          at += w.length
        }
        out.push({key: '\n', from: at, to: at})
        at++
      }
      return out
    },
    mark: (marks, sp) => {
      const cm = codemirror()
      cm.operation(() => {
        drawn.forEach((d) => d.clear())
        lines.forEach((l) => cm.removeLineClass(l, 'background', 'vx-compare-changed'))
        framed.forEach((l) => {
          cm.removeLineClass(l, 'wrap', 'vx-compare-source')
          cm.removeLineClass(l, 'wrap', 'vx-compare-off-line')
        })
        drawn = []
        lines = []
        framed = []
        for (const b of sourceBlocks(cm.getValue())) {
          for (let i = b.from; i < b.to; i++) framed.push(cm.addLineClass(i, 'wrap', 'vx-compare-source'))
        }
        for (const [i, s] of sp) {
          const el = spaceEl(s)
          const n = cm.lineCount()
          drawn.push(cm.addLineWidget(Math.min(i, n - 1), el, {above: i < n, coverGutter: true}))
        }
        for (const m of marks) {
          for (let i = m.from; i < m.to; i++) {
            lines.push(cm.addLineClass(i, 'background', 'vx-compare-changed'))
            if (m.off) framed.push(cm.addLineClass(i, 'wrap', 'vx-compare-off-line'))
          }
          for (const [from, to] of m.words) {
            if (to > from) drawn.push(cm.markText(cm.posFromIndex(from), cm.posFromIndex(to), {className: 'vx-compare-word'}))
          }
        }
      })
    },
    copy: (from, to) => codemirror().getValue().split('\n').slice(from, to),
    paste: (from, to, content) => {
      const cm = codemirror(), all: string[] = cm.getValue().split('\n')
      const start = {line: from, ch: 0}
      const text = (content as string[]).join('\n')
      if (to < all.length) cm.replaceRange(text + (content.length ? '\n' : ''), start, {line: to, ch: 0})
      else {
        // to the end: the break before it instead of the one after
        const last = {line: all.length - 1, ch: all[all.length - 1].length}
        if (from > 0) cm.replaceRange((content.length ? '\n' : '') + text, {line: from - 1, ch: all[from - 1].length}, last)
        else cm.replaceRange(text, start, last)
      }
    },
    undo: () => codemirror().undo(),
    steps: () => codemirror().historySize().undo
  }
}

// changesOf are the changes of two sides, with the words changed in each.
export function changesOf(a: CompareSide, b: CompareSide) {
  const chunks = diffKeys(a.keys(), b.keys())
  const marksA: Mark[] = [], marksB: Mark[] = []
  for (const c of chunks) {
    const ma: Mark = {from: c.fromA, to: c.toA, words: []}, mb: Mark = {from: c.fromB, to: c.toB, words: []}
    if (c.toA > c.fromA && c.toB > c.fromB) {
      const wa = a.words(c.fromA, c.toA), wb = b.words(c.fromB, c.toB)
      for (const w of diffKeys(wa.map((x) => x.key), wb.map((x) => x.key))) {
        for (let i = w.fromA; i < w.toA; i++) join(ma.words, wa[i])
        for (let i = w.fromB; i < w.toB; i++) join(mb.words, wb[i])
      }
    }
    marksA.push(ma)
    marksB.push(mb)
  }
  return {chunks, marksA, marksB}
}

function join(out: [number, number][], w: {from: number, to: number}) {
  const last = out[out.length - 1]
  if (last && last[1] === w.from) last[1] = w.to
  else out.push([w.from, w.to])
}
