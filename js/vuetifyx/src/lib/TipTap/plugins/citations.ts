// The plugin "citations" of vx-tiptap-editor: a citation of a reference —
// Pandoc's [prefix @key, locator suffix] —, an atom in the line
// (span[data-type=citation]: its key, its locator, its prefix, its suffix in
// data-*, its text the citation as written), made and changed by its dialog
// (CitationAction: the reference chosen among the editor's citations, the
// locator, the prefix, the suffix); one clicked, the same on it. What the
// citation becomes (an author-date, a number) is the application's: it
// formats the citations of the HTML kept.
//
// In the editor a citation shows its name as the application resolves it
// (go-rvq/rvq#31: the editor's citationTitles, asked by its event
// "citations" for the keys it has none of) — "Silva (2020), p. 23",
// "📖 Livro › Cap. 1", "Seção 2.3" —, unavailable in red with why in its
// tooltip; its code (Pandoc's) only where there is no name. Typed or pasted
// as text — [prefix @key, locator suffix] of a key known, or of a prefix of
// the editor's (citationPrefixes: pub:, sec:…), and @sec:x in the text — it
// becomes a citation.
import {Extension, InputRule, Node, PasteRule, mergeAttributes} from '@tiptap/core'
import {Plugin, PluginKey} from '@tiptap/pm/state'
import CitationAction from '../components/CitationAction.vue'
import type {TiptapPlugin} from './index'

export interface CitationAttrs {
  key: string
  locator?: string
  prefix?: string
  suffix?: string
  /** intext: in the text (@key), not in brackets ("1") */
  intext?: string
}

/** CitationTitle is a citation's name as the application resolves it:
 * state unavailable (why: hint). */
export interface CitationTitle {
  title: string
  state?: 'ok' | 'unavailable'
  hint?: string
}

/** citationText is the citation as Pandoc writes it: [ver @silva2020, p. 23]
 * (in the text: @silva2020). */
export function citationText(a: CitationAttrs): string {
  if (a.intext) return '@' + (a.key || '')
  let s = '@' + (a.key || '')
  if (a.locator) s += ', ' + a.locator
  if (a.suffix) s += ' ' + a.suffix
  if (a.prefix) s = a.prefix + ' ' + s
  return '[' + s + ']'
}

/** citationLabel is how the editor shows a citation of name t: its prefix,
 * its name, its locator, its suffix (no name: its code). */
export function citationLabel(a: CitationAttrs, t?: CitationTitle): string {
  if (!t || !t.title) return citationText(a)
  let s = t.title
  if (a.locator) s += ', ' + a.locator
  if (a.suffix) s += ' ' + a.suffix
  if (a.prefix) s = a.prefix + ' ' + s
  return s
}

// a key, as Pandoc's (rvq/hermon cite's)
const KEY = String.raw`[\p{L}\p{N}_](?:[\p{L}\p{N}_:.#$%&+?<>~/-]*[\p{L}\p{N}_])?`
const itemRe = new RegExp(String.raw`^(.*?)@(` + KEY + String.raw`)(.*)$`, 'u')
const locatorRe = /^(?:p|pp|pág|cap|chap|v|vol|sec|seç|fig|n|nº|l|f|fl|fls|t|col|ed|line|para|§)\.?\s*[\divxlcdm]/i

/** parseCitation is the citation of the inside of the brackets s
 * ("ver @a, p. 2"): one item only (else null). */
export function parseCitation(s: string): CitationAttrs | null {
  if (s.includes(';')) return null
  const m = itemRe.exec(s.trim())
  if (!m) return null
  const a: CitationAttrs = {key: m[2], prefix: m[1].trim(), locator: '', suffix: '', intext: ''}
  let rest = m[3].trim()
  if (rest.startsWith(',')) {
    rest = rest.slice(1).trim()
    if (locatorRe.test(rest)) {
      a.locator = rest
      rest = ''
    }
  }
  a.suffix = rest
  return a
}

const attr = (name: string) => ({
  default: '',
  parseHTML: (el: HTMLElement) => el.getAttribute('data-' + name) || '',
  renderHTML: (attrs: Record<string, any>) => (attrs[name] ? {['data-' + name]: attrs[name]} : {})
})

/** CitationSource is a source of citations of the application (a tab of
 * the dialog): its name, label, icon, the prefixes of its keys, and the
 * event (url, event, more of its query) that answers {items: [{key?,
 * title, subtitle?, next?, icon?}]} for a search (q) at a path (path: the
 * nexts opened, JSON). */
export interface CitationSource {
  name: string
  label: string
  icon?: string
  prefixes: string[]
  url: string
  event: string
  query?: Record<string, string>
}

/** CitationsStorage is the storage of the citations: the dialog's opener
 * and choices; the names resolved by key; who asks the application for the
 * names of keys (its event "citations"); the prefixes of keys typed as text
 * that become citations; the views drawn (each drawn again with a name). */
export interface CitationsStorage {
  open: null | ((attrs?: CitationAttrs, pos?: number | null) => void)
  items: {key: string, title: string}[]
  titles: Record<string, CitationTitle>
  ask: null | ((keys: string[]) => void)
  prefixes: string[]
  sources: CitationSource[]
  views: Set<() => void>
}

// storageOf is the citations' storage of the editor
const storageOf = (editor: any): CitationsStorage | undefined => editor?.storage?.citations

// known says the key is to become a citation: one of the references, or of
// a prefix of the editor's
function known(s: CitationsStorage | undefined, key: string): boolean {
  if (!s) return false
  return s.items.some((it) => it.key === key) || s.prefixes.some((p) => key.startsWith(p))
}

// asked are the keys asked for (once each), by editor
const pending = new WeakMap<object, {keys: Set<string>, timer: any}>()

// want asks the application the name of key (a moment after: the keys of a
// text together), when there is none
function want(editor: any, key: string) {
  const s = storageOf(editor)
  if (!s || !s.ask || !key || s.titles[key]) return
  let p = pending.get(editor)
  if (!p) pending.set(editor, p = {keys: new Set(), timer: null})
  p.keys.add(key)
  clearTimeout(p.timer)
  p.timer = setTimeout(() => {
    const keys = [...p!.keys].filter((k) => !s.titles[k])
    p!.keys.clear()
    if (keys.length) s.ask!(keys)
  }, 150)
}

/** convertCitations turns the citations written as text in the editor's
 * document — [prefix @key, locator suffix] of a key known, @key of a
 * prefix of the editor's in the text — into citations (the old texts):
 * how many. */
export function convertCitations(editor: any): number {
  const s = storageOf(editor)
  const type = editor.schema.nodes.citation
  if (!s || !type) return 0
  const bracket = /\[([^[\]]*@[^[\]]+)\]/g
  const inText = new RegExp(String.raw`(^|[\s(])@(` + KEY + String.raw`)`, 'gu')
  const found: {from: number, to: number, attrs: CitationAttrs}[] = []
  editor.state.doc.descendants((node: any, pos: number) => {
    if (!node.isText) return
    const text: string = node.text
    const taken: [number, number][] = []
    for (const m of text.matchAll(bracket)) {
      const a = parseCitation(m[1])
      if (!a || !known(s, a.key)) continue
      found.push({from: pos + m.index!, to: pos + m.index! + m[0].length, attrs: a})
      taken.push([m.index!, m.index! + m[0].length])
    }
    for (const m of text.matchAll(inText)) {
      const at = m.index! + m[1].length
      const key = m[2]
      if (!s.prefixes.some((p) => key.startsWith(p)) || taken.some(([a, b]) => at >= a && at < b)) continue
      found.push({from: pos + at, to: pos + at + 1 + key.length, attrs: {key, intext: '1'}})
    }
  })
  if (!found.length) return 0
  const tr = editor.state.tr
  // from the end: the positions before it stay
  for (const f of found.sort((a, b) => b.from - a.from)) tr.replaceWith(f.from, f.to, type.create(f.attrs))
  editor.view.dispatch(tr)
  return found.length
}

// Citation is the node of a citation
export const Citation = Node.create({
  name: 'citation',
  group: 'inline',
  inline: true,
  atom: true,
  selectable: true,
  addAttributes() {
    return {key: attr('key'), locator: attr('locator'), prefix: attr('prefix'), suffix: attr('suffix'), intext: attr('intext')}
  },
  parseHTML() {
    return [{tag: 'span[data-type="citation"]'}]
  },
  renderHTML({node, HTMLAttributes}) {
    return ['span', mergeAttributes(HTMLAttributes, {'data-type': 'citation', class: 'citation'}),
      citationText(node.attrs as CitationAttrs)]
  },
  renderText({node}) {
    return citationText(node.attrs as CitationAttrs)
  },
  // in the editor: its name, as a link of the content (none: its code)
  addNodeView() {
    return ({node, editor}) => {
      let attrs = node.attrs as CitationAttrs
      const dom = document.createElement('span')
      dom.setAttribute('data-type', 'citation')
      const draw = () => {
        const s = storageOf(editor)
        const t = s?.titles[attrs.key]
        dom.className = 'citation vx-citation' + (t ? (t.state === 'unavailable' ? ' vx-citation--unavailable' : ' vx-citation--resolved') : '')
        dom.textContent = (t?.state === 'unavailable' ? '⚠ ' : '') + citationLabel(attrs, t)
        dom.title = t?.hint || citationText(attrs)
        dom.setAttribute('data-key', attrs.key)
      }
      draw()
      want(editor, attrs.key)
      const views = storageOf(editor)?.views
      views?.add(draw)
      return {
        dom,
        update: (n) => {
          if (n.type.name !== 'citation') return false
          attrs = n.attrs as CitationAttrs
          draw()
          want(editor, attrs.key)
          return true
        },
        destroy: () => { views?.delete(draw) }
      }
    }
  },
  // typed: [… @key …] of a key known; @sec:x and a space, in the text
  addInputRules() {
    const type = this.type
    const editor = this.editor
    return [
      new InputRule({
        find: /\[([^[\]]*@[^[\]]+)\]$/,
        handler: ({state, range, match}) => {
          const a = parseCitation(match[1])
          if (!a || !known(storageOf(editor), a.key)) return null
          state.tr.replaceWith(range.from, range.to, type.create(a))
        }
      }),
      new InputRule({
        find: new RegExp(String.raw`(?:^|\s)@(` + KEY + String.raw`)([\s.,;:!?])$`, 'u'),
        handler: ({state, range, match}) => {
          const key = match[1]
          const s = storageOf(editor)
          if (!s || !s.prefixes.some((p) => key.startsWith(p))) return null
          const from = range.from + match[0].indexOf('@')
          state.tr.replaceWith(from, range.to, [type.create({key, intext: '1'}), state.schema.text(match[2])])
        }
      })
    ]
  },
  // pasted: each [… @key …] of a key known
  addPasteRules() {
    const type = this.type
    const editor = this.editor
    return [new PasteRule({
      find: /\[([^[\]]*@[^[\]]+)\]/g,
      handler: ({state, range, match}) => {
        const a = parseCitation(match[1])
        if (!a || !known(storageOf(editor), a.key)) return null
        state.tr.replaceWith(range.from, range.to, type.create(a))
      }
    })]
  }
})

// CitationControl is the button of the dialog, and the clicks on a
// citation that open it (editor.storage.citations.open: the button's)
export const CitationControl = Extension.create({
  name: 'citations',
  addStorage(): CitationsStorage {
    return {open: null, items: [], titles: {}, ask: null, prefixes: [], sources: [], views: new Set()}
  },
  addOptions() {
    return {
      divider: false,
      spacer: false,
      button: ({editor}: any) => ({component: CitationAction, componentProps: {editor}})
    } as any
  },
  // the old texts: their citations written as text, citations (once the
  // editor is made — its storage, the references and the prefixes, given)
  onCreate() {
    const editor = this.editor
    setTimeout(() => { if (!editor.isDestroyed) convertCitations(editor) })
  },
  addCommands() {
    return {
      /** setCitationTitles sets the names of the keys (the application's,
       * again): each citation drawn again */
      setCitationTitles: (titles: Record<string, CitationTitle>) => ({editor}: any) => {
        const s = storageOf(editor)
        if (!s) return false
        s.titles = {...s.titles, ...(titles || {})}
        s.views.forEach((draw) => draw())
        return true
      }
    } as any
  },
  addProseMirrorPlugins() {
    const storage = this.storage
    return [new Plugin({
      key: new PluginKey('citationClicks'),
      props: {
        handleClickOn: (_view, _pos, node, nodePos) => {
          if (node.type.name !== 'citation' || !storage.open) return false
          storage.open(node.attrs as CitationAttrs, nodePos)
          return true
        }
      }
    })]
  }
})

declare module '@tiptap/core' {
  interface Commands<ReturnType> {
    citations: {
      /** setCitationTitles sets the names of the keys of citations */
      setCitationTitles: (titles: Record<string, CitationTitle>) => ReturnType
    }
  }
}

const citations: TiptapPlugin = {
  // the button's storage holds the editor's references (its dialog's
  // choices), the names resolved, who asks for them, the prefixes
  extensions: (ctx) => [Citation, CitationControl.extend({
    addStorage(): CitationsStorage {
      return {
        open: null, items: ctx.citations || [], titles: {...(ctx.citationTitles || {})},
        ask: ctx.emit ? (keys) => ctx.emit!('citations', keys) : null,
        prefixes: [...(ctx.citationPrefixes || []), ...(ctx.citationSources || []).flatMap((s) => s.prefixes)],
        sources: ctx.citationSources || [], views: new Set()
      }
    }
  })]
}

export default citations
