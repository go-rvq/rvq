// A filter fixed by the URL of the listing (presets f_!key: locked): its chip
// with a lock, no clearing (no ×), no menu — its click opens nothing.
import {describe, expect, it} from 'vitest'
import {mount} from '@vue/test-utils'
import {nextTick} from 'vue'
import {createVuetify} from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import ItemFilter from '@/lib/Filter/components/ItemFilter.vue'
import StringItem from '@/lib/Filter/components/StringItem.vue'

global.ResizeObserver = require('resize-observer-polyfill')
const vuetify = createVuetify({components, directives})

const mountIt = (op: any) => mount(ItemFilter as any, {
  props: {
    modelValue: {key: 'f_kind', label: 'Kind', itemType: 'StringItem', modifier: 'equals', valuesAre: [], selected: true, valueIs: 'system', ...op},
    isFoldedItem: false, itemComp: StringItem, translations: {apply: 'Apply', filterBy: 'Filter by {filter}'},
    compTranslations: {equals: 'is', contains: 'contains'}, internalValue: [], index: 0, config: {}
  },
  global: {plugins: [vuetify]}
})

describe('a filter locked', () => {
  it('its chip: a lock, no clearing, no menu', async () => {
    const w = mountIt({locked: true})
    await nextTick()
    expect(w.find('[data-filter-locked="f_kind"]').exists()).toBe(true)
    expect(w.find('[data-filter-lock]').exists()).toBe(true)
    expect(w.html()).not.toContain('mdi-close-circle')
    await w.find('[data-filter-locked="f_kind"]').trigger('click')
    await nextTick()
    expect(w.emitted('clear')).toBeUndefined()
    expect(w.emitted('change')).toBeUndefined()
    expect(document.body.innerHTML).not.toContain('Filter by Kind')
  })

  it('not locked: its × and its menu', async () => {
    const w = mountIt({})
    await nextTick()
    expect(w.find('[data-filter-locked]').exists()).toBe(false)
    expect(w.html()).toContain('mdi-close-circle')
  })
})
