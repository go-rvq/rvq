// mdkit: the editors of a text — Markdown (EasyMDE: its bar, preview modes,
// pictures, files included, help), rich (tiptap) — and their builders —
// tables as a sheet, footnotes (their map, relabeled for texts put
// together) —, Vue components made with Vuetify (the page's), their words
// the page's (configure, or window.mdkitWords). For a site (its bundle:
// window.RvqMdKit, the pack of rvq x/ui/mdkit) and for the admin (vuetifyx:
// the plugins of vx-tiptap-editor, the MarkdownBuilder); the link cards of
// a text drawn (watchLinkCards).
import RichEditor from './rich-editor.js'
import MarkdownEditor from './markdown-editor.js'
import TableBuilder, { TableBuilderForm, TableBuilderPanel } from './table-builder.js'
import FootnoteBuilder, { FootnoteBuilderForm, FootnoteBuilderPanel } from './footnote-builder.js'
import LinkCardPicker from './link-card-picker.js'
import DataPickerC from './data-picker.js'
import LinkPicker, { LinkForm } from './link-picker.js'
import HelpDialogC from './help-dialog.js'
import { config, configure, wordsOf } from './config.js'
import { textStyle } from './text-style.js'
import { footnoteBalloons } from './balloons.js'

export { FootnoteBuilderForm, FootnoteBuilderPanel, TableBuilderForm, TableBuilderPanel }
export { RichEditor, MarkdownEditor, TableBuilder, FootnoteBuilder, config, configure, wordsOf, textStyle, footnoteBalloons }
export * as tables from './table-model.js'
export * as footnotes from './footnote-model.js'
export { FootnoteRef, Footnotes, numbers as footnoteNumbers } from './footnote-tiptap.js'
export { finalize as finalizeFootnotes, noteHTML } from './footnote-rich.js'
export { tiptapFootnoteAdapter } from './footnote-adapter.js'
// the link cards of a text (a page, a record linked on a line of its own)
export { linkCards, watchLinkCards, metaResolver, drawCard, safeHref, cardClass, cardTarget } from './link-cards.js'
export { LinkCard } from './link-card-tiptap.js'
// the data of a text (go-rvq/rvq#38): its Sheets and charts, the
// application's models referred to
export { dataRefs, watchDataRefs, dataMeta, dataRef, dataRefOf, dataLine, parseDataLine, dataContext, drawDataCard, searchData, sheetFromTable, forgetData, dataRefClass } from './data-refs.js'
export { DataRef, dataTableAt } from './data-ref-tiptap.js'
export { default as DataPicker, DataPickerForm, DataPickerPanel } from './data-picker.js'
// the formulas and diagrams of a text (KaTeX, Mermaid)
// the diagrams of a text in Markdown: where each is, one changed
export { diagrams, diagramEdit } from './math-markdown.js'
export { watchBlocks, drawBlocks, mathTitle, vendorOf, load as loadVendor } from './blocks.js'
export { Diagram, drawInto as drawDiagramInto } from './diagram-tiptap.js'
export { InlineMath, BlockMath, MathCommands, drawMath } from './math-tiptap.js'
export { explain as explainMath } from './math-errors.js'
export { default as BlockDialog, BlockForm, BlockPanel } from './block-dialog.js'
// the shells of a form: a dialog, a panel (go-rvq/rvq#37)
export { dialogOf, panelOf, formMixin, actionsAt, primaryOf } from './shell.js'
export { default as HelpDialog, HelpView, HelpPanel, helpOf } from './help-dialog.js'
export { CodeBlockView, withCodeMirror, CODE_LANGUAGES } from './code-block-tiptap.js'
export { Buttons, Tabs } from './widgets-tiptap.js'
export { ButtonsDialog, TabsDialog, ButtonsForm, TabsForm, ButtonsPanel, TabsPanel } from './widgets-dialog.js'
export * as widgets from './widgets-model.js'
export { drawButtons, drawTabs } from './widgets.js'
export { default as LinkCardPicker, LinkCardPickerForm, LinkCardPickerPanel, metaSearch } from './link-card-picker.js'
export { default as LinkPicker, LinkForm, LinkPickerForm, LinkPickerPanel, hrefOf } from './link-picker.js'
export { LinkIcon, validIcon as validLinkIcon, iconLinkHTML, iconLinkOf } from './link-icon.js'
export { LinkFacets, LinkResults, countText, foundOf } from './link-search.js'

// components are the components, by their names after the prefix
export const components = {
  'rich-editor': RichEditor,
  'markdown-editor': MarkdownEditor,
  'table-builder': TableBuilder,
  'footnote-builder': FootnoteBuilder,
  'link-card-picker': LinkCardPicker,
  'data-picker': DataPickerC,
  'link-picker': LinkPicker,
  'link-form': LinkForm,
  'help-dialog': HelpDialogC,
}

// install gives app the components, named prefix-… (mdkit-rich-editor, …)
export function install(app, { prefix = 'mdkit' } = {}) {
  Object.keys(components).forEach((name) => app.component(prefix + '-' + name, components[name]))
}
export { inlineHTML } from './rich-cells.js'
export { notify } from './notify.js'
export { loadSheet } from './sheet-engine.js'
