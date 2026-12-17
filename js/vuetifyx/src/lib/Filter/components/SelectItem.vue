<script setup lang="ts">
// SelectItem filters by one of its options: in a select, or — config.chips
// (a few values fixed) — as chips, the one marked the value.
import Autocomplete from '@/lib/Autocomplete.vue'

const props = defineProps<{
  modelValue: any
  config?: { chips?: boolean }
}>()

const emit = defineEmits(['update:modelValue'])
</script>

<template>
  <v-chip-group
    v-if="config?.chips"
    v-model="modelValue.valueIs"
    column
    selected-class="bg-primary"
    data-filter-chips
  >
    <v-chip
      v-for="o in modelValue.options"
      :key="o.value"
      :value="o.value"
      variant="tonal"
      filter
      :data-filter-chip="o.value"
    >{{ o.text }}</v-chip>
  </v-chip-group>
  <div v-else style="width: 200px">
    <autocomplete
      v-model="modelValue.valueIs"
      :items="modelValue.options"
      style="width: 200px"
      class="d-inline-block"
      hide-details
    />
  </div>
</template>

<style scoped></style>
