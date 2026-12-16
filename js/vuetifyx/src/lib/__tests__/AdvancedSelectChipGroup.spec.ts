import { expect, it } from 'vitest'

import AdvancedSelect from '../AdvancedSelect.vue'
import { mountTemplate } from '@/lib/__tests__/testutils'
import { nextTick } from 'vue'

const kinds = [
  { ID: 'despesa', Text: 'Despesa' },
  { ID: 'receita', Text: 'Receita' },
  { ID: 'mista', Text: 'Mista' }
]

it('chipGroup: every item a chip, the one chosen marked; a chip marked, the value', async () => {
  const wrapper = mountTemplate(AdvancedSelect, {
    chipGroup: true,
    mandatory: true,
    items: kinds,
    itemValue: 'ID',
    itemText: 'Text',
    modelValue: 'receita'
  })
  await nextTick()
  const chips = wrapper.findAllComponents({ name: 'VChip' })
  expect(chips.map((c) => c.text())).toEqual(['Despesa', 'Receita', 'Mista'])
  const group = wrapper.findComponent({ name: 'VChipGroup' })
  expect(group.props('modelValue')).toBe('receita')
  expect(group.props('mandatory')).toBe(true)
  // the one marked filled (flat, its color); the others outlined
  expect(chips.map((c) => c.props('variant'))).toEqual(['outlined', 'flat', 'outlined'])
  expect(chips[1].props('color')).toBe('primary')
  // no search, no dialog
  expect(wrapper.findComponent({ name: 'VAutocomplete' }).exists()).toBe(false)

  const vm: any = wrapper.vm
  vm.setChipGroup('mista')
  await nextTick()
  expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual(['mista'])
  expect(group.props('modelValue')).toBe('mista')
})

it('chipGroup of many: the chips marked, several', async () => {
  const wrapper = mountTemplate(AdvancedSelect, {
    chipGroup: true,
    many: true,
    items: kinds,
    itemValue: 'ID',
    itemText: 'Text',
    modelValue: ['despesa']
  })
  await nextTick()
  const group = wrapper.findComponent({ name: 'VChipGroup' })
  expect(group.props('modelValue')).toEqual(['despesa'])
  expect(group.props('multiple')).toBe(true)

  const vm: any = wrapper.vm
  vm.setChipGroup(['despesa', 'mista'])
  await nextTick()
  expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([['despesa', 'mista']])
  vm.setChipGroup([])
  await nextTick()
  expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([[]])
})
