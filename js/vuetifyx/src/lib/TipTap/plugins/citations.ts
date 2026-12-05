// The plugin "citations" of vx-tiptap-editor: a citation of a reference —
// Pandoc's [prefix @key, locator suffix] —, an atom in the line
// (span[data-type=citation]: its key, its locator, its prefix, its suffix in
// data-*, its text the citation as written), made and changed by its dialog
// (CitationAction: the reference chosen among the editor's citations, the
// locator, the prefix, the suffix); one clicked, the same on it. What the
// citation becomes (an author-date, a number) is the application's: it
// formats the citations of the HTML kept.
import {Extension, Node, mergeAttributes} from '@tiptap/core'
import {Plugin, PluginKey} from '@tiptap/pm/state'
import CitationAction from '../components/CitationAction.vue'
import type {TiptapPlugin} from './index'

export interface CitationAttrs {
  key: string
  locator?: string
  prefix?: string
  suffix?: string
}

/** citationText is the citation as Pandoc writes it: [ver @silva2020, p. 23]. */
export function citationText(a: CitationAttrs): string {
  let s = '@' + (a.key || '')
  if (a.locator) s += ', ' + a.locator
  if (a.suffix) s += ' ' + a.suffix
  if (a.prefix) s = a.prefix + ' ' + s
  return '[' + s + ']'
}

const attr = (name: string) => ({
  default: '',
  parseHTML: (el: HTMLElement) => el.getAttribute('data-' + name) || '',
  renderHTML: (attrs: Record<string, any>) => (attrs[name] ? {['data-' + name]: attrs[name]} : {})
})

// Citation is the node of a citation
export const Citation = Node.create({
  name: 'citation',
  group: 'inline',
  inline: true,
  atom: true,
  selectable: true,
  addAttributes() {
    return {key: attr('key'), locator: attr('locator'), prefix: attr('prefix'), suffix: attr('suffix')}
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
  }
})

// CitationControl is the button of the dialog, and the clicks on a
// citation that open it (editor.storage.citations.open: the button's)
export const CitationControl = Extension.create({
  name: 'citations',
  addStorage() {
    return {
      open: null as null | ((attrs?: CitationAttrs, pos?: number | null) => void),
      items: [] as {key: string, title: string}[]
    }
  },
  addOptions() {
    return {
      divider: false,
      spacer: false,
      button: ({editor}: any) => ({component: CitationAction, componentProps: {editor}})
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

const citations: TiptapPlugin = {
  // the button's storage holds the editor's references (its dialog's choices)
  extensions: (ctx) => [Citation, CitationControl.extend({
    addStorage() {
      return {open: null, items: ctx.citations || []}
    }
  })]
}

export default citations
