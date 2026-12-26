<script setup lang="ts">
// The button of the plugin data on the bar of vx-tiptap-editor
// (go-rvq/rvq#38): rvq mdkit's panel Dados — the Sheets and the charts of the
// context of the text (its editor's data-mdkit-data-context), found as one
// types —; chosen, its reference put at the cursor.
import type {Editor} from '@tiptap/vue-3'
import {mdiDatabaseOutline} from '@mdi/js'
import {ActionButton} from 'vuetify-pro-tiptap'
import {ref} from 'vue'
import {DataPicker, DataPickerPanel, dataContext, dataTableAt} from '@rvq/mdkit'
import {useI18n} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import {useToolWindow} from './toolWindow'

const props = defineProps<{ editor: Editor, disabled?: boolean }>()
const {t} = useI18n()
const words = mdkitWords(t)
const picker = ref<any>(null)
const context = ref('')
// the table under the cursor: offered to be made a Sheet
const table = ref<{ text: string, format: string } | null>(null)
// its window: a panel of the editor's host, else the dialog
const win = useToolWindow(picker, () => ({id: 'data', label: words.data.button, icon: 'mdi-database-outline',
  component: DataPickerPanel, props: {words: words.data, context: context.value, table: table.value}}))

function open() {
  context.value = dataContext(props.editor.view.dom as Element)
  const found = dataTableAt(props.editor)
  table.value = found && found.markdown ? {text: found.markdown, format: 'markdown'} : null
  win((r: { kind: string, ref: string, made?: boolean }) => {
    const chain = props.editor.chain().focus() as any
    // a table made a Sheet: its reference in its place
    if (r.made && found) chain.replaceWithDataRef(r, found.from, found.to).run()
    else chain.insertDataRef(r).run()
  })
}
</script>

<template>
  <ActionButton :rawIcon="`svg:${mdiDatabaseOutline}`" :editor="editor" :tooltip="words.data.button" :disabled="disabled"
                :action="open" data-tiptap-plugin="data"/>
  <DataPicker ref="picker" :words="words.data" :context="context" :table="table"/>
</template>
