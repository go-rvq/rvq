<script setup lang="ts">
// The panel Citations of vx-tiptap-editor (go-rvq/rvq#37): the citations of
// the text in its order — each as the editor shows it (its name as the
// application resolves it: unavailable in red, why in its tooltip) —,
// followed as it is written and as their names come; one clicked, the
// citation in the text (seen, selected); ✎ its dialog on it; New citation,
// the dialog at the cursor.
import type {Editor} from '@tiptap/vue-3'
import {onBeforeUnmount, onMounted, shallowRef} from 'vue'
import {useI18n} from '@/lib/locale'
import {citationLabel, type CitationAttrs, type CitationsStorage} from '../plugins/citations'

const props = defineProps<{ editor: Editor }>()
const {t} = useI18n()

interface CitationRow { pos: number, attrs: CitationAttrs, label: string, state: string, hint: string }
const rows = shallowRef<CitationRow[]>([])

const storage = () => (props.editor.storage as any).citations as CitationsStorage | undefined

// read: the citations of the document, their names
function read() {
  const titles = storage()?.titles || {}
  const out: CitationRow[] = []
  props.editor.state.doc.descendants((node, pos) => {
    if (node.type.name === 'citation') {
      const a = node.attrs as CitationAttrs
      const ti = titles[a.key]
      out.push({pos, attrs: a, label: citationLabel(a, ti), state: ti?.state || 'ok', hint: ti?.hint || ''})
      return false
    }
    return true
  })
  rows.value = out
}

function go(r: CitationRow) {
  props.editor.chain().focus().setNodeSelection(r.pos).scrollIntoView().run()
}

function edit(r: CitationRow) {
  storage()?.open?.({...r.attrs}, r.pos)
}

function add() {
  storage()?.open?.()
}

defineExpose({add, rows})

onMounted(() => {
  read()
  props.editor.on('update', read)
  // the names that came (setCitationTitles)
  storage()?.views.add(read)
})
onBeforeUnmount(() => {
  props.editor.off('update', read)
  storage()?.views.delete(read)
})
</script>

<template>
  <div class="vx-citations" data-vx-citations>
    <div v-if="!rows.length" class="text-body-2 text-medium-emphasis pa-3">{{ t('editorCitationsNone') }}</div>
    <v-list v-else density="compact" class="py-1">
      <v-list-item v-for="r in rows" :key="r.pos" :data-citation-row="r.attrs.key" @click="go(r)">
        <template #prepend>
          <v-icon icon="mdi-format-quote-open" size="small" class="me-2" :color="r.state === 'unavailable' ? 'error' : undefined"/>
        </template>
        <v-list-item-title class="text-body-2" :class="{'text-error': r.state === 'unavailable'}" :title="r.hint || undefined">{{ r.label }}</v-list-item-title>
        <v-list-item-subtitle class="text-caption">@{{ r.attrs.key }}</v-list-item-subtitle>
        <template #append>
          <v-btn icon="mdi-pencil-outline" size="x-small" variant="text" :title="t('editorCitationEdit')" @click.stop="edit(r)" data-citation-edit/>
        </template>
      </v-list-item>
    </v-list>
  </div>
</template>
