<script setup lang="ts">
// vx-markdown-editor: a text in Markdown in the admin — rvq mdkit's editor
// (tables, footnotes, files included, pictures, preview, help) with its
// label, hint and errors as a field's, its words the page's vue-i18n's (vx
// Mdkit…). preview and upload: rvq admin/presets/fields/markdown's events (a
// function), or addresses.
// In the host of its panels (EditorPanels, go-rvq/rvq#37), as the rich text
// editor: its structure (the headings of the text) on the left, its preview
// on the right, the windows of its tools (the table, the footnotes, the
// link…) in the panel of the tools, its words in the footer of the dock.
// Tabs beside the editor in the middle of the dock (mainTabs: a review of
// the text, say), each its slot tab-<id>: the editor kept while another is
// shown (its cursor, its history), the tab chosen kept (tabsKey).
import {computed, h, inject, nextTick, onMounted, onBeforeUnmount, ref, watch} from 'vue'
import {MarkdownEditor, config, configure, textStyle} from '@rvq/mdkit'
import {useI18n} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import {EditorPanels, type EditorPanelDef, type EditorPanelsApi, type EditorTool} from '@/lib/TipTap/EditorPanels'
import {cardName} from '@/lib/compare/cards'
import {compareSlotKey, markdownSide} from '@/lib/compare/sides'
import {markdownHeadings} from '@/lib/MarkdownEditor/headings'

const props = withDefaults(defineProps<{
  modelValue?: string
  label?: string
  helpHref?: string
  // the guide of the Sheets (the help of the formulas of the table builder)
  sheetsHelpHref?: string
  // the guide of the formulas (the help of the formula panel)
  formulasHelpHref?: string
  helpDoc?: string
  hint?: string
  errorMessages?: string[] | string
  rows?: number | string
  disabled?: boolean
  placeholder?: string
  preview?: string | ((text: string) => Promise<string>)
  upload?: string | ((body: FormData) => Promise<any>)
  // fill: the height of its area, its text scrolled in it (go-rvq/rvq#41)
  fill?: boolean
  // panelsFloatWide: in a wide area too, its panels float over the text
  // (EditorPanels floatWide); false, beside it
  panelsFloatWide?: boolean
  // mainTabs: the tabs beside the editor's (the first, its source), each
  // drawn by its slot tab-<id>; count, a number on its label
  mainTabs?: {id: string, label: string, icon?: string, count?: number}[]
  // tabsKey: where the tab chosen is kept (the browser's); none, not kept
  tabsKey?: string
}>(), {fill: false, panelsFloatWide: true, mainTabs: () => [], tabsKey: '', modelValue: '', label: '', helpHref: '', sheetsHelpHref: '', formulasHelpHref: '', helpDoc: '', hint: '', errorMessages: () => [], rows: 8, disabled: false, placeholder: '', preview: '', upload: ''})
// the guide of the Sheets, the table builder's help
if (props.sheetsHelpHref) configure({sheetsHelp: props.sheetsHelpHref})
if (props.formulasHelpHref) configure({formulasHelp: props.formulasHelpHref})

const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()
const {t} = useI18n()
const words = mdkitWords(t)
configure({words})
textStyle()

// the editor: its ? opens the guide (helpDoc) in its dialog
const editor = ref<any>(null)
// a side of a comparison (vx-editor-compare): the editor alone, whole
const compare = inject(compareSlotKey, null)
if (compare) {
  const cm = () => editor.value?.mde?.codemirror
  onMounted(() => {
    // all of its lines drawn: each has its height
    cm().setOption('viewportMargin', Infinity)
    cm().on('change', compare.changed)
    cm().on('update', compare.changed)
    compare.ready(markdownSide(cm, {titleOf: (n) => cardName(n, t)}))
  })
  onBeforeUnmount(() => compare.ready(null))
}
// the host of its panels
const host = ref<EditorPanelsApi | null>(null)

const errors = computed(() => (Array.isArray(props.errorMessages) ? props.errorMessages : props.errorMessages ? [props.errorMessages] : []))

// openTool opens the window of a tool of the editor in the panel of the
// tools of the host
const openTool = (tool: EditorTool, ...args: any[]) => host.value?.tool(tool, ...args)

// the headings of the text, its structure
const headings = computed(() => markdownHeadings(props.modelValue || ''))

// its preview: rendered by the editor (its preview: the server's) while its
// panel is open, a moment after the text stops changing
const previewHtml = ref('')
let timer: any = null
const render = () => {
  clearTimeout(timer)
  if (!props.preview || !host.value?.isOpen('preview')) return
  timer = setTimeout(async () => {
    const ed = editor.value
    if (ed && typeof ed.renderHTML === 'function') previewHtml.value = await ed.renderHTML(props.modelValue || '')
  }, 400)
}
watch(() => [props.modelValue, host.value?.isOpen('preview')], render)
onBeforeUnmount(() => clearTimeout(timer))

const panelDefs = computed<EditorPanelDef[]>(() => [
  {id: 'structure', label: t('editorStructure'), icon: 'mdi-format-list-bulleted-type', side: 'left',
    render: () => headings.value.length
      ? h('div', {class: 'vx-md-structure', 'data-md-structure': ''}, headings.value.map((hd) =>
        h('div', {class: 'vx-md-structure__item', style: {paddingLeft: (hd.level - 1) * 12 + 8 + 'px'},
          'data-md-heading': hd.line, onClick: () => editor.value?.goToLine(hd.line)}, hd.text)))
      : h('div', {class: 'text-medium-emphasis text-body-2 pa-2'}, t('editorStructureNone'))},
  ...(props.preview ? [{id: 'preview', label: t('preview'), icon: 'mdi-eye-outline', side: 'right' as const,
    // the text's style (mdkit's textClass), as the editor's own preview
    render: () => h('div', {class: ['vx-md-preview pa-3', config.textClass], 'data-md-preview': '', innerHTML: previewHtml.value})}] : [])
])

// the tab shown: the editor's ('editor') or one of mainTabs, kept by tabsKey
const storeKey = () => (props.tabsKey ? 'vx-markdown.tab.' + props.tabsKey : '')
const readTab = () => {
  try {
    const v = storeKey() ? localStorage.getItem(storeKey()) || '' : ''
    return props.mainTabs.some((x) => x.id === v) ? v : 'editor'
  } catch (e) {
    return 'editor'
  }
}
const tab = ref(readTab())
watch(tab, (v) => {
  try {
    if (storeKey()) localStorage.setItem(storeKey(), v)
  } catch (e) { /* not kept */ }
  // the editor shown again: its text measured anew (CodeMirror)
  if (v === 'editor') nextTick(() => editor.value?.mde?.codemirror.refresh())
})

// the words of the text, in the footer of the dock
const counts = computed(() => {
  const text = (props.modelValue || '').trim()
  return {words: text ? text.split(/\s+/).length : 0, characters: (props.modelValue || '').length}
})
</script>

<template>
  <div v-if="compare" class="vx-markdown-editor vx-markdown-editor--compare" :class="{'vx-markdown-editor--read': !compare.editable}" data-vx-markdown-editor>
    <MarkdownEditor ref="editor" :help-doc="helpDoc" :help-href="helpHref" :help-words="words.help" :model-value="modelValue"
                    :words="words.markdown" :bar-words="words.rich" :rows="3" :disabled="!compare.editable" :preview="preview" :upload="upload"
                    @update:model-value="(v: string) => emit('update:modelValue', v)"/>
  </div>
  <div v-else class="vx-markdown-editor" :class="{'vx-markdown-editor--error': errors.length, 'vx-markdown-editor--fill': fill, 'mb-4': !fill}" data-vx-markdown-editor>
    <div v-if="label || helpHref || helpDoc" class="d-flex align-center text-caption text-medium-emphasis mb-1">
      <span>{{ label }}</span>
      <VBtn v-if="helpDoc" icon="mdi-help-circle-outline" size="x-small" variant="text" density="comfortable" class="ms-1"
            @click="editor && editor.openHelp()" data-markdown-help-link>
        <VIcon icon="mdi-help-circle-outline"/>
        <VTooltip activator="parent" location="top" :text="words.blocks.editorGuide"/>
      </VBtn>
      <VBtn v-else-if="helpHref" icon="mdi-help-circle-outline" size="x-small" variant="text" density="comfortable" class="ms-1"
            :href="helpHref" target="_blank" rel="noopener" data-markdown-help-link>
        <VIcon icon="mdi-help-circle-outline"/>
        <VTooltip activator="parent" location="top" :text="words.blocks.editorGuide"/>
      </VBtn>
    </div>
    <!-- the dock in its box: a border, as the rich text editor's card -->
    <div class="vx-markdown-editor__box" :class="{'vx-markdown-editor__box--error': errors.length}">
    <EditorPanels ref="host" :panels="panelDefs" storage-key="vx-markdown.panels" :float-wide="panelsFloatWide"
                  @focus-editor="() => editor && editor.mde && editor.mde.codemirror.focus()">
      <div class="vx-md-main" data-md-main>
        <!-- its tabs: the editor's (its source), then the others -->
        <VTabs v-if="mainTabs.length" v-model="tab" density="compact" color="primary" class="vx-md-main__tabs" data-md-tabs>
          <VTab value="editor" data-md-tab="editor">
            <VIcon start icon="mdi-language-markdown-outline"/>{{ t('editorSource') }}
          </VTab>
          <VTab v-for="tb in mainTabs" :key="tb.id" :value="tb.id" :data-md-tab="tb.id">
            <VIcon v-if="tb.icon" start :icon="tb.icon"/>{{ tb.label }}
            <VChip v-if="tb.count" size="x-small" color="warning" variant="tonal" class="ms-2">{{ tb.count }}</VChip>
          </VTab>
        </VTabs>
        <div v-show="tab === 'editor'" class="vx-md-main__pane" data-md-tab-pane="editor">
          <MarkdownEditor ref="editor" :help-doc="helpDoc" :help-href="helpHref" :help-words="words.help" :model-value="modelValue" @update:model-value="(v: string) => emit('update:modelValue', v)"
                          :words="words.markdown" :bar-words="words.rich" :rows="rows" :disabled="disabled"
                          :placeholder="placeholder" :invalid="errors.length > 0" :preview="preview" :upload="upload"
                          :open-tool="openTool"/>
        </div>
        <div v-for="tb in mainTabs" :key="tb.id" v-show="tab === tb.id" class="vx-md-main__pane" :data-md-tab-pane="tb.id">
          <slot :name="'tab-' + tb.id"/>
        </div>
      </div>
      <template #footer>
        <span class="text-overline" data-vx-words>{{ counts.words }} {{ t('editorWords') }}</span>
        <span class="text-overline" data-vx-characters>{{ counts.characters }} {{ t('editorCharacters') }}</span>
      </template>
    </EditorPanels>
    </div>
    <div v-for="e in errors" :key="e" class="text-caption text-error mt-1">{{ e }}</div>
    <div v-if="hint && !errors.length" class="text-caption text-medium-emphasis mt-1">{{ hint }}</div>
  </div>
</template>

<style>
/* the structure of the text: its headings, a click goes to one */
.vx-md-structure__item { cursor: pointer; padding: 2px 8px; font-size: .875rem; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.vx-md-structure__item:hover { background: rgba(var(--v-theme-on-surface), .06); }
.vx-md-preview { overflow: auto; height: 100%; }
/* its box: the border of the rich text editor's card (its color the
   error's when invalid); EasyMDE's own border inside it, none */
.vx-markdown-editor__box { border: thin solid rgba(var(--v-border-color), var(--v-border-opacity)); border-radius: 4px; overflow: hidden; }
.vx-markdown-editor__box--error { border-color: rgb(var(--v-theme-error)); }
.vx-markdown-editor__box .EasyMDEContainer .CodeMirror,
.vx-markdown-editor__box .editor-toolbar { border-left: 0; border-right: 0; border-radius: 0; }
.vx-markdown-editor__box .editor-toolbar { border-top: 0; }
.vx-markdown-editor__box .EasyMDEContainer .CodeMirror { border-bottom: 0; }
/* the old side of a comparison: read, no bar */
.vx-markdown-editor--read .editor-toolbar { display: none; }
.vx-markdown-editor--read .mdkit-markdown-editor.disabled { opacity: 1; pointer-events: auto; }
/* fill (go-rvq/rvq#41): the editor the height of its area — the dock and
   mdkit's EasyMDE (toolbar, text, status bar) a column, its text the rest,
   scrolled */
.vx-markdown-editor--fill { display: flex; flex-direction: column; height: 100%; min-height: 0; }
.vx-markdown-editor--fill > .vx-markdown-editor__box { flex: 1 1 0; min-height: 0; display: flex; flex-direction: column; }
.vx-markdown-editor--fill .vx-ep-frame { flex: 1 1 0; min-height: 0; }
.vx-markdown-editor--fill .vx-ep { flex: 1 1 auto; min-height: 0; }
.vx-markdown-editor--fill .vx-ep__editor { display: flex; flex-direction: column; min-height: 0; }
.vx-markdown-editor--fill .vx-md-main,
.vx-markdown-editor--fill .vx-md-main__pane:not([style*="display: none"]) { flex: 1 1 0; min-height: 0; display: flex; flex-direction: column; }
.vx-md-main__tabs { border-bottom: thin solid rgba(var(--v-border-color), var(--v-border-opacity)); flex: 0 0 auto; }
.vx-markdown-editor--fill .mdkit-markdown-editor,
.vx-markdown-editor--fill .EasyMDEContainer { flex: 1 1 0; min-height: 0; display: flex; flex-direction: column; }
.vx-markdown-editor--fill .EasyMDEContainer .CodeMirror { flex: 1 1 0; min-height: 0; height: auto; }
.vx-markdown-editor--fill .EasyMDEContainer .CodeMirror-scroll { min-height: 0 !important; }
</style>
