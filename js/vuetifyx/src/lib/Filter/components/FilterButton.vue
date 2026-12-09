<script setup lang="ts">
import {FilterItem} from '@/lib/Filter/Model'
import FilterButtonBody from '@/lib/Filter/components/FilterButtonBody.vue'

const props = defineProps<{
  op: FilterItem
  isFoldedItem: boolean
  slotProps: any
  compTranslations: any
}>()

const emit = defineEmits(['clear'])
const clear = (e: any) => {
  emit('clear', e)
}
</script>

<template>
  <v-list-item v-if="isFoldedItem" variant="outlined" class="my-1 px-2" v-bind="slotProps">
    <filter-button-body :comp-translations="compTranslations" :op="op" @clear="clear" />
  </v-list-item>
  <v-chip
    v-else
    variant="outlined"
    class="mr-2 my-1"
    :class="{ 'vx-filter-empty': !op.selected }"
    v-bind="slotProps"
  >
    <filter-button-body :comp-translations="compTranslations" :op="op" @clear="clear" />
  </v-chip>
</template>

<style scoped>
/* a filter with no value: dashed, its text and border of the theme, lighter
   than a filter set (solid, its value highlighted) */
.vx-filter-empty {
  border-style: dashed;
  color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));
  border-color: rgba(var(--v-theme-on-surface), calc(var(--v-border-opacity) * 2.5));
}
</style>
