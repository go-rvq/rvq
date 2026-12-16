// mdkit-block-dialog: a formula or a diagram, written: a formula's LaTeX, in
// the line or on a line of its own, a diagram's Mermaid source; its preview
// as it is written (KaTeX, Mermaid: loaded from where the page's meta
// mdkit-vendor says); done given {text, block}, or null to take it out (one
// there). BlockForm is the content (open(kind, value, done)); BlockDialog,
// it in a dialog; BlockPanel, in a panel (shell.js).
import { wordsOf } from './config.js'
import { drawMath } from './math-tiptap.js'
import { drawInto } from './diagram-tiptap.js'
import { dialogOf, formMixin, panelOf } from './shell.js'

const sample = 'graph TD\n  A[Start] --> B{Ok?}\n  B -->|Yes| C[Done]\n  B -->|No| A'

export const BlockForm = {
  name: 'MdkitBlockForm',
  mixins: [formMixin],
  props: {
    words: { type: Object, default: () => wordsOf('blocks') },
  },
  data: () => ({ kind: 'math', text: '', block: false, there: false, invalid: false, timer: null }),
  computed: {
    title() {
      const w = this.words
      return this.kind === 'math' ? (w.formulaTitle || 'Formula (LaTeX)') : (w.diagramTitle || 'Diagram (Mermaid)')
    },
    guide() {
      return this.kind === 'math' ? 'https://katex.org/docs/supported.html' : 'https://mermaid.js.org/intro/syntax-reference.html'
    },
    // the window's: its title, its actions — Guide (the header), Remove (one
    // there), Cancel, Insert or Update
    panel() {
      const w = this.words
      return {
        title: this.title,
        icon: this.kind === 'math' ? 'mdi-sigma' : 'mdi-sitemap-outline',
        width: this.kind === 'math' ? 640 : 900,
        closeTitle: w.cancel || 'Cancel',
        actions: [
          { id: 'guide', at: 'header', title: w.guide || 'Guide', icon: 'mdi-book-open-variant', href: this.guide },
          ...(this.there ? [{ id: 'remove', at: 'start', title: w.remove || 'Remove', color: 'error',
            attrs: { 'data-block-remove': '' }, onClick: () => this.finish(null) }] : []),
          { id: 'cancel', title: w.cancel || 'Cancel', onClick: () => this.cancel() },
          { id: 'apply', primary: true, title: this.there ? (w.update || 'Update') : (w.insert || 'Insert'),
            disabled: !this.text.trim(), attrs: { 'data-block-apply': '' }, onClick: () => this.apply() },
        ],
      }
    },
  },
  watch: {
    text() { this.schedule() },
    block() { this.schedule() },
  },
  template: `
<div class="d-flex ga-4 flex-wrap" data-block-form>
  <div style="flex: 1 1 18rem; min-width: 0">
    <v-textarea v-model="text" :label="kind === 'math' ? (words.latex || 'LaTeX') : (words.source || 'Source (Mermaid)')"
      :rows="kind === 'math' ? 3 : 10" auto-grow autofocus variant="outlined" hide-details style="font-family: monospace"
      data-block-text></v-textarea>
    <v-btn-toggle v-if="kind === 'math'" v-model="block" mandatory density="compact" variant="outlined" class="mt-3" data-block-kind>
      <v-btn :value="false" size="small">{{ words.inline || 'In the line' }}</v-btn>
      <v-btn :value="true" size="small">{{ words.block || 'On a line of its own' }}</v-btn>
    </v-btn-toggle>
  </div>
  <div style="flex: 1 1 18rem; min-width: 0">
    <div class="text-caption text-medium-emphasis">{{ words.preview || 'Preview' }}</div>
    <div ref="preview" class="pa-3 border rounded" :class="kind === 'diagram' || block ? 'text-center' : ''"
      style="min-height: 4rem; overflow: auto" data-block-preview></div>
    <div v-if="invalid" class="text-caption text-error mt-1" data-block-invalid>{{ words.invalid || 'It does not draw: check the source.' }}</div>
  </div>
</div>`,
  methods: {
    // open fills the form of kind (math, diagram) with value — {text, block,
    // there: one in the text} —, done given what is written
    open(kind, value, done) {
      this.kind = kind
      this.text = (value && value.text) || (kind === 'diagram' ? sample : '')
      this.block = !!(value && value.block)
      this.there = !!(value && value.there)
      this.done = done
      this.invalid = false
      this.formOpen = true
      this.schedule(0)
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
        this.invalid = this.kind === 'math' ? !(await drawMath(el, this.text, this.block)) : !(await drawInto(el, this.text))
      }, wait)
    },
  },
}

export const BlockPanel = panelOf(BlockForm, { name: 'MdkitBlockPanel', attrs: { 'data-block-panel': '' } })

export default dialogOf(BlockForm, { name: 'MdkitBlockDialog', attrs: { 'data-block-dialog': '' } })
