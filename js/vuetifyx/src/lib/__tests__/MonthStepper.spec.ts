// The month walked (vx-month-stepper), and in the chips of a filter
// (config.months): its value beside those of the options.
import {describe, expect, it} from 'vitest'
import {mount} from '@vue/test-utils'
import {nextTick} from 'vue'
import {createVuetify} from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import MonthStepper from '@/lib/MonthStepper.vue'
import MultipleSelectItem from '@/lib/Filter/components/MultipleSelectItem.vue'
import FilterButtonBody from '@/lib/Filter/components/FilterButtonBody.vue'
import {isMonth, monthPlus, thisMonth} from '@/lib/month'

global.ResizeObserver = require('resize-observer-polyfill')
const vuetify = createVuetify({components, directives})

const stepper = (modelValue: string) => {
  const w: any = mount(MonthStepper as any, {
    props: {modelValue, 'onUpdate:modelValue': (v: string) => w.setProps({modelValue: v})},
    global: {plugins: [vuetify]}
  })
  return w
}

describe('a month', () => {
  it('walks over the years', () => {
    expect(monthPlus('2026-12', 1)).toBe('2027-01')
    expect(monthPlus('2027-01', -1)).toBe('2026-12')
    expect(monthPlus('2027-03', -12)).toBe('2026-03')
    expect(thisMonth(new Date(2027, 0, 31))).toBe('2027-01')
    expect([isMonth('2027-01'), isMonth('2027-13'), isMonth('mes')]).toEqual([true, false, false])
  })

  it('starts at the current one, not chosen; a click chooses it, another takes it out', async () => {
    const w = stepper('')
    const chip = () => w.find('[data-month]')
    expect(chip().attributes('data-month')).toBe(thisMonth())
    expect(chip().attributes('aria-pressed')).toBe('false')
    await chip().trigger('click')
    expect(w.props('modelValue')).toBe(thisMonth())
    await chip().trigger('click')
    expect(w.props('modelValue')).toBe('')
  })

  it('by month and by year', async () => {
    const w = stepper('2027-01')
    await w.find('[data-month-step="-1"]').trigger('click')
    expect(w.props('modelValue')).toBe('2026-12')
    await w.find('[data-month-step="12"]').trigger('click')
    expect(w.props('modelValue')).toBe('2027-12')
    await w.find('[data-month-step="1"]').trigger('click')
    expect(w.props('modelValue')).toBe('2028-01')
  })
})

describe('the month of a filter of chips', () => {
  const options = [{text: 'This week', value: 'week'}, {text: 'This month', value: 'month'}]
  const filter = (valuesAre: string[], config: any) => {
    const model = {options, valuesAre, modifier: 'in'}
    const w = mount(MultipleSelectItem as any, {
      props: {modelValue: model, 'onUpdate:modelValue': (v: any) => Object.assign(model, v), translations: {in: 'in', notIn: 'not in'}, config},
      global: {plugins: [vuetify]}
    })
    return {model, w}
  }

  it('one month, beside the options', async () => {
    const {model, w} = filter(['week'], {chips: true, months: true})
    await w.find('[data-month]').trigger('click')
    expect(model.valuesAre).toEqual(['week', thisMonth()])
    await w.find('[data-month-step="1"]').trigger('click')
    expect(model.valuesAre).toEqual(['week', monthPlus(thisMonth(), 1)])
    await w.find('[data-filter-chip="month"]').trigger('click')
    await nextTick()
    expect([...model.valuesAre].sort()).toEqual([monthPlus(thisMonth(), 1), 'month', 'week'].sort())
    await w.find('[data-month]').trigger('click')
    expect([...model.valuesAre].sort()).toEqual(['month', 'week'])
  })

  it('opens at the month applied; none without months', () => {
    expect(filter(['2026-05'], {chips: true, months: true}).w.find('[data-month]').attributes('data-month')).toBe('2026-05')
    expect(filter([], {chips: true}).w.find('[data-month]').exists()).toBe(false)
  })

  it('its name in the chip of the filter', () => {
    const op: any = {key: 'due', label: 'Period', itemType: 'MultipleSelectItem', selected: true, modifier: 'in',
      valuesAre: ['week', '2026-05'], options, config: {chips: true, months: true}}
    const w = mount(FilterButtonBody as any, {props: {op, compTranslations: {in: 'in'}}, global: {plugins: [vuetify]}})
    expect(w.text()).toMatch(/This week, \S+ 2026/)
  })
})
