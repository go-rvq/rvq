// mdkit-data-picker: the panel Dados (go-rvq/rvq#38) — DataPickerForm, the
// content (open(done)); DataPicker, it in a dialog; DataPickerPanel, in a
// panel —: the Sheets and the charts of the context of the text (its
// record's: a publication's and the globals; the application's groups, its
// scopes), found as one types, each its card (its thumbnail, its title, its
// summary); a scope's New Sheet / New chart open where they are made. Chosen,
// its reference ({kind, ref}) given to done.
import { wordsOf } from './config.js'
import { DEBOUNCE } from './link-search.js'
import { dataMeta, searchData, sheetFromTable, thumbSrcOk } from './data-refs.js'
import { dialogOf, formMixin, panelOf } from './shell.js'

export const DataPickerForm = {
  name: 'MdkitDataPickerForm',
  mixins: [formMixin],
  props: {
    // the words: by default the page's (config wordsOf)
    words: { type: Object, default: () => wordsOf('data') },
    // context: the context of the data of the text (its editor's)
    context: { type: String, default: '' },
    // search: (context, q, kind) → {scopes, items}; by default the page's meta's
    search: { type: Function, default: null },
    // table: the table under the editor's cursor ({text}: Markdown, the
    // table builder's): offered to be made a Sheet ("Transformar em Sheet"); its
    // reference given to done with made: true
    table: { type: Object, default: null },
  },
  data: () => ({ dataOn: true, q: '', kind: '', scopes: [], items: [], loading: false, searched: false, timer: null, seq: 0, mkScope: '', mkName: '', mkTitle: '', mkError: '', making: false }),
  computed: {
    // groups are the items by scope, in the order of the scopes (a scope
    // with none still shown: its New buttons)
    groups() {
      const by = new Map(this.scopes.map((s) => [s.key, { scope: s, items: [] }]))
      for (const it of this.items) {
        const key = String(it.ref || '').split(':')[0]
        if (!by.has(key)) by.set(key, { scope: { key, title: key }, items: [] })
        by.get(key).items.push(it)
      }
      return [...by.values()]
    },
    panel() {
      const w = this.words
      return { title: w.title || 'Data', icon: 'mdi-database-outline', width: 680, closeTitle: w.cancel || 'Cancel',
        actions: [{ id: 'cancel', title: w.cancel || 'Cancel', onClick: () => this.cancel() }] }
    },
    // makeScopes are the scopes where a Sheet may be made (a table made one)
    makeScopes() { return this.scopes.filter((s) => s.newSheet).map((s) => ({ value: s.key, title: s.title })) },
    kinds() {
      const w = this.words
      return [{ value: '', title: w.all || 'All' }, { value: 'sheet', title: w.sheets || 'Sheets' }, { value: 'chart', title: w.charts || 'Charts' }]
    },
  },
  template: `
<div data-data-picker-form>
  <v-card v-if="table && makeScopes.length" variant="tonal" color="primary" class="mb-3 pa-3" data-data-make>
    <div class="text-subtitle-2 mb-2 d-flex align-center ga-1"><v-icon icon="mdi-table-arrow-right" size="small"></v-icon>{{ words.make || 'Make the table a Sheet' }}</div>
    <div class="d-flex flex-wrap ga-2">
      <v-select v-model="mkScope" :items="makeScopes" density="compact" variant="outlined" hide-details style="max-width: 14rem"
        :label="words.scope || 'Where'" data-data-make-scope></v-select>
      <v-text-field v-model="mkName" density="compact" variant="outlined" hide-details style="max-width: 12rem"
        :label="words.name || 'Name'" placeholder="vendas-2025" data-data-make-name></v-text-field>
      <v-text-field v-model="mkTitle" density="compact" variant="outlined" hide-details style="min-width: 12rem"
        :label="words.caption || 'Title'" data-data-make-title></v-text-field>
      <v-btn color="primary" variant="flat" :loading="making" :disabled="!mkScope || !mkName" class="text-none" @click="make"
        data-data-make-go>{{ words.makeGo || 'Make' }}</v-btn>
    </div>
    <div v-if="mkError" class="text-caption text-error mt-1" data-data-make-error>{{ mkError }}</div>
    <div class="text-caption text-medium-emphasis mt-1">{{ words.makeHint || 'The table leaves the text: its reference in its place.' }}</div>
  </v-card>
  <v-text-field v-model="q" autofocus density="compact" variant="outlined" hide-details clearable
    prepend-inner-icon="mdi-magnify" :loading="loading" :placeholder="words.search || 'Search the Sheets and the charts'"
    @update:model-value="later()" @keydown.enter.prevent="enter" data-data-q></v-text-field>
  <v-chip-group v-model="kind" mandatory class="mt-1" @update:model-value="run()" data-data-kinds>
    <v-chip v-for="k in kinds" :key="k.value" :value="k.value" size="small" filter variant="outlined" :data-data-kind="k.value">{{ k.title }}</v-chip>
  </v-chip-group>
  <div v-for="g in groups" :key="g.scope.key" class="mt-2" :data-data-scope="g.scope.key">
    <div class="d-flex align-center ga-1">
      <span class="text-subtitle-2">{{ g.scope.title }}</span>
      <v-spacer></v-spacer>
      <v-btn v-if="g.scope.newSheet" :href="g.scope.newSheet" target="_blank" rel="noopener" size="x-small" variant="text"
        prepend-icon="mdi-table-plus" class="text-none" data-data-new="sheet">{{ words.newSheet || 'New Sheet' }}</v-btn>
      <v-btn v-if="g.scope.newChart" :href="g.scope.newChart" target="_blank" rel="noopener" size="x-small" variant="text"
        prepend-icon="mdi-chart-box-plus-outline" class="text-none" data-data-new="chart">{{ words.newChart || 'New chart' }}</v-btn>
    </div>
    <v-list v-if="g.items.length" density="compact" class="py-0">
      <v-list-item v-for="it in g.items" :key="it.kind + ':' + it.ref" :disabled="!!it.error" @click="pick(it)"
        :data-data-item="it.kind + ':' + it.ref">
        <template #prepend>
          <div class="mr-3 d-flex align-center justify-center" style="width: 64px; height: 44px; overflow: hidden; background: rgba(128,128,128,.08); border-radius: 4px">
            <img v-if="svgOf(it)" :src="svgOf(it)" alt="" style="max-width: 100%; max-height: 100%">
            <table v-else-if="it.thumbGrid && it.thumbGrid.rows && it.thumbGrid.rows.length" style="font-size: 7px; border-collapse: collapse; line-height: 1">
              <tr v-for="(row, i) in it.thumbGrid.rows.slice(0, 4)" :key="i">
                <td v-for="(c, j) in row.slice(0, 3)" :key="j" style="border: 1px solid rgba(128,128,128,.3); padding: 0 2px; max-width: 20px; overflow: hidden; white-space: nowrap">{{ c }}</td>
              </tr>
            </table>
            <v-icon v-else :icon="it.kind === 'chart' ? 'mdi-chart-bar' : 'mdi-table'" color="primary"></v-icon>
          </div>
        </template>
        <v-list-item-title>{{ it.title || it.ref }}</v-list-item-title>
        <v-list-item-subtitle>{{ it.error || it.summary || (it.kind === 'chart' ? (words.chart || 'Chart') : (words.sheet || 'Sheet')) }}</v-list-item-subtitle>
        <template #append>
          <v-btn v-if="it.href" :href="it.href" target="_blank" rel="noopener" icon="mdi-open-in-new" size="x-small" variant="text"
            :title="words.open || 'Open'" @click.stop></v-btn>
        </template>
      </v-list-item>
    </v-list>
    <div v-else-if="searched && !loading" class="text-caption text-medium-emphasis">{{ words.none || 'Nothing found.' }}</div>
  </div>
  <div v-if="!dataOn" class="text-body-2 text-medium-emphasis mt-3" data-data-off>{{ words.off || 'This page has no data.' }}</div>
  <div class="text-caption text-medium-emphasis mt-3">{{ words.hint || 'In the editor, a card; where the text is read, the Sheet or the chart drawn.' }}</div>
</div>`,
  created() {
    this.dataOn = !!(this.search || dataMeta())
  },
  methods: {
    // open shows the picker, done given the reference chosen
    open(done) {
      this.done = done
      this.formOpen = true
      this.q = ''
      this.mkName = ''
      this.mkTitle = ''
      this.mkError = ''
      this.run()
    },
    // make makes the table a Sheet of the scope chosen: its reference given
    async make() {
      this.making = true
      this.mkError = ''
      const out = await sheetFromTable(this.context, { scope: this.mkScope, name: this.mkName.trim(), title: this.mkTitle.trim(),
        table: this.table.text })
      this.making = false
      if (!out.item) {
        this.mkError = out.error || 'not made'
        return
      }
      this.finish({ kind: 'sheet', ref: out.item.ref, made: true })
    },
    later() {
      clearTimeout(this.timer)
      this.timer = setTimeout(() => this.run(), DEBOUNCE)
    },
    // run asks the items of q and the kind (the last answer asked kept)
    async run() {
      clearTimeout(this.timer)
      const seq = ++this.seq
      this.loading = true
      const find = this.search || ((ctx, q, kind) => searchData(ctx, q, kind))
      let out = { scopes: [], items: [] }
      try {
        out = (await find(this.context, (this.q || '').trim(), this.kind || '')) || out
      } catch (e) {
        out = { scopes: [], items: [] }
      }
      if (seq !== this.seq) return
      this.scopes = out.scopes || []
      this.items = out.items || []
      if (!this.mkScope && this.makeScopes.length) this.mkScope = this.makeScopes[0].value
      this.loading = false
      this.searched = true
    },
    // svgOf is the thumbnail of a chart (an address of the site); '', none
    svgOf(it) {
      const s = String(it.thumbSVG || '')
      return thumbSrcOk(s) ? s : ''
    },
    // enter takes the first item
    enter() {
      const first = this.items.find((it) => !it.error)
      if (first) this.pick(first)
    },
    pick(it) {
      if (it.error) return
      this.finish({ kind: it.kind, ref: it.ref })
    },
  },
}

export const DataPickerPanel = panelOf(DataPickerForm, { name: 'MdkitDataPickerPanel', attrs: { 'data-data-panel': '' } })

export default dialogOf(DataPickerForm, { name: 'MdkitDataPicker', attrs: { 'data-data-picker': '' } })
