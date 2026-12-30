<script setup lang="ts">
// vx-editor-compare: two versions of a text side by side, each in its own
// editor (slots old and current: vx-tiptap-editor, vx-markdown-editor) — the
// old only read, the current edited when editable. The blocks that changed are
// marked and stand at the same height, each with the buttons that take it to
// the other side; drawn again as the text changes. The current's value is the
// page's (the v-model of its editor); what is taken to the old side changes
// only what it shows.
// With edited, the text of the current is kept there, by name, as the merge
// view of the diff browser does — value when it is not —, its editor bound to
// the scope of its slot (side.value): each change has a checkbox, and one not
// checked is shown, and is the old's in the text kept.
import {draftOf, partKeys, setDraft, take as takeAll} from '@gad-lang/git-vuetify/diff'
import {computed, defineAsyncComponent, defineComponent, onBeforeUnmount, onMounted, provide, reactive, ref, shallowRef, watch} from 'vue'
import {VBtn, VIcon} from 'vuetify/components'
import {useVxMessages} from '@/lib/locale'
import {pairsOf, type Card} from './config'
import {diffKeys, pointsOf, spacers, type Chunk, type Space} from './diff'
import {changesOf, compareSlotKey, type CompareSide} from './sides'

const props = withDefaults(defineProps<{
  oldLabel?: string
  newLabel?: string
  editable?: boolean
  // lines: the HTML of the current given a block a line (compared as text too)
  lines?: boolean
  // toNewTitle, toOldTitle: the titles of the buttons of a change
  toNewTitle?: string
  toOldTitle?: string
  edited?: Record<string, any>
  name?: string
  value?: string
  // old is the old side's text; kept, the name that says it is not chosen
  old?: string
  kept?: string
  // the titles of the checkbox, and of the buttons of the whole text
  partTitle?: string
  takeOldTitle?: string
  restoreTitle?: string
}>(), {edited: undefined, name: '', value: '', old: '', kept: '', partTitle: '', takeOldTitle: '', restoreTitle: '', oldLabel: '', newLabel: '', editable: false, lines: false, toNewTitle: '', toOldTitle: ''})

const vx = useVxMessages()
const old = shallowRef<CompareSide | null>(null)
const current = shallowRef<CompareSide | null>(null)
const root = ref<HTMLElement | null>(null)
const gutter = ref<HTMLElement | null>(null)
const buttons = ref<{top: number, chunk: Chunk, cards: boolean, key: string}[]>([])

// what is kept: the text of the current, its parts not checked the old's
const file = () => ({old: props.old, new: props.value, editKey: props.name, keepKey: props.kept || undefined})
const bound = computed(() => props.editable && !!props.edited && !!props.name)
const now = () => String(props.edited?.[props.name] ?? props.value)
const draft = () => (bound.value ? draftOf(props.edited!, props.name, 'blocks', props.old, props.value) : undefined)
const off = ref(new Set<string>(draft()?.off))
const side = reactive({value: draft()?.full ?? now()})
let kept = now()

interface Part {chunk: Chunk, key: string}
const partsOf = (chunks: Chunk[]): Part[] => {
  const ka = old.value!.keys(), kb = current.value!.keys()
  const keys = partKeys(chunks.map((c) => ({old: ka.slice(c.fromA, c.toA).join('\n'), current: kb.slice(c.fromB, c.toB).join('\n')})))
  return chunks.map((chunk, i) => ({chunk, key: keys[i]}))
}

// tell keeps what the current says now
function tell() {
  if (!bound.value) return
  const a = old.value, b = current.value
  let text = side.value, state
  if (off.value.size && a?.el() && b?.el() && b.text) {
    const parts = partsOf(diffKeys(a.keys(), b.keys()))
    // (one written in again is another: checked)
    off.value = new Set(parts.filter((p) => off.value.has(p.key)).map((p) => p.key))
    if (off.value.size) {
      const out: any[] = []
      let at = 0
      for (const {chunk: c, key} of parts) {
        if (!off.value.has(key)) continue
        out.push(...b.copy(at, c.fromB), ...a.copy(c.fromA, c.toA))
        at = c.toB
      }
      text = b.text(out.concat(b.copy(at, b.keys().length)))
      state = {full: side.value, off: [...off.value], none: off.value.size === parts.length, saved: text}
    }
  }
  setDraft(props.edited!, props.name, 'blocks', state, props.old, props.value)
  kept = text
  if (text === props.value) delete props.edited![props.name]
  else props.edited![props.name] = text
}
watch(() => side.value, (v) => {
  // (given by what is kept: nothing to tell)
  if (!bound.value || (v === kept && !off.value.size)) return
  if (props.kept) delete props.edited![props.kept]
  tell()
})
// changed out of it: another text, all of its parts checked
watch(() => props.edited?.[props.name], () => {
  if (!bound.value || now() === kept) return
  off.value = new Set()
  kept = side.value = now()
  schedule()
})
function check(key: string, on: boolean) {
  if (on) off.value.delete(key)
  else off.value.add(key)
  if (props.kept) delete props.edited![props.kept]
  tell()
  schedule()
}
// whole gives the current all of the old side, or its first text again
function whole(toCurrent: boolean) {
  const a = old.value
  for (let i = 0; a && a.steps() > 0 && i < 1000; i++) a.undo()
  takeAll(props.edited!, file(), toCurrent)
  // (its parts not checked, the same text kept)
  if (off.value.size) {
    off.value = new Set()
    side.value = kept = now()
    setDraft(props.edited!, props.name, 'blocks', undefined)
  }
  schedule()
}
const checks = computed(() => bound.value && !!current.value?.text)

// the settings of the cards of a change, compared (it compares an HTML inside
// a card by this component again)
const ConfigCompare = defineAsyncComponent(() => import('./ConfigCompare.vue'))
interface CardPair { card: Card, old: any, current: any, title: string }
const config = shallowRef<CardPair[] | null>(null)
const canUndoOld = ref(false)
const at = ref(-1)
const oldBox = ref<HTMLElement | null>(null)
const over = ref(0)
// a side only read with nothing written
const emptyOld = ref(false)
const emptyNew = ref(false)
const textless = (s: CompareSide) => {
  const keys = s.keys()
  return keys.length === 0 || (keys.length === 1 && !s.words(0, 1).some((w) => w.key.trim()) && !s.el()!.querySelector('img, table, hr, iframe, video, .vx-compare-card'))
}

// Side gives its editor the side it is
const Side = defineComponent({
  props: {old: Boolean},
  setup(p, {slots}) {
    const side = p.old ? old : current
    provide(compareSlotKey, {
      old: p.old,
      editable: !p.old && props.editable,
      lines: props.lines,
      ready: (s) => {
        side.value = s
        schedule()
      },
      changed: () => schedule()
    })
    return () => slots.default?.()
  }
})

let frame = 0
let drawing = false
function schedule() {
  // (the marks are changes of the editor too)
  if (drawing || frame) return
  frame = requestAnimationFrame(() => {
    frame = 0
    draw()
  })
}

function draw() {
  const a = old.value, b = current.value
  if (!a?.el() || !b?.el() || !gutter.value) return
  drawing = true
  // the spacers out and in again: where it was scrolled to
  const scrolled = root.value!.scrollTop
  try {
    const {chunks, marksA, marksB} = changesOf(a, b)
    if (off.value.size) partsOf(chunks).forEach((p, i) => { marksB[i].off = off.value.has(p.key) })
    const none = new Map<number, Space>()
    a.mark(marksA, none)
    b.mark(marksB, none)
    // the bar of the current: as much over the old
    const y = (s: CompareSide) => s.el()!.getBoundingClientRect().top
    const bar = y(b) - y(a) + over.value
    if (Math.abs(bar - over.value) >= 1) {
      over.value = Math.max(0, bar)
      oldBox.value!.style.paddingTop = over.value + 'px'
    }
    const sp = spacers(pointsOf(chunks, a.keys().length, b.keys().length), a.top, b.top)
    if (sp.a.size) a.mark(marksA, sp.a)
    if (sp.b.size) b.mark(marksB, sp.b)
    root.value!.scrollTop = scrolled
    const top = gutter.value.getBoundingClientRect().top
    buttons.value = partsOf(chunks).map(({chunk, key}) => ({
      chunk,
      key,
      cards: cardsOf(chunk).length > 0,
      top: (chunk.toB > chunk.fromB ? b.top(chunk.fromB) : a.top(chunk.fromA)) - top
    }))
    canUndoOld.value = a.steps() > 0
    emptyOld.value = textless(a)
    emptyNew.value = !props.editable && textless(b)
  } finally {
    drawing = false
  }
}

// cardsOf are the cards of a change that are in both sides, and not the same
function cardsOf(chunk: Chunk): CardPair[] {
  const a = old.value, b = current.value
  if (!a?.cards || !b?.cards || chunk.toA === chunk.fromA || chunk.toB === chunk.fromB) return []
  const ca = a.cards(chunk.fromA, chunk.toA), cb = b.cards(chunk.fromB, chunk.toB)
  return pairsOf(ca.map((c) => c.node), cb.map((c) => c.node))
    .map((p) => ({card: cb[p.b], old: ca[p.a].node, current: cb[p.b].node, title: b.titleOf?.(cb[p.b].node) || cb[p.b].node.type}))
    .filter((p) => JSON.stringify(p.old) !== JSON.stringify(p.current))
}

function applyConfig(nodes: any[]) {
  const pairs = config.value!
  config.value = null
  // the last first: the places of the others stay
  for (let i = pairs.length - 1; i >= 0; i--) {
    if (JSON.stringify(pairs[i].current) !== JSON.stringify(nodes[i])) pairs[i].card.put(nodes[i])
  }
  schedule()
}

function take(chunk: Chunk, toOld: boolean) {
  const a = old.value!, b = current.value!
  if (toOld) a.paste(chunk.fromA, chunk.toA, b.copy(chunk.fromB, chunk.toB))
  else b.paste(chunk.fromB, chunk.toB, a.copy(chunk.fromA, chunk.toA))
  schedule()
}

function undoOld() {
  old.value?.undo()
  schedule()
}

// the changes, one by one
function go(step: number) {
  const n = buttons.value.length
  if (!n || !root.value) return
  at.value = (at.value + step + n) % n
  root.value.scrollTo({top: Math.max(0, buttons.value[at.value].top - 60), behavior: 'smooth'})
}
const count = computed(() => buttons.value.length)
watch(count, () => { at.value = -1 })

// its width, and what is drawn late (a picture, a formula): measured again
let sizes: ResizeObserver | null = null
let last = ''
onMounted(() => {
  if (typeof ResizeObserver === 'undefined') return
  sizes = new ResizeObserver(() => {
    const now = [...(root.value?.querySelectorAll('[data-compare-side]') || [])].map((e) => {
      const r = e.getBoundingClientRect()
      return Math.round(r.width) + 'x' + Math.round(r.height)
    }).join()
    // the spacers drawn change it once: told by what it was then
    if (now === last) return
    last = now
    schedule()
  })
  root.value!.querySelectorAll('[data-compare-side]').forEach((e) => sizes!.observe(e))
})
onBeforeUnmount(() => {
  sizes?.disconnect()
  cancelAnimationFrame(frame)
  frame = 0
  drawing = true
})
defineExpose({draw, go})
</script>

<template>
  <div class="vx-compare" data-vx-editor-compare>
    <div class="vx-compare__head">
      <div class="vx-compare__label">
        <span>{{ oldLabel || vx.diffOld }}</span>
        <v-btn v-if="editable && canUndoOld" size="x-small" variant="text" density="comfortable" prepend-icon="mdi-undo"
          class="text-none ms-2" data-compare-undo-old @click="undoOld">{{ vx.undo }}</v-btn>
      </div>
      <div class="vx-compare__nav">
        <button v-if="bound" type="button" :title="restoreTitle || vx.diffRestore" :disabled="edited![name] === undefined" data-compare-take-new
          @mousedown.prevent @click="whole(false)"><v-icon size="16" icon="mdi-chevron-double-left"/></button>
        <button type="button" :title="vx.diffPrev" :disabled="!count" data-compare-prev @click="go(-1)"><v-icon size="16" icon="mdi-arrow-up"/></button>
        <button type="button" :title="vx.diffNext" :disabled="!count" data-compare-next @click="go(1)"><v-icon size="16" icon="mdi-arrow-down"/></button>
        <button v-if="bound" type="button" :title="takeOldTitle || vx.diffTakeOld" :disabled="!count" data-compare-take-old
          @mousedown.prevent @click="whole(true)"><v-icon size="16" icon="mdi-chevron-double-right"/></button>
      </div>
      <div class="vx-compare__label">{{ newLabel || vx.diffCurrent }}</div>
    </div>
    <div ref="root" class="vx-compare__body">
      <div ref="oldBox" class="vx-compare__side vx-compare__side--old" data-compare-side="old"><Side old><slot name="old"/></Side>
        <div v-if="emptyOld" class="vx-diff-empty vx-compare__empty" data-diff-empty><span><i class="mdi mdi-circle-off-outline"/>{{ vx.diffEmptySide }}</span></div></div>
      <div ref="gutter" class="vx-compare__gutter">
        <template v-for="(b, i) in buttons" :key="i">
          <div v-if="editable || b.cards" class="vx-compare__take" :style="{top: b.top + 'px'}">
            <input v-if="checks" type="checkbox" :checked="!off.has(b.key)" :title="partTitle || vx.diffPart" data-compare-part
              @change="check(b.key, ($event.target as HTMLInputElement).checked)">
            <button v-if="editable" type="button" :title="toOldTitle || vx.diffToOld" data-compare-to-old @mousedown.prevent @click="take(b.chunk, true)">‹</button>
            <button v-if="editable" type="button" :title="toNewTitle || vx.diffRevert" data-compare-to-new @mousedown.prevent @click="take(b.chunk, false)">›</button>
            <button v-if="b.cards" type="button" class="vx-compare__config" :title="vx.diffConfig" data-compare-config
              @mousedown.prevent @click="config = cardsOf(b.chunk)"><v-icon size="14" icon="mdi-tune-variant"/></button>
          </div>
        </template>
      </div>
      <div class="vx-compare__side vx-compare__side--new" data-compare-side="new"><Side><slot name="current" :side="side"/></Side>
        <div v-if="emptyNew" class="vx-diff-empty vx-compare__empty" data-diff-empty><span><i class="mdi mdi-circle-off-outline"/>{{ vx.diffEmptySide }}</span></div></div>
    </div>
    <ConfigCompare v-if="config" :pairs="config" :editable="editable" :old-label="oldLabel" :new-label="newLabel"
      :to-new-title="toNewTitle" :to-old-title="toOldTitle" :editor-props="current?.editorProps" @apply="applyConfig" @close="config = null"/>
  </div>
</template>

<style>
.vx-compare { display: flex; flex-direction: column; height: 100%; min-height: 0; }
.vx-compare__head, .vx-compare__body { display: grid; grid-template-columns: minmax(0, 1fr) 72px minmax(0, 1fr); }
.vx-compare__head { flex: 0 0 auto; align-items: center; border-bottom: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)); }
.vx-compare__label { padding: 2px 8px; min-height: 24px; font-size: .7rem; text-transform: uppercase; letter-spacing: .02em; display: flex; align-items: center; opacity: .75; }
.vx-compare__nav { display: flex; justify-content: center; }
.vx-compare__nav button:disabled { opacity: .35; }
.vx-compare__body { flex: 1 1 auto; min-height: 0; overflow: auto; position: relative; }
.vx-compare__side { min-width: 0; position: relative; }
.vx-compare__empty { position: absolute; inset: 0; z-index: 5; }
.vx-compare__gutter { position: relative; border-inline: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)); }
.vx-compare__take { position: absolute; left: 0; right: 0; display: flex; justify-content: center; flex-wrap: wrap; gap: 2px; }
.vx-compare__take .vx-compare__config { width: 42px; }
/* what is no text to write — tabs, buttons, a formula, a link's card —, drawn
   in a frame with its name; in a source, its lines by a bar */
.vx-compare .vx-compare-card { position: relative; margin: 14px 0 8px; padding: 14px 10px 8px; border: 1px solid rgba(var(--v-theme-primary), .45); border-radius: 6px; background-color: rgba(var(--v-theme-primary), .04); }
.vx-compare .vx-compare-card::before { content: attr(data-compare-name); position: absolute; top: -9px; left: 8px; padding: 0 6px; font-size: .7rem; line-height: 16px; border-radius: 4px; color: rgb(var(--v-theme-on-primary)); background: rgb(var(--v-theme-primary)); }
.vx-compare .vx-compare-source { box-shadow: inset 3px 0 0 rgba(var(--v-theme-primary), .55); }
.vx-compare__take button { width: 20px; height: 20px; line-height: 16px; border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)); border-radius: 4px; color: rgb(var(--v-theme-primary)); background: rgb(var(--v-theme-surface)); }
.vx-compare__take button:hover { background: rgba(var(--v-theme-primary), .12); }
/* the changes, on each side */
.vx-compare__side--old .vx-compare-changed { background-color: rgba(var(--v-theme-error), .10) !important; }
.vx-compare__side--new .vx-compare-changed { background-color: rgba(var(--v-theme-success), .12) !important; }
.vx-compare__side--old .vx-compare-word { background-color: rgba(var(--v-theme-error), .28); border-radius: 2px; }
.vx-compare__side--new .vx-compare-word { background-color: rgba(var(--v-theme-success), .32); border-radius: 2px; }
.vx-compare-space { flex: 0 0 auto; user-select: none; pointer-events: none; }
.vx-compare-space--gap { background: repeating-linear-gradient(135deg, transparent 0 5px, rgba(var(--v-border-color), .07) 5px 7px); }
.vx-compare__take input { width: 14px; margin: 0 2px; cursor: pointer; }
/* a part not checked: it will not be */
.vx-compare__side--new .vx-compare-changed.vx-compare-off { opacity: .4; background-color: transparent !important; }
.vx-compare .vx-compare-off-line { opacity: .4; }
/* the blocks of a rich text one under the other, their margins never merged:
   a spacer adds its height alone */
.vx-compare .ProseMirror { display: flex; flex-direction: column; }
.vx-compare .ProseMirror:focus-visible { outline: none; }
.vx-compare .ProseMirror > * { min-width: 0; max-width: 100%; }
/* the editors with no frame of their own; the bar of the current in sight */
.vx-compare .v-card { border: 0 !important; border-radius: 0; overflow: visible; box-shadow: none; }
.vx-compare .vuetify-pro-tiptap-editor__content { overflow: visible !important; }
.vx-compare .vuetify-pro-tiptap-editor__toolbar, .vx-compare .editor-toolbar { position: sticky; top: 0; z-index: 4; }
.vx-compare .EasyMDEContainer .CodeMirror { border: 0; height: auto; }
</style>
