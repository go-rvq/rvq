<script lang="ts">
// The form of a citation of vx-tiptap-editor (go-rvq/rvq#37: a form of
// mdkit's shape — open(attrs, pos, done), its `panel` —, drawn in the
// panel of the editor's host or in its dialog): the reference (one of the
// editor's citations), the locator (p. 23), what comes before and after;
// done given {attrs} (Insert, Update) or {remove: true}.
//
// Its tabs (go-rvq/rvq#31): Referência, and the sources of the application
// (the editor's citationSources: another publication, a cross-reference…):
// each asks its event (url, event) for the items of a search at a path —
// one chosen (its key), or opened (its next level: a publication › a
// division › a revision) —; the one clicked opens on the tab of its key.
import type {Editor} from '@tiptap/vue-3'
import {computed, defineComponent, ref, watch, type PropType} from 'vue'
import {formMixin} from '@rvq/mdkit'
import {useI18n} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import {citationLabel, citationText, type CitationAttrs, type CitationSource} from '../plugins/citations'

interface Item { key?: string, title: string, subtitle?: string, next?: string, icon?: string }

export default defineComponent({
  name: 'VXTipTapCitationForm',
  mixins: [formMixin],
  props: {
    editor: {type: Object as PropType<Editor>, required: true}
  },
  setup(props) {
    const {t} = useI18n()
    const words = mdkitWords(t).blocks
    const key = ref('')
    const locator = ref('')
    const prefix = ref('')
    const suffix = ref('')
    const intext = ref(false)
    const pos = ref<number | null>(null)
    const tab = ref('ref')

    const storage = computed(() => (props.editor.storage as any).citations)
    // the references to choose: their key and title
    const items = computed(() => (storage.value?.items || []).map((it: any) => ({
      title: it.key + ' — ' + (it.title || ''), value: it.key
    })))
    const sources = computed<CitationSource[]>(() => storage.value?.sources || [])

    // the source's tab: its search, its path (the levels opened), its items
    const q = ref('')
    const path = ref<{next: string, title: string}[]>([])
    const found = ref<Item[]>([])
    const loading = ref(false)
    const chosenTitle = ref<{title: string} | null>(null)
    let asking = 0

    const attrsNow = (): CitationAttrs => ({key: key.value, locator: locator.value, prefix: prefix.value, suffix: suffix.value,
      intext: intext.value ? '1' : ''})
    // how it shows: its name (the application's, or the item chosen), else its code
    const preview = computed(() => citationLabel(attrsNow(), storage.value?.titles?.[key.value] || chosenTitle.value || undefined))
    const sourceLabel = computed(() => sources.value.find((s) => s.name === tab.value)?.label || '')

    function browse() {
      const src = sources.value.find((s) => s.name === tab.value)
      if (!src) return
      const n = ++asking
      loading.value = true
      const u = new URL(src.url, window.location.href)
      u.searchParams.set('__execute_event__', src.event)
      u.searchParams.set('source', src.name)
      u.searchParams.set('q', q.value)
      u.searchParams.set('path', JSON.stringify(path.value.map((p) => p.next)))
      for (const k in src.query || {}) u.searchParams.set(k, src.query![k])
      fetch(u.toString(), {credentials: 'same-origin', headers: {'X-Plaid-Request': '1'}})
        .then((r) => r.json())
        .then((r) => { if (n === asking) found.value = (r?.data?.items || []) as Item[] })
        .catch(() => { if (n === asking) found.value = [] })
        .finally(() => { if (n === asking) loading.value = false })
    }
    let timer: any
    watch(q, () => { clearTimeout(timer); timer = setTimeout(browse, 250) })
    watch(tab, () => { q.value = ''; path.value = []; browse() })

    function choose(it: Item) {
      if (!it.key) return
      key.value = it.key
      chosenTitle.value = {title: it.title.trim()}
    }
    function enter(it: Item) {
      if (!it.next) return
      path.value = [...path.value, {next: it.next, title: it.title}]
      q.value = ''
      browse()
    }
    function back(i: number) {
      path.value = path.value.slice(0, i)
      browse()
    }

    // the tab of a key: the source of its prefix, else the references'
    function tabOf(k: string): string {
      return sources.value.find((s) => s.prefixes.some((p) => k.startsWith(p)))?.name || 'ref'
    }

    // fill: the citation a (at p: the one there), its tab
    function fill(a: CitationAttrs = {key: ''}, p: number | null = null) {
      key.value = a.key || ''
      locator.value = a.locator || ''
      prefix.value = a.prefix || ''
      suffix.value = a.suffix || ''
      intext.value = !!a.intext
      pos.value = p
      chosenTitle.value = null
      const next = a.key ? tabOf(a.key) : tab.value
      if (next === tab.value && next !== 'ref') browse()
      tab.value = next
    }

    function attrs(): CitationAttrs {
      const a = attrsNow()
      return {key: a.key.trim(), locator: a.locator!.trim(), prefix: a.prefix!.trim(), suffix: a.suffix!.trim(), intext: a.intext}
    }

    return {t, words, key, locator, prefix, suffix, intext, pos, tab, items, sources, q, path, found, loading,
      preview, sourceLabel, attrsNow, citationText, choose, enter, back, fill, attrs}
  },
  computed: {
    // the window's: Remove (the one there), Cancel, Insert / Update
    panel(): any {
      const w = this.words
      return {title: w.citationTitle, icon: 'mdi-format-quote-open', width: 640, closeTitle: w.cancel,
        actions: [
          ...(this.pos !== null ? [{id: 'remove', at: 'start', title: w.remove, icon: 'mdi-delete-outline', color: 'error', attrs: {'data-citation-remove': ''},
            onClick: () => (this as any).finish({remove: true})}] : []),
          {id: 'cancel', title: w.cancel, onClick: () => (this as any).cancel()},
          {id: 'apply', primary: true, title: this.pos !== null ? w.update : w.insert, disabled: !this.key.trim(),
            attrs: {'data-citation-apply': ''}, onClick: () => this.apply()}
        ]}
    }
  },
  methods: {
    // open fills it with the citation a (at p), done given what was chosen
    open(a: CitationAttrs | undefined, p: number | null, done: (v: any) => void) {
      const self = this as any
      self.fill(a, p)
      self.done = done
      self.formOpen = true
    },
    apply() {
      const a = this.attrs()
      if (!a.key) return
      ;(this as any).finish({attrs: a})
    }
  }
})
</script>

<template>
  <div data-tiptap-citation>
    <VTabs v-if="sources.length" v-model="tab" density="compact" class="mb-2" data-citation-tabs>
      <VTab value="ref" prepend-icon="mdi-bookshelf">{{ t('citeTabReference') }}</VTab>
      <VTab v-for="s in sources" :key="s.name" :value="s.name" :prepend-icon="s.icon" :data-citation-tab="s.name">{{ s.label }}</VTab>
    </VTabs>
    <template v-if="tab === 'ref'">
      <VAlert v-if="!items.length" type="info" variant="tonal" density="compact" class="mb-3">{{ words.citationNone }}</VAlert>
      <VAutocomplete v-model="key" :items="items" :label="words.citationKey" variant="underlined" autofocus
                     data-citation-key/>
    </template>
    <template v-else>
      <VTextField v-model="q" :label="t('citeSearch')" prepend-inner-icon="mdi-magnify" variant="underlined"
                  density="compact" hide-details autofocus data-citation-search/>
      <div v-if="path.length" class="d-flex flex-wrap align-center ga-1 mt-2 text-caption" data-citation-path>
        <a href="#" @click.prevent="back(0)">{{ sourceLabel }}</a>
        <template v-for="(p, i) in path" :key="p.next">
          <span>›</span>
          <a href="#" @click.prevent="back(i + 1)">{{ p.title }}</a>
        </template>
      </div>
      <VList density="compact" class="mt-1" style="max-height: 260px; overflow-y: auto" data-citation-items>
        <VProgressLinear v-if="loading" indeterminate height="2"/>
        <div v-if="!loading && !found.length" class="text-medium-emphasis text-body-2 pa-2">{{ t('citeNothing') }}</div>
        <VListItem v-for="it in found" :key="(it.key || '') + '|' + (it.next || '')" :active="!!it.key && it.key === key"
                   color="primary" :prepend-icon="it.icon" :title="it.title" :subtitle="it.subtitle"
                   :data-citation-item="it.key || it.next" @click="it.key ? choose(it) : enter(it)">
          <template #append>
            <VBtn v-if="it.next && it.key" icon="mdi-chevron-right" size="small" variant="text" :title="t('citeOpen')"
                  @click.stop="enter(it)" data-citation-open/>
            <VIcon v-else-if="it.next" icon="mdi-chevron-right"/>
          </template>
        </VListItem>
      </VList>
    </template>
    <VTextField v-model="locator" :label="words.citationLocator" variant="underlined" data-citation-locator/>
    <div class="d-flex ga-3">
      <VTextField v-model="prefix" :label="words.citationPrefix" variant="underlined" data-citation-prefix/>
      <VTextField v-model="suffix" :label="words.citationSuffix" variant="underlined" data-citation-suffix/>
    </div>
    <VCheckbox v-model="intext" :label="t('citeInText')" density="compact" hide-details data-citation-intext/>
    <div class="mt-2" data-citation-preview>
      <span v-if="key" class="citation vx-citation vx-citation--resolved">{{ preview }}</span>
      <span class="text-medium-emphasis ms-2" style="font-family: monospace" v-text="citationText(attrsNow())"/>
    </div>
  </div>
</template>
