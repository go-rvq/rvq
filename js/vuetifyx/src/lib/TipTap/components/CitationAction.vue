<script setup lang="ts">
// The button of the plugin citations on the bar of vx-tiptap-editor: the
// form of a citation (CitationForm) — in the panel of the editor's host
// (go-rvq/rvq#37), else in its dialog —, put at the cursor, or the one
// clicked changed (or taken out).
import type {Editor} from '@tiptap/vue-3'
import {mdiFormatQuoteOpen} from '@mdi/js'
import {ActionButton} from 'vuetify-pro-tiptap'
import {computed, markRaw, onMounted, ref} from 'vue'
import {dialogOf, panelOf} from '@rvq/mdkit'
import {useI18n} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import type {CitationAttrs} from '../plugins/citations'
import CitationForm from './CitationForm.vue'
import {useToolWindow} from './toolWindow'
import {keepSelection} from './toolDialogs'

const CitationDialog = markRaw(dialogOf(CitationForm, {name: 'VXTipTapCitationDialog', attrs: {'data-tiptap-citation-dialog': ''}}))
const CitationPanel = markRaw(panelOf(CitationForm, {name: 'VXTipTapCitationPanel', attrs: {'data-citation-panel': ''}}))

const props = defineProps<{ editor: Editor, disabled?: boolean }>()
const {t} = useI18n()
const words = mdkitWords(t).blocks
const dialog = ref<any>(null)
const storage = computed(() => (props.editor.storage as any).citations)
const win = useToolWindow(dialog, () => ({id: 'citation', label: words.citationTitle, icon: 'mdi-format-quote-open',
  component: CitationPanel, props: {editor: props.editor}}))

function open(a: CitationAttrs = {key: ''}, p: number | null = null) {
  const back = keepSelection(props.editor)
  win(a, p, (v: {attrs?: CitationAttrs, remove?: boolean}) => {
    if (!v) return
    // the chain made after the selection is back (it takes the state then)
    if (v.remove || p !== null) {
      // the one there still a citation (the text changed meanwhile: none)
      if (p === null || props.editor.state.doc.nodeAt(p)?.type.name !== 'citation') return
      const chain: any = props.editor.chain()
      if (v.remove) {
        chain.focus().command(({tr}: any) => {
          const node = tr.doc.nodeAt(p)
          if (node) tr.delete(p, p + node.nodeSize)
          return true
        }).run()
        return
      }
      // its name: the application's (asked by its view), not the item's
      chain.focus().command(({tr}: any) => {
        tr.setNodeMarkup(p, undefined, v.attrs)
        return true
      }).run()
      return
    }
    back()
    props.editor.chain().focus().insertContent({type: 'citation', attrs: v.attrs}).run()
  })
}

onMounted(() => {
  if (storage.value) storage.value.open = open
})
</script>

<template>
  <ActionButton :rawIcon="`svg:${mdiFormatQuoteOpen}`" :editor="editor" :tooltip="words.citation" :disabled="disabled"
                :action="() => open()" data-tiptap-plugin="citations"/>
  <component :is="CitationDialog" ref="dialog" :editor="editor"/>
</template>
