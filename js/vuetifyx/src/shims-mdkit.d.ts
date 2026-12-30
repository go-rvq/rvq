// rvq mdkit (js/mdkit: '@rvq/mdkit', its source) is JavaScript: its exports,
// untyped.
declare module '@rvq/mdkit' {
  export const FootnoteBuilder: any
  export const TableBuilder: any
  export const RichEditor: any
  export const MarkdownEditor: any
  export const FootnoteRef: any
  export const Footnotes: any
  export const finalizeFootnotes: (html: string) => string
  export const tiptapFootnoteAdapter: (editor: any, refPos?: number | null) => any
  export const tables: any
  export const diagrams: any
  export const diagramEdit: any
  export const dataLine: any
  export const dataRef: any
  export const parseDataLine: any
  export const footnotes: any
  export const inlineHTML: (md: string) => string
  export function configure(options: { textClass?: string, words?: Record<string, Record<string, string>>, sheetsHelp?: string, formulasHelp?: string }): any
  // config: what configure set (textClass: the class of a text's style)
  export const config: { textClass: string, [key: string]: any }
  export function textStyle(cls?: string): void
  export function footnoteBalloons(): void
  export function install(app: any, options?: { prefix?: string }): void
  export const components: Record<string, any>
  export const LinkCard: any
  // the data of a text (go-rvq/rvq#38)
  export const DataRef: any
  export function dataTableAt(editor: any): { from: number, to: number, html: string, markdown: string } | null
  export const DataPicker: any
  export const DataPickerForm: any
  export const DataPickerPanel: any
  export function dataMeta(doc?: Document): { items: string, search: string, draw: string } | null
  export function dataContext(el: Element | null): string
  export function watchDataRefs(root?: Element, meta?: any, words?: Record<string, string>): void
  export function forgetData(): void
  export function watchBlocks(root?: Element, assets?: Record<string, any>): void
  export function drawBlocks(root: Element, assets?: Record<string, any>): Promise<any>
  export function mathTitle(el: HTMLElement, error: any, latex: string): void
  export function loadVendor(name: string, global: string, assets?: Record<string, any>): Promise<any>
  export const Diagram: any
  export const InlineMath: any
  export const BlockMath: any
  export const MathCommands: any
  export function drawDiagramInto(el: Element, source: string): Promise<boolean>
  export const LinkCardPicker: any
  export const HelpDialog: any
  export const Buttons: any
  export const Tabs: any
  export const ButtonsDialog: any
  export const TabsDialog: any
  export const widgets: any
  export function withCodeMirror<T>(codeBlock: T): T
  export const CODE_LANGUAGES: [string, string][]
  export const LinkPicker: any
  export const LinkForm: any
  export const LinkIcon: any
  export function validLinkIcon(name: string): string
  export function hrefOf(target: string): Promise<string>
  export function cardTarget(text: string, origin?: string): string
  export function metaSearch(doc?: Document): ((q: string, values?: Record<string, string[]>) => Promise<any>) | null
  export function linkCards(root: Element, resolve: (targets: string[]) => Promise<Record<string, any>>): Promise<void>
  export function watchLinkCards(root?: Element, resolve?: ((targets: string[]) => Promise<Record<string, any>>) | null): void
  export function metaResolver(doc?: Document): ((targets: string[]) => Promise<Record<string, any>>) | null
  // the windows as content, dialog and panel (go-rvq/rvq#37): the shells
  export const BlockDialog: any
  export const BlockForm: any
  export const BlockPanel: any
  export const HelpView: any
  export const HelpPanel: any
  export const LinkCardPickerForm: any
  export const LinkCardPickerPanel: any
  export const LinkPickerForm: any
  export const LinkPickerPanel: any
  export const ButtonsForm: any
  export const ButtonsPanel: any
  export const TabsForm: any
  export const TabsPanel: any
  export const FootnoteBuilderForm: any
  export const FootnoteBuilderPanel: any
  export const TableBuilderForm: any
  export const TableBuilderPanel: any
  export function dialogOf(form: any, options?: { name?: string, attrs?: Record<string, string>, width?: number }): any
  export function panelOf(form: any, options?: { name?: string, attrs?: Record<string, string> }): any
  export const formMixin: any
  export function actionsAt(panel: any, at: 'start' | 'end' | 'header' | 'lead'): any[]
  export function primaryOf(panel: any): any
}
