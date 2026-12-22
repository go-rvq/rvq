<script setup lang="ts">
// The buttons of the plugin fields on the bar of vx-tiptap-editor
// (go-rvq/rvq#45): Inserir campo — the menu of the fields of the editor, by
// group, searched by label, hint or name; one chosen, inserted — and the
// preview (the samples in place of the chips). "{" typed opens the same menu
// beside the cursor (editor.storage.fields.open), the "{" taken out by the
// field chosen; Esc keeps it.
import type {Editor} from '@tiptap/vue-3'
import {mdiCodeBraces, mdiEyeOutline, mdiEyeOffOutline} from '@mdi/js'
import {ActionButton} from 'vuetify-pro-tiptap'
import {computed, nextTick, onBeforeUnmount, onMounted, ref} from 'vue'
import {useI18n} from '@/lib/locale'
import {filterGroups, type FieldsStorage} from '../plugins/fields'

const props = defineProps<{ editor: Editor, disabled?: boolean }>()
const {t} = useI18n()
const open = ref(false)
const q = ref('')
// where the menu opens: beside the cursor ("{" typed), else under the button
const target = ref<[number, number] | undefined>(undefined)
const brace = ref(false)
const preview = ref(false)
const search = ref<any>(null)
const storage = (): FieldsStorage | undefined => (props.editor.storage as any).fields
const groups = computed(() => (open.value ? filterGroups(storage()?.groups || [], q.value) : []))

function show(fromBrace: boolean) {
  q.value = ''
  brace.value = fromBrace
  target.value = undefined
  if (fromBrace) {
    const pos = props.editor.state.selection.from
    try {
      const c = props.editor.view.coordsAtPos(pos)
      target.value = [c.left, c.bottom]
    } catch {
      target.value = undefined
    }
  }
  open.value = true
  // the search focused once the menu is there (its transition)
  nextTick(() => setTimeout(() => search.value?.focus?.(), 120))
}

function choose(name: string) {
  props.editor.commands.insertField(name, brace.value)
  open.value = false
}

function togglePreview() {
  preview.value = !preview.value
  props.editor.commands.setFieldsPreview(preview.value)
}

onMounted(() => {
  const s = storage()
  if (s) s.open = show
})
onBeforeUnmount(() => {
  const s = storage()
  if (s && s.open === show) s.open = null
})
</script>

<template>
  <span class="d-inline-flex align-center">
    <v-menu v-model="open" :target="target" :close-on-content-click="false" max-height="360" min-width="280"
            location="bottom start">
      <template #activator="{ props: act }">
        <span v-bind="target ? {} : act">
          <ActionButton :rawIcon="`svg:${mdiCodeBraces}`" :editor="editor" :tooltip="t('editorFieldInsert')"
                        :disabled="disabled" :action="() => show(false)" data-tiptap-plugin="fields"/>
        </span>
      </template>
      <v-card class="border rounded-lg" variant="flat" data-tiptap-fields-menu>
        <div class="pa-2">
          <v-text-field ref="search" v-model="q" :placeholder="t('editorFieldSearch')" density="compact" variant="outlined"
                        hide-details clearable prepend-inner-icon="mdi-magnify" autofocus
                        @keydown.enter.prevent="groups[0]?.fields[0] && choose(groups[0].fields[0].name)"/>
        </div>
        <v-list density="compact" class="pt-0">
          <template v-for="g in groups" :key="g.label">
            <v-list-subheader>{{ g.label }}</v-list-subheader>
            <v-list-item v-for="f in g.fields" :key="f.name" :title="f.label" :subtitle="f.hint || f.sample"
                         :data-tiptap-field="f.name" @click="choose(f.name)"/>
          </template>
          <v-list-item v-if="groups.length === 0" :title="t('editorFieldNone')" disabled/>
        </v-list>
      </v-card>
    </v-menu>
    <ActionButton :rawIcon="`svg:${preview ? mdiEyeOffOutline : mdiEyeOutline}`" :editor="editor"
                  :tooltip="t('editorFieldPreview')" :disabled="disabled" :action="togglePreview"
                  :isActive="() => preview" data-tiptap-fields-preview/>
  </span>
</template>
