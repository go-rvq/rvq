// mdkit-table-builder: the table of a Markdown text, built as a sheet —
// TableBuilderForm, the content (open(table, done)); TableBuilder, it in a
// dialog; TableBuilderPanel, in a panel (shell.js) —: its cells written in place;
// a range chosen by dragging (or Shift and a click; a column by its letter,
// a row by its number), grown to the merges it touches; rows and columns put
// before and after it, or taken out; its cells merged into one, or one
// merge undone; the first row the header or not; the content of the cells
// placed across (whole columns: the columns') and up and down; the columns
// sized by dragging the border of their letter — in pixels or in parts of
// the table (a double click: automatic) —; the table fluid (the default: as
// wide as the text) or not, then placed left, center or right; the
// text of a cell formatted (Markdown: bold, italic, strikethrough, code, a
// link, a picture — when `image` —, a footnote — when `footnote` —;
// Shift+Enter, a line break); the dialog expanded to the whole screen; a
// table pasted — a spreadsheet's cells (Excel's HTML, or its text of tabs:
// Ctrl+V in a cell spreads them), a page's table, a CSV of a separator
// detected or chosen, or a CSV file —, replacing the table or from the chosen
// cell; its
// preview, as it is written — when `render` (the server's) —, as the
// editor's: a menu of modes, the sheet alone, side by side — a line between,
// their vertical scrolls together —, the preview alone. Done,
// the table's text (table-model toMarkdown: GFM, else HTML) given to done.
//
// A Sheet (go-rvq/rvq#37): a cell of = is a formula — Excel's style, or
// gad's (the Sheet's menu) —, calculated in the browser by rvq's x/sheet
// (the wasm loaded the first time a Sheet asks it: the builder's loading on
// while it comes; sheet-engine.js): the cell shows its value, its formula
// while it is written, and the bar of the formula above the sheet; rows and
// columns put or taken out move the references of the formulas, a column of
// the header renamed renames it in them; its values written beside the
// formulas (the page drawn of them), or fixed (📌: never calculated again,
// ⟳ calculated once more, ✕ released).
// Its words: `words` (the page's, the config's) and `barWords`
// (the rich text editor's: bold, italic, …).
import * as T from './table-model.js'
import { config, wordsOf } from './config.js'
import { dialogOf, formMixin, panelOf } from './shell.js'
import { loadSheet } from './sheet-engine.js'
import { load } from './blocks.js'
import { formulaEditor } from './codemirror/formula-editor.js'

const letters = (n) => {
  let s = ''
  for (n++; n > 0; n = Math.floor((n - 1) / 26)) s = String.fromCharCode(65 + ((n - 1) % 26)) + s
  return s
}

// style is the sheet's look, once for the page.
function style() {
  if (document.getElementById('mdkit-table-builder-style')) return
  const st = document.createElement('style')
  st.id = 'mdkit-table-builder-style'
  st.textContent =
    '.htb-grid{overflow:auto;max-height:60vh;border:1px solid #d1d5db;border-radius:4px;user-select:none}' +
    '.htb-grid table{border-collapse:collapse;min-width:100%}' +
    '.htb-grid td,.htb-grid th{border:1px solid #d1d5db;padding:0;vertical-align:top;min-width:3rem}' +
    '.htb-grid td{min-width:7rem}' +
    '.htb-grid table.htb-sized td{min-width:3rem}' +
    // the handle that sizes a column: the right border of its letter
    '.htb-grid th.htb-col{position:relative}' +
    '.htb-resize{position:absolute;top:0;right:-4px;width:8px;height:100%;cursor:col-resize;z-index:1}' +
    '.htb-resize:hover,.htb-resizing .htb-resize{background:#3b82f6;opacity:.5}' +
    '.htb-width{color:#2563eb;margin-left:.35rem}' +
    '.htb-grid th.htb-ref{background:#f3f4f6;font-weight:500;font-size:.75rem;color:#6b7280;min-width:2rem;padding:.15rem .4rem;cursor:pointer;text-align:center}' +
    '.htb-grid td.htb-head{background:#f9fafb}' +
    '.htb-grid td.htb-head textarea{font-weight:600}' +
    '.htb-grid td.htb-sel{background:#dbeafe}' +
    // side by side: the preview by the sheet, a vertical line between
    '.htb-split{border-left:1px solid #d1d5db;margin-left:.75rem;padding-top:0!important}' +
    // the bars: groups of controls that wrap, a line between groups
    '.htb-bar{display:flex;flex-wrap:wrap;align-items:center;gap:.25rem .5rem;padding:.25rem .75rem;background:#f5f5f5;border-top:1px solid #e5e7eb}' +
    '.htb-group{display:flex;align-items:center;flex:0 0 auto;gap:.1rem;padding-right:.5rem;border-right:1px solid #e0e0e0}' +
    '.htb-group:last-child{border-right:0}' +
    '.htb-mini{border-collapse:collapse;font-size:.8125rem}' +
    '.htb-mini td{border:1px solid #e5e7eb;padding:.15rem .4rem;white-space:pre-wrap;max-width:12rem;overflow:hidden;text-overflow:ellipsis}' +
    '.htb-fx{display:flex;align-items:center;gap:.4rem;padding:.25rem .75rem;border-top:1px solid #e5e7eb}' +
    '.htb-fx-ref{min-width:3rem;font-size:.75rem;color:#6b7280;font-weight:600}' +
    '.htb-fx-input{flex:1;border:1px solid #d1d5db;border-radius:4px;padding:.2rem .5rem;font:inherit;font-family:monospace;outline:0}' +
    '.htb-fx-code{flex:1;min-width:0;border:1px solid #d1d5db;border-radius:4px}' +
    '.htb-fx-code .cm-editor.cm-focused{outline:0}' +
    '.htb-fx-code .cm-scroller{max-height:9rem;overflow:auto}' +
    '.htb-fx-error{padding:0 .75rem .25rem;font-size:.75rem;color:#dc2626;white-space:pre-wrap;overflow-wrap:anywhere}' +
    '.htb-grid td.htb-formula textarea{color:#1d4ed8}' +
    '.htb-grid td.htb-error textarea{color:#dc2626}' +
    '.htb-grid textarea{display:block;width:100%;border:0;outline:0;resize:none;background:transparent;padding:.35rem .5rem;font:inherit;line-height:1.4;min-height:2.1rem;user-select:text}'
  document.head.append(st)
}

export const TableBuilderForm = {
  name: 'MdkitTableBuilderForm',
  mixins: [formMixin],
  props: {
    // the words: by default the page's (config wordsOf)
    words: { type: Object, default: () => wordsOf('table') },
    // the words of the buttons of the text (bold, italic, …)
    barWords: { type: Object, default: () => wordsOf('rich') },
    // image, when pictures may be put in: the Markdown of pictures the user
    // chooses (a promise; '' none) — the Markdown editor's
    image: { type: Function, default: null },
    // footnote, when notes may be put in: the label of a note chosen or made
    // (a promise) — the Markdown editor's footnotes builder
    footnote: { type: Function, default: null },
    // render, when there is a preview: the HTML of a text (a promise)
    render: { type: Function, default: null },
    // sheet is the engine of the Sheets of a style (a promise): the wasm of
    // the page, loaded on demand
    sheet: { type: Function, default: (style) => loadSheet(style) },
    // codemirror is the CodeMirror of the bar of the formula of a Sheet of
    // gad's (a promise): the page's, loaded on demand; none, a plain input
    codemirror: { type: Function, default: () => load('codemirror', 'RvqCodeMirror') },
  },
  data: () => ({
    editing: false, t: T.create(), sel: { r1: 0, c1: 0, r2: 0, c2: 0 },
    anchor: { r: 0, c: 0 }, dragging: false, cell: null,
    mode: 'sheet', previewHTML: '', following: null, unit: 'px', resizing: null, expanded: false,
    pasting: false, pasteText: '', pasteHTML: '', sep: '', sepOther: '', pasteMode: 'replace',
    // the Sheet: its engine (of its style), loading it, its failure, why
    // each formula failed ("r,c"), the cell being written
    engine: null, engineStyle: '', sheetLoading: false, sheetError: '', errors: {}, places: {}, writing: null,
    // the CodeMirror of the bar of the formula is there
    fxReady: false,
    // the hint of a large table dismissed
    largeDismissed: false,
  }),
  computed: {
    // the window's: its size (rows × columns), Expand (the dialog to the
    // whole screen), Cancel, Insert or Update
    panel() {
      const w = this.words
      return {
        title: w.title || 'Table', subtitle: this.t.rows + ' × ' + this.t.cols, icon: 'mdi-table',
        width: this.mode === 'split' ? 1400 : 960, fullscreen: this.expanded, expand: (on) => { this.expanded = on }, closeTitle: w.cancel || 'Cancel',
        actions: [
          { id: 'expand', at: 'header', iconOnly: true, icon: this.expanded ? 'mdi-arrow-collapse' : 'mdi-arrow-expand',
            title: this.expanded ? (w.shrink || 'Back to the dialog') : (w.expand || 'Expand to the whole screen'),
            attrs: { 'data-table-op': 'expand' }, onClick: () => { this.expanded = !this.expanded } },
          { id: 'cancel', title: w.cancel || 'Cancel', onClick: () => this.cancel() },
          { id: 'done', primary: true, title: this.editing ? (w.update || 'Update') : (w.insert || 'Insert'),
            attrs: { 'data-table-done': '' }, onClick: () => this.apply() },
        ],
      }
    },
    // the class of a text shown (config: the page's)
    textClass: () => config.textClass,
    // the buttons of the text of a cell
    formats() {
      return [
        { key: 'bold', icon: 'mdi-format-bold' }, { key: 'italic', icon: 'mdi-format-italic' },
        { key: 'strike', icon: 'mdi-format-strikethrough' }, { key: 'code', icon: 'mdi-code-tags' },
        { key: 'link', icon: 'mdi-link-variant' },
        ...(this.image ? [{ key: 'image', icon: 'mdi-image-plus' }] : []),
        ...(this.footnote ? [{ key: 'footnote', icon: 'mdi-format-superscript' }] : []),
      ]
    },
    // the modes of the preview
    modes() {
      const w = this.words
      return [
        { key: 'sheet', icon: 'mdi-table-edit', title: w.modeSheet || 'Sheet' },
        { key: 'split', icon: 'mdi-view-split-vertical', title: w.modeSplit || 'Side by side' },
        { key: 'total', icon: 'mdi-eye-outline', title: w.modePreview || 'Preview only' },
      ]
    },
    // the places of the content of a cell, across and up and down; of the
    // table not fluid
    across() {
      const w = this.words
      return [
        { value: 'left', icon: 'mdi-format-align-left', title: w.alignLeft || 'Align left' },
        { value: 'center', icon: 'mdi-format-align-center', title: w.alignCenter || 'Center' },
        { value: 'right', icon: 'mdi-format-align-right', title: w.alignRight || 'Align right' },
      ]
    },
    upDown() {
      const w = this.words
      return [
        { value: 'top', icon: 'mdi-format-vertical-align-top', title: w.valignTop || 'Content at the top' },
        { value: 'middle', icon: 'mdi-format-vertical-align-center', title: w.valignMiddle || 'Content in the middle' },
        { value: 'bottom', icon: 'mdi-format-vertical-align-bottom', title: w.valignBottom || 'Content at the bottom' },
      ]
    },
    positions() {
      const w = this.words
      return [
        { value: 'left', icon: 'mdi-format-horizontal-align-left', title: w.positionLeft || 'Table on the left' },
        { value: 'center', icon: 'mdi-format-horizontal-align-center', title: w.positionCenter || 'Table in the center' },
        { value: 'right', icon: 'mdi-format-horizontal-align-right', title: w.positionRight || 'Table on the right' },
      ]
    },
    html() { return !T.gfm(this.t) },
    // the sheet and the preview as tall as the screen lets them, expanded
    boxHeight() { return this.expanded ? 'max-height:calc(100vh - 15rem)' : '' },
    // the separators of the columns of a CSV ('' detected)
    sepItems() {
      const w = this.words
      return [
        { value: '', title: w.sepAuto || 'Automatic' }, { value: '\t', title: w.sepTab || 'Tab' },
        { value: ',', title: w.sepComma || 'Comma ,' }, { value: ';', title: w.sepSemicolon || 'Semicolon ;' },
        { value: '|', title: w.sepPipe || 'Vertical bar |' }, { value: 'other', title: w.sepOther || 'Other' },
      ]
    },
    // pasted is the table of what is to be pasted; null, nothing
    pasted() {
      const sep = this.sep === 'other' ? this.sepOther : this.sep
      if (this.sep === 'other' && !sep) return null
      if (!this.pasteHTML && !this.pasteText.trim()) return null
      return T.fromClipboard(this.pasteHTML, this.pasteText, sep)
    },
    // sized: a column has its width
    sized() { return this.t.widths.some((w) => w) },
    // the sheet as wide as the parts of its columns ask (100%), else as its
    // columns
    sheetStyle() {
      if (T.percent(this.t)) return 'width:100%'
      return this.sized ? 'width:auto' : 'min-width:100%'
    },
    multi() { return this.sel.r1 !== this.sel.r2 || this.sel.c1 !== this.sel.c2 },
    merged() { return this.t.merges.some((m) => m.r >= this.sel.r1 && m.r <= this.sel.r2 && m.c >= this.sel.c1 && m.c <= this.sel.c2) },
    // where the content of the first cell chosen goes (none: the default)
    align() { return T.cellAlign(this.t, this.sel.r1, this.sel.c1) },
    valign() { return T.cellVAlign(this.t, this.sel.r1, this.sel.c1) },
    // columns says whole columns are chosen (their letters): the alignment
    // of the columns, not of their cells
    columns() { return this.sel.r1 === 0 && this.sel.r2 === this.t.rows - 1 && this.t.rows > 1 },
    // large: a table of more than 200 cells (the hint to collapse it)
    large() { return this.t.rows * this.t.cols > 200 },
    // the Sheet: it has formulas; what its calculation depends on
    isSheet() { return T.hasFormulas(this.t) },
    calcKey() {
      const t = this.t
      return JSON.stringify([t.cells, t.header, t.name, t.colNames, t.formulas, t.pinned])
    },
    // the guide of the Sheets (config: the editor's), its help in the menu
    sheetsHelp: () => config.sheetsHelp,
    // the cell of the bar of the formula: the first chosen, its reference
    fxRef() { return this.letter(this.sel.c1) + (this.sel.r1 + 1) },
    fxText: {
      get() { return (this.t.cells[this.sel.r1] || [])[this.sel.c1] || '' },
      set(v) { this.setCell(this.sel.r1, this.sel.c1, v) },
    },
    // the bar of the formula in CodeMirror: gad's
    fxCode() { return this.fxReady && this.t.formulas === 'gad' },
    // the error of the formula of the bar: why, where (line 0: not known)
    fxError() {
      const { r1: r, c1: c } = this.sel
      if (!this.t.cells[r] || !this.errorOf(r, c)) return null
      const at = this.placeOf(r, c)
      return { message: this.errorOf(r, c), line: at ? at.line : 0, column: at ? at.column : 0 }
    },
    styles() {
      const w = this.words
      return [{ value: 'sheet', title: w.sheetStyleSheet || 'Spreadsheet' }, { value: 'gad', title: w.sheetStyleGad || 'Gad' }]
    },
  },
  template: `
<div data-table-form>
  <!-- the table: rows, columns, merges, widths, layout, header -->
  <div class="htb-bar" data-table-bar="table">
    <div v-if="render" class="htb-group">
      <v-menu location="bottom">
        <template #activator="{ props }">
          <v-btn v-bind="props" :prepend-icon="modes.find((m) => m.key === mode).icon" size="small" variant="tonal"
            :active="mode !== 'sheet'" :title="words.preview || 'Preview'" data-table-op="preview">{{ modes.find((m) => m.key === mode).title }}</v-btn>
        </template>
        <v-list density="compact">
          <v-list-item v-for="m in modes" :key="m.key" :prepend-icon="m.icon" :title="m.title" :active="mode === m.key"
            :data-table-mode="m.key" @click="setMode(m.key)"></v-list-item>
        </v-list>
      </v-menu>
    </div>
    <div class="htb-group">
      <v-btn icon="mdi-content-paste" size="small" variant="text" data-table-op="paste" @click="openPaste"><v-icon icon="mdi-content-paste"></v-icon><v-tooltip
        activator="parent" location="top" :text="words.paste || 'Paste CSV, Excel or HTML'"></v-tooltip></v-btn>
    </div>
    <div class="htb-group">
      <v-btn icon="mdi-table-row-plus-before" size="small" variant="text" data-table-op="row-above" @click="op('rowAbove')"><v-icon icon="mdi-table-row-plus-before"></v-icon><v-tooltip activator="parent" location="top" :text="words.rowAbove || 'Row above'"></v-tooltip></v-btn>
      <v-btn icon="mdi-table-row-plus-after" size="small" variant="text" data-table-op="row-below" @click="op('rowBelow')"><v-icon icon="mdi-table-row-plus-after"></v-icon><v-tooltip activator="parent" location="top" :text="words.rowBelow || 'Row below'"></v-tooltip></v-btn>
      <v-btn icon="mdi-table-row-remove" size="small" variant="text" :disabled="t.rows <= 1" data-table-op="row-remove" @click="op('rowRemove')"><v-icon icon="mdi-table-row-remove"></v-icon><v-tooltip activator="parent" location="top" :text="words.rowRemove || 'Remove rows'"></v-tooltip></v-btn>
    </div>
    <div class="htb-group">
      <v-btn icon="mdi-table-column-plus-before" size="small" variant="text" data-table-op="col-left" @click="op('colLeft')"><v-icon icon="mdi-table-column-plus-before"></v-icon><v-tooltip activator="parent" location="top" :text="words.colLeft || 'Column left'"></v-tooltip></v-btn>
      <v-btn icon="mdi-table-column-plus-after" size="small" variant="text" data-table-op="col-right" @click="op('colRight')"><v-icon icon="mdi-table-column-plus-after"></v-icon><v-tooltip activator="parent" location="top" :text="words.colRight || 'Column right'"></v-tooltip></v-btn>
      <v-btn icon="mdi-table-column-remove" size="small" variant="text" :disabled="t.cols <= 1" data-table-op="col-remove" @click="op('colRemove')"><v-icon icon="mdi-table-column-remove"></v-icon><v-tooltip activator="parent" location="top" :text="words.colRemove || 'Remove columns'"></v-tooltip></v-btn>
    </div>
    <div class="htb-group">
      <v-btn icon="mdi-table-merge-cells" size="small" variant="text" :disabled="!multi" data-table-op="merge" @click="op('merge')"><v-icon icon="mdi-table-merge-cells"></v-icon><v-tooltip activator="parent" location="top" :text="words.merge || 'Merge cells'"></v-tooltip></v-btn>
      <v-btn icon="mdi-table-split-cell" size="small" variant="text" :disabled="!merged" data-table-op="unmerge" @click="op('unmerge')"><v-icon icon="mdi-table-split-cell"></v-icon><v-tooltip activator="parent" location="top" :text="words.unmerge || 'Unmerge cells'"></v-tooltip></v-btn>
    </div>
    <div class="htb-group">
      <v-btn-toggle :model-value="unit" density="compact" variant="text" mandatory @update:model-value="setUnit" data-table-unit>
        <v-btn value="px" size="small"><v-tooltip activator="parent" location="top" :text="words.widthFixed || 'Widths in pixels'"></v-tooltip>px</v-btn>
        <v-btn value="%" size="small"><v-tooltip activator="parent" location="top" :text="words.widthPercent || 'Widths in parts of the table'"></v-tooltip>%</v-btn>
      </v-btn-toggle>
      <v-btn icon="mdi-table-column-width" size="small" variant="text" :disabled="!sized" data-table-op="width-auto" @click="t.widths = t.widths.map(() => '')"><v-icon icon="mdi-table-column-width"></v-icon><v-tooltip activator="parent" location="top" :text="words.widthAuto || 'Automatic widths'"></v-tooltip></v-btn>
    </div>
    <div class="htb-group">
      <v-btn icon="mdi-arrow-expand-horizontal" size="small" variant="text" :active="t.fluid !== false" data-table-fluid @click="t.fluid = t.fluid === false"><v-icon icon="mdi-arrow-expand-horizontal"></v-icon><v-tooltip activator="parent" location="top" :text="words.fluid || 'Fluid'"></v-tooltip></v-btn>
      <template v-if="!t.fluid">
        <v-btn v-for="o in positions" :key="o.value" :icon="o.icon" size="small" variant="text" :active="t.position === o.value" :data-table-position="o.value" @click="t.position = o.value"><v-icon :icon="o.icon"></v-icon><v-tooltip activator="parent" location="top" :text="o.title"></v-tooltip></v-btn>
      </template>
    </div>
    <div class="htb-group">
      <v-btn icon="mdi-page-layout-header" size="small" variant="text" :active="t.header" data-table-header @click="t.header = !t.header"><v-icon icon="mdi-page-layout-header"></v-icon><v-tooltip activator="parent" location="top" :text="words.header || 'Header row'"></v-tooltip></v-btn>
      <v-menu :close-on-content-click="false" location="bottom">
        <template #activator="{ props }">
          <v-btn v-bind="props" icon="mdi-function-variant" size="small" variant="text" :active="isSheet" data-table-sheet><v-icon icon="mdi-function-variant"></v-icon><v-tooltip
            activator="parent" location="top" :text="words.sheet || 'Sheet'"></v-tooltip></v-btn>
        </template>
        <v-card min-width="320" class="pa-3" data-table-sheet-menu>
          <div class="text-subtitle-2 mb-2">{{ words.sheet || 'Sheet' }}</div>
          <div class="text-caption text-medium-emphasis mb-1">{{ words.sheetStyle || 'Formulas' }}</div>
          <v-btn-toggle :model-value="t.formulas" density="compact" variant="outlined" mandatory divided class="mb-3"
            @update:model-value="(v) => (t.formulas = v)" data-table-sheet-style>
            <v-btn v-for="o in styles" :key="o.value" :value="o.value" size="small" :data-table-sheet-style-value="o.value">{{ o.title }}</v-btn>
          </v-btn-toggle>
          <v-text-field v-model="t.name" :label="words.sheetName || 'Name of the Sheet'" placeholder="T" density="compact" variant="outlined"
            hide-details class="mb-3" data-table-sheet-name></v-text-field>
          <div class="text-caption text-medium-emphasis mb-1">{{ words.sheetCols || 'Internal names of the columns' }}</div>
          <div class="d-flex flex-wrap ga-2 mb-3">
            <v-text-field v-for="c in t.cols" :key="c" :model-value="t.colNames[c - 1]" @update:model-value="(v) => renameInternal(c - 1, v)"
              :label="letter(c - 1)" density="compact" variant="outlined" hide-details style="max-width:7.5rem" :data-table-sheet-col="c - 1"></v-text-field>
          </div>
          <div class="d-flex flex-wrap ga-2">
            <v-btn v-if="!t.pinned" size="small" variant="tonal" prepend-icon="mdi-pin" :disabled="!isSheet" data-table-sheet-pin @click="pin">{{ words.sheetPin || 'Fix the data' }}</v-btn>
            <template v-else>
              <v-btn size="small" variant="tonal" prepend-icon="mdi-refresh" data-table-sheet-refresh @click="refresh">{{ words.sheetRefresh || 'Update the data' }}</v-btn>
              <v-btn size="small" variant="text" prepend-icon="mdi-pin-off" data-table-sheet-unpin @click="t.pinned = false">{{ words.sheetUnpin || 'Release the data' }}</v-btn>
            </template>
          </div>
          <v-divider class="my-3"></v-divider>
          <v-switch v-model="t.collapsed" :label="words.collapsed || 'Collapse in the editor'" color="primary" density="compact" hide-details
            data-table-collapsed></v-switch>
          <div class="text-caption text-medium-emphasis">{{ words.collapsedHint || 'A card in the editor; whole in the builder and on the page.' }}</div>
          <v-btn v-if="sheetsHelp" :href="sheetsHelp" target="_blank" rel="noopener" size="small" variant="text" prepend-icon="mdi-help-circle-outline"
            class="mt-2 px-0" data-table-sheet-help>{{ words.sheetHelp || 'Help of the formulas' }}</v-btn>
        </v-card>
      </v-menu>
    </div>
  </div>
  <!-- the cells chosen: their text formatted, their content placed -->
  <div class="htb-bar" data-table-bar="cells">
    <div class="htb-group">
      <v-btn v-for="f in formats" :key="f.key" :icon="f.icon" size="small" variant="text"
        :disabled="!cell" :data-table-format="f.key" @mousedown.prevent @click="format(f.key)"><v-icon :icon="f.icon"></v-icon><v-tooltip activator="parent" location="top" :text="(f.key === 'footnote' ? words.footnote : barWords[f.key]) || f.key"></v-tooltip></v-btn>
    </div>
    <div class="htb-group">
      <v-btn v-for="o in across" :key="o.value" :icon="o.icon" size="small" variant="text" :active="align === o.value" :data-table-align="o.value" @click="setAlign(align === o.value ? '' : o.value)"><v-icon :icon="o.icon"></v-icon><v-tooltip activator="parent" location="top" :text="o.title"></v-tooltip></v-btn>
    </div>
    <div class="htb-group">
      <v-btn v-for="o in upDown" :key="o.value" :icon="o.icon" size="small" variant="text" :active="valign === o.value" :data-table-valign="o.value" @click="setVAlign(valign === o.value ? '' : o.value)"><v-icon :icon="o.icon"></v-icon><v-tooltip activator="parent" location="top" :text="o.title"></v-tooltip></v-btn>
    </div>
  </div>
  <!-- the bar of the formula: the cell chosen, its text (a formula: =…) -->
  <div class="htb-fx" data-table-fx>
    <span class="htb-fx-ref" data-table-fx-ref>{{ fxRef }}</span>
    <v-icon icon="mdi-function-variant" size="small" class="text-medium-emphasis"></v-icon>
    <div v-if="fxCode" class="htb-fx-code" :ref="mountFx" data-table-fx-code></div>
    <input v-else ref="fxInput" class="htb-fx-input" v-model="fxText" :placeholder="words.sheetFx || '=SUM(B2:B5)'" data-table-fx-input>
  </div>
  <div v-if="fxError" class="htb-fx-error" role="status" data-table-fx-error>{{ whyOf(sel.r1, sel.c1) }}</div>
  <v-alert v-if="large && !t.collapsed && !largeDismissed" type="info" density="compact" variant="tonal" class="ma-2" closable
    @click:close="largeDismissed = true" data-table-large>
    {{ words.largeHint || 'A large table: collapse it in the editor, to keep the text light?' }}
    <v-btn size="small" variant="text" color="primary" class="ms-2" data-table-large-collapse @click="t.collapsed = true">{{ words.collapsed || 'Collapse in the editor' }}</v-btn>
  </v-alert>
  <v-progress-linear v-if="sheetLoading" indeterminate height="2" color="primary" data-table-sheet-loading></v-progress-linear>
  <v-alert v-if="sheetError" type="warning" density="compact" variant="tonal" class="ma-2" data-table-sheet-error>{{ words.sheetFailed || 'The calculation of the Sheet could not be loaded.' }} {{ sheetError }}</v-alert>
  <div class="pt-3">
    <div class="d-flex" :class="mode === 'split' ? '' : 'flex-column ga-3'">
    <div v-show="mode !== 'total'" ref="grid" class="htb-grid flex-grow-1" :style="[mode === 'split' ? 'flex-basis:0;min-width:0' : '', boxHeight]"
      @scroll="follow('grid')" @mouseup="dragging = false" @mouseleave="dragging = false"
      @dragstart.prevent @drop.prevent data-table-grid>
      <table ref="sheet" :class="{ 'htb-sized': sized }" :style="sheetStyle">
        <colgroup>
          <col style="width:2.5rem">
          <col v-for="c in t.cols" :key="c" :style="colStyle(c - 1)">
        </colgroup>
        <tr>
          <th class="htb-ref"></th>
          <th v-for="c in t.cols" :key="c" class="htb-ref htb-col" :class="{ 'htb-resizing': resizing === c - 1 }"
            :data-col="c - 1" @mousedown.prevent="pick(0, c - 1, t.rows - 1, c - 1)">
            {{ letter(c - 1) }}<span v-if="t.widths[c - 1]" class="htb-width">{{ widthLabel(t.widths[c - 1]) }}</span>
            <div class="htb-resize" :title="words.resize || 'Drag to size the column; a double click: automatic'"
              data-table-resize @mousedown.prevent.stop="startResize($event, c - 1)" @dblclick.stop="t.widths[c - 1] = ''"></div>
          </th>
        </tr>
        <tr v-for="(row, r) in t.cells" :key="r">
          <th class="htb-ref" @mousedown.prevent="pick(r, 0, r, t.cols - 1)">{{ r + 1 }}</th>
          <template v-for="(cell, c) in row" :key="c">
            <td v-if="!covered(r, c)" :colspan="spanOf(r, c).cs" :rowspan="spanOf(r, c).rs" :style="cellStyle(r, c)"
              :class="{ 'htb-sel': inSel(r, c), 'htb-head': t.header && r === 0, 'htb-formula': isFormula(r, c), 'htb-error': errorOf(r, c) }"
              :title="whyOf(r, c) || undefined"
              @mousedown="down($event, r, c)" @mouseenter="enter(r, c)" :data-cell="r + ',' + c">
              <textarea rows="1" :value="shown(r, c)" @paste="pasteCells($event, r, c)" :style="{ textAlign: cellAlign(r, c) || 'left' }"
                @focus="focus(r, c, $event.target)" @blur="writing = null" @input="setCell(r, c, $event.target.value); grow($event.target)"
                @keydown.enter.exact.prevent="move(r, c, 1)"
                @keydown.ctrl.b.prevent="format('bold')" @keydown.meta.b.prevent="format('bold')"
                @keydown.ctrl.i.prevent="format('italic')" @keydown.meta.i.prevent="format('italic')"></textarea>
            </td>
          </template>
        </tr>
      </table>
    </div>
    <div v-if="mode !== 'sheet'" class="flex-grow-1" :style="mode === 'split' ? 'flex-basis:0;min-width:0' : ''" data-table-preview>
      <div v-if="mode === 'total'" class="text-caption text-medium-emphasis mb-1">{{ words.preview || 'Preview' }}</div>
      <div ref="preview" class="pa-3" :class="[textClass, mode === 'split' ? 'htb-split' : 'border rounded']"
        style="overflow:auto;max-height:60vh" :style="boxHeight" @scroll="follow('preview')" v-html="previewHTML"></div>
    </div>
    </div>
    <div v-if="html" class="text-caption text-medium-emphasis mt-2" data-table-html>
      <v-icon icon="mdi-information-outline" size="small"></v-icon>
      {{ words.htmlNote || 'With merged cells, or no header row, the table is written as HTML.' }}
    </div>
  </div>
<!-- a table pasted (a spreadsheet's cells, a page's table, a CSV) or a CSV file -->
<v-dialog v-model="pasting" max-width="720" scrollable data-table-paste>
  <v-card>
    <v-card-title class="d-flex align-center ga-2">
      <v-icon icon="mdi-content-paste"></v-icon>{{ words.pasteTitle || 'Paste a table' }}
    </v-card-title>
    <v-card-text>
      <div class="text-body-2 text-medium-emphasis mb-2">{{ words.pasteHint || 'Paste here (Ctrl+V) the cells copied from a spreadsheet (Excel, LibreOffice) or a page, or a CSV text; or open a CSV file.' }}</div>
      <v-textarea v-model="pasteText" rows="6" variant="outlined" density="compact" hide-details autofocus
        :placeholder="words.pastePlaceholder || 'Ctrl+V'" style="font-family:monospace"
        @paste="pasteArea" @update:model-value="pasteHTML = ''" data-table-paste-text></v-textarea>
      <div class="d-flex flex-wrap align-center ga-3 mt-3">
        <v-btn size="small" variant="tonal" prepend-icon="mdi-file-delimited-outline" data-table-paste-file
          @click="$refs.csvFile.click()">{{ words.pasteFile || 'Open a CSV file' }}</v-btn>
        <input ref="csvFile" type="file" accept=".csv,.tsv,.txt,text/csv,text/tab-separated-values,text/plain" hidden @change="readCSV">
        <v-select v-model="sep" :items="sepItems" item-title="title" item-value="value" density="compact" hide-details variant="outlined"
          :label="words.separator || 'Column separator'" :disabled="!!pasteHTML" style="max-width:15rem" data-table-paste-sep></v-select>
        <v-text-field v-if="sep === 'other'" v-model="sepOther" density="compact" hide-details variant="outlined"
          :label="words.sepOtherChar || 'Separator'" style="max-width:8rem" data-table-paste-sep-other></v-text-field>
      </div>
      <div v-if="pasteHTML" class="text-caption text-medium-emphasis mt-1">{{ words.pasteHTML || 'A table of HTML: its cells as they are (no separator).' }}</div>
      <v-radio-group v-model="pasteMode" inline hide-details density="compact" class="mt-2" data-table-paste-mode>
        <v-radio value="replace" :label="words.pasteReplace || 'Replace the table'"></v-radio>
        <v-radio value="at" :label="(words.pasteAt || 'From the chosen cell') + ' (' + letter(sel.c1) + (sel.r1 + 1) + ')'"></v-radio>
      </v-radio-group>
      <div v-if="pasted" class="mt-2" data-table-paste-found>
        <div class="text-caption text-medium-emphasis mb-1">{{ (words.pasteFound || '{rows} × {cols} cells').replace('{rows}', pasted.rows).replace('{cols}', pasted.cols) }}</div>
        <div class="htb-grid" style="max-height:12rem">
          <table class="htb-mini">
            <tr v-for="(row, i) in pasted.cells.slice(0, 6)" :key="i">
              <td v-for="(cell, j) in row.slice(0, 8)" :key="j">{{ cell }}</td>
            </tr>
          </table>
        </div>
      </div>
    </v-card-text>
    <v-card-actions>
      <v-spacer></v-spacer>
      <v-btn variant="text" @click="pasting = false">{{ words.cancel || 'Cancel' }}</v-btn>
      <v-btn color="primary" variant="flat" :disabled="!pasted" data-table-paste-do @click="doPaste">{{ words.pasteDo || 'Paste' }}</v-btn>
    </v-card-actions>
  </v-card>
</v-dialog>
</div>`,
  watch: {
    // the preview, a moment after the last change
    t: {
      deep: true,
      handler() { if (this.mode !== 'sheet') this.schedule() },
    },
    // the Sheet calculated again, a moment after what it depends on changed
    calcKey() { this.scheduleCalc() },
    // CodeMirror, once the formulas are gad's; none (no network), the input
    't.formulas': {
      immediate: true,
      handler(v) {
        if (v !== 'gad' || this.fxReady) return
        this.codemirror().then((CM) => {
          this.fxCM = CM
          // who writes in the input goes on in it
          this.fxFocus = !!this.$refs.fxInput && document.activeElement === this.$refs.fxInput
          this.fxReady = true
        }).catch(() => {})
      },
    },
    fxText(v) {
      if (this.fx && this.fx.setText(v || '')) this.fx.mark(this.fxError)
    },
    fxError() { if (this.fx) this.fx.mark(this.fxError) },
  },
  mounted() {
    style()
  },
  beforeUnmount() { this.mountFx(null) },
  methods: {
    // open shows the builder with table (a copy; none, a new one of 3 × 3),
    // done given the text of the table when it is finished
    open(table, done) {
      this.editing = !!table
      this.t = T.normalize(table ? JSON.parse(JSON.stringify(table)) : T.create(3, 3))
      this.unit = T.percent(this.t) ? '%' : 'px'
      this.errors = {}
      this.places = {}
      this.done = done
      this.cell = null
      this.pick(0, 0, 0, 0)
      this.formOpen = true
      // the boxes as tall as their texts, once drawn
      setTimeout(() => document.querySelectorAll('[data-table-grid] textarea').forEach((el) => this.grow(el)), 50)
    },
    letter: letters,
    covered(r, c) { return T.covered(this.t, r, c) },
    cellAlign(r, c) { return T.cellAlign(this.t, r, c) },
    spanOf(r, c) { return T.mergeAt(this.t, r, c) || { rs: 1, cs: 1 } },
    inSel(r, c) { return r >= this.sel.r1 && r <= this.sel.r2 && c >= this.sel.c1 && c <= this.sel.c2 },
    // pick chooses the range, grown to the merges it touches
    pick(r1, c1, r2, c2) {
      this.anchor = { r: r1, c: c1 }
      this.sel = T.span(this.t, r1, c1, r2, c2)
    },
    down(e, r, c) {
      if (e.shiftKey) {
        e.preventDefault()
        this.sel = T.span(this.t, this.anchor.r, this.anchor.c, r, c)
        return
      }
      this.pick(r, c, r, c)
      this.dragging = true
    },
    // enter grows the range being dragged; out of its first cell, a range of
    // cells (not of text: the box left)
    enter(r, c) {
      if (!this.dragging) return
      this.sel = T.span(this.t, this.anchor.r, this.anchor.c, r, c)
      if ((r !== this.anchor.r || c !== this.anchor.c) && document.activeElement && document.activeElement.closest('[data-table-grid]')) {
        document.activeElement.blur()
        const ws = window.getSelection()
        if (ws) ws.removeAllRanges()
      }
    },
    focus(r, c, el) {
      this.cell = { r, c, el }
      this.writing = { r, c }
      if (!this.dragging && !this.inSel(r, c)) this.pick(r, c, r, c)
    },
    // grow makes the box of a cell as tall as its text
    grow(el) {
      el.style.height = 'auto'
      el.style.height = el.scrollHeight + 'px'
    },
    // format puts the marks of key (Markdown) around the text chosen in the
    // cell being written — or takes them off —, the text chosen after; a
    // link, [text](https://), its address chosen
    async format(key) {
      if (!this.cell) return
      const { r, c, el } = this.cell
      let a = el.selectionStart
      let b = el.selectionEnd
      if (key === 'footnote') {
        // a reference to a note, at the caret of the cell
        const label = this.footnote ? await this.footnote() : ''
        if (!label) return
        const v = this.t.cells[r][c] || ''
        const ref = '[^' + label + ']'
        this.t.cells[r][c] = v.slice(0, a) + ref + v.slice(b)
        this.$nextTick(() => {
          el.focus()
          el.setSelectionRange(a + ref.length, a + ref.length)
        })
        return
      }
      if (key === 'image') {
        // the pictures, at the caret of the cell
        const md = this.image ? await this.image() : ''
        if (!md) return
        const v = this.t.cells[r][c] || ''
        this.t.cells[r][c] = v.slice(0, a) + md + v.slice(b)
        this.$nextTick(() => {
          el.focus()
          el.setSelectionRange(a + md.length, a + md.length)
          this.grow(el)
        })
        return
      }
      const v = this.t.cells[r][c] || ''
      const marks = { bold: '**', italic: '_', strike: '~~', code: '`' }
      let next
      let from
      let to
      if (key === 'link') {
        const label = v.slice(a, b) || (this.barWords.link || 'link')
        next = v.slice(0, a) + '[' + label + '](https://)' + v.slice(b)
        from = a + label.length + 3
        to = from + 8
      } else {
        const m = marks[key]
        if (v.slice(a - m.length, a) === m && v.slice(b, b + m.length) === m) {
          next = v.slice(0, a - m.length) + v.slice(a, b) + v.slice(b + m.length)
          from = a - m.length
          to = b - m.length
        } else {
          next = v.slice(0, a) + m + v.slice(a, b) + m + v.slice(b)
          from = a + m.length
          to = b + m.length
        }
      }
      this.t.cells[r][c] = next
      this.$nextTick(() => {
        el.focus()
        el.setSelectionRange(from, to)
        this.grow(el)
      })
    },
    // move goes to the cell dr rows below (Enter)
    move(r, c, dr) {
      const to = Math.min(this.t.rows - 1, r + this.spanOf(r, c).rs * dr)
      const el = this.$el && document.querySelector(`[data-table-builder] [data-cell="${to},${c}"] textarea`)
      if (el) el.focus()
    },
    op(name) {
      const t = this.t
      const s = this.sel
      // the references of the formulas moved as the rows and columns
      const n = (a, b) => b - a + 1
      switch (name) {
        case 'rowAbove': this.rewrite('rows', s.r1, 1); break
        case 'rowBelow': this.rewrite('rows', s.r2 + 1, 1); break
        case 'rowRemove': this.rewrite('rows', s.r1, -Math.min(n(s.r1, s.r2), t.rows - 1)); break
        case 'colLeft': this.rewrite('cols', s.c1, 1); break
        case 'colRight': this.rewrite('cols', s.c2 + 1, 1); break
        case 'colRemove': this.rewrite('cols', s.c1, -Math.min(n(s.c1, s.c2), t.cols - 1)); break
      }
      switch (name) {
        case 'rowAbove': T.insertRow(t, s.r1); this.pick(s.r1, s.c1, s.r1, s.c2); break
        case 'rowBelow': T.insertRow(t, s.r2 + 1); this.pick(s.r2 + 1, s.c1, s.r2 + 1, s.c2); break
        case 'rowRemove':
          for (let r = s.r2; r >= s.r1 && t.rows > 1; r--) T.removeRow(t, r)
          this.pick(Math.min(s.r1, t.rows - 1), 0, Math.min(s.r1, t.rows - 1), 0)
          break
        case 'colLeft': T.insertCol(t, s.c1); this.pick(s.r1, s.c1, s.r2, s.c1); break
        case 'colRight': T.insertCol(t, s.c2 + 1); this.pick(s.r1, s.c2 + 1, s.r2, s.c2 + 1); break
        case 'colRemove':
          for (let c = s.c2; c >= s.c1 && t.cols > 1; c--) T.removeCol(t, c)
          this.pick(0, Math.min(s.c1, t.cols - 1), 0, Math.min(s.c1, t.cols - 1))
          break
        case 'merge': if (T.merge(t, s.r1, s.c1, s.r2, s.c2)) this.pick(s.r1, s.c1, s.r1, s.c1); break
        case 'unmerge':
          for (const m of t.merges.filter((m) => m.r >= s.r1 && m.r <= s.r2 && m.c >= s.c1 && m.c <= s.c2)) T.unmerge(t, m.r, m.c)
          break
      }
    },
    colStyle(c) {
      const w = this.t.widths[c]
      return w ? 'width:' + (/%$/.test(w) ? w : w + 'px') : ''
    },
    widthLabel: (w) => (/%$/.test(w) ? w : w + 'px'),
    // dataWidth is the width of the columns of the sheet (not of its numbers)
    dataWidth() {
      const sheet = this.$refs.sheet
      const nums = sheet && sheet.querySelector('th.htb-ref')
      return sheet ? sheet.offsetWidth - (nums ? nums.offsetWidth : 0) : 1
    },
    // startResize sizes the column c as the pointer goes: its width the
    // pixels, or the part of the sheet's (unit)
    startResize(e, c) {
      const th = e.target.closest('th')
      const x0 = e.clientX
      const w0 = th.offsetWidth
      const total = this.dataWidth()
      this.resizing = c
      const move = (ev) => {
        const w = Math.max(32, w0 + ev.clientX - x0)
        this.t.widths[c] = this.unit === '%' ? Math.max(1, Math.min(100, Math.round((w / total) * 100))) + '%' : String(Math.round(w))
      }
      const up = () => {
        this.resizing = null
        window.removeEventListener('mousemove', move)
        window.removeEventListener('mouseup', up)
      }
      window.addEventListener('mousemove', move)
      window.addEventListener('mouseup', up)
    },
    // setUnit makes the widths there are of unit: as they are drawn now
    setUnit(unit) {
      if (unit === this.unit) return
      const total = this.dataWidth()
      const ths = this.$refs.sheet ? this.$refs.sheet.querySelectorAll('th.htb-col') : []
      this.t.widths = this.t.widths.map((w, c) => {
        if (!w || !ths[c]) return w
        const px = ths[c].offsetWidth
        return unit === '%' ? Math.max(1, Math.round((px / total) * 100)) + '%' : String(px)
      })
      this.unit = unit
    },
    // follow scrolls the other side as from scrolled, side by side: the same
    // part of its height (one moved, not both by each other)
    follow(from) {
      if (this.mode !== 'split' || this.following === from) return
      const a = from === 'grid' ? this.$refs.grid : this.$refs.preview
      const b = from === 'grid' ? this.$refs.preview : this.$refs.grid
      if (!a || !b) return
      const max = a.scrollHeight - a.clientHeight
      this.following = from === 'grid' ? 'preview' : 'grid'
      b.scrollTop = max > 0 ? (a.scrollTop / max) * (b.scrollHeight - b.clientHeight) : 0
      requestAnimationFrame(() => { this.following = null })
    },
    // setMode shows the sheet, the preview, or both side by side
    setMode(m) {
      this.mode = m
      if (m !== 'sheet') this.schedule(0)
    },
    // schedule renders the table's text (the server's), after wait ms
    schedule(wait = 250) {
      clearTimeout(this.timer)
      this.timer = setTimeout(async () => {
        if (this.render) this.previewHTML = await this.render(T.toMarkdown(this.t))
      }, wait)
    },
    // setAlign places the content of the cells chosen across — of whole
    // columns, the columns' (GFM when it can) —; a, none: the default
    setAlign(a) {
      const s = this.sel
      for (let c = s.c1; c <= s.c2; c++) {
        if (this.columns) this.t.aligns[c] = a || ''
        for (let r = s.r1; r <= s.r2; r++) this.t.halign[r][c] = this.columns ? '' : a || ''
      }
    },
    // setVAlign places the content of the cells chosen up and down
    setVAlign(a) {
      const s = this.sel
      for (let r = s.r1; r <= s.r2; r++) for (let c = s.c1; c <= s.c2; c++) this.t.valign[r][c] = a || ''
    },
    // cellStyle is where the content of the cell goes in the sheet
    cellStyle(r, c) {
      const v = T.cellVAlign(this.t, r, c)
      return v ? { verticalAlign: v } : {}
    },
    // empty says no cell of the table has a text
    empty() { return this.t.cells.every((row) => row.every((c) => !String(c || '').trim())) },
    openPaste() {
      this.pasteText = ''
      this.pasteHTML = ''
      this.pasteMode = this.empty() ? 'replace' : 'at'
      this.pasting = true
    },
    // pasteArea keeps the HTML of a table copied (a spreadsheet's), its text
    // shown
    pasteArea(e) {
      const html = e.clipboardData && e.clipboardData.getData('text/html')
      if (html && /<table\b/i.test(html)) {
        e.preventDefault()
        this.pasteText = e.clipboardData.getData('text/plain')
        this.$nextTick(() => { this.pasteHTML = html })
      }
    },
    // readCSV reads the CSV file chosen
    readCSV(e) {
      const file = e.target.files && e.target.files[0]
      e.target.value = ''
      if (!file) return
      const reader = new FileReader()
      reader.onload = () => {
        this.pasteText = String(reader.result || '').replace(/^\uFEFF/, '')
        this.$nextTick(() => { this.pasteHTML = '' })
      }
      reader.readAsText(file)
    },
    // doPaste puts the table pasted in: the table's place (its layout kept),
    // or from the chosen cell
    doPaste() {
      const src = this.pasted
      if (!src) return
      if (this.pasteMode === 'replace') {
        const { fluid, position, header } = this.t
        this.t = T.normalize({ ...src, fluid, position, header })
        this.unit = 'px'
        this.pick(0, 0, 0, 0)
      } else {
        T.paste(this.t, src, this.sel.r1, this.sel.c1)
        this.pick(this.sel.r1, this.sel.c1, this.sel.r1 + src.rows - 1, this.sel.c1 + src.cols - 1)
      }
      this.pasting = false
      setTimeout(() => document.querySelectorAll('[data-table-grid] textarea').forEach((el) => this.grow(el)), 50)
    },
    // pasteCells spreads cells copied (a spreadsheet's: its HTML, or a text
    // of tabs) over the sheet from the cell (r, c); one cell's text, as text
    pasteCells(e, r, c) {
      const d = e.clipboardData
      if (!d) return
      const html = d.getData('text/html')
      const text = d.getData('text/plain')
      const table = html && /<table\b/i.test(html)
      if (!table && !text.includes('\t')) return
      const src = T.fromClipboard(table ? html : '', text, '\t')
      if (!src || src.rows * src.cols < 2) return
      e.preventDefault()
      T.paste(this.t, src, r, c)
      this.pick(r, c, r + src.rows - 1, c + src.cols - 1)
      setTimeout(() => document.querySelectorAll('[data-table-grid] textarea').forEach((el) => this.grow(el)), 50)
    },
    // apply gives done the text of the table
    async apply() {
      // the Sheet's values as its formulas are now
      if (this.isSheet && !this.t.pinned) await this.calc()
      this.finish(T.toMarkdown(this.t))
    },
    isFormula(r, c) { return T.isFormula(this.t.cells[r][c]) },
    // shown is the text of the box of the cell: a formula's value, its
    // formula while it is written
    shown(r, c) {
      const w = this.writing
      if (w && w.r === r && w.c === c) return this.t.cells[r][c]
      return T.valueAt(this.t, r, c)
    },
    // errorOf is why the formula of the cell failed ('' none): its reason,
    // else its error (#DIV/0!…)
    errorOf(r, c) {
      if (!this.isFormula(r, c)) return ''
      const v = (this.t.values[r] || [])[c] || ''
      return /^#[A-Z/0!?]+/.test(v) ? (this.errors[r + ',' + c] || v) : ''
    },
    // placeOf is where in the formula of the cell its error is, when known
    placeOf(r, c) { return this.places[r + ',' + c] || null },
    // whyOf is errorOf after its place
    whyOf(r, c) {
      const why = this.errorOf(r, c)
      const at = why && this.placeOf(r, c)
      return at ? (this.words.sheetAt || 'Line {line}, column {column}').replace('{line}', at.line).replace('{column}', at.column) + ': ' + why : why
    },
    // mountFx puts CodeMirror in el, the bar of the formula; null, takes it
    // out
    mountFx(el) {
      if (this.fx && (!el || this.fxEl !== el)) {
        this.fx.destroy()
        this.fx = null
      }
      this.fxEl = el
      if (!el || this.fx) return
      this.fx = formulaEditor(this.fxCM, el, {
        text: this.fxText, label: this.words.sheetStyle || 'Formulas',
        onChange: (v) => { this.fxText = v },
      })
      this.fx.mark(this.fxError)
      if (this.fxFocus) this.fx.focus()
      this.fxFocus = false
    },
    // setCell writes the text of the cell; a column of the header renamed
    // (no internal name) is renamed in the formulas
    setCell(r, c, v) {
      const t = this.t
      const old = t.cells[r][c]
      t.cells[r][c] = v
      if (t.header && r === 0 && !t.colNames[c] && old && old !== v && this.engine && T.hasFormulas(t)) {
        T.mapFormulas(t, (f) => this.engine.renameColumn(f, old.trim(), v.trim()))
      }
    },
    // renameInternal names the column c inside the formulas (its internal
    // name), the formulas renamed
    renameInternal(c, v) {
      const t = this.t
      const old = t.colNames[c] || (t.header ? (t.cells[0][c] || '').trim() : '')
      t.colNames[c] = v
      const now = v || (t.header ? (t.cells[0][c] || '').trim() : '')
      if (old && now && old !== now && this.engine) T.mapFormulas(t, (f) => this.engine.renameColumn(f, old, now))
    },
    // ensureEngine is the engine of the Sheet's style, loaded the first time
    // (the builder's loading on meanwhile); null, it failed (told)
    async ensureEngine() {
      const style = this.t.formulas === 'gad' ? 'gad' : 'sheet'
      if (this.engine && this.engineStyle === style) return this.engine
      this.sheetLoading = true
      this.sheetError = ''
      try {
        this.engine = await this.sheet(style)
        this.engineStyle = style
        return this.engine
      } catch (e) {
        this.sheetError = String((e && e.message) || e)
        return null
      } finally {
        this.sheetLoading = false
      }
    },
    scheduleCalc() {
      clearTimeout(this.calcTimer)
      if (!this.isSheet || this.t.pinned) return
      this.calcTimer = setTimeout(() => this.calc(), 120)
    },
    // calc calculates the Sheet: its values, why its formulas failed
    async calc() {
      clearTimeout(this.calcTimer)
      if (!this.isSheet) return
      const engine = await this.ensureEngine()
      if (!engine) return
      const t = this.t
      const res = engine.evaluate({ style: t.formulas, name: t.name, header: t.header, columns: t.colNames, cells: t.cells })
      if (res.error) {
        this.sheetError = res.error
        return
      }
      t.values = (res.values || []).map((row) => row.map((v) => v ?? ''))
      this.errors = res.errors || {}
      this.places = res.places || {}
    },
    // rewrite moves the references of the formulas for the rows or columns
    // put (count > 0) or taken out (count < 0) at at
    rewrite(axis, at, count) {
      if (!count || !T.hasFormulas(this.t)) return
      const move = (e) => T.mapFormulas(this.t, (f) => e.rewrite(f, axis, at, count))
      if (this.engine) move(this.engine)
      else this.ensureEngine().then((e) => e && move(e))
    },
    // pin fixes the Sheet's values (calculated now): never again calculated
    async pin() {
      await this.calc()
      this.t.pinned = true
    },
    // refresh calculates a fixed Sheet once more
    async refresh() {
      this.t.pinned = false
      await this.calc()
      this.t.pinned = true
    },
  },
}

export const TableBuilderPanel = panelOf(TableBuilderForm, { name: 'MdkitTableBuilderPanel', attrs: { 'data-table-panel': '' } })

export default dialogOf(TableBuilderForm, { name: 'MdkitTableBuilder', attrs: { 'data-table-builder': '' } })
