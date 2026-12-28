// The windows of mdkit as a dialog and as a panel (go-rvq/rvq#37): the same
// form (BlockForm) — open(kind, value, done) —, its actions in the dialog's
// foot or the panel's header; done given what is written, not on a cancel.
import {describe, expect, it} from 'vitest'
import {nextTick} from 'vue'
import {BlockDialog, BlockPanel, TableBuilder, TableBuilderPanel, TabsPanel, FootnoteBuilderPanel} from '@rvq/mdkit'
import {mountTemplate} from '@/lib/__tests__/testutils'

// jsdom has no visualViewport, which the VDialog reads
;(globalThis as any).visualViewport ??= Object.assign(new EventTarget(), {width: 1024, height: 768, scale: 1, offsetLeft: 0, offsetTop: 0})

const ticks = async (n = 4) => { for (let i = 0; i < n; i++) await nextTick() }
const q = (sel: string) => document.querySelector(sel) as HTMLElement | null

describe('BlockPanel', () => {
  it('opens filled, applies, cancels', async () => {
    const w = mountTemplate(BlockPanel, {})
    const vm: any = w.vm
    const got: any[] = []
    await vm.open('math', {text: 'x^2', block: true, there: true}, (v: any) => got.push(v))
    await ticks()
    expect(w.find('[data-block-panel]').isVisible()).toBe(true)
    expect(w.find('.mdkit-panel__header').text()).toContain('Formula (LaTeX)')
    // its actions in its header: Guide, ⤢, Remove (one there), Cancel, Update
    const ids = w.findAll('.mdkit-panel__header [data-panel-action]').map((b) => b.attributes('data-panel-action'))
    expect(ids).toEqual(['guide', 'expand', 'remove', 'cancel', 'apply'])
    expect(w.find('[data-block-apply]').text()).toBe('Update')
    // Ctrl+Enter: the main action
    await w.find('[data-block-panel]').trigger('keydown', {key: 'Enter', ctrlKey: true})
    await ticks()
    expect(got).toEqual([{text: 'x^2', block: true}])
    expect(w.emitted('close')).toBeTruthy()

    // open again, Esc: closed, done not called
    await vm.open('diagram', null, (v: any) => got.push(v))
    await ticks()
    expect(w.find('.mdkit-panel__header').text()).toContain('Diagram (Mermaid)')
    expect(w.find('[data-block-remove]').exists()).toBe(false)
    await w.find('[data-block-panel]').trigger('keydown', {key: 'Escape'})
    await ticks()
    expect(got.length).toBe(1)
    expect(w.emitted('close')!.length).toBe(2)
  })

  it('chrome false: no header, the window given to the host', async () => {
    const w = mountTemplate(BlockPanel, {chrome: false})
    await (w.vm as any).open('math', null, () => {})
    await ticks()
    expect(w.find('.mdkit-panel__header').exists()).toBe(false)
    const p: any = w.emitted('panel')!.at(-1)![0]
    expect(p.title).toBe('Formula (LaTeX)')
    expect(p.actions.find((a: any) => a.primary).disabled).toBe(true)
  })
})

describe('BlockDialog', () => {
  it('as it was: its actions at its foot, done on Insert', async () => {
    const w = mountTemplate(BlockDialog, {})
    const got: any[] = []
    await (w.vm as any).open('math', {text: 'a+b'}, (v: any) => got.push(v))
    await ticks(6)
    expect(q('[data-block-dialog]')).not.toBe(null)
    expect(q('.v-card-actions [data-block-apply]')!.textContent!.trim()).toBe('Insert')
    q('[data-block-apply]')!.click()
    await ticks()
    expect(got).toEqual([{text: 'a+b', block: false}])
    expect((w.vm as any).show).toBe(false)
    w.unmount()
  })
})

describe('TableBuilder', () => {
  it('a panel: its size in its header, Expand, the table built given to done', async () => {
    const w = mountTemplate(TableBuilderPanel, {})
    const got: any[] = []
    await (w.vm as any).open(null, (v: any) => got.push(v))
    await ticks()
    expect(w.find('[data-panel-subtitle]').text()).toBe('3 × 3')
    expect(w.find('[data-table-op="expand"]').exists()).toBe(true)
    const t = (w.vm as any).form().t
    expect([t.rows, t.cols]).toEqual([3, 3])
    await w.find('[data-table-done]').trigger('click')
    await ticks()
    expect(typeof got[0]).toBe('string')
    expect(got[0]).toContain('|')
  })
  it('a dialog: form() the table (as TableAction reads it)', async () => {
    const w = mountTemplate(TableBuilder, {})
    await (w.vm as any).open(null, () => {})
    await ticks(6)
    expect((w.vm as any).form().t.rows).toBe(3)
    w.unmount()
  })
})

describe('TabsPanel', () => {
  // the tab chosen is its own `active`, not the form's open (formOpen)
  it('opens with two tabs, the first chosen', async () => {
    const w = mountTemplate(TabsPanel, {})
    const got: any[] = []
    await (w.vm as any).open(null, (v: any) => got.push(v))
    await ticks()
    const f = (w.vm as any).form()
    expect(f.items.length).toBe(2)
    expect(f.active).toBe(0)
    expect(f.formOpen).toBe(true)
    await w.find('[data-widget-apply]').trigger('click')
    await ticks()
    expect(got[0].items.length).toBe(2)
  })
})

describe('FootnoteBuilderPanel', () => {
  it('New note in its header; Done organizes the notes', async () => {
    const calls: string[] = []
    const adapter = {
      kind: 'markdown', notes: () => [], next: () => 'n1', create: () => 'n1', insert: () => {}, edit: () => {},
      rename: () => true, remove: () => {}, done: () => calls.push('done'),
    }
    const w = mountTemplate(FootnoteBuilderPanel, {})
    await (w.vm as any).open(adapter, {})
    await ticks()
    expect(w.find('.mdkit-panel__header [data-footnote-new]').exists()).toBe(true)
    await w.find('[data-footnote-done]').trigger('click')
    await ticks()
    expect(calls).toEqual(['done'])
    expect(w.emitted('close')).toBeTruthy()
  })
})
