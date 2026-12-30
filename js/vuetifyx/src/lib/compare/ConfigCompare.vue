<script setup lang="ts">
// The settings of the cards of a change (config.ts) — tables, data, diagrams,
// tabs… — in the diff browser, as the fields of a record: a tree of the
// properties that changed, each one's two values side by side, the current's
// edited by the input of what it is (an icon's, a color's…); an HTML (the content
// of a tab) in its editor again.
import {computed, reactive, resolveComponent} from 'vue'
import {VBtn, VCard, VDialog, VIcon, VSelect, VSpacer, VSwitch, VTextField, VToolbar, VToolbarTitle} from 'vuetify/components'
import {useI18n, useVxMessages} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import VXDiffBrowser from '@/lib/VXDiffBrowser'
import VXIconInput from '@/lib/VXIconInput'
import EditorCompare from './EditorCompare.vue'
import FieldEdit from './FieldEdit.vue'
import {configOf, type ConfigWords, type Prop, type PropKind} from './config'

const props = defineProps<{
  // the cards, in pairs (their JSON), and what each is called
  pairs: {old: any, current: any, title: string}[]
  editable?: boolean
  oldLabel?: string
  newLabel?: string
  toNewTitle?: string
  toOldTitle?: string
  // the plugins of the editor of an HTML
  editorProps?: Record<string, any>
}>()
const emit = defineEmits<{ (e: 'apply', nodes: any[]): void, (e: 'close'): void }>()

const vx = useVxMessages()
const {t} = useI18n()
const m = mdkitWords(t)
const words = computed<ConfigWords>(() => {
  const g = m.widgets, d = m.data
  return {
    cells: vx.value.diffCells, row: vx.value.diffRow, align: g.align, title: g.title, description: g.description, color: g.color,
    iconLeft: g.iconLeft, iconRight: g.iconRight, newTab: g.newTab, group: g.group, link: g.link, tab: g.tab, content: g.content,
    reference: vx.value.diffReference, columns: d.columns, rows: d.maxRows, size: d.size, source: m.blocks.source,
    layout: vx.value.diffLayout, widths: vx.value.diffWidths, merged: vx.value.diffMerged, formulas: t('mdkitTableSheetStyle'), name: t('mdkitTableSheetName'), columnNames: t('mdkitTableSheetCols'),
    pinned: t('mdkitTableSheetPin'), collapsed: t('mdkitTableCollapsed'),
    names: {title: g.title, href: g.link, target: vx.value.diffReference, description: g.description, color: g.color, iconLeft: g.iconLeft,
      iconRight: g.iconRight, newTab: g.newTab, align: g.align, size: d.size, caption: d.caption, latex: 'LaTeX', src: vx.value.diffAddress, alt: t('imageAlt'), width: vx.value.diffWidth, height: vx.value.diffHeight}
  }
})

const nodes = props.pairs.map((p) => JSON.parse(JSON.stringify(p.current)))
const all: Prop[] = props.pairs.flatMap((p, i) =>
  configOf(p.old, nodes[i], words.value, props.pairs.length > 1 ? (i + 1) + ' · ' + p.title : ''))
const files = all.map((p) => p.file)
const kinds: Record<string, PropKind | undefined> = Object.fromEntries(all.map((p) => [p.file.path, p.kind]))
// the choices of a kind
const choices = computed<Record<string, {title: string, value: string}[]>>(() => {
  const g = m.widgets as any
  const of = (values: string[], title: (v: string) => string) => values.map((value) => ({value, title: title(value)}))
  return {
    color: of(['', 'primary', 'secondary', 'success', 'info', 'warning', 'error'], (v) => g[v || 'default']),
    align: of(['start', 'center', 'end', 'stretch'], (v) => g[v]),
    size: of(['', 's', 'm', 'l'], (v) => v.toUpperCase() || g.default),
    formulas: of(['sheet', 'gad'], (v) => t(v === 'gad' ? 'mdkitTableSheetStyleGad' : 'mdkitTableSheetStyleSheet'))
  }
})
const edited = reactive<Record<string, any>>({})
const changed = computed(() => Object.keys(edited).length > 0)
const title = computed(() => vx.value.diffConfig + (props.pairs.length === 1 ? ': ' + props.pairs[0].title : ''))
const editorComp = resolveComponent('vx-tiptap-editor')

function apply() {
  for (const p of all) if (p.set && typeof edited[p.file.editKey!] === 'string') p.set(edited[p.file.editKey!])
  emit('apply', nodes)
}
</script>

<template>
  <v-dialog model-value max-width="1400" width="92vw" data-vx-config-compare @update:model-value="emit('close')">
    <v-card>
      <v-toolbar density="compact">
        <v-toolbar-title class="text-subtitle-1">{{ title }}</v-toolbar-title>
        <v-spacer/>
        <v-btn v-if="editable" variant="flat" color="primary" class="text-none me-2" :disabled="!changed" data-config-apply @click="apply">{{ m.data.apply }}</v-btn>
        <v-btn icon="mdi-close" density="comfortable" :title="t('close')" data-config-close @click="emit('close')"/>
      </v-toolbar>
      <div class="pa-3">
        <VXDiffBrowser :files="files" height="65vh" :files-title="vx.diffConfigProps" :old-label="oldLabel || vx.diffOld" :new-label="newLabel || vx.diffCurrent"
          :edited="editable ? edited : undefined" :both="editable" v-bind="{...(toNewTitle ? {revertText: toNewTitle} : {}), ...(toOldTitle ? {toOldText: toOldTitle} : {})}"
          :alt-view="(f: any) => f.language === 'html' || (editable && !!kinds[f.path])">
          <template #view="{file}: any">
            <FieldEdit v-if="kinds[file.path]" :key="file.path" :edited="edited" :name="file.editKey" :value="file.new" :old="file.old" text
              :old-label="oldLabel" :new-label="newLabel" :take-title="toNewTitle" style="flex: 1 1 auto">
              <template v-if="file.old || kinds[file.path] === 'bool'" #old>
                <v-switch v-if="kinds[file.path] === 'bool'" :model-value="file.old === 'true'" readonly color="primary" density="compact" hide-details/>
                <span v-else-if="kinds[file.path] === 'icon'"><v-icon :icon="file.old" class="me-2"/>{{ file.old }}</span>
                <span v-else>{{ choices[kinds[file.path]!]?.find((c) => c.value === file.old)?.title || file.old }}</span>
              </template>
              <template #default="{field}: any">
                <v-switch v-if="kinds[file.path] === 'bool'" :model-value="field.value === 'true'" color="primary" density="compact" hide-details
                  @update:model-value="(v: any) => (field.value = v ? 'true' : '')"/>
                <VXIconInput v-else-if="kinds[file.path] === 'icon'" :model-value="field.value" variant="outlined" density="compact" clearable
                  @update:model-value="(v: any) => (field.value = v || '')"/>
                <v-select v-else-if="choices[kinds[file.path]!]" v-model="field.value" :items="choices[kinds[file.path]!]" variant="outlined"
                  density="compact" hide-details/>
                <v-text-field v-else v-model="field.value" :type="kinds[file.path] === 'number' ? 'number' : 'text'" variant="outlined"
                  density="compact" hide-details/>
              </template>
            </FieldEdit>
            <EditorCompare v-else :old-label="oldLabel" :new-label="newLabel" :editable="editable && !!file.editKey" :to-new-title="toNewTitle" :to-old-title="toOldTitle">
              <template #old><component :is="editorComp" v-bind="editorProps" output="html" :model-value="file.old"/></template>
              <template #current><component :is="editorComp" v-bind="editorProps" output="html" :model-value="edited[file.editKey] ?? file.new"
                @update:model-value="(v: string) => (edited[file.editKey] = v)"/></template>
            </EditorCompare>
          </template>
        </VXDiffBrowser>
      </div>
    </v-card>
  </v-dialog>
</template>
