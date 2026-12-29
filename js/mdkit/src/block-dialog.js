// mdkit-block-dialog: a formula or a diagram, written: a formula's LaTeX, in
// the line or on a line of its own, a diagram's Mermaid source; its preview
// as it is written (KaTeX, Mermaid: loaded from where the page's meta
// mdkit-vendor says); done given {text, block}, or null to take it out (one
// there). BlockForm is the content (open(kind, value, done)); BlockDialog,
// it in a dialog; BlockPanel, in a panel (shell.js).
//
// A formula has its palette (go-rvq/rvq#37, step 7; math-palette.js): tabs of
// buttons, each its symbol drawn by KaTeX and its name in its tooltip, that
// put a template at the cursor of the LaTeX — its gaps \square, the cursor at
// the first, Tab and Shift+Tab between them, a selection wrapped into the
// first —; a search by name; the recent ones (the browser's); the gaps left
// told by the preview; the help of the tab (its buttons: symbol, LaTeX, name,
// an example with Use, which puts it in the LaTeX) and the guide of the
// formulas (config formulasHelp).
//
// A formula that does not draw says why (go-rvq/rvq#43; math-errors.js) by
// its preview, in the page's language: a click chooses its place in the
// LaTeX; a command not known, the one meant put in its place.
//
// Expanded (⤢: the dialog over the page; a panel, over the page or the
// host's own: its panel's expand), the LaTeX is written in CodeMirror
// (codemirror/math-editor.js; loaded then, and only then — not there, the
// box stays), the same text and selection both ways, the error marked at its
// place; the palette shows every tab at once, below the LaTeX and a preview
// larger.
import { config, wordsOf } from './config.js'
import { load } from './blocks.js'
import * as P from './math-palette.js'
import { explain } from './math-errors.js'
import { readMath } from './math-tiptap.js'
import { mathEditor } from './codemirror/math-editor.js'
import { drawInto } from './diagram-tiptap.js'
import { dialogOf, formMixin, panelOf } from './shell.js'

// recentKey keeps the recent buttons of the palette in the browser
const recentKey = 'mdkit.math.recent'
function readRecent() {
  try { return JSON.parse(localStorage.getItem(recentKey) || '[]') || [] } catch (e) { return [] }
}
function keepRecent(v) {
  try { localStorage.setItem(recentKey, JSON.stringify(v)) } catch (e) { /* not kept */ }
}

// paletteStyle is the palette's look, once for the page
function paletteStyle() {
  if (typeof document === 'undefined' || document.getElementById('mdkit-palette-style')) return
  const st = document.createElement('style')
  st.id = 'mdkit-palette-style'
  st.textContent = '.mdkit-pal-btn{min-width:2.5rem!important;padding:.15rem .4rem!important;height:auto!important;min-height:1.75rem}' +
    '.mdkit-pal-sym{font-size:.95em;pointer-events:none}' +
    '.mdkit-pal-help{max-height:16rem;overflow:auto}' +
    '.mdkit-pal-table{border-collapse:collapse;font-size:.8125rem;width:100%}' +
    '.mdkit-pal-table td{padding:.2rem .4rem;border-bottom:1px solid #eee;vertical-align:middle}' +
    '.mdkit-pal-table code{font-size:.75rem;white-space:nowrap}' +
    '.mdkit-block-wide{display:grid;gap:1rem;grid-template-columns:repeat(auto-fit,minmax(min(100%,max(22rem,50% - 1rem)),1fr));align-items:start}' +
    '.mdkit-block-wide .mdkit-block-source{order:1}.mdkit-block-wide .mdkit-block-preview{order:2}' +
    '.mdkit-block-wide .mdkit-palette{order:3;grid-column:1/-1}' +
    '.mdkit-pal-groups{display:grid;gap:.75rem 1.25rem;grid-template-columns:repeat(auto-fill,minmax(min(100%,15rem),1fr))}' +
    '.mdkit-latex-cm .cm-editor{border:1px solid rgba(127,127,127,.45);border-radius:4px;font-size:.9375rem}' +
    '.mdkit-latex-cm .cm-editor.cm-focused{outline:2px solid rgb(var(--v-theme-primary,25,118,210));outline-offset:-1px}' +
    // what is written in is as tall as its box: a click under the last line
    // is of it too (a 100% of the scroller's min-height is none)
    '.mdkit-latex-cm .cm-scroller,.mdkit-latex-cm .cm-content{min-height:12rem}' +
    '.mdkit-latex-cm .cm-scroller{max-height:45vh;overflow:auto}' +
    '.mdkit-latex-cm .cm-gutters{background:transparent;border-right:1px solid rgba(127,127,127,.25)}' +
    '.mdkit-gap{padding:0 .1em;color:rgb(var(--v-theme-primary,25,118,210))}'
  document.head.append(st)
}

const sample = 'graph TD\n  A[Start] --> B{Ok?}\n  B -->|Yes| C[Done]\n  B -->|No| A'

export const BlockForm = {
  name: 'MdkitBlockForm',
  mixins: [formMixin],
  props: {
    words: { type: Object, default: () => wordsOf('blocks') },
  },
  data: () => ({ kind: 'math', text: '', block: false, there: false, invalid: false, error: null, timer: null,
    tab: 'basic', q: '', recent: [], helpOpen: false, expanded: false, cmOn: false }),
  // cm is the CodeMirror of the LaTeX, expanded (not Vue's: not reactive)
  created() { this.cm = null },
  beforeUnmount() { this.dropEditor() },
  computed: {
    title() {
      const w = this.words
      return this.kind === 'math' ? (w.formulaTitle || 'Formula (LaTeX)') : (w.diagramTitle || 'Diagram (Mermaid)')
    },
    guide() {
      if (this.kind === 'math') return config.formulasHelp || 'https://katex.org/docs/supported.html'
      return 'https://mermaid.js.org/intro/syntax-reference.html'
    },
    // the palette: its tabs, the buttons shown (the search's, else the tab's),
    // the recent ones, the names in the page's language
    pt() { return /^pt/i.test(this.words.lang || (typeof document !== 'undefined' && document.documentElement.lang) || 'pt') },
    tabs() { return P.tabs.map((t) => ({ key: t.key, title: this.pt ? t.pt : t.en })) },
    searching() { return !!(this.q || '').trim() },
    // the groups of buttons shown: the search's, the tab's or — expanded —
    // every tab's, with its name
    groups() {
      if (this.searching) return [{ key: 'search', buttons: P.search(this.q) }]
      const of = (key) => P.buttons.filter((x) => x.tab === key)
      if (this.expanded) return this.tabs.map((t) => ({ ...t, buttons: of(t.key) }))
      return [{ key: this.tab, buttons: of(this.tab) }]
    },
    recentButtons() {
      return this.recent.map((tpl) => P.buttons.find((x) => x.tpl === tpl)).filter((x) => x)
    },
    // the buttons of the tab with what the help says of them
    helpButtons() { return this.expanded ? P.buttons : P.buttons.filter((x) => x.tab === this.tab) },
    gapsLeft() { return this.kind === 'math' ? P.gaps(this.text) : 0 },
    // the window's: its title, its actions — Guide (the header), Remove (one
    // there), Cancel, Insert or Update
    panel() {
      const w = this.words
      return {
        title: this.title,
        icon: this.kind === 'math' ? 'mdi-sigma' : 'mdi-sitemap-outline',
        width: this.kind === 'math' ? 640 : 900,
        fullscreen: this.expanded,
        expand: (on) => this.setExpanded(on),
        closeTitle: w.cancel || 'Cancel',
        actions: [
          { id: 'guide', at: 'header', title: w.guide || 'Guide', icon: 'mdi-book-open-variant', href: this.guide },
          { id: 'expand', at: 'header', iconOnly: true, icon: this.expanded ? 'mdi-arrow-collapse' : 'mdi-arrow-expand',
            title: this.expanded ? (w.shrink || 'Back to its size') : (w.expand || 'Expand to the whole screen'),
            attrs: { 'data-block-expand': '' }, onClick: () => this.setExpanded(!this.expanded) },
          ...(this.there ? [{ id: 'remove', at: 'start', title: w.remove || 'Remove', icon: 'mdi-delete-outline', color: 'error',
            attrs: { 'data-block-remove': '' }, onClick: () => this.finish(null) }] : []),
          { id: 'cancel', title: w.cancel || 'Cancel', onClick: () => this.cancel() },
          { id: 'apply', primary: true, title: this.there ? (w.update || 'Update') : (w.insert || 'Insert'),
            disabled: !this.text.trim(), attrs: { 'data-block-apply': '' }, onClick: () => this.apply() },
        ],
      }
    },
  },
  watch: {
    // written: the error told no longer at its place
    text(v) {
      this.error = null
      if (this.cm) this.cm.setText(v)
      this.schedule()
    },
    error(v) { if (this.cm) this.cm.mark(v) },
    // closed: back to its size, no CodeMirror kept
    formOpen(v) { if (!v) this.setExpanded(false) },
    block() { this.schedule() },
    // the symbols of the palette drawn, as they are shown
    groups() { this.drawSymbols() },
    helpOpen() { this.drawSymbols() },
    tab() { this.drawSymbols() },
    recent() { this.drawSymbols() },
  },
  template: `
<div :class="expanded ? 'mdkit-block-wide' : 'd-flex ga-4 flex-wrap'" data-block-form :data-block-expanded="expanded || undefined">
  <div :style="expanded ? 'display: contents' : 'flex: 1 1 18rem; min-width: 0'">
    <div v-if="kind === 'math'" class="mdkit-palette mb-2" data-math-palette>
      <div v-if="!expanded" class="d-flex align-center ga-2 flex-wrap mb-1">
        <v-chip-group v-model="tab" mandatory selected-class="text-primary" column class="flex-grow-1" data-math-tabs>
          <v-chip v-for="t in tabs" :key="t.key" :value="t.key" size="small" variant="outlined" :data-math-tab="t.key">{{ t.title }}</v-chip>
        </v-chip-group>
      </div>
      <div class="d-flex align-center ga-2 mb-1">
        <v-text-field v-model="q" :placeholder="words.paletteSearch || 'Search: root, sum, greater…'" prepend-inner-icon="mdi-magnify"
          density="compact" variant="outlined" hide-details clearable data-math-search></v-text-field>
        <v-btn icon="mdi-help-circle-outline" size="small" variant="text" :active="helpOpen" :title="words.paletteHelp || 'Help of this tab'"
          data-math-help @click="helpOpen = !helpOpen"></v-btn>
      </div>
      <div v-if="expanded && recentButtons.length && !searching" class="d-flex flex-wrap align-center ga-1 mb-2" data-math-recent>
        <span class="text-caption text-medium-emphasis me-1">{{ words.paletteRecent || 'Recent' }}</span>
        <v-btn v-for="x in recentButtons" :key="'r' + x.tpl" size="x-small" variant="text" class="mdkit-pal-btn text-none" :title="pt ? x.pt : x.en"
          @mousedown.prevent @click="put(x)"><span class="mdkit-pal-sym" :data-pal-latex="x.label">{{ x.label }}</span></v-btn>
      </div>
      <div :class="{ 'mdkit-pal-groups': expanded && !searching }" data-math-buttons>
        <section v-for="g in groups" :key="g.key" :data-math-group="g.key">
          <div v-if="g.title" class="text-caption text-medium-emphasis mb-1">{{ g.title }}</div>
          <div class="d-flex flex-wrap ga-1">
            <v-btn v-for="x in g.buttons" :key="x.tab + x.tpl" size="small" variant="tonal" class="mdkit-pal-btn text-none" :title="pt ? x.pt : x.en"
              :data-math-button="x.tpl" @mousedown.prevent @click="put(x)"><span class="mdkit-pal-sym" :data-pal-latex="x.label">{{ x.label }}</span></v-btn>
          </div>
        </section>
      </div>
      <div v-if="!expanded && recentButtons.length && !searching" class="d-flex flex-wrap align-center ga-1 mt-1" data-math-recent>
        <span class="text-caption text-medium-emphasis me-1">{{ words.paletteRecent || 'Recent' }}</span>
        <v-btn v-for="x in recentButtons" :key="'r' + x.tpl" size="x-small" variant="text" class="mdkit-pal-btn text-none" :title="pt ? x.pt : x.en"
          @mousedown.prevent @click="put(x)"><span class="mdkit-pal-sym" :data-pal-latex="x.label">{{ x.label }}</span></v-btn>
      </div>
      <div v-if="helpOpen" class="mdkit-pal-help border rounded pa-2 mt-2" data-math-help-box>
        <table class="mdkit-pal-table">
          <tr v-for="x in helpButtons" :key="'h' + x.tpl" :data-math-help-row="x.tpl">
            <td><span class="mdkit-pal-sym" :data-pal-latex="x.label">{{ x.label }}</span></td>
            <td><code>{{ x.tpl }}</code></td>
            <td>{{ pt ? x.pt : x.en }}</td>
            <td><template v-if="x.ex"><span class="mdkit-pal-sym" :data-pal-latex="x.ex">{{ x.ex }}</span>
              <v-btn size="x-small" variant="text" color="primary" class="ms-1" data-math-use @click="use(x.ex)">{{ words.paletteUse || 'Use' }}</v-btn></template></td>
          </tr>
        </table>
        <a v-if="guide" :href="guide" target="_blank" rel="noopener" class="text-caption" data-math-guide>{{ words.paletteGuide || 'The whole guide of the formulas' }}</a>
      </div>
    </div>
    <div style="min-width: 0" class="mdkit-block-source">
      <div v-if="cmOn" ref="cmHost" class="mdkit-latex-cm" data-block-cm></div>
      <v-textarea v-else ref="latex" v-model="text" :label="kind === 'math' ? (words.latex || 'LaTeX') : (words.source || 'Source (Mermaid)')"
        :rows="kind === 'math' ? 3 : 10" auto-grow autofocus variant="outlined" hide-details style="font-family: monospace"
        @keydown.tab="jump($event, 1)" @keydown.shift.tab="jump($event, -1)"
        data-block-text></v-textarea>
      <v-btn-toggle v-if="kind === 'math'" v-model="block" mandatory density="compact" variant="outlined" class="mt-3" data-block-kind>
        <v-btn :value="false" size="small">{{ words.inline || 'In the line' }}</v-btn>
        <v-btn :value="true" size="small">{{ words.block || 'On a line of its own' }}</v-btn>
      </v-btn-toggle>
    </div>
  </div>
  <div style="flex: 1 1 18rem; min-width: 0" class="mdkit-block-preview">
    <div class="text-caption text-medium-emphasis">{{ words.preview || 'Preview' }}</div>
    <div ref="preview" class="pa-3 border rounded" :class="kind === 'diagram' || block ? 'text-center' : ''"
      :style="'overflow: auto; min-height: ' + (expanded ? '12rem; font-size: 1.35em' : '4rem')" data-block-preview></div>
    <div v-if="gapsLeft" class="text-caption text-warning mt-1" data-math-gaps>{{ (words.paletteGaps || '{n} gap(s) to fill').replace('{n}', gapsLeft) }}</div>
    <div v-if="error" class="d-flex align-center flex-wrap ga-1 text-body-2 text-error mt-1" role="status" data-block-error>
      <span :style="error.from === null ? '' : 'cursor: pointer'" :title="error.from === null ? undefined : (words.errorShow || 'Show it in the LaTeX')"
        data-block-error-message @click="showError">{{ error.message }}</span>
      <v-btn v-if="error.suggestion" size="x-small" variant="tonal" color="primary" class="text-none" @click="useSuggestion"
        data-block-error-fix>{{ (words.errorUse || 'Use {x}').replace('{x}', () => error.suggestion) }}</v-btn>
    </div>
    <div v-if="invalid" class="text-caption text-error mt-1" data-block-invalid>{{ words.invalid || 'It does not draw: check the source.' }}</div>
  </div>
</div>`,
  methods: {
    // open fills the form of kind (math, diagram) with value — {text, block,
    // there: one in the text} —, done given what is written
    open(kind, value, done) {
      this.kind = kind
      this.setExpanded(false)
      this.text = (value && value.text) || (kind === 'diagram' ? sample : '')
      this.block = !!(value && value.block)
      this.there = !!(value && value.there)
      this.done = done
      this.invalid = false
      this.error = null
      this.formOpen = true
      this.recent = readRecent()
      this.q = ''
      this.schedule(0)
      paletteStyle()
      if (kind === 'math') this.drawSymbols()
    },
    // latexEl is the box of the LaTeX (not expanded)
    latexEl() {
      const c = this.$refs.latex
      return (c && c.$el && c.$el.querySelector('textarea')) || null
    },
    // latexSel is what is selected in the LaTeX, in CodeMirror or in its
    // box; select selects in it, the focus there
    latexSel() {
      if (this.cm) return this.cm.selection()
      const el = this.latexEl()
      return el ? { from: el.selectionStart, to: el.selectionEnd } : { from: this.text.length, to: this.text.length }
    },
    select(from, to = from) {
      if (this.cm) return this.cm.select(from, to)
      const el = this.latexEl()
      if (!el) return
      el.focus()
      el.setSelectionRange(from, to)
    },
    // setExpanded expands the form, or takes it back: a formula's LaTeX to
    // CodeMirror (loaded now; not loaded, its box stays) and back to its box,
    // what is selected kept
    async setExpanded(on) {
      if (on === this.expanded) return
      if (this.kind !== 'math') {
        // the focus back in the source, out of the button
        const { from, to } = this.latexSel()
        this.expanded = on
        await this.$nextTick()
        if (this.formOpen) this.select(from, to)
        return
      }
      this.expanded = on
      if (!on) {
        if (!this.cm) return
        const sel = this.latexSel()
        this.dropEditor()
        await this.$nextTick()
        if (this.formOpen) this.select(sel.from, sel.to)
        return
      }
      let CM
      try {
        CM = await load('codemirror', 'RvqCodeMirror')
      } catch (e) {
        return
      }
      // closed, or taken back, while it loaded
      if (!this.expanded || !this.formOpen || this.cm || !CM.setDiagnostics) return
      const sel = this.latexSel()
      this.cmOn = true
      await this.$nextTick()
      if (!this.$refs.cmHost || !this.cmOn || this.cm) return
      this.cm = mathEditor(CM, this.$refs.cmHost, {
        text: this.text, ...sel, label: this.words.latex || 'LaTeX',
        onChange: (t) => { this.text = t }, onApply: () => this.apply(),
      })
      this.cm.mark(this.error)
      this.cm.view.focus()
    },
    dropEditor() {
      if (this.cm) this.cm.destroy()
      this.cm = null
      this.cmOn = false
    },
    // put puts the button's template at the cursor of the LaTeX (the
    // selection into its first gap), the cursor at its first gap; kept among
    // the recent ones
    put(x) {
      const { from, to } = this.latexSel()
      const r = P.insert(this.text, from, to, x.tpl)
      this.text = r.text
      this.recent = [x.tpl, ...this.recent.filter((t) => t !== x.tpl)].slice(0, 8)
      keepRecent(this.recent)
      this.$nextTick(() => this.select(r.from, r.to))
    },
    // use puts an example of the help in the LaTeX, in place of what is there
    use(ex) {
      this.text = ex
      this.$nextTick(() => this.select(ex.length))
    },
    // jump goes to the next gap (dir 1) or the one before (-1) — Tab, Shift+Tab
    // —; none there, Tab as it is
    jump(e, dir) {
      if (this.kind !== 'math' || (dir === 1 && e.shiftKey)) return
      const el = this.latexEl()
      if (!el) return
      const g = dir > 0 ? P.nextGap(this.text, el.selectionEnd) : P.prevGap(this.text, el.selectionStart)
      if (!g) return
      e.preventDefault()
      el.setSelectionRange(g[0], g[1])
    },
    // showError chooses the piece of the LaTeX in error
    showError() {
      if (this.error && this.error.from !== null) this.select(this.error.from, this.error.to)
    },
    // useSuggestion puts the command meant in the place of the one not known
    useSuggestion() {
      const { from, to, suggestion } = this.error
      this.text = this.text.slice(0, from) + suggestion + this.text.slice(to)
      this.error = null
      const at = from + suggestion.length
      this.$nextTick(() => this.select(at))
    },
    // drawSymbols draws the symbols of the palette not drawn yet (KaTeX)
    drawSymbols() {
      this.$nextTick(async () => {
        const els = [...(this.$el && this.$el.querySelectorAll ? this.$el.querySelectorAll('[data-pal-latex]:not([data-drawn])') : [])]
        if (!els.length) return
        let katex
        try {
          load('katex-css', '').catch(() => {})
          katex = await load('katex', 'katex')
        } catch (e) {
          return
        }
        for (const el of els) {
          try {
            katex.render(el.getAttribute('data-pal-latex'), el, { throwOnError: false })
            el.setAttribute('data-drawn', '')
          } catch (e) { /* its text */ }
        }
      })
    },
    apply() {
      const text = this.text.trim()
      if (text) this.finish({ text, block: this.block })
    },
    // schedule draws the preview, a moment after the last key
    schedule(wait = 300) {
      clearTimeout(this.timer)
      this.timer = setTimeout(async () => {
        const el = this.$refs.preview
        if (!this.formOpen || !el) return
        if (this.kind !== 'math') {
          this.error = null
          this.invalid = !(await drawInto(el, this.text))
          return
        }
        const { text } = this
        const { ok, error } = await readMath(el, text, this.block)
        // written over meanwhile: the next preview tells
        if (text !== this.text) return
        this.invalid = !ok
        this.error = error && text.trim() ? explain(error, text, this.pt ? 'pt' : 'en') : null
      }, wait)
    },
  },
}

export const BlockPanel = panelOf(BlockForm, { name: 'MdkitBlockPanel', attrs: { 'data-block-panel': '' } })

export default dialogOf(BlockForm, { name: 'MdkitBlockDialog', attrs: { 'data-block-dialog': '' } })
