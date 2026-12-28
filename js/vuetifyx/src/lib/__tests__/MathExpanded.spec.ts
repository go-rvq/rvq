// The formula panel expanded (go-rvq/rvq#43): its LaTeX in CodeMirror — the
// bundle the app serves (js/cdn/codemirror) —, the same text and selection
// both ways; the palette, every tab at once, writing in it; Tab between the
// gaps, drawn as □; what is written closed; the error marked at its place.
// Not expanded, CodeMirror is not asked for.
import {readFileSync} from 'node:fs'
import {resolve} from 'node:path'
import {afterAll, beforeAll, beforeEach, describe, expect, it, vi} from 'vitest'
import {nextTick} from 'vue'
import katex from 'katex'
import {BlockDialog, BlockPanel, TableBuilderPanel} from '@rvq/mdkit'
import {mountTemplate} from '@/lib/__tests__/testutils'

const win = window as any
;(globalThis as any).visualViewport ??= Object.assign(new EventTarget(), {width: 1024, height: 768, scale: 1, offsetLeft: 0, offsetTop: 0})
const ticks = async (n = 6) => { for (let i = 0; i < n; i++) await nextTick() }
let CM: any
let asked = 0

beforeAll(() => {
  win.katex = katex
  document.documentElement.lang = 'pt-BR'
  // jsdom measures nothing
  Range.prototype.getClientRects = () => [] as any
  Range.prototype.getBoundingClientRect = () => ({left: 0, right: 0, top: 0, bottom: 0, width: 0, height: 0}) as any
  new Function(readFileSync(resolve(__dirname, '../../../../cdn/codemirror/6/codemirror.min.js'), 'utf8'))()
  CM = win.RvqCodeMirror
})
beforeEach(() => {
  asked = 0
  Object.defineProperty(win, 'RvqCodeMirror', {configurable: true, get: () => { asked++; return CM }})
})
afterAll(() => {
  delete win.katex
  delete win.RvqCodeMirror
  document.documentElement.lang = ''
})

async function open(text: string, component: any = BlockPanel) {
  const w = mountTemplate(component, {}, {attachTo: document.body})
  const got: any[] = []
  await (w.vm as any).open('math', {text}, (v: any) => got.push(v))
  await ticks()
  const form = () => (w.vm as any).form()
  const box = () => document.querySelector('[data-block-text] textarea') as HTMLTextAreaElement
  const toggle = async () => {
    (document.querySelector('[data-block-expand]') as HTMLElement).click()
    await ticks()
  }
  return {w, form, box, toggle, got}
}
// type writes s at the cursor of the view, as the keyboard does
const type = (view: any, s: string) => {
  const {from, to} = view.state.selection.main
  if (!view.state.facet(CM.EditorView.inputHandler).some((f: any) => f(view, from, to, s, () => null))) view.dispatch(view.state.replaceSelection(s))
}
const key = (view: any, k: string, o: any = {}) =>
  view.contentDOM.dispatchEvent(new KeyboardEvent('keydown', {key: k, bubbles: true, cancelable: true, ...o}))

describe('the formula panel expanded', () => {
  it('not expanded, no CodeMirror asked for', async () => {
    const {w} = await open('x')
    expect(asked).toBe(0)
    expect(document.querySelector('[data-block-cm]')).toBe(null)
    w.unmount()
  })

  it('the LaTeX in CodeMirror, its text and selection; back in its box', async () => {
    const {w, form, box, toggle} = await open('a + b')
    box().setSelectionRange(2, 3)
    await toggle()
    const {view} = form().cm
    expect(box()).toBe(null)
    expect(view.state.doc.toString()).toBe('a + b')
    expect([view.state.selection.main.from, view.state.selection.main.to]).toEqual([2, 3])
    expect((w.find('[data-block-panel]').element as HTMLElement).style.position).toBe('fixed')
    // written in it: the form's text
    type(view, '-')
    expect(form().text).toBe('a - b')
    view.dispatch({selection: {anchor: 0, head: 1}})
    await toggle()
    expect(document.querySelector('[data-block-cm]')).toBe(null)
    expect(box().value).toBe('a - b')
    expect([box().selectionStart, box().selectionEnd]).toEqual([0, 1])
    expect(form().cm).toBe(null)
    w.unmount()
  })

  it('every tab of the palette; a button in CodeMirror, its gaps □, Tab between them', async () => {
    const {w, form, toggle} = await open('x')
    await toggle()
    expect(w.find('[data-math-tabs]').exists()).toBe(false)
    expect(w.findAll('[data-math-group]').length).toBe(11)
    const {view} = form().cm
    view.dispatch({selection: {anchor: 0, head: 1}})
    await w.find('[data-math-group="fractions"] [data-math-button="\\\\frac{\\\\square}{\\\\square}"]').trigger('click')
    await ticks()
    expect(view.state.doc.toString()).toBe('\\frac{x}{\\square}')
    const sel = () => { const {from, to} = view.state.selection.main; return [from, to] }
    expect(sel()).toEqual([9, 16])
    expect(view.contentDOM.querySelector('.mdkit-gap')!.textContent).toBe('□')
    form().text = '\\frac{\\square}{\\square}'
    await ticks()
    view.dispatch({selection: {anchor: 0}})
    key(view, 'Tab')
    expect(sel()).toEqual([6, 13])
    key(view, 'Tab')
    expect(sel()).toEqual([15, 22])
    key(view, 'Tab', {shiftKey: true})
    expect(sel()).toEqual([6, 13])
    // the search: its buttons only
    await w.find('[data-math-search] input').setValue('raiz')
    await ticks()
    expect(w.findAll('[data-math-group]').length).toBe(1)
    w.unmount()
  })

  it('what is written closed: {, \\left(, \\{; a prime not', async () => {
    const {w, form, toggle} = await open('')
    await toggle()
    const {view} = form().cm
    const written = (before: string, s: string) => {
      view.dispatch({changes: {from: 0, to: view.state.doc.length, insert: before}, selection: {anchor: before.length}})
      type(view, s)
      return view.state.doc.toString()
    }
    expect(written('\\frac', '{')).toBe('\\frac{}')
    expect(written('\\left', '(')).toBe('\\left(\\right)')
    expect(view.state.selection.main.head).toBe(6)
    expect(written('\\', '{')).toBe('\\{\\}')
    expect(written('x', "'")).toBe("x'")
    w.unmount()
  })

  it('the error marked at its place, gone once right; the one meant put there', async () => {
    const {w, form, toggle} = await open('1 + \\alfa')
    await toggle()
    await vi.waitFor(() => expect(document.querySelector('[data-block-cm] .cm-lintRange-error')).not.toBe(null))
    expect(document.querySelector('[data-block-cm] .cm-lintRange-error')!.textContent).toBe('\\alfa')
    expect(document.querySelector('[data-block-cm] .cm-lint-marker-error')).not.toBe(null)
    await w.find('[data-block-error-fix]').trigger('click')
    await ticks()
    expect(form().cm.view.state.doc.toString()).toBe('1 + \\alpha')
    expect(document.querySelector('[data-block-cm] .cm-lintRange-error')).toBe(null)
    // an error at the end: on the last character
    form().text = '\\frac{a}'
    await vi.waitFor(() => expect(document.querySelector('[data-block-cm] .cm-lintRange-error')?.textContent).toBe('}'))
    w.unmount()
  })

  it('Ctrl+Enter applies, once; Esc cancels; opened again, its size', async () => {
    const {w, form, toggle, got} = await open('x^2')
    await toggle()
    key(form().cm.view, 'Enter', {ctrlKey: true})
    await ticks()
    expect(got).toEqual([{text: 'x^2', block: false}])
    expect(w.emitted('close')!.length).toBe(1)
    await (w.vm as any).open('math', {text: 'y'}, (v: any) => got.push(v))
    await ticks()
    expect(form().expanded).toBe(false)
    await toggle()
    key(form().cm.view, 'Escape')
    await ticks()
    expect(got.length).toBe(1)
    expect(w.emitted('close')!.length).toBe(2)
    w.unmount()
  })

  it('the dialog expanded: the whole screen', async () => {
    const {w, form, toggle} = await open('x', BlockDialog)
    await toggle()
    expect(document.querySelector('.v-dialog--fullscreen [data-block-cm] .cm-editor')).not.toBe(null)
    key(form().cm.view, 'Enter', {ctrlKey: true})
    await ticks()
    expect((w.vm as any).show).toBe(false)
    w.unmount()
  })

  it('CodeMirror not loaded: the box stays', async () => {
    Object.defineProperty(win, 'RvqCodeMirror', {configurable: true, value: undefined})
    const {w, form, box, toggle} = await open('x')
    await toggle()
    expect(form().expanded).toBe(true)
    expect(box().value).toBe('x')
    w.unmount()
  })

  it('the panel of the table expands too', async () => {
    const w = mountTemplate(TableBuilderPanel, {})
    await (w.vm as any).open(null, () => {})
    await ticks()
    await w.find('[data-table-op="expand"]').trigger('click')
    expect((w.element as HTMLElement).style.position || (w.find('.mdkit-panel').element as HTMLElement).style.position).toBe('fixed')
    w.unmount()
  })
})
