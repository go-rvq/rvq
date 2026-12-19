<script setup lang="ts">
// The panel Structure of vx-tiptap-editor (go-rvq/rvq#37): the headings of
// the text, indented by their level, followed as it is written; one clicked,
// the text there (its heading selected, seen). A table collapsed (its card:
// go-rvq/rvq#37) is an item too, chosen whole.
import type {Editor} from '@tiptap/vue-3'
import {onBeforeUnmount, onMounted, shallowRef} from 'vue'
import {NodeSelection} from '@tiptap/pm/state'
import {useI18n} from '@/lib/locale'

const props = defineProps<{ editor: Editor }>()
const {t} = useI18n()

interface Heading { level: number, text: string, pos: number, table?: boolean }
const headings = shallowRef<Heading[]>([])

// read: the headings of the document, in its order
function read() {
  const out: Heading[] = []
  props.editor.state.doc.descendants((node, pos) => {
    if (node.type.name === 'heading') {
      out.push({level: node.attrs.level || 1, text: node.textContent, pos})
      return false
    }
    if (node.type.name === 'table') {
      if (node.attrs.sheetCollapsed != null) {
        let sheet = false
        node.descendants((n) => { if (n.attrs && n.attrs.sheetFormula) sheet = true; return !sheet })
        const word = t(sheet ? 'editorCollapsedSheet' : 'editorCollapsedTable')
        out.push({level: 1, text: '▦ ' + word + (node.attrs.sheetName ? ' ' + node.attrs.sheetName : ''), pos, table: true})
      }
      return false
    }
    return true
  })
  headings.value = out
}

function go(h: Heading) {
  if (h.table) {
    props.editor.chain().focus().command(({tr}) => { tr.setSelection(NodeSelection.create(tr.doc, h.pos)); return true }).scrollIntoView().run()
    return
  }
  props.editor.chain().focus().setTextSelection(h.pos + 1).scrollIntoView().run()
}

onMounted(() => {
  read()
  props.editor.on('update', read)
})
onBeforeUnmount(() => props.editor.off('update', read))
</script>

<template>
  <div class="vx-structure" data-vx-structure>
    <div v-if="!headings.length" class="text-body-2 text-medium-emphasis pa-3">{{ t('editorStructureNone') }}</div>
    <v-list v-else density="compact" class="py-1">
      <v-list-item v-for="h in headings" :key="h.pos" :title="h.text || '—'" :style="{paddingInlineStart: (8 + (h.level - 1) * 14) + 'px'}"
                   :data-structure-level="h.level" :data-structure-table="h.table ? '' : undefined" @click="go(h)"/>
    </v-list>
  </div>
</template>
