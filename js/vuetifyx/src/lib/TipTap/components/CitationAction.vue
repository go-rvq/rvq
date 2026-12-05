<script setup lang="ts">
// The button of the plugin citations on the bar of vx-tiptap-editor: the
// dialog of a citation — the reference (one of the editor's citations), the
// locator (p. 23), what comes before and after —, put at the cursor, or the
// one clicked changed (or taken out).
import type {Editor} from '@tiptap/vue-3'
import {mdiFormatQuoteOpen} from '@mdi/js'
import {ActionButton} from 'vuetify-pro-tiptap'
import {computed, onMounted, ref} from 'vue'
import {useI18n} from '@/lib/locale'
import {mdkitWords} from '@/lib/locale/mdkit'
import {citationText, type CitationAttrs} from '../plugins/citations'

const props = defineProps<{ editor: Editor, disabled?: boolean }>()
const {t} = useI18n()
const words = mdkitWords(t).blocks
const show = ref(false)
const key = ref('')
const locator = ref('')
const prefix = ref('')
const suffix = ref('')
const pos = ref<number | null>(null)

const storage = computed(() => (props.editor.storage as any).citations)
// the references to choose: their key and title
const items = computed(() => (storage.value?.items || []).map((it: any) => ({
  title: it.key + ' — ' + (it.title || ''), value: it.key
})))
const preview = computed(() => citationText({key: key.value, locator: locator.value, prefix: prefix.value, suffix: suffix.value}))

function open(a: CitationAttrs = {key: ''}, p: number | null = null) {
  key.value = a.key || ''
  locator.value = a.locator || ''
  prefix.value = a.prefix || ''
  suffix.value = a.suffix || ''
  pos.value = p
  show.value = true
}

onMounted(() => {
  if (storage.value) storage.value.open = open
})

function attrs(): CitationAttrs {
  return {key: key.value.trim(), locator: locator.value.trim(), prefix: prefix.value.trim(), suffix: suffix.value.trim()}
}

function apply() {
  const a = attrs()
  if (!a.key) return
  const chain: any = props.editor.chain().focus()
  if (pos.value !== null) {
    chain.command(({tr}: any) => {
      tr.setNodeMarkup(pos.value, undefined, a)
      return true
    }).run()
  } else {
    chain.insertContent({type: 'citation', attrs: a}).run()
  }
  show.value = false
}

function remove() {
  if (pos.value === null) return
  const p = pos.value
  props.editor.chain().focus().command(({tr}: any) => {
    const node = tr.doc.nodeAt(p)
    if (node) tr.delete(p, p + node.nodeSize)
    return true
  }).run()
  show.value = false
}
</script>

<template>
  <ActionButton :rawIcon="`svg:${mdiFormatQuoteOpen}`" :editor="editor" :tooltip="words.citation" :disabled="disabled"
                :action="() => open()" data-tiptap-plugin="citations"/>
  <VDialog v-model="show" max-width="560" data-tiptap-citation>
    <VCard>
      <VCardTitle class="d-flex align-center ga-2">
        <VIcon icon="mdi-format-quote-open"/>
        {{ words.citationTitle }}
      </VCardTitle>
      <VCardText>
        <VAlert v-if="!items.length" type="info" variant="tonal" density="compact" class="mb-3">{{ words.citationNone }}</VAlert>
        <VAutocomplete v-model="key" :items="items" :label="words.citationKey" variant="underlined" autofocus
                       data-citation-key/>
        <VTextField v-model="locator" :label="words.citationLocator" variant="underlined" data-citation-locator/>
        <div class="d-flex ga-3">
          <VTextField v-model="prefix" :label="words.citationPrefix" variant="underlined" data-citation-prefix/>
          <VTextField v-model="suffix" :label="words.citationSuffix" variant="underlined" data-citation-suffix/>
        </div>
        <div class="text-medium-emphasis mt-1" style="font-family: monospace" v-text="preview" data-citation-preview/>
      </VCardText>
      <VCardActions>
        <VBtn v-if="pos !== null" color="error" variant="text" @click="remove" data-citation-remove>{{ words.remove }}</VBtn>
        <VSpacer/>
        <VBtn variant="text" @click="show = false">{{ words.cancel }}</VBtn>
        <VBtn color="primary" variant="flat" :disabled="!key.trim()" @click="apply" data-citation-apply>
          {{ pos !== null ? words.update : words.insert }}
        </VBtn>
      </VCardActions>
    </VCard>
  </VDialog>
</template>
