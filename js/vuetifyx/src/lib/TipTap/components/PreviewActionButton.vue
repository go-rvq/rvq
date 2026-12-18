<script setup lang="ts">
// The preview of vx-tiptap-editor (its slot preview): in the panel of the
// editor's host (go-rvq/rvq#37), else in its dialog.
import type {Editor} from '@tiptap/vue-3'
import {mdiEye} from '@mdi/js'
import {inject, markRaw} from 'vue'
import Dialog from '@/lib/Dialog.vue'
import {useI18n} from '@/lib/locale'
import {EditorPanelsKey} from '../EditorPanels'
import {PreviewPanel} from './toolDialogs'

import {ActionButton} from 'vuetify-pro-tiptap'

const props = withDefaults(defineProps<Props>(), {
  disabled: false
})

interface Props {
  editor: Editor
  disabled?: boolean
  component?:any
  componentProps?:Object
}

const { t } = useI18n()
const title = t('preview')
const host = inject(EditorPanelsKey, null)

function openPanel() {
  host?.tool({id: 'preview', label: title, icon: 'mdi-eye', component: PreviewPanel,
    props: {title, component: props.component && markRaw(props.component), editor: props.editor, componentProps: props.componentProps, t}})
}
</script>

<template>
  <ActionButton v-if="component && host" :editor="editor" :tooltip="title" :disabled="disabled" :action="openPanel" data-tiptap-preview>
    <VIcon>{{ `svg:${mdiEye}` }}</VIcon>
  </ActionButton>
  <Dialog expandable closable :title="title" density="compact" v-else-if="component">
    <template #activator="{props: activatorProps}">
      <ActionButton :editor="editor" :tooltip="title" :disabled="disabled" v-bind="activatorProps">
        <VIcon>{{ `svg:${mdiEye}` }}</VIcon>
      </ActionButton>
    </template>
    <template #body>
      <component :is="component" :editor="editor" :t="t" v-bind="componentProps || {}" />
    </template>
  </Dialog>
</template>
