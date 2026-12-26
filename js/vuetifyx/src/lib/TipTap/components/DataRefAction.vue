<script setup lang="ts">
// The button of the plugin data on the bar of vx-tiptap-editor
// (go-rvq/rvq#38): rvq mdkit's panel Dados — the Sheets and the charts of the
// context of the text (its editor's data-mdkit-data-context), found as one
// types —; chosen, its reference put at the cursor.
import type {Editor} from '@tiptap/vue-3'
import {mdiDatabaseOutline} from '@mdi/js'
import {ActionButton} from 'vuetify-pro-tiptap'
import {ref} from 'vue'
import {DataPicker, DataPickerPanel, dataContext} from '@rvq/mdkit'
import {useI18n} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import {useToolWindow} from './toolWindow'

const props = defineProps<{ editor: Editor, disabled?: boolean }>()
const {t} = useI18n()
const words = mdkitWords(t)
const picker = ref<any>(null)
const context = ref('')
// its window: a panel of the editor's host, else the dialog
const win = useToolWindow(picker, () => ({id: 'data', label: words.data.button, icon: 'mdi-database-outline',
  component: DataPickerPanel, props: {words: words.data, context: context.value}}))

function open() {
  context.value = dataContext(props.editor.view.dom as Element)
  win((r: { kind: string, ref: string }) => (props.editor.chain().focus() as any).insertDataRef(r).run())
}
</script>

<template>
  <ActionButton :rawIcon="`svg:${mdiDatabaseOutline}`" :editor="editor" :tooltip="words.data.button" :disabled="disabled"
                :action="open" data-tiptap-plugin="data"/>
  <DataPicker ref="picker" :words="words.data" :context="context"/>
</template>
