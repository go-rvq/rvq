<script setup lang="ts">
// A month, walked: back and forward by month and by year, from the current
// one. The model is the month (yyyy-MM), '' none: a click on its name chooses
// it, or takes it out; walking chooses.
import {computed, ref, watch} from 'vue'
import {useVxMessages} from '@/lib/locale'
import {monthName, monthPlus, thisMonth} from '@/lib/month'

const model = defineModel<string>({default: ''})

const vx = useVxMessages()
const shown = ref(model.value || thisMonth())
watch(model, (v) => {
  if (v) shown.value = v
})

const walk = (n: number) => {
  shown.value = monthPlus(shown.value, n)
  model.value = shown.value
}
const toggle = () => {
  model.value = model.value ? '' : shown.value
}
const label = computed(() => monthName(shown.value, vx.value.monthNames))
const steps = computed(() => [
  {n: -12, icon: 'mdi-chevron-double-left', text: vx.value.previousYear},
  {n: -1, icon: 'mdi-chevron-left', text: vx.value.previousMonth},
  {n: 1, icon: 'mdi-chevron-right', text: vx.value.nextMonth},
  {n: 12, icon: 'mdi-chevron-double-right', text: vx.value.nextYear}
])
</script>

<template>
  <div class="d-inline-flex align-center" data-month-stepper>
    <v-btn
      v-for="s in steps.slice(0, 2)"
      :key="s.n"
      :icon="s.icon"
      :title="s.text"
      :aria-label="s.text"
      :data-month-step="s.n"
      variant="text"
      size="small"
      density="comfortable"
      @click="walk(s.n)"
    />
    <v-chip
      class="mx-1 justify-center"
      style="min-width: 150px"
      :variant="model ? 'flat' : 'tonal'"
      :color="model ? 'primary' : undefined"
      :prepend-icon="model ? 'mdi-check' : 'mdi-calendar-month'"
      :aria-pressed="!!model"
      :data-month="shown"
      @click="toggle"
    >{{ label }}</v-chip>
    <v-btn
      v-for="s in steps.slice(2)"
      :key="s.n"
      :icon="s.icon"
      :title="s.text"
      :aria-label="s.text"
      :data-month-step="s.n"
      variant="text"
      size="small"
      density="comfortable"
      @click="walk(s.n)"
    />
  </div>
</template>
