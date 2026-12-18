<script setup lang="ts">
import {FilterItem} from '@/lib/Filter/Model'
import FilterButton from '@/lib/Filter/components/FilterButton.vue'
import {computed, inject, onBeforeUnmount, ref} from 'vue'
import {fmt} from '@/lib/locale'
import VxDialog from '@/lib/Dialog.vue'
import {openRecordSelection} from '@/lib/record-selection'

interface WithBeforeDoneHandler {
  beforeDoneHandler: (cb:(empty:boolean)=>void)=>void
}

const props = defineProps<{
  modelValue: FilterItem
  isFoldedItem: boolean
  itemComp: any
  translations: any
  compTranslations: any
  internalValue: any
  index: number
  config: any
}>()


let beforeDoneHandler:(cb:(empty:boolean)=>void)=>void

const value = ref({ ...props.modelValue })
const menu = ref(false)
const emit = defineEmits(['update:modelValue', 'change', 'clear'])

const save = (empty:boolean) => {
  if (empty) {
    clear(new Event("save"))
    return
  }
  if (
    !value.value.valueIs &&
    (!value.value.valuesAre || value.value.valuesAre.length == 0) &&
    !value.value.valueFrom &&
    !value.value.valueTo
  ) {
    return
  }
  value.value.selected = true
  Object.assign(props.modelValue, value.value)
  emit('update:modelValue', props.modelValue)
  emit('change', null)
}

const clickDone = () => {
  menu.value = false

  if (beforeDoneHandler) {
    beforeDoneHandler(save)
  } else {
    save(false)
  }
}

// a filter by records chosen by the listing of their model (config.selection,
// go-rvq/rvq#42): its chip opens the choice at once — no menu —, what is
// chosen (its Done; one, its click) applied; config.menu, the menu as the
// others
const plaid = inject<(() => any) | null>('plaid', null)
const direct = computed(() =>
  props.modelValue.itemType === 'RecordPickerItem' && !!props.config?.selection && !props.config?.menu && !!plaid)
const uid = 'vxf' + Math.random().toString(36).slice(2)
const w = window as any

// chosen are the records given back (window.__vxSelects[uid]): their keys,
// their titles (in the key of its text: config.itemText)
const chosen = (items: any[]) => {
  const iv = props.config?.itemValue || 'ID'
  const it = props.config?.itemText || 'Text'
  const recs = (items || []).filter((r: any) => r)
  value.value.modifier = 'in'
  value.value.valuesAre = recs.map((r: any) => String(r[iv]))
  value.value.options = recs.map((r: any) => ({ value: String(r[iv]), text: String(r[it] ?? r.Text ?? r.Title ?? r[iv]) }))
  if (!value.value.valuesAre.length) {
    clear(new Event('save'))
    return
  }
  save(false)
}

// justCleared: the click of the × of the chip, which goes on to the chip —
// not an opening
let justCleared = false
const openDirect = () => {
  if (justCleared) {
    justCleared = false
    return
  }
  w.__vxSelects = w.__vxSelects || {}
  w.__vxSelects[uid] = chosen
  openRecordSelection(plaid!(), props.config.selection, { uid, replace: -1, selected: (value.value.valuesAre || []).map(String) })
}
onBeforeUnmount(() => {
  if (w.__vxSelects) delete w.__vxSelects[uid]
})

const clear = (e: any) => {
  if (!value.value.selected) {
    return
  }
  justCleared = direct.value && e?.type === 'click'
  value.value.valueIs = ''
  value.value.valuesAre = []
  value.value.valueFrom = ''
  value.value.valueTo = ''
  value.value.selected = false
  Object.assign(props.modelValue, value.value)
  emit('update:modelValue', props.modelValue)
  emit('clear', e)
}
</script>

<template>
  <!-- fixed by the URL (f_!key): its chip alone — no menu, no clearing -->
  <filter-button
    v-if="modelValue.locked"
    :comp-translations="compTranslations"
    :op="value"
    :is-folded-item="false"
    :slotProps="{ 'data-filter-locked': modelValue.key }"
  />
  <!-- a filter by records, at once: its chip opens their choice -->
  <filter-button
    v-else-if="direct"
    :comp-translations="compTranslations"
    :op="value"
    :is-folded-item="isFoldedItem"
    :slotProps="{ onClick: openDirect, 'data-filter-direct': modelValue.key }"
    @clear="clear"
  />
  <!-- the dialog of a filter: its item's component, "Apply" in its actions -->
  <vx-dialog
    v-else
    v-model="menu"
    :title="modelValue.translations?.filterBy || fmt(translations.filterBy, { filter: modelValue.label ?? '' })"
    :container-props="{ maxWidth: 560 }"
    density="compact"
    closable
  >
    <template v-slot:activator="{ props }">
      <filter-button
        :comp-translations="compTranslations"
        :op="value"
        :is-folded-item="isFoldedItem"
        :slotProps="props"
        @clear="clear"
      />
    </template>
    <template v-slot:body>
      <component ref="itemEl"
        v-model="value"
        :is="itemComp"
        :translations="compTranslations"
        :config="config"
        @postSetup="(o:WithBeforeDoneHandler) => beforeDoneHandler = o.beforeDoneHandler"
      ></component>
    </template>
    <template v-slot:bottom>
      <v-spacer />
      <v-btn color="primary" variant="flat" @click="clickDone">{{ translations.apply }}</v-btn>
    </template>
  </vx-dialog>
</template>

<style scoped></style>
