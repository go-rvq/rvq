<script setup lang="ts">
// The button ⛶ of the bar: the editor in its studio (extensions/studio.ts).
import type {Editor} from '@tiptap/vue-3'
import {mdiFullscreen} from '@mdi/js'
import {ActionButton} from 'vuetify-pro-tiptap'
import {useI18n} from '@/lib/locale'

const props = defineProps<{ editor: Editor, disabled?: boolean, onOpen?: () => void }>()
const {t} = useI18n()
</script>

<template>
  <ActionButton :rawIcon="`svg:${mdiFullscreen}`" :editor="editor" :tooltip="t('studioOpen')" :disabled="disabled"
                :action="() => props.onOpen?.()" data-tiptap-studio/>
</template>
