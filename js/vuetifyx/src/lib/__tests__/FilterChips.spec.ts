// The items of a select of a filter as chips (config.chips: a few values
// fixed): several marked, the values (one of them: in); one, the value —
// and the chip of the filter with their names.
import {describe, expect, it} from 'vitest'
import {mount} from '@vue/test-utils'
import {nextTick} from 'vue'
import {createVuetify} from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import MultipleSelectItem from '@/lib/Filter/components/MultipleSelectItem.vue'
import SelectItem from '@/lib/Filter/components/SelectItem.vue'
import FilterButtonBody from '@/lib/Filter/components/FilterButtonBody.vue'

global.ResizeObserver = require('resize-observer-polyfill')
const vuetify = createVuetify({components, directives})
const options = [{text: 'Aberta', value: 'aberta'}, {text: 'Parcial', value: 'parcial'}, {text: 'Liquidada', value: 'liquidada'}]

describe('filter items as chips', () => {
  it('several: the chips marked, the values; no modifier', async () => {
    const model = {options, valuesAre: [] as string[], modifier: 'notIn'}
    const w = mount(MultipleSelectItem as any, {
      props: {modelValue: model, 'onUpdate:modelValue': (v: any) => Object.assign(model, v), translations: {in: 'in', notIn: 'not in'}, config: {chips: true}},
      global: {plugins: [vuetify]}
    })
    expect(model.modifier).toBe('in')
    expect(w.findAll('[data-filter-chip]').length).toBe(3)
    expect(w.find('.v-select').exists()).toBe(false)
    await w.find('[data-filter-chip="aberta"]').trigger('click')
    await w.find('[data-filter-chip="liquidada"]').trigger('click')
    await nextTick()
    expect(model.valuesAre).toEqual(['aberta', 'liquidada'])
  })

  it('one: the chip marked, the value', async () => {
    const model = {options, valueIs: ''}
    const w = mount(SelectItem as any, {props: {modelValue: model, config: {chips: true}}, global: {plugins: [vuetify]}})
    await w.find('[data-filter-chip="parcial"]').trigger('click')
    await nextTick()
    expect(model.valueIs).toBe('parcial')
  })

  it('the chip of the filter: their names', () => {
    const op: any = {key: 'situacao', label: 'Situação', itemType: 'MultipleSelectItem', selected: true, modifier: 'in',
      valuesAre: ['aberta', 'parcial'], options, config: {chips: true}}
    const w = mount(FilterButtonBody as any, {props: {op, compTranslations: {in: 'em'}}, global: {plugins: [vuetify]}})
    expect(w.text()).toContain('Aberta, Parcial')
    expect(w.text()).not.toContain('[')
  })
})
