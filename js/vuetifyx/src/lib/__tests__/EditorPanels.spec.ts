// The host of the panels of an editor (go-rvq/rvq#37): the strips around it,
// a fixed panel by its button (open by default, its count, kept closed), a
// tool's window in the right panel — its header the host's, its actions the
// form's —, ⤢ over the editor, Esc and ✕ closing; in an area too narrow,
// folded, floating when opened.
import {beforeAll, beforeEach, describe, expect, it} from 'vitest'
import {h, nextTick} from 'vue'
import {BlockPanel} from '@rvq/mdkit'
import {EditorPanels} from '@/lib/TipTap/EditorPanels'
import {mountTemplate} from '@/lib/__tests__/testutils'

// shown says the element of sel is not hidden (v-show), it and its host
const shown = (w: any, sel: string) => {
  const el = w.find(sel)
  const hidden = (e: any) => (e.attributes('style') || '').includes('display: none')
  return !hidden(el) && !hidden(w.find('[data-ep-host="' + (sel.includes('structure') ? 'left' : 'right') + '"]'))
}
const ticks = async (n = 4) => { for (let i = 0; i < n; i++) await nextTick() }
const panels: any[] = [
  {id: 'structure', label: 'Structure', icon: 'mdi-list', side: 'left', render: () => h('div', {'data-x': 'structure'}, 'headings')},
  {id: 'notes', label: 'Notes', icon: 'mdi-comment', side: 'right', open: true, badge: () => 3,
    render: () => h('div', {'data-x': 'notes'}, 'the notes')},
]
const mountIt = (floatWide = true) => mountTemplate({
  render: () => h(EditorPanels, {panels, storageKey: 'test.panels', floatWide, ref: 'host'}, {default: () => h('div', {'data-x': 'editor'}, 'text')}),
} as any, {})

// a localStorage of the test's (the page of jsdom here has no origin: none)
beforeAll(() => {
  if (window.localStorage) return
  const data = new Map<string, string>()
  Object.defineProperty(window, 'localStorage', {
    configurable: true,
    value: {
      getItem: (k: string) => (data.has(k) ? data.get(k)! : null),
      setItem: (k: string, v: string) => void data.set(k, String(v)),
      removeItem: (k: string) => void data.delete(k),
      clear: () => data.clear()
    }
  })
})
beforeEach(() => window.localStorage.clear())

describe('EditorPanels', () => {
  it('the strips, a fixed panel open by default, its count', async () => {
    const w = mountIt()
    await ticks()
    expect(w.find('[data-ide-strip-left] [data-extra-open="structure"]').attributes('data-open')).toBe('false')
    expect(w.find('[data-ide-strip-right] [data-extra-open="notes"]').attributes('data-open')).toBe('true')
    expect(w.find('[data-strip-badge="notes"]').text()).toBe('3')
    expect(w.find('[data-ep-panel="notes"]').isVisible()).toBe(true)
    // opened by its button; closed by its ✕, kept so
    await w.find('[data-extra-open="structure"]').trigger('click')
    await ticks()
    expect(w.find('[data-ep-panel="structure"]').isVisible()).toBe(true)
    await w.find('[data-ep-close="notes"]').trigger('click')
    await ticks()
    expect(w.find('[data-extra-open="notes"]').attributes('data-open')).toBe('false')
    expect(JSON.parse(window.localStorage.getItem('test.panels')!)).toEqual({left: 'structure', right: ''})
    w.unmount()
    const again = mountIt()
    await ticks()
    expect(again.find('[data-extra-open="notes"]').attributes('data-open')).toBe('false')
    expect(again.find('[data-extra-open="structure"]').attributes('data-open')).toBe('true')
  })

  it('⤢ over the editor, Esc closes', async () => {
    const w = mountIt()
    await ticks()
    await w.find('[data-ep-expand="notes"]').trigger('click')
    await ticks()
    expect(w.find('.vx-ep__editor').attributes('style')).toContain('display: none')
    expect(w.find('[data-strip-expand="notes"]').attributes('data-maximized')).toBe('true')
    // over the editor, in its row: not the whole window (a phone's), not floating
    expect(w.find('[data-ep-host="right"]').classes()).not.toContain('vx-ep__host--full')
    expect(w.find('[data-ep-host="right"]').classes()).not.toContain('vx-ep__host--float')
    await w.find('[data-ep-host="right"]').trigger('keydown', {key: 'Escape'})
    await ticks()
    expect(w.find('[data-extra-open="notes"]').attributes('data-open')).toBe('false')
    expect(w.find('.vx-ep__editor').attributes('style') || '').not.toContain('display: none')
  })

  it('⤢ of a panel not open opens it, maximized', async () => {
    const w = mountIt()
    await ticks()
    expect(w.find('[data-extra-open="structure"]').attributes('data-open')).toBe('false')
    await w.find('[data-ep-expand="structure"]').trigger('click')
    await ticks()
    expect(w.find('[data-extra-open="structure"]').attributes('data-open')).toBe('true')
    expect(w.find('[data-ep-panel="structure"]').isVisible()).toBe(true)
    expect(w.find('.vx-ep__editor').attributes('style')).toContain('display: none')
  })

  it('a tool in the right panel: its header and actions the form\'s, its button while open', async () => {
    const w = mountIt()
    await ticks()
    const host: any = (w.vm as any).$refs.host
    const got: any[] = []
    const shell = await host.tool({id: 'formula', label: 'Formula', icon: 'mdi-sigma', component: BlockPanel}, 'math',
      {text: 'x^2'}, (v: any) => got.push(v))
    await ticks()
    expect(shell.form().text).toBe('x^2')
    // the tool in the place of the notes, its button temporary
    expect(w.find('[data-extra-open="notes"]').attributes('data-open')).toBe('false')
    expect(w.find('[data-extra-open="formula"]').attributes('data-open')).toBe('true')
    expect(w.find('[data-strip-close="formula"]').exists()).toBe(true)
    expect(w.find('[data-ep-header="formula"] [data-ep-title]').text()).toBe('Formula (LaTeX)')
    // no header of its own (chrome false); its actions in the host's
    expect(w.find('.mdkit-panel__header').exists()).toBe(false)
    await w.find('[data-ep-header="formula"] [data-block-apply]').trigger('click')
    await ticks()
    expect(got).toEqual([{text: 'x^2', block: false}])
    expect(w.find('[data-extra-open="formula"]').exists()).toBe(false)

    // another, closed by ✕: done not called
    await host.tool({id: 'formula', label: 'Formula', icon: 'mdi-sigma', component: BlockPanel}, 'math', null, (v: any) => got.push(v))
    await ticks()
    await w.find('[data-ep-close="formula"]').trigger('click')
    await ticks()
    expect(got.length).toBe(1)
    expect(w.find('[data-ep-tool]').exists()).toBe(false)
  })

  it('⤢ of the formula: its form told, one ⤢ only (the host\'s)', async () => {
    const w = mountIt()
    await ticks()
    const host: any = (w.vm as any).$refs.host
    const shell = await host.tool({id: 'formula', label: 'Formula', icon: 'mdi-sigma', component: BlockPanel}, 'math', {text: 'x'}, () => {})
    await ticks()
    expect(w.find('[data-ep-header="formula"] [data-block-expand]').exists()).toBe(false)
    await w.find('[data-ep-expand="formula"]').trigger('click')
    await ticks()
    expect(shell.form().expanded).toBe(true)
    expect(w.findAll('[data-math-group]').length).toBeGreaterThan(5)
    await w.find('[data-ep-expand="formula"]').trigger('click')
    await ticks()
    expect(shell.form().expanded).toBe(false)
    w.unmount()
  })

  it('an area too narrow: folded; opened, floating; wide again, in place', async () => {
    // the area's width told by the test (jsdom has no ResizeObserver)
    let resize: (w: number) => void = () => {}
    const prev = (globalThis as any).ResizeObserver
    ;(globalThis as any).ResizeObserver = class {
      constructor(cb: any) { resize = (w) => cb([{contentRect: {width: w}}]) }
      observe() {}
      disconnect() {}
    }
    try {
      const w = mountIt(false)
      await ticks()
      expect(shown(w, '[data-ep-panel="notes"]')).toBe(true)
      resize(500)
      await ticks()
      // folded: the editor alone, the notes still kept open
      expect(w.find('[data-extra-open="notes"]').attributes('data-open')).toBe('false')
      expect(shown(w, '[data-ep-panel="notes"]')).toBe(false)
      // opened: floating; the other side folded
      await w.find('[data-extra-open="notes"]').trigger('click')
      await ticks()
      expect(w.find('[data-ep-host="right"]').classes()).toContain('vx-ep__host--float')
      await w.find('[data-extra-open="structure"]').trigger('click')
      await ticks()
      expect(w.find('[data-ep-host="left"]').classes()).toContain('vx-ep__host--float')
      expect(shown(w, '[data-ep-panel="notes"]')).toBe(false)
      // ✕: folded again, still kept open
      await w.find('[data-ep-close="structure"]').trigger('click')
      await ticks()
      expect(shown(w, '[data-ep-panel="structure"]')).toBe(false)
      expect(JSON.parse(window.localStorage.getItem('test.panels')!)).toEqual({left: 'structure', right: 'notes'})
      // wide again: both in their places
      resize(1200)
      await ticks()
      expect(shown(w, '[data-ep-panel="structure"]')).toBe(true)
      expect(shown(w, '[data-ep-panel="notes"]')).toBe(true)
      expect(w.find('[data-ep-host="right"]').classes()).not.toContain('vx-ep__host--float')
      // wide: no pin
      expect(w.find('[data-ep-dock="notes"]').exists()).toBe(false)

      // narrow, the notes fixed by their pin: in place, kept so
      resize(500)
      await ticks()
      await w.find('[data-extra-open="notes"]').trigger('click')
      await ticks()
      await w.find('[data-ep-dock="notes"]').trigger('click')
      await ticks()
      expect(w.find('[data-ep-host="right"]').classes()).not.toContain('vx-ep__host--float')
      expect(shown(w, '[data-ep-panel="notes"]')).toBe(true)
      expect(JSON.parse(window.localStorage.getItem('test.panels.docked')!)).toEqual({notes: true})
      // a floating one opened: the fixed one stays
      await w.find('[data-extra-open="structure"]').trigger('click')
      await ticks()
      expect(w.find('[data-ep-host="left"]').classes()).toContain('vx-ep__host--float')
      expect(shown(w, '[data-ep-panel="notes"]')).toBe(true)
      w.unmount()
      // again, narrow: the notes in place at once, the structure folded
      const again = mountIt(false)
      await ticks()
      resize(500)
      await ticks()
      expect(shown(again, '[data-ep-panel="notes"]')).toBe(true)
      expect(again.find('[data-ep-host="right"]').classes()).not.toContain('vx-ep__host--float')
      expect(shown(again, '[data-ep-panel="structure"]')).toBe(false)
      // the pin again: floating (folded once another opens)
      await again.find('[data-ep-dock="notes"]').trigger('click')
      await ticks()
      expect(again.find('[data-ep-host="right"]').classes()).toContain('vx-ep__host--float')
    } finally {
      (globalThis as any).ResizeObserver = prev
    }
  })

  it('a wide area: floating by default (fixed by its pin); floatWide false, beside', async () => {
    let resize: (w: number) => void = () => {}
    const prev = (globalThis as any).ResizeObserver
    ;(globalThis as any).ResizeObserver = class {
      constructor(cb: any) { resize = (w) => cb([{contentRect: {width: w}}]) }
      observe() {}
      disconnect() {}
    }
    try {
      const w = mountIt()
      await ticks()
      resize(1200)
      await ticks()
      // open, floating; both sides at once
      expect(shown(w, '[data-ep-panel="notes"]')).toBe(true)
      expect(w.find('[data-ep-host="right"]').classes()).toContain('vx-ep__host--float')
      await w.find('[data-extra-open="structure"]').trigger('click')
      await ticks()
      expect(w.find('[data-ep-host="left"]').classes()).toContain('vx-ep__host--float')
      expect(shown(w, '[data-ep-panel="notes"]')).toBe(true)
      // its pin: beside the editor
      await w.find('[data-ep-dock="notes"]').trigger('click')
      await ticks()
      expect(w.find('[data-ep-host="right"]').classes()).not.toContain('vx-ep__host--float')
      // ✕ closes (kept closed)
      await w.find('[data-ep-close="structure"]').trigger('click')
      await ticks()
      expect(JSON.parse(window.localStorage.getItem('test.panels')!).left).toBe('')
      w.unmount()

      window.localStorage.clear()
      const beside = mountIt(false)
      await ticks()
      resize(1200)
      await ticks()
      expect(beside.find('[data-ep-host="right"]').classes()).not.toContain('vx-ep__host--float')
      expect(beside.find('[data-ep-dock="notes"]').exists()).toBe(false)
    } finally {
      (globalThis as any).ResizeObserver = prev
    }
  })

  it('its footer below the whole dock; none, the dock alone', async () => {
    const w = mountTemplate({
      render: () => h(EditorPanels, {panels, storageKey: 'test.panels'},
        {default: () => h('div', 'text'), footer: () => h('span', {'data-x': 'words'}, '3 words')}),
    } as any, {})
    await ticks()
    const frame = w.find('.vx-ep-frame')
    expect(frame.exists()).toBe(true)
    // the dock, then the footer — the strips inside the dock
    const kids = frame.element.children
    expect(kids[0].classList.contains('gad-dock')).toBe(true)
    expect(kids[1].getAttribute('data-ep-footer')).not.toBeNull()
    expect(w.find('[data-ep-footer] [data-x="words"]').text()).toBe('3 words')
    expect(w.find('.gad-dock [data-ep-footer]').exists()).toBe(false)
    const alone = mountIt()
    await ticks()
    expect(alone.find('.vx-ep-frame').exists()).toBe(false)
    expect(alone.find('[data-ep-footer]').exists()).toBe(false)
  })
})
