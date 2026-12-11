// The annotations of vx-tiptap-editor (go-rvq/rvq#30): marks on its text —
// a note at a point, a highlight of a passage — drawn as decorations (never
// in the document: its HTML never has them), each in its author's colour;
// their places following each change of the text (its mapping), their
// anchors given back to the application to keep (the event "anchors"). In
// annotate-only, the text is not changed (no transaction that changes it),
// selected only. What the annotations are, and who may do what, are the
// application's: its config, its events.
import {Extension} from '@tiptap/core'
import {Plugin, PluginKey} from '@tiptap/pm/state'
import {Decoration, DecorationSet} from '@tiptap/pm/view'
import type {Node as PMNode} from '@tiptap/pm/model'
import {type Anchor, type Range, makeAnchor, resolveAnchor} from './anchor'

/** The kinds of an annotation (phase 1: note, highlight). */
export type AnnotationKind = 'note' | 'highlight' | 'underline' | 'strike' | 'insert' | 'replace'

/** The states of an annotation. */
export type AnnotationStatus = 'open' | 'resolved' | 'rejected'

/** Author is who wrote an annotation: its colour, theirs. */
export interface Author {
  id: string
  name: string
  color: string
}

/** Annotation is an annotation of the text, as the application keeps it. */
export interface Annotation {
  id: string
  kind: AnnotationKind
  anchor: Anchor
  author: Author
  status: AnnotationStatus
  /** text is its note (HTML, the application's sanitized) */
  text?: string
  /** suggestion is the text it suggests (insert, replace) */
  suggestion?: string
  /** replies are how many answers it has */
  replies?: number
  createdAt?: string
}

/** AnnotationsConfig is what the application tells the editor. */
export interface AnnotationsConfig {
  items: Annotation[]
  /** user is who reads: their annotations theirs */
  user: Author
  /** can are what they may do: annotate, resolve, reply (the application
   * has the conversations: the event open) */
  can: {annotate?: boolean, resolve?: boolean, reply?: boolean}
  /** revision is the text's (the anchors made of it, found by it) */
  revision?: string
  /** only: annotate only — the text not changed */
  only?: boolean
  /** authorPicker, when given, chooses the authors of the filter by the
   * listing of a model (the filter's RecordPickerItem config) */
  authorPicker?: Record<string, any>
}

/** AnnotationEvent is what the editor tells the application. */
export interface AnnotationEvent {
  action: 'create' | 'update' | 'delete' | 'resolve' | 'reopen' | 'open' | 'anchors' | 'accept' | 'reject' | 'list'
  id?: string
  kind?: AnnotationKind
  anchor?: Anchor
  text?: string
  /** suggestion is the text suggested (insert, replace) */
  suggestion?: string
  /** anchors are, by id, where each is now (the event anchors) */
  anchors?: Record<string, Anchor>
}

export const annotationsKey = new PluginKey<DecorationSet>('vxAnnotations')

declare module '@tiptap/core' {
  interface Commands<ReturnType> {
    vxAnnotations: {
      /** setAnnotations sets the annotations (the application's, again) */
      setAnnotations: (config: AnnotationsConfig) => ReturnType
      /** activateAnnotation makes id the one active (its mark lit) */
      activateAnnotation: (id: string | null) => ReturnType
      /** annotate tells the application of a new annotation at the selection */
      annotate: (kind: AnnotationKind, text: string, suggestion?: string) => ReturnType
      /** acceptAnnotation applies the change a suggestion suggests (strike,
       * insert, replace) to the text, and tells the application */
      acceptAnnotation: (id: string) => ReturnType
    }
  }
}

/** The storage of the extension: the config, where each is now (null,
 * loose), the one active, the emitter. */
export interface AnnotationsStorage {
  config: AnnotationsConfig
  places: Map<string, Range | null>
  active: string | null
  emit: (e: AnnotationEvent) => void
  /** select is called with the annotation clicked */
  onSelect: ((id: string | null) => void) | null
  /** version grows at each change of the places (the panel's watch) */
  version: number
}

/** atPoint says annotations of kind are at a point (a note, an insertion). */
export const atPoint = (kind: AnnotationKind) => kind === 'note' || kind === 'insert'

/** suggests says annotations of kind suggest a change of the text. */
export const suggests = (kind: AnnotationKind) => kind === 'strike' || kind === 'insert' || kind === 'replace'

// place resolves the places of the annotations of config in doc
function place(doc: PMNode, config: AnnotationsConfig): Map<string, Range | null> {
  const out = new Map<string, Range | null>()
  for (const a of config.items) out.set(a.id, resolveAnchor(doc, a.anchor, config.revision))
  return out
}

// COLOR is the colour of an author of none, or of one not a colour
const COLOR = '#ffb300'
const colorRe = /^(#[0-9a-fA-F]{3,8}|(rgb|rgba|hsl|hsla)\(\s*[0-9.%,\s/]+\))$/

/** safeColor is c when it is a colour (#hex, rgb(), hsl()) — nothing else
 * reaches a style —, else the default. */
export function safeColor(c?: string): string {
  return c && colorRe.test(c.trim()) ? c.trim() : COLOR
}

// decorations are the marks of the annotations at their places
function decorations(doc: PMNode, s: AnnotationsStorage): DecorationSet {
  const ds: Decoration[] = []
  for (const a of s.config.items) {
    const r = s.places.get(a.id)
    if (!r) continue
    const cls = ['vx-annot', 'vx-annot--' + a.kind, 'vx-annot--' + a.status, s.active === a.id ? 'vx-annot--active' : '']
      .filter(Boolean).join(' ')
    const style = '--vx-annot-color: ' + safeColor(a.author?.color)
    if (r.from === r.to) {
      ds.push(Decoration.widget(r.from, () => {
        const pin = document.createElement('span')
        // an insertion: a caret, its text in the tooltip
        pin.className = cls + (a.kind === 'insert' ? ' vx-annot-caret' : ' vx-annot-pin')
        if (a.kind === 'insert') pin.textContent = '‸'
        pin.setAttribute('style', style)
        pin.setAttribute('data-annot-id', a.id)
        pin.setAttribute('title', (a.author?.name || '') + (a.suggestion ? ': + ' + a.suggestion : ''))
        pin.setAttribute('role', 'button')
        return pin
      }, {side: -1, key: a.id + ':' + a.status + ':' + (s.active === a.id)}))
    } else {
      ds.push(Decoration.inline(r.from, r.to, {class: cls, style, 'data-annot-id': a.id}))
      // a replacement: its text after the passage
      if (a.kind === 'replace' && a.suggestion) {
        ds.push(Decoration.widget(r.to, () => {
          const s2 = document.createElement('span')
          s2.className = 'vx-annot-suggestion vx-annot--' + a.status
          s2.setAttribute('style', style)
          s2.setAttribute('data-annot-id', a.id)
          s2.textContent = a.suggestion!
          return s2
        }, {side: 1, key: a.id + ':s:' + a.suggestion}))
      }
    }
  }
  return DecorationSet.create(doc, ds)
}

/** Annotations is the extension of the annotations. */
export const Annotations = Extension.create<{config: AnnotationsConfig, emit: (e: AnnotationEvent) => void}, AnnotationsStorage>({
  name: 'vxAnnotations',
  addOptions() {
    return {config: {items: [], user: {id: '', name: '', color: ''}, can: {}}, emit: () => {}}
  },
  addStorage() {
    return {
      config: this.options.config,
      places: new Map(),
      active: null,
      emit: this.options.emit,
      onSelect: null,
      version: 0
    }
  },
  addCommands() {
    return {
      /** setAnnotations sets the annotations (the application's, again) */
      setAnnotations: (config: AnnotationsConfig) => ({tr, dispatch, editor}: any) => {
        const s = editor.storage.vxAnnotations as AnnotationsStorage
        s.config = config
        s.places = place(tr.doc, config)
        s.version++
        if (dispatch) tr.setMeta(annotationsKey, 'refresh')
        return true
      },
      /** activateAnnotation makes id the one active (its mark lit) */
      activateAnnotation: (id: string | null) => ({tr, dispatch, editor}: any) => {
        const s = editor.storage.vxAnnotations as AnnotationsStorage
        s.active = id
        s.version++
        if (dispatch) tr.setMeta(annotationsKey, 'refresh')
        return true
      },
      /** annotate tells the application of a new annotation of kind at the
       * selection (a point: its head), its note text */
      annotate: (kind: AnnotationKind, text: string, suggestion = '') => ({state, editor}: any) => {
        const s = editor.storage.vxAnnotations as AnnotationsStorage
        if (!s.config.can?.annotate) return false
        let {from, to} = state.selection
        // a point: a note, an insertion (at the selection's head)
        if (atPoint(kind) && from !== to) from = to = state.selection.head
        if (!atPoint(kind) && from === to) return false
        if (suggests(kind) && kind !== 'strike' && !suggestion) return false
        s.emit({action: 'create', kind, text, suggestion, anchor: makeAnchor(state.doc, from, to, s.config.revision)})
        return true
      },
      acceptAnnotation: (id: string) => ({editor, tr, dispatch}: any) => {
        const s = editor.storage.vxAnnotations as AnnotationsStorage
        const a = s.config.items.find((x) => x.id === id)
        const r = s.places.get(id)
        if (!a || !r || !s.config.can?.resolve || s.config.only || !suggests(a.kind)) return false
        if (dispatch) {
          // the change, in the editor's transaction (saved with the text)
          if (a.kind === 'strike') tr.delete(r.from, r.to)
          else if (a.kind === 'insert') tr.insertText(a.suggestion || '', r.from)
          else tr.insertText(a.suggestion || '', r.from, r.to)
          // told once the change is the editor's
          setTimeout(() => s.emit({action: 'accept', id}))
        }
        return true
      }
    } as any
  },
  // the text changed (edited): the anchors where they are now, given back a
  // moment after (the application keeps them with the text)
  onUpdate() {
    const s = this.storage as AnnotationsStorage & {timer?: any}
    if (!s.config.items.length) return
    clearTimeout(s.timer)
    s.timer = setTimeout(() => s.emit({action: 'anchors', anchors: anchorsNow(this.editor.state.doc, s, s.config.revision)}), 800)
  },
  onCreate() {
    const s = this.storage
    s.places = place(this.editor.state.doc, s.config)
    s.version++
    this.editor.view.dispatch(this.editor.state.tr.setMeta(annotationsKey, 'refresh'))
  },
  addProseMirrorPlugins() {
    const ext = this
    return [new Plugin<DecorationSet>({
      key: annotationsKey,
      state: {
        init: (_, state) => decorations(state.doc, ext.storage),
        apply: (tr, old, _, state) => {
          const s = ext.storage
          if (tr.docChanged) {
            // each place where the change moved it
            for (const [id, r] of s.places) {
              if (!r) continue
              const from = tr.mapping.map(r.from, r.from === r.to ? -1 : 1)
              const to = r.from === r.to ? from : tr.mapping.map(r.to, -1)
              s.places.set(id, to < from ? null : {from, to})
            }
            s.version++
            return decorations(state.doc, s)
          }
          return tr.getMeta(annotationsKey) ? decorations(state.doc, s) : old
        }
      },
      // annotate only: nothing that changes the text
      filterTransaction: (tr) => !(ext.storage.config.only && tr.docChanged),
      props: {
        decorations(state): any {
          return annotationsKey.getState(state)
        },
        handleClick: (view, pos, event) => {
          const el = (event.target as HTMLElement)?.closest?.('[data-annot-id]') as HTMLElement | null
          const id = el?.dataset.annotId || null
          if (!id) return false
          ext.storage.onSelect?.(id)
          return false
        },
        // annotate only: typed nothing, pasted nothing, dropped nothing
        handleKeyPress: () => !!ext.storage.config.only,
        handlePaste: () => !!ext.storage.config.only,
        handleDrop: () => !!ext.storage.config.only
      }
    })]
  }
})

/** anchorsNow are the anchors of the annotations where they are now in doc
 * (the loose ones as they were): the event anchors, kept by the
 * application with the text. */
export function anchorsNow(doc: PMNode, s: AnnotationsStorage, revision?: string): Record<string, Anchor> {
  const out: Record<string, Anchor> = {}
  for (const a of s.config.items) {
    const r = s.places.get(a.id)
    out[a.id] = r ? makeAnchor(doc, r.from, r.to, revision) : a.anchor
  }
  return out
}
