<script lang="ts">
// asked are the texts the inputs were asked for again with, by the page's edited
const asked = new WeakMap<object, Map<string, unknown>>()
</script>

<script setup lang="ts">
// vx-field-edit: a field of a comparison edited by its own input — the one of
// its form: an icon picker, a switch, a select — beside its old value. What it
// says is kept as text in the page's (edited[name]), as the merge view keeps
// what is typed in it: a change of one is seen in the other.
//   - bound to a value: the slot's field.value;
//   - submit: an input of the server's, its values under its own keys in the
//     slot's form: the server makes the text of them (submit(state), its answer
//     calls state.done(text), or state.fail(error)); kept in edited[pending]
//     until then, so nothing is lost when the page is sent before.
import {computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, toRaw, watch} from 'vue'
import {useVxMessages} from '@/lib/locale'
import {filled, parseText, sameText, writeText} from './fieldText'

const props = withDefaults(defineProps<{
  edited?: Record<string, any>
  name?: string
  // value is its text before it is edited; old, the old side's
  value?: string
  old?: string
  // shown, oldShown: the two as the input shows them, what they do not say its
  // default ("", as they are)
  shown?: string
  oldShown?: string
  // text: the value is a text; else JSON
  text?: boolean
  oldLabel?: string
  newLabel?: string
  takeTitle?: string
  pending?: string
  // kept is the name, in the page's, that says it is not chosen (its old value
  // stays): written in, it is
  kept?: string
  submit?: (state: any) => void
  // oldEmpty: the old value says nothing, whatever its text (a record of blanks)
  oldEmpty?: boolean
  // redraw asks for the server's input again: its text changed out of it
  redraw?: () => void
}>(), {edited: () => ({}), name: '', value: '', old: '', shown: '', oldShown: '', text: false, oldEmpty: false, oldLabel: '', newLabel: '', takeTitle: '', pending: '', kept: ''})

const vx = useVxMessages()
const now = () => String(props.edited[props.name] ?? props.value)
// what a text shows in the input
const shownOf = (s: string) => {
  const by = s === props.old && s !== props.value ? props.oldShown : props.shown
  return by && (!s || !props.text) ? filled(parseText(s, props.text), parseText(by, false)) : parseText(s, props.text)
}
const field = reactive<{value: any}>({value: shownOf(now())})
const form = reactive<Record<string, any>>({})
const error = ref('')
const same = (a: string, b: string) => sameText(a, b, props.text)
const changed = computed(() => !same(writeText(shownOf(props.old), props.text), writeText(shownOf(String(props.edited[props.name] ?? props.value)), props.text)))

// what its input says, kept
watch(() => field.value, () => {
  if (props.submit) return
  const s = writeText(field.value, props.text)
  if (same(s, writeText(shownOf(now()), props.text))) return
  wanted()
  props.edited[props.name] = s
}, {deep: true})

const wanted = () => { if (props.kept) delete props.edited[props.kept] }

// its text changed out of it — or what it sent dropped —: shown again
let own: string | undefined
let answered = false
watch(() => [props.edited[props.name], props.pending ? props.edited[props.pending] : undefined], ([v, sent], [, before]) => {
  if (props.submit) {
    const dropped = before !== undefined && sent === undefined && !answered
    answered = false
    if (dropped || (sent === undefined && v !== own)) {
      own = v
      clearTimeout(timer)
      error.value = ''
      props.redraw?.()
    }
    return
  }
  const next = shownOf(now())
  if (!same(writeText(field.value, props.text), writeText(next, props.text))) field.value = next
})

let timer: any = 0
let last = ''
let ready = false
function send() {
  clearTimeout(timer)
  const sent = props.edited[props.pending]
  if (!props.submit || typeof sent !== 'string') return
  props.submit({
    done(s: string) {
      // (changed again since: the next answer is of it)
      if (props.edited[props.pending] !== sent) return
      error.value = ''
      answered = true
      delete props.edited[props.pending]
      own = s
      props.edited[props.name] = s
    },
    fail(message: string) {
      if (props.edited[props.pending] === sent) error.value = message
    }
  })
}
// drawn again by the page — its tab shown again — as it was before it was
// edited: asked for as it is now, once
function redrawn() {
  const text = props.edited[props.name]
  const key = toRaw(props.edited)
  const by = asked.get(key) ?? new Map<string, unknown>()
  asked.set(key, by)
  if (text === undefined || same(text, props.value) || by.get(props.name) === text) {
    by.delete(props.name)
    return
  }
  by.set(props.name, text)
  own = text
  props.redraw?.()
}
onMounted(async () => {
  if (!props.submit) return
  redrawn()
  // the values its input starts with are no change
  await nextTick()
  await new Promise((r) => setTimeout(r, 50))
  last = JSON.stringify(form)
  ready = true
})
watch(form, () => {
  const s = JSON.stringify(form)
  if (!ready || s === last) return
  last = s
  wanted()
  props.edited[props.pending] = s
  clearTimeout(timer)
  timer = setTimeout(send, 350)
}, {deep: true})
onBeforeUnmount(() => { if (timer) send() })

function take() {
  if (props.pending) delete props.edited[props.pending]
  wanted()
  props.edited[props.name] = props.old
}
</script>

<template>
  <div class="vx-field-edit" data-vx-field-edit>
    <div class="vx-field-edit__side" :class="{'vx-field-edit__side--empty': !$slots.old && (oldEmpty || !old)}">
      <div class="vx-diff-side-label">{{ oldLabel || vx.diffOld }}</div>
      <div v-if="$slots.old || (old && !oldEmpty)" class="pa-3"><slot name="old">{{ old }}</slot></div>
      <div v-else class="vx-diff-empty" data-diff-empty><span><i class="mdi mdi-circle-off-outline"/>{{ vx.diffEmptySide }}</span></div>
    </div>
    <div class="vx-field-edit__gutter">
      <button v-if="changed" type="button" :title="takeTitle || vx.diffRevert" data-field-take @click="take">›</button>
    </div>
    <div class="vx-field-edit__side">
      <div class="vx-diff-side-label">{{ newLabel || vx.diffCurrent }}</div>
      <div class="pa-3" data-field-input>
        <slot :field="field" :form="form"/>
        <div v-if="error" class="text-error text-caption" data-field-error>{{ error }}</div>
      </div>
    </div>
  </div>
</template>

<style>
.vx-field-edit { display: grid; grid-template-columns: minmax(0, 1fr) 34px minmax(0, 1fr); flex: 1 1 auto; min-height: 100%; }
/* what is drawn again by the server, as high as its view */
[data-history-view] > .go-plaid-portal { min-height: 100%; display: flex; flex-direction: column; }
[data-history-view] > .go-plaid-portal > * { flex: 1 0 auto; }
.vx-field-edit__side { min-width: 0; overflow-x: auto; overflow-wrap: anywhere; }
.vx-field-edit__side--empty { display: flex; flex-direction: column; overflow: visible; }
.vx-field-edit__side--empty > .vx-diff-empty { flex: 1 1 auto; }
.vx-field-edit__gutter { border-inline: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)); padding-top: 38px; text-align: center; }
.vx-field-edit__gutter button { width: 22px; height: 20px; line-height: 16px; border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)); border-radius: 4px; color: rgb(var(--v-theme-primary)); }
</style>
