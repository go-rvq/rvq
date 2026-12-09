<script setup lang="ts">
import {FilterItem} from '@/lib/Filter/Model'
import FilterButton from '@/lib/Filter/components/FilterButton.vue'
import {ref} from 'vue'
import {fmt} from '@/lib/locale'
import VxDialog from '@/lib/Dialog.vue'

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

const clear = (e: any) => {
  if (!value.value.selected) {
    return
  }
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
  <!-- the dialog of a filter: its item's component, "Apply" in its actions -->
  <vx-dialog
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
