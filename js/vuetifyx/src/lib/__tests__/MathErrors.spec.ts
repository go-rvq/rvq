// The errors of the formula panel (go-rvq/rvq#43): why the formula does not
// draw, in the language of the page, by its preview; a click its place in
// the LaTeX; the command meant put in its place.
import {afterAll, beforeAll, describe, expect, it, vi} from 'vitest'
import {nextTick} from 'vue'
import katex from 'katex'
import {BlockPanel} from '@rvq/mdkit'
import {mountTemplate} from '@/lib/__tests__/testutils'

beforeAll(() => { (window as any).katex = katex; document.documentElement.lang = 'pt-BR' })
afterAll(() => { delete (window as any).katex; document.documentElement.lang = '' })

async function open(text: string) {
  const w = mountTemplate(BlockPanel, {})
  await (w.vm as any).open('math', {text}, () => {})
  await nextTick()
  const box = () => w.find('[data-block-text] textarea').element as HTMLTextAreaElement
  return {w, form: () => (w.vm as any).form(), box}
}

describe('the errors of the formula panel', () => {
  it('told in Portuguese; a click chooses its place; gone once written right', async () => {
    const {w, form, box} = await open('a + x^2^3')
    await vi.waitFor(() => expect(w.find('[data-block-error]').exists()).toBe(true))
    expect(w.find('[data-block-error]').text()).toContain('dois expoentes seguidos')
    expect(w.find('[data-block-invalid]').exists()).toBe(false)
    await w.find('[data-block-error-message]').trigger('click')
    expect(box().value.slice(box().selectionStart, box().selectionEnd)).toBe('^')
    expect(box().selectionStart).toBe(7)
    form().text = 'a + x^{23}'
    await nextTick()
    expect(w.find('[data-block-error]').exists()).toBe(false)
    await vi.waitFor(() => expect(w.find('[data-block-preview] .katex').exists()).toBe(true))
    expect(w.find('[data-block-error]').exists()).toBe(false)
    w.unmount()
  })

  it('a command not known: the one meant in its place, the cursor after it', async () => {
    const {w, form, box} = await open('1 + \\alfa + 2')
    await vi.waitFor(() => expect(w.find('[data-block-error-fix]').exists()).toBe(true))
    expect(w.find('[data-block-error-fix]').text()).toContain('\\alpha')
    await w.find('[data-block-error-fix]').trigger('click')
    await nextTick()
    await nextTick()
    expect(form().text).toBe('1 + \\alpha + 2')
    expect(box().selectionStart).toBe(10)
    w.unmount()
  })

  it('the gaps are not an error; nothing written neither', async () => {
    const {w} = await open('\\frac{\\square}{2}')
    await vi.waitFor(() => expect(w.find('[data-block-preview] .katex').exists()).toBe(true))
    expect(w.find('[data-math-gaps]').exists()).toBe(true)
    expect(w.find('[data-block-error]').exists()).toBe(false)
    w.unmount()
  })
})
