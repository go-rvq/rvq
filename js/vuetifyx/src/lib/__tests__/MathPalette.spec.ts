// The palette of the formula panel (go-rvq/rvq#37, step 7): a button puts its
// template at the cursor, the cursor at its first gap; Tab and Shift+Tab
// between the gaps; a selection wrapped; the search; the recent ones kept;
// the gaps told; the help of the tab with Use.
import {beforeAll, describe, expect, it} from 'vitest'
import {nextTick} from 'vue'
import {BlockPanel} from '@rvq/mdkit'
import {mountTemplate} from '@/lib/__tests__/testutils'

const ticks = async (n = 4) => { for (let i = 0; i < n; i++) await nextTick() }

beforeAll(() => {
  if (window.localStorage) return
  const data = new Map<string, string>()
  Object.defineProperty(window, 'localStorage', {configurable: true, value: {
    getItem: (k: string) => (data.has(k) ? data.get(k)! : null), setItem: (k: string, v: string) => void data.set(k, String(v)),
    removeItem: (k: string) => void data.delete(k), clear: () => data.clear()}})
})

async function open(text = '') {
  const w = mountTemplate(BlockPanel, {})
  await (w.vm as any).open('math', {text}, () => {})
  await ticks()
  const form = () => (w.vm as any).form()
  const box = () => w.find('[data-block-text] textarea').element as HTMLTextAreaElement
  return {w, form, box}
}

describe('the palette of the formula panel', () => {
  it('a button: its template at the cursor, its first gap chosen; Tab, Shift+Tab', async () => {
    const {w, form, box} = await open('a + ')
    box().setSelectionRange(4, 4)
    await w.find('[data-math-button="\\\\frac{\\\\square}{\\\\square}"]').trigger('click')
    await ticks()
    expect(form().text).toBe('a + \\frac{\\square}{\\square}')
    expect([box().selectionStart, box().selectionEnd]).toEqual([10, 17])
    expect(w.find('[data-math-gaps]').text()).toContain('2')
    await w.find('[data-block-text] textarea').trigger('keydown', {key: 'Tab'})
    expect([box().selectionStart, box().selectionEnd]).toEqual([19, 26])
    await w.find('[data-block-text] textarea').trigger('keydown', {key: 'Tab', shiftKey: true})
    expect([box().selectionStart, box().selectionEnd]).toEqual([10, 17])
    // kept among the recent ones
    expect(JSON.parse(window.localStorage.getItem('mdkit.math.recent')!)[0]).toBe('\\frac{\\square}{\\square}')
    w.unmount()
  })

  it('a selection wrapped; the search; the help of the tab with Use', async () => {
    const {w, form, box} = await open('x')
    box().setSelectionRange(0, 1)
    await w.find('[data-math-button="\\\\sqrt{\\\\square}"]').trigger('click')
    await ticks()
    expect(form().text).toBe('\\sqrt{x}')
    await w.find('[data-math-search] input').setValue('maior igual')
    await ticks()
    expect(w.findAll('[data-math-buttons] [data-math-button]').map((b) => b.attributes('data-math-button'))).toContain('\\geq')
    await w.find('[data-math-search] input').setValue('')
    await w.find('[data-math-tab="ready"]').trigger('click')
    await w.find('[data-math-help]').trigger('click')
    await ticks()
    expect(w.findAll('[data-math-help-row]').length).toBeGreaterThan(3)
    await w.find('[data-math-tab="calculus"]').trigger('click')
    await ticks()
    await w.find('[data-math-help-box] [data-math-use]').trigger('click')
    await ticks()
    expect(form().text).toBe('\\lim_{x \\to 0} \\frac{\\sin x}{x} = 1')
    w.unmount()
  })
})
