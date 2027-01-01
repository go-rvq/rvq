<script setup lang="ts">
import * as Vue from 'vue'
import {computed, ref} from 'vue'
import MonthStepper from '@/lib/MonthStepper.vue'
import {isMonth} from '@/lib/month'

declare var window: any

class Item {
  text: string = ''
  value: string = ''
}

class Model {
  options: Item[] = []
  valuesAre: Item[] = []
  modifier: String = 'in'
}

interface CompArgs {
  window: any
  Vue: any
}

interface Config {
  component?: ((scope: CompArgs) => void)
  // chips: the options as chips, the ones marked the values (a few values
  // fixed); one of them (in) only
  chips?: boolean
  // months: a month of any year too (yyyy-MM, a value as the others), walked
  // under the chips
  months?: boolean
}

const props = defineProps<{
  translations: any
  config: Config
}>()

const t = props.translations
const config = props.config || {}

const model = defineModel<Model>()

if (!model.value) {
  model.value = new Model()
}

if (!model.value.options) {
  model.value.options = []
}

if (!model.value.modifier || config.chips) {
  model.value.modifier = 'in'
}

// the values of the options, apart from the month: a group of chips drops what
// none of them has
const marked = computed<any[]>({
  get: () => ((model.value as any).valuesAre ?? []).filter((v: any) => !config.months || !isMonth(v)),
  set: (vs) => {
    ;(model.value as any).valuesAre = month.value ? [...vs, month.value] : vs
  }
})
// the month among the values: one
const month = computed<string>({
  get: () => (config.months && ((model.value as any).valuesAre ?? []).find(isMonth)) || '',
  set: (m) => {
    const others = ((model.value as any).valuesAre ?? []).filter((v: any) => !isMonth(v))
    ;(model.value as any).valuesAre = m ? [...others, m] : others
  }
})

const items = ref([
  { text: t.in, value: 'in' },
  { text: t.notIn, value: 'notIn' }
])

const itemSelectorComp = config.component?.({
  window,
  Vue
})

</script>

<template>
  <template v-if="config.chips">
  <v-chip-group
    v-model="marked"
    multiple
    column
    selected-class="bg-primary"
    data-filter-chips
  >
    <v-chip
      v-for="o in (model as Model).options"
      :key="o.value"
      :value="o.value"
      variant="tonal"
      filter
      :data-filter-chip="o.value"
    >{{ o.text }}</v-chip>
  </v-chip-group>
  <MonthStepper v-if="config.months" v-model="month" />
  </template>
  <div v-else>
    <div>
      <v-select
        class="d-inline-block"
        style="width: 200px"
        v-model="(model as Model).modifier"
        :items="items"
        item-title="text"
        item-value="value"
        variant="underlined"
        hide-details
      ></v-select>
    </div>
    <itemSelectorComp
      v-if="itemSelectorComp"
      v-model="(model as Model).valuesAre"
      :items="(model as Model).options"
      item-title="text"
      item-value="value" />
    <v-select
      v-else
      chips
      v-model="(model as Model).valuesAre"
      :items="(model as Model).options"
      item-title="text"
      item-value="value"
      multiple
      density="comfortable"
    />
  </div>
</template>
