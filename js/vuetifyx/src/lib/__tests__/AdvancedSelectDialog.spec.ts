import { expect, it } from 'vitest'

import AdvancedSelect from '../AdvancedSelect.vue'
import { filterData } from '../Filter/FilterData'
import { mountTemplate } from '@/lib/__tests__/testutils'
import { nextTick } from 'vue'

// jsdom has no visualViewport, which the VDialog reads
;(globalThis as any).visualViewport ??= {
  width: 1024,
  height: 768,
  offsetLeft: 0,
  offsetTop: 0,
  scale: 1,
  addEventListener() {},
  removeEventListener() {}
}

const flush = () => new Promise((r) => setTimeout(r, 0))

// a search of 25 records, 10 a page
const searchPage = (keyword: string, page: number) => {
  const all = Array.from({ length: 25 }, (_, i) => ({
    ID: String(i + 1),
    Text: `rec ${i + 1}`
  })).filter((r) => !keyword || r.Text.includes(keyword))
  return Promise.resolve({
    Records: all.slice((page - 1) * 10, page * 10),
    TotalCount: all.length,
    PerPage: 10
  })
}

it('the dialog: a page of the search, picking one closes it', async () => {
  const wrapper = mountTemplate(AdvancedSelect, {
    dialog: true,
    itemValue: 'ID',
    itemText: 'Text',
    selectText: 'Pick',
    searchPageFunc: searchPage
  })
  await nextTick()
  expect(wrapper.text()).toContain('Pick')
  // no autocomplete in the dialog mode
  expect(wrapper.findComponent({ name: 'VAutocomplete' }).exists()).toBe(false)

  const vm: any = wrapper.vm
  vm.openDialog()
  await flush()
  await nextTick()
  const dialog = wrapper.findComponent({ name: 'VDialog' })
  expect(dialog.props('modelValue')).toBe(true)

  vm.pick({ ID: '3', Text: 'rec 3' })
  await nextTick()
  expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual(['3'])
  expect((wrapper.emitted('update:selectedItems')!.at(-1) as any)[0]).toEqual([
    { ID: '3', Text: 'rec 3' }
  ])
  expect(dialog.props('modelValue')).toBe(false)
  expect(wrapper.text()).toContain('rec 3')
  // chosen: no "select" chip, the change is the icon on the right of it
  expect(wrapper.text()).not.toContain('Pick')
  expect(wrapper.find('.vx-advanced-select__change').exists()).toBe(true)
})

it('the dialog many: picks mark and unmark, the dialog stays open', async () => {
  const wrapper = mountTemplate(AdvancedSelect, {
    dialog: true,
    many: true,
    itemValue: 'ID',
    itemText: 'Text',
    searchPageFunc: searchPage
  })
  const vm: any = wrapper.vm
  vm.openDialog()
  await flush()
  vm.pick({ ID: '1', Text: 'rec 1' })
  vm.pick({ ID: '2', Text: 'rec 2' })
  vm.pick({ ID: '1', Text: 'rec 1' })
  await nextTick()
  expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([['2']])
  expect(wrapper.findComponent({ name: 'VDialog' }).props('modelValue')).toBe(true)
})

it('a RecordPickerItem goes as key.in, one record or many', () => {
  expect(
    filterData([
      { key: 'moeda', itemType: 'RecordPickerItem', selected: true, valuesAre: ['a', 'b'] }
    ])
  ).toEqual([['moeda.in', 'a,b']])
})

it('a value no item has (of another key): not drawn, no error', async () => {
  const wrapper = mountTemplate(AdvancedSelect, {
    dialog: true,
    itemValue: 'ID',
    itemText: 'Text',
    label: 'Parent',
    selectText: 'Pick',
    items: [{ ID: 'a_en-US', Text: 'About' }],
    modelValue: 'a',
    searchPageFunc: searchPage
  })
  await nextTick()
  expect(wrapper.text()).toContain('Pick')
  expect(wrapper.text()).toContain('Parent')
  // the label on a line of its own
  expect(wrapper.find('label.d-block').exists()).toBe(true)
})

it('itemsTree: each under its parent when there, else at the root by its full text', async () => {
  const { itemsTree } = await import('../advancedSelectTree')
  const items = [
    { ID: 'a', Name: 'About', Title: 'About', Parent: '' },
    { ID: 't', Name: 'Team', Title: 'About › Team', Parent: 'a' },
    { ID: 'l', Name: 'Leadership', Title: 'About › Team › Leadership', Parent: 't' },
    { ID: 's', Name: 'Small', Title: 'Services › Small', Parent: 'x' }
  ]
  const tree = itemsTree(items, 'ID', 'Parent', 'Name', 'Title')
  expect(tree.map((n) => n.title)).toEqual(['About', 'Services › Small'])
  expect(tree[0].children!.map((n) => n.title)).toEqual(['Team'])
  expect(tree[0].children![0].children!.map((n) => n.title)).toEqual(['Leadership'])
})

// the one chosen: its change beside its removal, both on its right — of its
// line in the list, of its chip (chips)
it('the change and the removal of the one chosen: on its right, together', async () => {
  for (const chips of [false, true]) {
    const wrapper = mountTemplate(AdvancedSelect, {
      dialog: true,
      chips,
      itemValue: 'ID',
      itemText: 'Text',
      items: [{ ID: '3', Text: 'rec 3' }],
      modelValue: '3',
      searchPageFunc: searchPage
    })
    await flush()
    await nextTick()
    const change = wrapper.find('.vx-advanced-select__change')
    const remove = wrapper.find('.vx-advanced-select__remove')
    expect(change.exists() && remove.exists(), `chips ${chips}`).toBe(true)
    // the same parent, the change first
    expect(change.element.parentElement, `chips ${chips}`).toBe(remove.element.parentElement)
    expect(change.element.nextElementSibling, `chips ${chips}`).toBe(remove.element)
    const side = chips ? '.v-chip__append' : '.v-list-item__append'
    expect(change.element.closest(side), `chips ${chips}: on the right`).not.toBeNull()
    if (chips) {
      const chip = wrapper.find('.v-chip.vx-advanced-select__chip')
      expect(chip.text()).toContain('rec 3')
      // a color of its own (chipColor: primary by default), tonal
      expect(chip.classes()).toContain('text-primary')
      expect(chip.classes()).toContain('v-chip--variant-tonal')
      // its text apart from its first icon
      expect(chip.find('.vx-advanced-select__item-text').classes()).toContain('me-2')
    }
  }
})

// itemHref: the one chosen opened by its icon on its right, in place of its
// change — its href for the middle button (a new tab), clicked the event
// openItem (its detail in a dialog) —; its text, clicked, the choice again
// (its dialog) — of its chip and of its line in the list
it('itemHref: its open in place of its change, its text the choice again', async () => {
  for (const chips of [false, true]) {
    const wrapper = mountTemplate(AdvancedSelect, {
      dialog: true,
      chips,
      itemValue: 'ID',
      itemText: 'Text',
      items: [{ ID: 'a b', Text: 'rec 3' }],
      modelValue: 'a b',
      itemHref: '/admin/recs/{id}',
      searchPageFunc: searchPage
    })
    await flush()
    await nextTick()
    const at = `chips ${chips}`
    const open = wrapper.find('a.vx-advanced-select__item-link')
    expect(open.exists(), at).toBe(true)
    expect(open.attributes('href'), at).toBe('/admin/recs/a%20b')
    expect(wrapper.find('.vx-advanced-select__change').exists(), at).toBe(false)
    // beside the removal, on the right
    expect(open.element.nextElementSibling, at).toBe(
      wrapper.find('.vx-advanced-select__remove').element
    )
    await open.trigger('click')
    expect((wrapper.emitted('openItem') as any)?.at(-1)?.[0], at).toEqual({
      ID: 'a b',
      Text: 'rec 3'
    })
    expect((wrapper.vm as any).dialogOpen, at).toBeFalsy()
    // its text: the choice again
    const text = wrapper.find('.vx-advanced-select__item-text')
    expect(text.text(), at).toBe('rec 3')
    await text.trigger('click')
    await flush()
    expect((wrapper.vm as any).dialogOpen, at).toBe(true)
  }
})

// readonly: the one chosen alone — no change (its text changes nothing), no
// removal, no choice — its open still (itemHref): of a chip, the chip
it('readonly: no change, no removal, no choice', async () => {
  for (const chips of [false, true]) {
    for (const modelValue of ['3', '']) {
      const wrapper = mountTemplate(AdvancedSelect, {
        dialog: true,
        chips,
        readonly: true,
        itemValue: 'ID',
        itemText: 'Text',
        items: [{ ID: '3', Text: 'rec 3' }],
        modelValue,
        selectText: 'Pick',
        itemHref: '/admin/recs/{id}',
        searchPageFunc: searchPage
      })
      await flush()
      await nextTick()
      const at = `chips ${chips}, value "${modelValue}"`
      expect(wrapper.find('.vx-advanced-select__change').exists(), at).toBe(false)
      expect(wrapper.find('.vx-advanced-select__remove').exists(), at).toBe(false)
      expect(wrapper.find('.vx-advanced-select__open').exists(), at).toBe(false)
      expect(wrapper.text(), at).not.toContain('Pick')
      if (modelValue) {
        // its open still — of a chip, the chip itself (a link: the middle
        // click in a new tab), no icon —; its text changes nothing
        expect(wrapper.find('a.vx-advanced-select__item-link').exists(), at).toBe(!chips)
        if (chips) {
          const chip = wrapper.find('a.vx-advanced-select__chip')
          expect(chip.attributes('href'), at).toBe('/admin/recs/3')
          await chip.trigger('click')
          expect((wrapper.emitted('openItem') as any)?.at(-1)?.[0], at).toEqual({
            ID: '3',
            Text: 'rec 3'
          })
        }
        const text = wrapper.find('.vx-advanced-select__item-text')
        expect(text.text(), at).toBe('rec 3')
        await text.trigger('click')
        await flush()
        expect((wrapper.vm as any).dialogOpen, at).toBeFalsy()
      }
    }
  }
})

// the icons of the one chosen: their tooltips (and labels) the texts given —
// the language's
it('the icons of the one chosen: their texts the ones given', async () => {
  for (const [itemHref, icons] of [
    ['/admin/recs/{id}', { 'item-link': 'Abrir', remove: 'Remover' }],
    ['', { change: 'Trocar', remove: 'Remover' }]
  ] as const) {
    const wrapper = mountTemplate(AdvancedSelect, {
      dialog: true,
      chips: true,
      itemValue: 'ID',
      itemText: 'Text',
      items: [{ ID: '3', Text: 'rec 3' }],
      modelValue: '3',
      itemHref,
      openText: 'Abrir',
      changeText: 'Trocar',
      removeText: 'Remover',
      searchPageFunc: searchPage
    })
    await flush()
    await nextTick()
    for (const [cls, text] of Object.entries(icons)) {
      const btn = wrapper.find('.vx-advanced-select__' + cls)
      expect(btn.attributes('aria-label'), `${cls} (${itemHref})`).toBe(text)
      expect(
        btn.findComponent({ name: 'VTooltip' }).exists(),
        `${cls} (${itemHref}): tooltip`
      ).toBe(true)
      // its icon drawn (a tooltip in the button's slot takes the place of
      // its icon prop: the icon its own)
      const icon = {
        'item-link': 'mdi-open-in-new',
        change: 'mdi-swap-horizontal',
        remove: 'mdi-close'
      }[cls]!
      expect(btn.find('.v-icon.' + icon).exists(), `${cls} (${itemHref}): its icon`).toBe(true)
      if (cls === 'remove') {
        // the X of the removal: the color of an error
        expect(btn.find('.v-icon').classes(), `remove (${itemHref}): its color`).toContain(
          'text-error'
        )
      }
    }
  }
})

// openSelectionFunc: the choice by the listing of the records — called with
// the select's uid, the ones chosen (in order) and the one replaced (the
// text of a chip of many: its index); what it gives back
// (window.__vxSelects[uid]) replaces that one in its place (one chosen
// elsewhere already, not again), or the ones chosen (many: all; one: the
// first). Many: a chip group.
it('openSelectionFunc: the listing chooses; a chip of many replaced in its place', async () => {
  const calls: any[] = []
  const wrapper = mountTemplate(AdvancedSelect, {
    dialog: true,
    chips: true,
    many: true,
    itemValue: 'ID',
    itemText: 'Text',
    items: [
      { ID: '1', Text: 'one' },
      { ID: '2', Text: 'two' },
      { ID: '3', Text: 'three' }
    ],
    modelValue: ['1', '2', '3'],
    openSelectionFunc: (o: any) => calls.push(o)
  })
  await flush()
  await nextTick()
  expect(wrapper.find('.vx-advanced-select__chips').exists()).toBe(true)
  const w = window as any

  // the text of the second: replaced in its place
  await wrapper.findAll('.vx-advanced-select__item-text')[1].trigger('click')
  expect(calls.at(-1).replace).toBe(1)
  expect(calls.at(-1).selected).toEqual(['1', '2', '3'])
  const uid = calls.at(-1).uid
  w.__vxSelects[uid]([{ ID: '9', Text: 'nine' }], 1)
  await nextTick()
  expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([['1', '9', '3']])
  // one chosen elsewhere already: not again
  w.__vxSelects[uid]([{ ID: '1', Text: 'one' }], 2)
  await nextTick()
  expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([['1', '9', '3']])

  // the select chip: all of them, given back in their order
  await wrapper.find('.vx-advanced-select__open').trigger('click')
  expect(calls.at(-1).replace).toBe(-1)
  w.__vxSelects[uid](
    [
      { ID: '3', Text: 'three' },
      { ID: '5', Text: 'five' }
    ],
    -1
  )
  await nextTick()
  expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([['3', '5']])
  wrapper.unmount()
  expect(w.__vxSelects[uid]).toBeUndefined()
})

it('openSelectionFunc of one: the first given back', async () => {
  const calls: any[] = []
  const wrapper = mountTemplate(AdvancedSelect, {
    dialog: true,
    chips: true,
    itemValue: 'ID',
    itemText: 'Text',
    items: [{ ID: '1', Text: 'one' }],
    modelValue: '1',
    openSelectionFunc: (o: any) => calls.push(o)
  })
  await flush()
  await nextTick()
  expect(wrapper.find('.vx-advanced-select__chips').exists()).toBe(false)
  await wrapper.find('.vx-advanced-select__item-text').trigger('click')
  expect(calls.at(-1).replace).toBe(-1)
  ;(window as any).__vxSelects[calls.at(-1).uid](
    [
      { ID: '2', Text: 'two' },
      { ID: '3', Text: 'three' }
    ],
    -1
  )
  await nextTick()
  expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual(['2'])
  expect(wrapper.text()).toContain('two')
})

// orderable (many, editable): each chip a handle before its text; a drop,
// the value in the new order. Not orderable, of one, or read only: none
it('chips orderable: dragged by their handle', async () => {
  const items = [
    { ID: '1', Text: 'rec 1' },
    { ID: '2', Text: 'rec 2' },
    { ID: '3', Text: 'rec 3' }
  ]
  const mount = (props: any) =>
    mountTemplate(AdvancedSelect, {
      dialog: true,
      chips: true,
      many: true,
      itemValue: 'ID',
      itemText: 'Text',
      items,
      modelValue: ['1', '2', '3'],
      searchPageFunc: searchPage,
      ...props
    })
  const wrapper = mount({ orderable: true })
  await flush()
  await nextTick()
  const handles = wrapper.findAll('.vx-advanced-select__chip-handle')
  expect(handles.length).toBe(3)
  // before its text
  const chip = wrapper.find('.vx-advanced-select__chip')
  expect(chip.html().indexOf('chip-handle')).toBeLessThan(chip.html().indexOf('rec 1'))

  const d: any = wrapper.findComponent({ name: 'draggable' })
  d.vm.$emit('start')
  d.vm.$emit('update:modelValue', [items[2], items[0], items[1]])
  d.vm.$emit('change', { moved: { oldIndex: 2, newIndex: 0 } })
  await nextTick()
  expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([['3', '1', '2']])

  for (const props of [
    {},
    { orderable: true, readonly: true },
    { orderable: true, many: false, modelValue: '1' }
  ]) {
    const w = mount(props)
    await flush()
    await nextTick()
    expect(w.findAll('.vx-advanced-select__chip-handle').length, JSON.stringify(props)).toBe(0)
  }
})
