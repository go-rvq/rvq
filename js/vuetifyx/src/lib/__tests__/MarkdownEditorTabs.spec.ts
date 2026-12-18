// The tabs beside the Markdown editor in the middle of its dock (mainTabs):
// the editor's (its source) first; another shown, the editor kept (hidden,
// not destroyed); the tab chosen kept by tabsKey; none, no tabs.
import {beforeAll, describe, expect, it, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {h, nextTick} from 'vue'
import {createVuetify} from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'

global.ResizeObserver = require('resize-observer-polyfill')
const vuetify = createVuetify({components, directives})

// mdkit's editor out: a box of its text, counted when made
let made = 0
vi.mock('@rvq/mdkit', async (orig) => ({
  ...(await orig() as any),
  MarkdownEditor: {name: 'MdkitMarkdownEditor', props: ['modelValue'], setup: (p: any) => {
    made++
    return () => h('div', {'data-md-editor': ''}, p.modelValue)
  }}
}))
const {default: VXMarkdownEditor} = await import('@/lib/MarkdownEditor/VXMarkdownEditor.vue')

beforeAll(() => {
  if (window.localStorage) return
  const data = new Map<string, string>()
  Object.defineProperty(window, 'localStorage', {configurable: true, value: {
    getItem: (k: string) => (data.has(k) ? data.get(k)! : null), setItem: (k: string, v: string) => void data.set(k, String(v)),
    removeItem: (k: string) => void data.delete(k), clear: () => data.clear()}})
})

const mountIt = (props: any = {}) => mount(VXMarkdownEditor as any, {
  props: {modelValue: '# Um', ...props},
  slots: {'tab-review': () => h('div', {'data-review': ''}, 'como é lido')},
  global: {plugins: [vuetify]}
})
const hidden = (w: any, sel: string) => (w.find(sel).attributes('style') || '').includes('display: none')

describe('the tabs of the Markdown editor', () => {
  it('none: no tabs, the editor', () => {
    const w = mountIt()
    expect(w.find('[data-md-tabs]').exists()).toBe(false)
    expect(w.find('[data-md-editor]').exists()).toBe(true)
    expect(w.find('[data-review]').exists()).toBe(false)
  })

  it('the editor\'s first; another shown, the editor kept; the tab kept', async () => {
    window.localStorage.clear()
    made = 0
    const w = mountIt({mainTabs: [{id: 'review', label: 'Revisão', count: 2}], tabsKey: 'k'})
    await nextTick()
    expect(w.findAll('[data-md-tab]').map((t: any) => t.attributes('data-md-tab'))).toEqual(['editor', 'review'])
    expect(w.find('[data-md-tab="review"]').text()).toContain('2')
    expect(hidden(w, '[data-md-tab-pane="editor"]')).toBe(false)
    expect(hidden(w, '[data-md-tab-pane="review"]')).toBe(true)

    await w.find('[data-md-tab="review"]').trigger('click')
    await nextTick()
    expect(hidden(w, '[data-md-tab-pane="editor"]')).toBe(true)
    expect(hidden(w, '[data-md-tab-pane="review"]')).toBe(false)
    expect(w.find('[data-md-editor]').exists()).toBe(true)
    expect(made).toBe(1)
    expect(window.localStorage.getItem('vx-markdown.tab.k')).toBe('review')

    // made again: the tab kept
    const again = mountIt({mainTabs: [{id: 'review', label: 'Revisão'}], tabsKey: 'k'})
    await nextTick()
    expect(hidden(again, '[data-md-tab-pane="review"]')).toBe(false)
  })
})
