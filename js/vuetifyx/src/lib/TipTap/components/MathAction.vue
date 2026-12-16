<script setup lang="ts">
// The button of the plugin math on the bar of vx-tiptap-editor: the window of
// a formula (rvq mdkit's BlockForm: its LaTeX, in the line or on a line of
// its own, its preview) — a panel of the editor's host, else a dialog —, put
// at the cursor, or the one clicked changed (or taken out).
import type {Editor} from '@tiptap/vue-3'
import {mdiSigma} from '@mdi/js'
import {ActionButton} from 'vuetify-pro-tiptap'
import {onBeforeUnmount, onMounted, ref} from 'vue'
import {BlockDialog, BlockPanel, loadVendor} from '@rvq/mdkit'
import {useI18n} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import {useToolWindow} from './toolWindow'

const props = defineProps<{ editor: Editor, disabled?: boolean }>()
const {t} = useI18n()
const words = mdkitWords(t).blocks
const dialog = ref<any>(null)
const win = useToolWindow(dialog, () => ({id: 'formula', label: words.formula, icon: 'mdi-sigma', component: BlockPanel, props: {words}}))

// open: a formula (latex, block) there at pos, else a new one
function open(latex = '', pos: number | null = null, block = false) {
  win('math', {text: latex, block, there: pos !== null}, (v: {text: string, block: boolean} | null) => {
    const c: any = props.editor.chain().focus()
    if (pos === null) {
      if (v) (v.block ? c.insertBlockMath({latex: v.text}) : c.insertInlineMath({latex: v.text})).run()
      return
    }
    const node = props.editor.state.doc.nodeAt(pos)
    const wasBlock = node?.type.name === 'blockMath'
    if (!v) {
      ;(wasBlock ? c.deleteBlockMath({pos}) : c.deleteInlineMath({pos})).run()
    } else if (wasBlock === v.block) {
      ;(v.block ? c.updateBlockMath({latex: v.text, pos}) : c.updateInlineMath({latex: v.text, pos})).run()
    } else {
      // another kind: out, the new one in its place
      ;(wasBlock ? c.deleteBlockMath({pos}) : c.deleteInlineMath({pos}))
        [v.block ? 'insertBlockMath' : 'insertInlineMath']({latex: v.text, pos}).run()
    }
  })
}

onMounted(() => {
  // KaTeX's styles (its fonts): the page's copy (mdkit-vendor)
  loadVendor('katex-css', '').catch(() => {})
  const storage = (props.editor.storage as any).mdkitMath
  if (storage) storage.open = open
})
onBeforeUnmount(() => {
  const s = (props.editor.storage as any).mdkitMath
  if (s && s.open === open) s.open = null
})
</script>

<template>
  <ActionButton :rawIcon="`svg:${mdiSigma}`" :editor="editor" :tooltip="words.formula" :disabled="disabled"
                :action="() => open()" data-tiptap-plugin="math"/>
  <BlockDialog ref="dialog" :words="words" data-tiptap-math/>
</template>
