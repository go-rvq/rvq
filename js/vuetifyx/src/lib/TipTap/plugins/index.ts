// The plugins of vx-tiptap-editor: by name (its prop `plugins`, the Go
// VXTipTapEditorBuilder.Plugins and TiptapBuilder.Plugins), each its
// extensions — with their buttons on the bar — and what it makes of the HTML
// the field keeps (output). Registered here: footnotes, tables (rvq mdkit's
// builders), cards (its link cards), data (its Sheets and charts, go-rvq/rvq#38), math (formulas), diagrams (Mermaid),
// details (sections that fold), buttons, tabs (their dialogs), citations
// (Pandoc's, of the editor's references), fields (go-rvq/rvq#45: what the
// application replaces when it draws); an application registers its own (registerTiptapPlugin).
import type {AnyExtension} from '@tiptap/core'
import type {AnnotationsConfig} from './annotations/extension'

export interface TiptapPluginContext {
  /** t is the words of the namespace vx (useI18n) */
  t: (key: string) => string
  /** plugins are the names of the editor's plugins (the tabs' editor: the same) */
  plugins?: readonly string[]
  /** citations are the references the text cites (the plugin citations): their key, their title */
  citations?: {key: string, title: string}[]
  /** citationTitles are the names of the keys of citations, resolved by the
   * application (the plugin citations: its event "citations" asks them) */
  citationTitles?: Record<string, {title: string, state?: 'ok' | 'unavailable', hint?: string}> | null
  /** citationPrefixes are the prefixes of the keys that typed as text become
   * citations (pub:, sec:…) */
  citationPrefixes?: string[]
  /** citationSources are the sources of citations of the application (tabs
   * of the dialog of a citation) */
  citationSources?: import('./citations').CitationSource[]
  /** annotations are the annotations of the text (the plugin annotations) */
  annotations?: AnnotationsConfig | null
  /** emit tells the field's listeners (the plugin annotations: "annotation") */
  emit?: (name: string, value: any) => void
  /** fields are the fields of the editor (the plugin fields, go-rvq/rvq#45):
   * groups of them, each its name, label, hint, sample */
  fields?: import('./fields').TipTapFieldGroup[]
}

export interface TiptapPlugin {
  /** extensions are the plugin's extensions of the editor */
  extensions?: (ctx: TiptapPluginContext) => AnyExtension[]
  /** output is the HTML the field keeps, from the editor's */
  output?: (html: string) => string
}

const registry = new Map<string, TiptapPlugin>()

/** registerTiptapPlugin registers (or replaces) the plugin name. */
export function registerTiptapPlugin(name: string, plugin: TiptapPlugin) {
  registry.set(name, plugin)
}

/** tiptapPlugins are the plugins of names registered, in their order. */
export function tiptapPlugins(names: readonly string[] = []): TiptapPlugin[] {
  return names.map((n) => registry.get(n)).filter((p): p is TiptapPlugin => !!p)
}

// the plugins of rvq: the footnotes and the tables of mdkit
import footnotes from './footnotes'
import tablesPlugin from './tables'
import cards from './cards'
import data from './data'
import math from './math'
import diagrams from './diagrams'
import details from './details'
import buttons from './buttons'
import tabs from './tabs'
import citations from './citations'
import annotations from './annotations'
import fields from './fields'

registerTiptapPlugin('footnotes', footnotes)
registerTiptapPlugin('tables', tablesPlugin)
registerTiptapPlugin('cards', cards)
registerTiptapPlugin('data', data)
registerTiptapPlugin('math', math)
registerTiptapPlugin('diagrams', diagrams)
registerTiptapPlugin('details', details)
registerTiptapPlugin('buttons', buttons)
registerTiptapPlugin('tabs', tabs)
registerTiptapPlugin('citations', citations)
registerTiptapPlugin('annotations', annotations)
registerTiptapPlugin('fields', fields)
