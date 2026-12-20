import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, nextTick, ref } from 'vue'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'

import ActionBar from '../ActionBar.vue'
import ActionBarItem from '../ActionBarItem.vue'
import { ActionBarItem as Item, split } from '@/lib/action-bar'

global.ResizeObserver = require('resize-observer-polyfill')

// settle waits for the layout of the bar: its promises, the frame it lays out
// in (requestAnimationFrame) and the ticks after it — flushPromises alone
// does not wait for the frame (a loaded machine: the frame still to come)
const settle = async () => {
  await flushPromises()
  await new Promise((r) => requestAnimationFrame(() => r(null)))
  await flushPromises()
}

const item = (seq: number, width: number, pinned = false, priority = 0): Item => ({
  seq,
  width,
  pinned,
  priority,
  out: ref(false)
})

// all fit: none out; not: from the end, the pinned kept, the button of the
// menu counted; the first that does not fit and all after it out (the order
// kept); a priority kept before the slot's order
it('vx-action-bar: which go out', () => {
  const a = item(0, 100),
    b = item(1, 100),
    c = item(2, 100, true)
  const ids = (s: Set<Item>) => [...s].map((it) => it.seq).sort()
  expect(ids(split([a, b, c], 300, 40, 0))).toEqual([])
  // 250: c (100, pinned) + more (40) leave 110: a in, b out
  expect(ids(split([a, b, c], 250, 40, 0))).toEqual([1])
  // 150: c + more leave 10: a and b out, c never
  expect(ids(split([a, b, c], 150, 40, 0))).toEqual([0, 1])
  // no gaps filled: a small one after one that did not fit goes out too
  const big = item(0, 200),
    small = item(1, 10)
  expect(ids(split([big, small], 150, 40, 0))).toEqual([0, 1])
  // priority: b kept before a
  const pa = item(0, 100),
    pb = item(1, 100, false, 1)
  expect(ids(split([pa, pb], 150, 40, 0))).toEqual([0])
})

// jsdom has no layout: the widths of the bar and of its items given
let barWidth = 0
const widths: Record<string, number> = {}
beforeEach(() => {
  vi.spyOn(window, 'requestAnimationFrame').mockImplementation((f: FrameRequestCallback) => {
    f(0)
    return 1
  })
  Object.defineProperty(HTMLElement.prototype, 'clientWidth', {
    configurable: true,
    get() {
      return (this as HTMLElement).classList.contains('vx-action-bar') ? barWidth : 0
    }
  })
  Object.defineProperty(HTMLElement.prototype, 'offsetWidth', {
    configurable: true,
    get() {
      const el = this as HTMLElement
      const id = el.querySelector?.('[data-id]')?.getAttribute('data-id')
      // a pinned one in a tight bar: its icon's alone (40)
      if (id && el.closest('.vx-action-bar--tight') && el.classList.contains('vx-action-bar__item--pinned')) {
        return 40
      }
      return id ? widths[id] || 0 : 40
    }
  })
  Object.defineProperty(HTMLElement.prototype, 'offsetParent', {
    configurable: true,
    get() {
      return document.body
    }
  })
})
afterEach(() => {
  vi.restoreAllMocks()
  document.body.innerHTML = ''
})

// mounted in a narrow box: the last ones in the menu — the same components
// (their state kept: a counter clicked before goes on) —, the pinned one in
// the bar; a wider box brings them back; an item out, measured again
it('vx-action-bar: the items out in its menu, the same ones', async () => {
  const vuetify = createVuetify({ components, directives })
  const Counter = defineComponent({
    props: { id: String },
    setup(props) {
      const n = ref(0)
      return () => h('button', { 'data-id': props.id, onClick: () => n.value++ }, `${props.id}:${n.value}`)
    }
  })
  widths.a = 100
  widths.b = 100
  widths.c = 100
  barWidth = 400
  const w = mount(
    defineComponent({
      setup: () => () =>
        h(ActionBar, null, () => [
          h(ActionBarItem, null, () => h(Counter, { id: 'a' })),
          h(ActionBarItem, null, () => h(Counter, { id: 'b' })),
          h(ActionBarItem, { pinned: true }, () => h(Counter, { id: 'c' }))
        ])
    }),
    { attachTo: document.body, global: { plugins: [vuetify] } }
  )
  await settle()
  const bar = () => document.querySelector('.vx-action-bar')!
  const panel = () => document.querySelector('.vx-action-bar__overflow')!
  const inBar = () => [...bar().querySelectorAll('[data-id]')].map((e) => e.getAttribute('data-id'))
  const inMenu = () => [...panel().querySelectorAll('[data-id]')].map((e) => e.getAttribute('data-id'))
  expect(inBar()).toEqual(['a', 'b', 'c'])
  expect(inMenu()).toEqual([])

  ;(bar().querySelector('[data-id=b]') as HTMLElement).click()
  await nextTick()

  // 260: not all (308); the pinned one by its icon (40): all (248) — tight,
  // none out
  barWidth = 260
  const vm = w.findComponent(ActionBar).vm as any
  vm.layout()
  await settle()
  expect(inBar()).toEqual(['a', 'b', 'c'])
  expect(bar().classList.contains('vx-action-bar--tight')).toBe(true)

  // 200: c by its icon + the menu's button, each with its gap (4): a in, b
  // out
  barWidth = 200
  vm.layout()
  await settle()
  expect(inBar()).toEqual(['a', 'c'])
  expect(inMenu()).toEqual(['b'])
  expect(panel().querySelector('[data-id=b]')!.textContent).toBe('b:1')

  // opened: an action of an icon alone named by its label; one with a text,
  // not again
  ;(bar().querySelector('.vx-action-bar__more') as HTMLElement).click()
  await settle()
  expect(panel().querySelector('[data-id=b]')!.parentElement!.querySelector('.vx-action-bar__label')).toBeNull()
  expect(bar().classList.contains('vx-action-bar--tight')).toBe(true)

  barWidth = 400
  vm.layout()
  await settle()
  expect(inBar()).toEqual(['a', 'b', 'c'])
  expect(bar().querySelector('[data-id=b]')!.textContent).toBe('b:1')
  expect(bar().classList.contains('vx-action-bar--tight')).toBe(false)

  // a width taken before the styles loaded (wide): out; measured again in
  // the bar when they are, back
  widths.b = 300
  vm.layout()
  await settle()
  expect(inMenu()).toEqual(['b'])
  widths.b = 100
  vm.layout()
  await settle()
  expect(inBar()).toEqual(['a', 'b', 'c'])
  w.unmount()
})

// an action of an icon alone, in the menu: its label (or its title) beside
// it, a span of its own; back in the bar, none
it('vx-action-bar: the name of an icon in its menu', async () => {
  const vuetify = createVuetify({ components, directives })
  widths.x = 300
  widths.y = 300
  barWidth = 350
  const w = mount(
    defineComponent({
      setup: () => () =>
        h(ActionBar, null, () => [
          h(ActionBarItem, null, () => h('button', { 'data-id': 'x' }, 'X')),
          h(ActionBarItem, null, () => h('button', { 'data-id': 'y', title: 'Ajuda' }, h('i', { class: 'mdi-help' })))
        ])
    }),
    { attachTo: document.body, global: { plugins: [vuetify] } }
  )
  await settle()
  const panel = () => document.querySelector('.vx-action-bar__overflow')!
  expect(panel().querySelector('[data-id=y]')).not.toBeNull()
  ;(document.querySelector('.vx-action-bar__more') as HTMLElement).click()
  await settle()
  expect(panel().querySelector('[data-id=y] + .vx-action-bar__label, [data-id=y] .vx-action-bar__label, .vx-action-bar__label')!.textContent).toBe('Ajuda')
  // laid out again with the menu open (the bar resized, its observer late):
  // the name still there
  ;(w.findComponent(ActionBar).vm as any).layout()
  await settle()
  expect(panel().querySelector('.vx-action-bar__label')?.textContent).toBe('Ajuda')

  barWidth = 700
  ;(w.findComponent(ActionBar).vm as any).layout()
  await settle()
  expect(document.querySelector('.vx-action-bar__label')).toBeNull()
  w.unmount()
})
