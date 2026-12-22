// The plugin "fields" of vx-tiptap-editor (go-rvq/rvq#45): a field the
// application replaces when it draws the text — a page's number, a
// document's title —, chosen of a list (the editor's prop fields: groups of
// fields, each its name, label, hint, sample), an atom in the line
// (span[data-field]: its name; its text the label, so the HTML reads by
// itself — whoever draws replaces the span whole, never trusting it). In the
// editor a chip of its label, its hint in its tooltip; one of a name not of
// the list, a chip of warning of the name, kept as it is. Its button on the
// bar (FieldsAction) and "{" typed open the menu of the fields; the preview
// shows the samples in their place, the document unchanged. rvq knows no
// field: the list, what each means and its replacing are the application's.
import {Extension, Node, mergeAttributes} from '@tiptap/core'
import {Plugin, PluginKey} from '@tiptap/pm/state'
import FieldsAction from '../components/FieldsAction.vue'
import type {TiptapPlugin} from './index'

/** TipTapField is a field of the list: its name (what is kept), its label,
 * its hint, its sample (the preview's value). */
export interface TipTapField {
  name: string
  label: string
  hint?: string
  sample?: string
}

/** TipTapFieldGroup is a group of fields of the menu. */
export interface TipTapFieldGroup {
  label: string
  fields: TipTapField[]
}

/** FieldsStorage is the storage of the fields: the groups, their fields by
 * name, the preview, the menu's opener, the views drawn (each drawn again
 * of a list or a preview changed). */
export interface FieldsStorage {
  groups: TipTapFieldGroup[]
  byName: Record<string, TipTapField>
  preview: boolean
  open: null | ((brace: boolean) => void)
  views: Set<() => void>
}

// storageOf is the fields' storage of the editor
const storageOf = (editor: any): FieldsStorage | undefined => editor?.storage?.fields

/** byNameOf are the fields of groups by their names. */
export function byNameOf(groups: TipTapFieldGroup[]): Record<string, TipTapField> {
  const out: Record<string, TipTapField> = {}
  for (const g of groups || []) {
    for (const f of g.fields || []) {
      if (f && f.name && !out[f.name]) out[f.name] = f
    }
  }
  return out
}

/** filterGroups are the groups of the fields whose label, hint or name has
 * q (any case), the empty ones out. */
export function filterGroups(groups: TipTapFieldGroup[], q: string): TipTapFieldGroup[] {
  const s = (q || '').trim().toLowerCase()
  if (!s) return groups || []
  return (groups || []).map((g) => ({
    label: g.label,
    fields: (g.fields || []).filter((f) => [f.label, f.hint, f.name].some((x) => (x || '').toLowerCase().includes(s)))
  })).filter((g) => g.fields.length > 0)
}

/** fieldText is what a field of name shows: the sample in the preview, its
 * label, else (not of the list) its name. */
export function fieldText(name: string, s?: FieldsStorage): string {
  const f = s?.byName[name]
  if (!f) return name
  if (s?.preview) return f.sample ?? f.label
  return f.label
}

/** Field is the node of a field: span[data-field], its name. */
export const Field = Node.create({
  name: 'field',
  group: 'inline',
  inline: true,
  atom: true,
  selectable: true,
  addAttributes() {
    return {
      name: {
        default: '',
        parseHTML: (el: HTMLElement) => el.getAttribute('data-field') || '',
        renderHTML: (attrs: Record<string, any>) => ({'data-field': attrs.name})
      }
    }
  },
  parseHTML() {
    return [{tag: 'span[data-field]'}]
  },
  renderHTML({node, HTMLAttributes}) {
    // its label, the HTML read by itself (the application replaces it)
    const s = storageOf(this.editor)
    const f = s?.byName[node.attrs.name]
    return ['span', mergeAttributes(HTMLAttributes, {class: 'tt-field'}), f ? f.label : node.attrs.name]
  },
  renderText({node}) {
    return '{' + node.attrs.name + '}'
  },
  addNodeView() {
    const editor = this.editor
    return ({node}) => {
      let name = node.attrs.name as string
      const dom = document.createElement('span')
      dom.contentEditable = 'false'
      const draw = () => {
        const s = storageOf(editor)
        const f = s?.byName[name]
        dom.className = 'tt-field-chip' + (f ? '' : ' tt-field-chip--unknown') + (s?.preview && f ? ' tt-field-chip--preview' : '')
        dom.textContent = (f ? '' : '! ') + fieldText(name, s)
        dom.title = f ? (f.hint || f.name) : name
        dom.setAttribute('data-field', name)
      }
      draw()
      const views = storageOf(editor)?.views
      views?.add(draw)
      return {
        dom,
        update: (n) => {
          if (n.type.name !== 'field') return false
          name = n.attrs.name as string
          draw()
          return true
        },
        destroy: () => { views?.delete(draw) }
      }
    }
  }
})

declare module '@tiptap/core' {
  interface Commands<ReturnType> {
    fields: {
      /** insertField inserts the field of name at the selection (brace: the
       * "{" typed before it taken out) */
      insertField: (name: string, brace?: boolean) => ReturnType
      /** setFields sets the groups of the fields (the application's,
       * again): each field drawn again */
      setFields: (groups: TipTapFieldGroup[]) => ReturnType
      /** setFieldsPreview shows the samples (true) or the chips */
      setFieldsPreview: (on: boolean) => ReturnType
    }
  }
}

// FieldsControl is the button of the menu, the "{" that opens it, the
// commands of the fields
export const FieldsControl = Extension.create({
  name: 'fields',
  addStorage(): FieldsStorage {
    return {groups: [], byName: {}, preview: false, open: null, views: new Set()}
  },
  addOptions() {
    return {
      divider: false,
      spacer: false,
      button: ({editor}: any) => ({component: FieldsAction, componentProps: {editor}})
    } as any
  },
  addCommands() {
    return {
      insertField: (name: string, brace = false) => ({state, chain}: any) => {
        const {from} = state.selection
        let c = chain().focus()
        // the "{" typed that opened the menu: out
        if (brace && from > 0 && state.doc.textBetween(from - 1, from) === '{') {
          c = c.deleteRange({from: from - 1, to: from})
        }
        return c.insertContent({type: 'field', attrs: {name}}).run()
      },
      setFields: (groups: TipTapFieldGroup[]) => ({editor}: any) => {
        const s = storageOf(editor)
        if (!s) return false
        s.groups = groups || []
        s.byName = byNameOf(s.groups)
        s.views.forEach((draw) => draw())
        return true
      },
      setFieldsPreview: (on: boolean) => ({editor}: any) => {
        const s = storageOf(editor)
        if (!s) return false
        s.preview = !!on
        s.views.forEach((draw) => draw())
        return true
      }
    } as any
  },
  addProseMirrorPlugins() {
    const storage = this.storage
    return [new Plugin({
      key: new PluginKey('fieldsBrace'),
      props: {
        // "{" typed: written, and the menu opened (Esc keeps it)
        handleTextInput: (_view, _from, _to, text) => {
          if (text === '{' && storage.open && storage.groups.length > 0) {
            setTimeout(() => storage.open?.(true))
          }
          return false
        }
      }
    })]
  }
})

const fields: TiptapPlugin = {
  extensions: (ctx) => [Field, FieldsControl.extend({
    addStorage(): FieldsStorage {
      const groups = ctx.fields || []
      return {groups, byName: byNameOf(groups), preview: false, open: null, views: new Set()}
    }
  })]
}

export default fields
