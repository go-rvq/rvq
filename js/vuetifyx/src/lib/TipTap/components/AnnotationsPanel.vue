<script setup lang="ts">
// The panel of the annotations of vx-tiptap-editor (go-rvq/rvq#30): each in
// the order of the text — its author's colour, its kind, its passage, its
// note —, filtered by state and author, the loose ones apart; one clicked,
// its passage selected and its mark lit. The bar over the selection (Note,
// Highlight) and the box of the note; the actions the reader may do
// (reply, resolve, reopen, delete their own), told to the application. In
// the editor's host (EditorPanels, go-rvq/rvq#37): its count of the open
// ones (count) on its strip button; a mark clicked or a note begun, it asks
// to be shown (reveal), the draft written in it.
import type {Editor} from '@tiptap/vue-3'
import {computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch} from 'vue'
import VXFilter from '@/lib/Filter/index.vue'
import {filterData} from '@/lib/Filter/FilterData'
import {filterItems, matches, statePairs, states, type Pair, type State} from '../plugins/annotations/filters'
import {useI18n} from '@/lib/locale'
import {type Annotation, type AnnotationKind, type AnnotationsStorage, atPoint, safeColor, suggests} from '../plugins/annotations/extension'

const props = defineProps<{ editor: Editor }>()
const emits = defineEmits<{ (e: 'count', n: number): void, (e: 'reveal'): void }>()
const {t} = useI18n()

const storage = computed(() => (props.editor.storage as any).vxAnnotations as AnnotationsStorage)
// the version of the places: the list follows it
const version = ref(0)
const draft = ref<{kind: AnnotationKind} | null>(null)
const text = ref('')
const suggestion = ref('')
// the name of a kind
const kindName = (k: string) => t(({note: 'annotNote', highlight: 'annotHighlight', underline: 'annotUnderline',
  strike: 'annotStrike', insert: 'annotInsert', replace: 'annotReplace'} as any)[k] || 'annotNote')
// the kinds of the bar: a passage, its; a point, a note and an insertion
const rangeKinds: AnnotationKind[] = ['note', 'highlight', 'underline', 'strike', 'replace']
const pointKinds: AnnotationKind[] = ['note', 'insert']
const kindIcon: Record<string, string> = {note: 'mdi-comment-outline', highlight: 'mdi-marker', underline: 'mdi-format-underline-wavy',
  strike: 'mdi-format-strikethrough', insert: 'mdi-format-text-variant', replace: 'mdi-find-replace'}
const bar = shallowRef<{top: number, left: number, range: boolean} | null>(null)

const config = computed(() => { version.value; return storage.value.config })
const can = computed(() => config.value.can || {})
// the filter bar (a listing's: rvq Filter): its items, the conditions applied
const filters = ref<any[]>(filterItems(storage.value.config, t, storage.value.config.authorPicker))
const pairs = ref<Pair[]>(filterData(filters.value))
// the authors and kinds there are, again when the annotations change
watch(() => config.value.items.map((a) => a.author.id + a.kind).join(), () => {
  const fresh = filterItems(config.value, t, config.value.authorPicker)
  for (const f of filters.value) {
    const n = fresh.find((x) => x.key === f.key)
    if (n && n.options) f.options = n.options
  }
})
// the tabs of the states (open by default, kept in the browser): each its
// count, the other filters applied
const stateKey = 'vx-annotations.state'
const readState = (): State => {
  try {
    const v = localStorage.getItem(stateKey) as State
    return states.includes(v) ? v : 'open'
  } catch (e) {
    return 'open'
  }
}
const state = ref<State>(readState())
watch(state, (v) => {
  try { localStorage.setItem(stateKey, v) } catch (e) { /* not kept */ }
})
const stateLabel = (st: State) => t(({open: 'annotStateOpen', resolved: 'annotStateResolved', rejected: 'annotStateRejected',
  all: 'annotStateAll'} as const)[st])
const shownIn = (a: Annotation, st: State) => matches(a, [...pairs.value, ...statePairs(st)],
  {placed: !!storage.value.places.get(a.id), me: config.value.user.id})
const shown = (a: Annotation) => shownIn(a, state.value)
const stateCounts = computed(() => {
  version.value
  const out = {} as Record<State, number>
  for (const st of states) out[st] = config.value.items.filter((a) => shownIn(a, st)).length
  return out
})
// the bar of the filters, as a listing's: opened and closed by its button,
// open when a filter is applied; closed, the count of the applied ones on
// its button
const applied = computed(() => new Set(pairs.value.map(([k]) => k.split('.')[0])).size)
const filtersOpen = ref(applied.value > 0)
const onFilters = (d: Pair[]) => {
  pairs.value = d
  if (d.length) filtersOpen.value = true
}
// placed: in the order of the text; loose: not found in it
const placed = computed(() => {
  version.value
  return config.value.items.filter((a) => shown(a) && storage.value.places.get(a.id))
    .sort((a, b) => storage.value.places.get(a.id)!.from - storage.value.places.get(b.id)!.from)
})
const loose = computed(() => {
  version.value
  return config.value.items.filter((a) => shown(a) && !storage.value.places.get(a.id))
})

// the open ones: the count on the strip's button
const openCount = computed(() => { version.value; return config.value.items.filter((a) => a.status === 'open').length })
watch(openCount, (n) => emits('count', n), {immediate: true})

// spot shows the card of the annotation id chosen by its mark: scrolled to,
// lit a moment
const root = ref<HTMLElement | null>(null)
const flash = ref('')
let flashTimer: any = null
function spot(id: string) {
  nextTick(() => {
    const card = root.value?.querySelector(`[data-annot-card="${id.replace(/["\\]/g, '\\$&')}"]`) as HTMLElement | null
    card?.scrollIntoView({block: 'nearest', behavior: 'smooth'})
    flash.value = id
    clearTimeout(flashTimer)
    flashTimer = setTimeout(() => (flash.value = ''), 1200)
  })
}

// one chosen: its passage selected, seen, its mark lit
function choose(a: Annotation) {
  const r = storage.value.places.get(a.id)
  props.editor.commands.activateAnnotation(a.id)
  if (r) props.editor.chain().setTextSelection(r).scrollIntoView().run()
}
const emit = (action: any, a: Annotation) => storage.value.emit({action, id: a.id})
const mine = (a: Annotation) => a.author.id === config.value.user.id

// the bar over the selection: a passage, Highlight (and Note); a point, Note
function follow() {
  version.value++
  const {state, view} = props.editor
  if (!can.value.annotate || !view.hasFocus()) {
    bar.value = null
    return
  }
  const {from, to, head} = state.selection
  // above the selection: the bubble of formatting is under it
  const c = view.coordsAtPos(from === to ? head : from)
  bar.value = {top: Math.max(4, c.top - 42), left: c.left, range: from !== to}
}
function start(kind: AnnotationKind) {
  emits('reveal')
  draft.value = {kind}
  text.value = ''
  suggestion.value = ''
}
// what a draft needs: a note its text; an insertion, a replacement their text
const ready = computed(() => {
  const k = draft.value?.kind
  if (!k) return false
  if (k === 'note') return !!text.value.trim()
  if (k === 'insert' || k === 'replace') return !!suggestion.value.trim()
  return true
})
function save() {
  if (draft.value) props.editor.commands.annotate(draft.value.kind, text.value.trim(), suggestion.value)
  draft.value = null
  bar.value = null
}

onMounted(() => {
  storage.value.onSelect = (id) => {
    const a = config.value.items.find((x) => x.id === id)
    if (a) {
      emits('reveal')
      // of another tab: its state's (all, the other filters hiding it there)
      if (!shownIn(a, state.value)) state.value = shownIn(a, a.status as State) ? a.status as State : 'all'
      choose(a)
      spot(a.id)
    }
  }
  props.editor.on('selectionUpdate', follow)
  props.editor.on('transaction', () => version.value++)
  props.editor.on('blur', () => setTimeout(() => { if (!draft.value) bar.value = null }, 200))
})
onBeforeUnmount(() => {
  props.editor.off('selectionUpdate', follow)
  storage.value.onSelect = null
  clearTimeout(flashTimer)
})
</script>

<template>
  <div ref="root" class="vx-annotations d-flex flex-column" data-vx-annotations>
    <!-- the draft of a note, a suggestion: here, the text beside -->
    <v-card v-if="draft" variant="tonal" class="ma-2" data-annot-draft>
      <v-card-title class="text-subtitle-1">{{ kindName(draft.kind) }}</v-card-title>
      <v-card-text>
        <v-textarea v-if="draft.kind === 'insert' || draft.kind === 'replace'" v-model="suggestion" :label="t('annotSuggestion')"
                    auto-grow rows="2" autofocus class="mb-3" hide-details data-annot-suggestion/>
        <v-textarea v-model="text" :label="t('annotWrite')" auto-grow rows="3" :autofocus="!(draft.kind === 'insert' || draft.kind === 'replace')"
                    hide-details data-annot-text @keydown.esc.stop="draft = null" @keydown.ctrl.enter="ready && save()"/>
      </v-card-text>
      <v-card-actions>
        <v-spacer/>
        <v-btn variant="text" @click="draft = null">{{ t('annotCancel') }}</v-btn>
        <v-btn color="primary" variant="flat" :disabled="!ready" @click="save" data-annot-save>{{ t('annotSave') }}</v-btn>
      </v-card-actions>
    </v-card>
    <!-- the tabs of the states, their counts; beside them, the button of the
         bar of the filters (closed: the count of the applied ones) -->
    <div class="d-flex align-center pe-1 vx-annot-states" data-annot-states>
      <v-tabs v-model="state" density="compact" show-arrows color="primary" class="flex-grow-1" style="min-width: 0">
        <v-tab v-for="st in states" :key="st" :value="st" class="text-none px-2" :data-annot-state="st">
          {{ stateLabel(st) }}<v-chip size="x-small" variant="tonal" class="ms-1" :data-annot-state-count="st">{{ stateCounts[st] }}</v-chip>
        </v-tab>
      </v-tabs>
      <v-badge :model-value="!filtersOpen && applied > 0" :content="applied" color="primary" location="top end" data-annot-filters-count>
        <v-btn icon="mdi-filter-variant" size="small" variant="text" :color="filtersOpen ? 'primary' : undefined"
               :title="t('annotFilters')" :aria-label="t('annotFilters')" @click="filtersOpen = !filtersOpen" data-annot-filters-toggle/>
      </v-badge>
    </div>
    <!-- the filter bar of a listing: author, kind, period, text… -->
    <div v-show="filtersOpen" class="px-2 py-1 vx-annot-filters vx-annot-filters--box" data-annot-filters>
      <VXFilter :internal-value="filters" @data="onFilters"/>
    </div>
    <div class="px-3 pt-2 pb-2 text-caption text-medium-emphasis" v-if="can.annotate">{{ t('annotHint') }}</div>
    <v-divider/>
    <div class="overflow-y-auto flex-grow-1 pa-2">
      <div v-if="!placed.length && !loose.length" class="text-body-2 text-medium-emphasis pa-2">{{ t('annotNone') }}</div>
      <template v-for="group in [{items: placed, title: ''}, {items: loose, title: t('annotLoose')}]" :key="group.title">
        <div v-if="group.title && group.items.length" class="text-caption font-weight-bold mt-3 mb-1 px-1">{{ group.title }}</div>
        <v-card v-for="a in group.items" :key="a.id" variant="outlined" class="vx-annot-card mb-2"
                :class="{'vx-annot-card--active': storage.active === a.id, 'vx-annot-card--flash': flash === a.id, 'vx-annot-card--loose': !!group.title}"
                :style="{'--vx-annot-color': safeColor(a.author.color)}" :data-annot-card="a.id"
                @click="choose(a)" @mouseenter="editor.commands.activateAnnotation(a.id)">
          <div class="d-flex align-center px-2 pt-2 ga-1">
            <span class="vx-annot-dot"/>
            <span class="text-body-2 font-weight-medium">{{ a.author.name }}</span>
            <span class="text-caption text-medium-emphasis">· {{ kindName(a.kind) }}</span>
            <v-spacer/>
            <v-chip v-if="a.status !== 'open'" size="x-small" variant="tonal">{{ a.status === 'resolved' ? t('annotStatusResolved') : a.status === 'rejected' ? t('annotStatusRejected') : a.status }}</v-chip>
          </div>
          <div v-if="a.anchor.quote" class="vx-annot-quote text-caption px-2 pt-1">“{{ a.anchor.quote.length > 120 ? a.anchor.quote.slice(0, 120) + '…' : a.anchor.quote }}”</div>
          <div v-if="a.suggestion" class="text-body-2 px-2 pt-1 vx-annot-suggested">→ {{ a.suggestion }}</div>
          <div v-if="a.text" class="text-body-2 px-2 pt-1" style="white-space: pre-wrap">{{ a.text }}</div>
          <div class="d-flex align-center px-1 pb-1 ga-1">
            <v-btn v-if="can.reply" size="x-small" variant="text" @click.stop="emit('open', a)">
              {{ t('annotReply') }}<span v-if="a.replies" class="ms-1">({{ a.replies }})</span>
            </v-btn>
            <v-spacer/>
            <template v-if="can.resolve && a.status === 'open' && suggests(a.kind) && !config.only">
              <v-btn size="x-small" variant="text" color="success" :disabled="!storage.places.get(a.id)"
                     @click.stop="editor.commands.acceptAnnotation(a.id)" data-annot-accept>{{ t('annotAccept') }}</v-btn>
              <v-btn size="x-small" variant="text" @click.stop="emit('reject', a)" data-annot-reject>{{ t('annotReject') }}</v-btn>
            </template>
            <v-btn v-else-if="can.resolve && a.status === 'open'" size="x-small" variant="text" color="success" @click.stop="emit('resolve', a)">{{ t('annotResolve') }}</v-btn>
            <v-btn v-if="can.resolve && a.status !== 'open'" size="x-small" variant="text" @click.stop="emit('reopen', a)">{{ t('annotReopen') }}</v-btn>
            <v-btn v-if="mine(a) && a.status === 'open'" size="x-small" variant="text" color="error" @click.stop="emit('delete', a)">{{ t('annotDelete') }}</v-btn>
          </div>
        </v-card>
      </template>
    </div>

    <!-- the bar over the selection -->
    <Teleport to="body">
      <div v-if="bar && !draft" class="vx-annot-bar elevation-4" :style="{top: bar.top + 'px', left: bar.left + 'px'}"
           data-annot-bar @mousedown.prevent>
        <v-btn v-for="k in (bar.range ? rangeKinds : pointKinds)" :key="k" size="small" variant="text" :icon="kindIcon[k]"
               :title="kindName(k)" @click="start(k)" :data-annot-new="k"/>
      </div>
    </Teleport>
  </div>
</template>

<style>
.vx-annot { background: color-mix(in srgb, var(--vx-annot-color) 30%, transparent); border-radius: 2px; cursor: pointer; }
.vx-annot--resolved { background: color-mix(in srgb, var(--vx-annot-color) 10%, transparent); }
.vx-annot--active { background: color-mix(in srgb, var(--vx-annot-color) 55%, transparent); outline: 1px solid var(--vx-annot-color); }
.vx-annot-pin { display: inline-block; width: .8em; height: .8em; margin: 0 1px; border-radius: 50% 50% 50% 0; background: var(--vx-annot-color); vertical-align: super; cursor: pointer; }
.vx-annot-pin.vx-annot--resolved { opacity: .4; }
/* the suggestions: underlined (wavy), struck (to delete), a caret (to insert), the text of a replacement */
.vx-annot--underline { background: none; text-decoration: underline wavy var(--vx-annot-color); text-underline-offset: 3px; }
.vx-annot--strike { background: none; text-decoration: line-through 2px rgb(var(--v-theme-error)); }
.vx-annot--replace { background: none; text-decoration: line-through 2px rgb(var(--v-theme-error)); }
.vx-annot-suggestion { margin-left: 2px; padding: 0 3px; border-radius: 3px; color: rgb(var(--v-theme-success));
  background: color-mix(in srgb, var(--vx-annot-color) 20%, transparent); cursor: pointer; }
.vx-annot-caret { color: var(--vx-annot-color); font-weight: bold; cursor: pointer; margin: 0 1px; }
.vx-annot--resolved.vx-annot-suggestion, .vx-annot--rejected.vx-annot-suggestion, .vx-annot--rejected { opacity: .5; }
.vx-annot-suggested { color: rgb(var(--v-theme-success)); }
.vx-annot-pin.vx-annot--active { outline: 2px solid var(--vx-annot-color); outline-offset: 1px; }
.vx-annotations { min-width: 0; width: 100%; }
/* the panel beside the editor; under it where the room is little */
.vx-annotated { container-type: inline-size; }
/* annotate only: no bubble of formatting (nothing is formatted) */
.vx-annotated--only .vuetify-pro-tiptap-editor__menu-bubble { display: none !important; }
.vx-annotated__body { display: flex; }
.vx-annotated__editor { flex: 1 1 auto; min-width: 0; }
.vx-annotated__panel { flex: 0 0 300px; width: 300px; display: flex; border-left: thin solid rgba(var(--v-border-color), var(--v-border-opacity)); }
@container (max-width: 760px) {
  .vx-annotated__body { flex-direction: column; }
  .vx-annotated__panel { flex: 1 1 auto; width: 100%; max-height: 360px !important; border-left: 0; border-top: thin solid rgba(var(--v-border-color), var(--v-border-opacity)); }
}
.vx-annot-card { border-left: 4px solid var(--vx-annot-color) !important; cursor: pointer; }
/* the bar of the filters in its box: a shade, a border under it — apart from
   the annotations of the tab */
.vx-annot-filters--box { background: rgba(var(--v-theme-on-surface), .04);
  border-bottom: thin solid rgba(var(--v-border-color), var(--v-border-opacity)); }
.vx-annot-card--active { background: color-mix(in srgb, var(--vx-annot-color) 16%, transparent);
  border-color: var(--vx-annot-color) !important; box-shadow: 0 0 0 1px var(--vx-annot-color); }
/* chosen by its mark: lit a moment */
.vx-annot-card--flash { animation: vx-annot-flash 1.2s ease-out; }
@keyframes vx-annot-flash { 0%, 30% { background: color-mix(in srgb, var(--vx-annot-color) 40%, transparent); } }
.vx-annot-dot { width: 10px; height: 10px; border-radius: 50%; background: var(--vx-annot-color); display: inline-block; }
.vx-annot-quote { font-style: italic; opacity: .8; }
.vx-annot-bar { position: fixed; z-index: 3000; display: flex; gap: 2px; padding: 2px; border-radius: 6px; background: rgb(var(--v-theme-surface)); }
</style>
