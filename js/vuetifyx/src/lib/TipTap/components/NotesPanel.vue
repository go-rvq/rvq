<script setup lang="ts">
// The panel Notes of vx-tiptap-editor (go-rvq/rvq#37): the footnotes of the
// text by their numbers — the text of each, how many references point at
// it —, followed as it is written; one clicked, its first reference (seen,
// selected); ✎ the footnotes builder on it; New note, the builder at the
// cursor. A reference with no text and a note with no reference are told.
import type {Editor} from '@tiptap/vue-3'
import {onBeforeUnmount, onMounted, shallowRef} from 'vue'
import {useI18n} from '@/lib/locale'

const props = defineProps<{ editor: Editor }>()
const {t} = useI18n()

interface NoteRow { label: string, number: number | null, text: string, refs: number, pos: number | null, hasText: boolean }
const rows = shallowRef<NoteRow[]>([])

// textOf is the text of the HTML of a note (parsed in a document of its
// own, inert: nothing of it loaded nor run)
const textOf = (html: string) =>
  (new DOMParser().parseFromString(html || '', 'text/html').body.textContent || '').replace(/\s+/g, ' ').trim()

// read: the references (their order, their first place, their count) and
// the notes of the document
function read() {
  const refs = new Map<string, { number: number, pos: number, count: number }>()
  let notes: { label: string, html: string }[] = []
  props.editor.state.doc.descendants((node, pos) => {
    if (node.type.name === 'footnoteRef') {
      const r = refs.get(node.attrs.label)
      if (r) r.count++
      else refs.set(node.attrs.label, {number: refs.size + 1, pos, count: 1})
    } else if (node.type.name === 'footnotes') {
      notes = node.attrs.notes || []
    }
    return true
  })
  const html = new Map(notes.map((n) => [n.label, n.html]))
  const out: NoteRow[] = [...refs].map(([label, r]) => ({label, number: r.number, refs: r.count, pos: r.pos,
    text: textOf(html.get(label) || ''), hasText: html.has(label)}))
  for (const n of notes) {
    if (!refs.has(n.label)) out.push({label: n.label, number: null, refs: 0, pos: null, text: textOf(n.html), hasText: true})
  }
  rows.value = out
}

const storage = () => (props.editor.storage as any).mdkitFootnotes

function go(r: NoteRow) {
  if (r.pos == null) return edit(r)
  props.editor.chain().focus().setNodeSelection(r.pos).scrollIntoView().run()
}

function edit(r: NoteRow) {
  storage()?.open?.(r.label, r.pos)
}

function add() {
  storage()?.open?.()
}

defineExpose({add, rows})

onMounted(() => {
  read()
  props.editor.on('update', read)
})
onBeforeUnmount(() => props.editor.off('update', read))
</script>

<template>
  <div class="vx-notes" data-vx-notes>
    <div v-if="!rows.length" class="text-body-2 text-medium-emphasis pa-3">{{ t('editorNotesNone') }}</div>
    <v-list v-else density="compact" class="py-1">
      <v-list-item v-for="r in rows" :key="r.label" :data-note="r.label" @click="go(r)">
        <template #prepend>
          <span class="vx-notes__n text-primary font-weight-bold me-3">{{ r.number ?? '–' }}</span>
        </template>
        <v-list-item-title class="text-body-2">
          <span v-if="r.text">{{ r.text }}</span>
          <span v-else class="text-error font-italic" data-note-no-text>{{ t('editorNoteNoText') }}</span>
        </v-list-item-title>
        <v-list-item-subtitle v-if="!r.refs" class="text-warning" data-note-no-ref>{{ t('editorNoteNoRef') }}</v-list-item-subtitle>
        <template #append>
          <span v-if="r.refs > 1" class="text-caption text-medium-emphasis me-1" :data-note-refs="r.refs">×{{ r.refs }}</span>
          <v-btn icon="mdi-pencil-outline" size="x-small" variant="text" :title="t('editorNoteEdit')" @click.stop="edit(r)" data-note-edit/>
        </template>
      </v-list-item>
    </v-list>
  </div>
</template>

<style scoped>
.vx-notes__n { min-width: 1.5em; text-align: right; display: inline-block; }
</style>
