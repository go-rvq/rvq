import { expect, it } from 'vitest'

import SortableList from '../SortableList.vue'
import { mountTemplate } from '@/lib/__tests__/testutils'
import { nextTick } from 'vue'

// a flat list: an item a row with its handle, its title (or the slot); after
// a drop, "change" with the keys in the new order; disabled, no handle
it('vx-sortable-list: its items, their handles, the keys of the new order', async () => {
  const items = [
    { id: '1', title: 'one' },
    { id: '2', title: 'two' },
    { id: '3', title: 'three' }
  ]
  const wrapper = mountTemplate(SortableList, { items })
  await nextTick()
  const rows = wrapper.findAll('.vx-sortable-list__item')
  expect(rows.map((r) => r.attributes('data-id'))).toEqual(['1', '2', '3'])
  expect(rows[1].text()).toContain('two')
  expect(wrapper.findAll('.vx-sortable-list__handle').length).toBe(3)

  // a drop: the list as it is after it
  const vm: any = wrapper.vm
  vm.list.splice(0, 3, items[2], items[0], items[1])
  vm.changed()
  expect(wrapper.emitted('change')!.at(-1)).toEqual([['3', '1', '2']])

  const off = mountTemplate(SortableList, { items, disabled: true })
  await nextTick()
  expect(off.findAll('.vx-sortable-list__handle').length).toBe(0)
})

// divided: a line between the items (its class); by default none
it('vx-sortable-list: divided', async () => {
  const items = [
    { id: '1', title: 'one' },
    { id: '2', title: 'two' }
  ]
  const plain = mountTemplate(SortableList, { items })
  await nextTick()
  expect(plain.find('.vx-sortable-list--divided').exists()).toBe(false)
  const divided = mountTemplate(SortableList, { items, divided: true })
  await nextTick()
  expect(divided.find('.vx-sortable-list--divided').exists()).toBe(true)
})
