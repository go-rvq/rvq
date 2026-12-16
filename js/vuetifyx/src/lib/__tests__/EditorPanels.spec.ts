// The host of the panels of an editor (go-rvq/rvq#37): the strips around it,
// a fixed panel by its button (open by default, its count, kept closed), a
// tool's window in the right panel — its header the host's, its actions the
// form's —, ⤢ over the editor, Esc and ✕ closing.
import {beforeAll, beforeEach, describe, expect, it} from 'vitest'
import {h, nextTick} from 'vue'
import {BlockPanel} from '@rvq/mdkit'
import {EditorPanels} from '@/lib/TipTap/EditorPanels'
import {mountTemplate} from '@/lib/__tests__/testutils'

const ticks = async (n = 4) => { for (let i = 0; i < n; i++) await nextTick() }
const panels: any[] = [
  {id: 'structure', label: 'Structure', icon: 'mdi-list', side: 'left', render: () => h('div', {'data-x': 'structure'}, 'headings')},
  {id: 'notes', label: 'Notes', icon: 'mdi-comment', side: 'right', open: true, badge: () => 3,
    render: () => h('div', {'data-x': 'notes'}, 'the notes')},
]
const mountIt = () => mountTemplate({
  render: () => h(EditorPanels, {panels, storageKey: 'test.panels', ref: 'host'}, {default: () => h('div', {'data-x': 'editor'}, 'text')}),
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
    await w.find('[data-ep-host="right"]').trigger('keydown', {key: 'Escape'})
    await ticks()
    expect(w.find('[data-extra-open="notes"]').attributes('data-open')).toBe('false')
    expect(w.find('.vx-ep__editor').attributes('style') || '').not.toContain('display: none')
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
})
