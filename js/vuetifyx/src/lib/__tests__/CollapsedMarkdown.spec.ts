// A table collapsed in the Markdown editor (go-rvq/rvq#37): its lines (the
// comment of its options and the table) folded into a card — Open in the
// builder, Show here (for this edit) —; in the preview of the editor, its
// card as a line; a table not collapsed as it is.
import {describe, expect, it} from 'vitest'
import {nextTick, reactive, watch} from 'vue'
import {MarkdownEditor} from '@rvq/mdkit'

const text = ['a', '', '<!--table collapsed name=V-->', '| v | t |', '| --- | --- |', '| 2 | <!--=A2*2-->4 |', '', '| x |', '| --- |', '| 1 |'].join('\n')

function ctx() {
  const marks: any[] = []
  const cm: any = {
    getValue: () => text,
    getLine: (l: number) => text.split('\n')[l],
    markText: (from: any, to: any, opts: any) => {
      const m = {from, to, opts, cleared: false, clear() { this.cleared = true }, find() { return this.cleared ? null : {from, to} }}
      marks.push(m)
      return m
    },
    setCursor() {}
  }
  const c: any = {mde: {codemirror: cm}, words: {collapsedSheet: 'Sheet', collapsedFormulas: '{n} fórmulas', collapsedNote: 'recolhida'},
    expanded: new Set(), folds: [], pending: new Map(), preview: (b: string) => b}
  const m = (MarkdownEditor as any).methods
  for (const k of ['collapsedTables', 'collapsedLabel', 'foldCollapsed', 'renderHTML', 'refoldWhenClosed']) c[k] = m[k].bind(c)
  c.$watch = (g: any, cb: any) => watch(g, cb)
  c.openTable = () => c.opened = true
  return {c, marks}
}

describe('a table collapsed in the Markdown editor', () => {
  it('its lines folded into a card; open; show here', () => {
    const {c, marks} = ctx()
    c.foldCollapsed()
    expect(marks.length).toBe(1)
    expect(marks[0].from).toEqual({line: 2, ch: 0})
    expect(marks[0].to.line).toBe(5)
    const card: HTMLElement = marks[0].opts.replacedWith
    expect(card.textContent).toContain('▦ Sheet V — 2 × 2 · 1 fórmulas')
    ;(card.querySelector('[data-collapsed-open]') as HTMLElement).click()
    expect(c.opened).toBe(true)
    ;(card.querySelector('[data-collapsed-show]') as HTMLElement).click()
    expect(marks[0].cleared).toBe(true)
    // shown: not folded again in this edit
    c.foldCollapsed()
    expect(marks.length).toBe(1)
  })

  it('in the preview, its card as a line; the other table as it is', async () => {
    const {c} = ctx()
    const out = await c.renderHTML(text)
    expect(out).toContain('*▦ Sheet V — 2 × 2 · 1 fórmulas (recolhida)*')
    expect(out).not.toContain('<!--table')
    expect(out).toContain('| x |')
  })

  it('the builder closed (cancelled): folded again', async () => {
    const {c, marks} = ctx()
    c.foldCollapsed()
    marks[0].clear() // the builder opened: the folds out of its way
    const form = reactive({formOpen: true})
    await c.refoldWhenClosed(Promise.resolve({form: () => form}))
    expect(marks.length).toBe(1)
    form.formOpen = false
    await nextTick()
    expect(marks.length).toBe(2)
    expect(marks[1].cleared).toBe(false)
  })
})
