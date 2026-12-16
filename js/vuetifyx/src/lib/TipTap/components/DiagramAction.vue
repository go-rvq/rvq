<script setup lang="ts">
// The button of the plugin diagrams on the bar of vx-tiptap-editor: the
// window of a diagram (rvq mdkit's BlockForm: its Mermaid source, its
// preview as it is written) — a panel of the editor's host, else a dialog
// —, put at the cursor, or the one clicked changed (or taken out).
import type {Editor} from '@tiptap/vue-3'
import {mdiSitemapOutline} from '@mdi/js'
import {ActionButton} from 'vuetify-pro-tiptap'
import {onBeforeUnmount, onMounted, ref} from 'vue'
import {BlockDialog, BlockPanel} from '@rvq/mdkit'
import {useI18n} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import {useToolWindow} from './toolWindow'

const props = defineProps<{ editor: Editor, disabled?: boolean }>()
const {t} = useI18n()
const words = mdkitWords(t).blocks
const dialog = ref<any>(null)
const win = useToolWindow(dialog, () => ({id: 'diagram', label: words.diagram, icon: 'mdi-sitemap-outline', component: BlockPanel, props: {words}}))

// open: a diagram (its source) there at pos, else a new one
function open(source = '', pos: number | null = null) {
  win('diagram', source ? {text: source, there: pos !== null} : {there: pos !== null}, (v: {text: string} | null) => {
    const c: any = props.editor.chain().focus()
    if (!v) {
      if (pos === null) return
      const node = props.editor.state.doc.nodeAt(pos)
      if (node) c.deleteRange({from: pos, to: pos + node.nodeSize}).run()
      return
    }
    ;(pos !== null ? c.updateDiagram(pos, v.text) : c.insertDiagram(v.text)).run()
  })
}

onMounted(() => {
  const storage = (props.editor.storage as any).mdkitDiagram
  if (storage) storage.open = open
})
onBeforeUnmount(() => {
  const s = (props.editor.storage as any).mdkitDiagram
  if (s && s.open === open) s.open = null
})
</script>

<template>
  <ActionButton :rawIcon="`svg:${mdiSitemapOutline}`" :editor="editor" :tooltip="words.diagram" :disabled="disabled"
                :action="() => open()" data-tiptap-plugin="diagrams"/>
  <BlockDialog ref="dialog" :words="words" data-tiptap-diagram/>
</template>
