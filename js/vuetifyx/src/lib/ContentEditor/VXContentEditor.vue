<script setup lang="ts">
// vx-content-editor: the editor of a content (go-rvq/rvq#37) — rich text
// (vx-tiptap-editor) or Markdown (vx-markdown-editor) by its format, in the
// same host of panels. Every other attribute (its value, label, hint,
// errors, fill, panels-float-wide; the rich one's plugins, citations,
// annotations; the Markdown one's preview, upload) goes to the editor.
import VXTipTapEditor from '@/lib/TipTap/VXTipTapEditor'
import VXMarkdownEditor from '@/lib/MarkdownEditor/VXMarkdownEditor.vue'

defineOptions({inheritAttrs: false})
withDefaults(defineProps<{
  // format: "markdown", the Markdown one; else ("rich", "html"…), the rich
  // text one
  format?: string
}>(), {format: 'rich'})
</script>

<template>
  <VXMarkdownEditor v-if="format === 'markdown'" v-bind="$attrs" data-vx-content-editor="markdown"/>
  <VXTipTapEditor v-else v-bind="$attrs" data-vx-content-editor="rich"/>
</template>
