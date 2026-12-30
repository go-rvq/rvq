// The Sheets of the table builder (go-rvq/rvq#37): the calculation loaded on
// demand — not for a table with no formula, at the first = written, of the
// style of the Sheet —, its loading while it comes, its failure told; a
// formula's value in its cell, its formula in the bar and while written, its
// error in red with why; the references moved by rows put; the data fixed
// (📌), updated, released; the text of the Sheet its formulas and values.
import {describe, expect, it} from 'vitest'
import {nextTick} from 'vue'
import {TableBuilderPanel} from '@rvq/mdkit'
import {mountTemplate} from '@/lib/__tests__/testutils'

// jsdom has no visualViewport, which the VMenu reads
;(globalThis as any).visualViewport ??= Object.assign(new EventTarget(), {width: 1024, height: 768, scale: 1, offsetLeft: 0, offsetTop: 0})

// jsdom draws nothing: CodeMirror measures its text
Range.prototype.getClientRects ??= () => [] as unknown as DOMRectList

const ticks = async (n = 6) => { for (let i = 0; i < n; i++) await nextTick() }
const wait = (ms: number) => new Promise((r) => setTimeout(r, ms))

// fake is an engine: a formula's value its text after =, upper case; =1/0
// #DIV/0!; its calls kept
function fake() {
  const calls: any = {loads: [] as string[], evaluate: 0, rewrite: [] as any[]}
  let fail = false
  const engine = {
    styles: ['sheet', 'gad'],
    evaluate(req: any) {
      calls.evaluate++
      const errors: any = {}
      const values = req.cells.map((row: string[], r: number) => row.map((c: string, i: number) => {
        if (!c.startsWith('=')) return c
        if (c === '=1/0') {
          errors[r + ',' + i] = 'division by zero'
          return '#DIV/0!'
        }
        return c.slice(1).toUpperCase()
      }))
      return {values, errors}
    },
    rewrite(src: string, axis: string, at: number, count: number) {
      calls.rewrite.push([src, axis, at, count])
      return src.replace('A2', 'A3')
    },
    renameColumn: (src: string, old: string, n: string) => src.split(old).join(n),
  }
  const sheet = async (style: string) => {
    calls.loads.push(style)
    await wait(5)
    if (fail) throw new Error('offline')
    return engine
  }
  return {calls, sheet, setFail: (v: boolean) => (fail = v)}
}

async function open(table: any, f: ReturnType<typeof fake>, props: any = {}) {
  const w = mountTemplate(TableBuilderPanel, {sheet: f.sheet, ...props})
  const got: any[] = []
  await (w.vm as any).open(table, (v: any) => got.push(v))
  await ticks()
  return {w, got, form: () => (w.vm as any).form()}
}

describe('the Sheets of the table builder', () => {
  it('loaded at the first =; the value in the cell, the formula in the bar; an error in red', async () => {
    const f = fake()
    const {w, form} = await open(null, f)
    await wait(200)
    // no formula: nothing loaded
    expect(f.calls.loads).toEqual([])
    const box = w.find('[data-cell="1,1"] textarea')
    await box.trigger('focus')
    await box.setValue('=a1+b1')
    await ticks()
    // loading while it comes
    await wait(130)
    expect(f.calls.loads).toEqual(['sheet'])
    await wait(30)
    await ticks()
    expect(form().t.values[1][1]).toBe('A1+B1')
    // written: its formula; left: its value
    expect((box.element as HTMLTextAreaElement).value).toBe('=a1+b1')
    await box.trigger('blur')
    await ticks()
    expect((box.element as HTMLTextAreaElement).value).toBe('A1+B1')
    expect(w.find('[data-cell="1,1"]').classes()).toContain('htb-formula')
    // the bar: the cell chosen, its formula
    expect(w.find('[data-table-fx-ref]').text()).toBe('B2')
    expect((w.find('[data-table-fx-input]').element as HTMLInputElement).value).toBe('=a1+b1')
    // an error: red, why in its tooltip
    await w.find('[data-cell="2,0"]').trigger('mousedown')
    await w.find('[data-table-fx-input]').setValue('=1/0')
    await wait(160)
    await ticks()
    expect(w.find('[data-cell="2,0"]').classes()).toContain('htb-error')
    expect(w.find('[data-cell="2,0"]').attributes('title')).toBe('division by zero')
    // loaded once
    expect(f.calls.loads).toEqual(['sheet'])
  })

  it('rows put move the references; the text its formulas and values; a failure told', async () => {
    const f = fake()
    const t = {rows: 3, cols: 2, cells: [['a', 'b'], ['1', '2'], ['=A2', '']], merges: [], header: true, aligns: ['', ''], widths: ['', '']}
    const {w, got, form} = await open(t, f)
    await wait(160)
    await ticks()
    expect(form().t.values[2][0]).toBe('A2')
    await w.find('[data-cell="1,0"]').trigger('mousedown')
    await w.find('[data-table-op="row-above"]').trigger('click')
    await ticks()
    expect(f.calls.rewrite[0]).toEqual(['=A2', 'rows', 1, 1])
    expect(form().t.cells[3][0]).toBe('=A3')
    await w.find('[data-table-done]').trigger('click')
    await wait(20)
    await ticks()
    expect(got[0]).toContain('<!--=A3-->A3')

    // offline: told; the next change tries again
    const g = fake()
    g.setFail(true)
    const o = await open(t, g)
    await wait(200)
    await ticks()
    expect(o.w.find('[data-table-sheet-error]').text()).toContain('offline')
    g.setFail(false)
    o.form().setCell(1, 1, '3')
    await wait(200)
    await ticks()
    expect(o.w.find('[data-table-sheet-error]').exists()).toBe(false)
    expect(g.calls.loads.length).toBe(2)
  })

  it('the data fixed: not calculated again; updated once; released; the style gad loads its own', async () => {
    const f = fake()
    const t = {rows: 2, cols: 1, cells: [['h'], ['=x']], merges: [], header: true, aligns: [''], widths: ['']}
    const {form} = await open(t, f)
    await wait(160)
    const fm = form()
    await fm.pin()
    expect(fm.t.pinned).toBe(true)
    const n = f.calls.evaluate
    fm.setCell(1, 0, '=y')
    await wait(160)
    expect(f.calls.evaluate).toBe(n)
    expect(fm.t.values[1][0]).toBe('X')
    await fm.refresh()
    expect(fm.t.values[1][0]).toBe('Y')
    expect(fm.t.pinned).toBe(true)
    fm.t.pinned = false
    fm.t.formulas = 'gad'
    await wait(160)
    expect(f.calls.loads).toEqual(['sheet', 'gad'])
  })
})

describe('the help of the Sheets', () => {
  it('the guide of the Sheets in the menu of a Sheet (configure sheetsHelp)', async () => {
    const {configure} = await import('@rvq/mdkit')
    configure({sheetsHelp: '/docs/guides/text-editors/03-sheets'})
    const f = fake()
    const {w} = await open(null, f)
    await w.find('[data-table-sheet]').trigger('click')
    await ticks(8)
    const a = document.querySelector('[data-table-sheet-help]')
    expect(a && a.getAttribute('href')).toBe('/docs/guides/text-editors/03-sheets')
    w.unmount()
  })

  // a formula of gad's: the bar in CodeMirror, the error at its place — in the
  // bar, under it, in the tooltip of the cell —, gone once it is right; another
  // cell chosen, its own
  it('gad: the error of a formula marked at its line and column', async () => {
    const f = fake()
    const sheet = async () => ({
      styles: ['gad'],
      evaluate: (req: any) => {
        const errors: any = {}, places: any = {}
        const values = req.cells.map((row: string[], r: number) => row.map((c, i) => {
          const at = c.indexOf('nada')
          if (c[0] !== '=' || at < 0) return c
          errors[r + ',' + i] = 'unresolved reference "nada"'
          places[r + ',' + i] = {line: 1, column: at + 1}
          return '#NAME?'
        }))
        return {values, errors, places}
      },
      rewrite: (src: string) => src,
      renameColumn: (src: string) => src,
    })
    await import('../../../../mdkit/src/codemirror/bundle.js' as any)
    const CM = (window as any).RvqCodeMirror
    const table = {rows: 2, cols: 2, header: true, cells: [['a', 'b'], ['=1 + nada', '=2']], merges: [], formulas: 'gad'}
    const {w, form} = await open(table, f, {sheet, codemirror: async () => CM})
    await ticks()
    expect(w.find('[data-table-fx-input]').exists()).toBe(false)
    await form().calc()
    await w.find('[data-cell="1,0"]').trigger('mousedown')
    await ticks()
    const marked = () => w.findAll('[data-table-fx-code] .cm-lintRange-error').map((x) => x.text())
    expect(form().fx.view.state.doc.toString()).toBe('=1 + nada')
    expect(marked()).toEqual(['nada'])
    const why = 'Line 1, column 6: unresolved reference "nada"'
    expect(w.find('[data-table-fx-error]').text()).toBe(why)
    expect(w.find('[data-cell="1,0"]').attributes('title')).toBe(why)
    // another cell
    await w.find('[data-cell="1,1"]').trigger('mousedown')
    await ticks()
    expect(form().fx.view.state.doc.toString()).toBe('=2')
    expect(marked()).toEqual([])
    expect(w.find('[data-table-fx-error]').exists()).toBe(false)
    // written in the bar: in the cell; right, nothing marked
    await w.find('[data-cell="1,0"]').trigger('mousedown')
    await ticks()
    const view = form().fx.view
    view.dispatch({changes: {from: 5, to: 9, insert: '3'}})
    await wait(160)
    await ticks()
    expect(form().t.cells[1][0]).toBe('=1 + 3')
    expect(marked()).toEqual([])
    // the other style: the input
    form().t.formulas = 'sheet'
    await ticks()
    expect(form().fx).toBe(null)
    expect((w.find('[data-table-fx-input]').element as HTMLInputElement).value).toBe('=1 + 3')
  })
})
