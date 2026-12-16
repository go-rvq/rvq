// A filter by records chosen by the listing of their model (go-rvq/rvq#42):
// its chip opens their choice at once (no menu), the records chosen applied
// — their titles in the key of its text (config.itemText), not their ids —;
// the × of the chip clears, not opening the choice; config.menu, the menu.
import {describe, expect, it, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {nextTick} from 'vue'
import {createVuetify} from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import ItemFilter from '@/lib/Filter/components/ItemFilter.vue'
import RecordPickerItem from '@/lib/Filter/components/RecordPickerItem.vue'

global.ResizeObserver = require('resize-observer-polyfill')
const vuetify = createVuetify({components, directives})

const selection = {
  url: '/admin/marcadores', event: 'presets_OpenListingDialogForSelection', chosenEvent: 'helper_recordsChosen',
  config: {m: 'marcadores', t: 'Label'}, many: true,
  params: {event: 'selectedEvent', config: 'selectedEventConfig', many: 'selectMany', orderable: 'selectOrderable',
    selected: 'selected_ids', disabled: 'disabled_ids', replacing: 'replacing'}
}

// plaid: the builder of the page, its calls recorded
const plaidCalls = () => {
  const calls: Record<string, any> = {queries: {}}
  const b: any = {
    url: (u: string) => ((calls.url = u), b),
    eventFunc: (e: string) => ((calls.event = e), b),
    query: (k: string, v: string) => ((calls.queries[k] = v), b),
    go: () => (calls.went = (calls.went || 0) + 1)
  }
  return {calls, plaid: () => b}
}

const mountIt = (config: any, op: any = {}) => {
  const {calls, plaid} = plaidCalls()
  const modelValue = {key: 'marcadores', label: 'Marcadores', itemType: 'RecordPickerItem', valuesAre: [], options: [], ...op}
  const w = mount(ItemFilter as any, {
    props: {modelValue, isFoldedItem: false, itemComp: RecordPickerItem, translations: {apply: 'Apply', filterBy: 'Filter by {filter}'},
      compTranslations: {}, internalValue: [], index: 0, config},
    global: {plugins: [vuetify], provide: {plaid}}
  })
  return {w, calls, modelValue}
}

describe('a filter by records, at once', () => {
  it('its chip opens the choice; the ones chosen applied with their titles', async () => {
    const {w, calls, modelValue} = mountIt({selection, many: true, itemValue: 'ID', itemText: 'Label'})
    await w.find('[data-filter-direct="marcadores"]').trigger('click')
    expect(calls.went).toBe(1)
    expect(calls.url).toBe('/admin/marcadores')
    expect(calls.queries.selectMany).toBe('1')
    const uid = JSON.parse(calls.queries.selectedEventConfig).u
    ;(window as any).__vxSelects[uid]([{ID: 'a', Label: 'Obra', Text: 'x'}, {ID: 'b', Title: 'Urgente'}])
    await nextTick()
    expect(modelValue.selected).toBe(true)
    expect(modelValue.valuesAre).toEqual(['a', 'b'])
    expect(modelValue.options.map((o: any) => o.text)).toEqual(['Obra', 'Urgente'])
    expect(w.emitted('change')).toBeTruthy()
    // no dialog of the filter
    expect(document.querySelector('.vx-dialog')).toBe(null)
  })

  it('its ×: cleared, the choice not opened', async () => {
    const {w, calls, modelValue} = mountIt({selection, many: true, itemText: 'Label'},
      {selected: true, valuesAre: ['a'], options: [{value: 'a', text: 'Obra'}]})
    await w.find('[data-filter-direct="marcadores"] .v-icon').trigger('click')
    expect(modelValue.selected).toBe(false)
    expect(calls.went).toBeUndefined()
    expect(w.emitted('clear')).toBeTruthy()
  })

  it('config.menu: the menu, as the other filters', async () => {
    const {w} = mountIt({selection, many: true, menu: true})
    expect(w.find('[data-filter-direct]').exists()).toBe(false)
  })
})
