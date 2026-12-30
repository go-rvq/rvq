import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { DiffMergeView } from '@gad-lang/git-vuetify/diff'

// jsdom draws nothing: CodeMirror measures its text
Range.prototype.getClientRects ??= () => [] as unknown as DOMRectList

const frame = () => new Promise((r) => setTimeout(r, 60))

// The buttons of each change to both sides (GoLand's), undone and redone in
// the order they were made — the old side is read only, its text a copy.
describe('DiffMergeView, both ways', () => {
  it('takes a change to each side, and undoes them in order', async () => {
    const w = mount(DiffMergeView, {
      attachTo: document.body,
      props: { old: 'a\nx\nb\ny\nc', current: 'a\n1\nb\n2\nc', editable: true, both: true } as any
    })
    await nextTick()
    await frame()
    const text = (side: string) =>
      [...w.element.querySelectorAll(`.cm-merge-${side} .cm-line`)].map((l) => l.textContent).join('|')
    const press = async (selector: string, i: number) => {
      w.element
        .querySelectorAll(selector)
        [i].dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }))
      await frame()
    }
    const old = '[data-merge-to-old]'
    const current = '.vx-merge-both button:not([data-merge-to-old])'
    expect(w.element.querySelectorAll(old).length).toBe(2)

    await press(current, 0)
    expect([text('a'), text('b')]).toEqual(['a|x|b|y|c', 'a|x|b|2|c'])
    await press(old, 0)
    expect([text('a'), text('b')]).toEqual(['a|x|b|2|c', 'a|x|b|2|c'])
    expect(w.element.querySelectorAll(old).length).toBe(0)

    const v = w.vm as any
    v.undo()
    expect([text('a'), text('b')]).toEqual(['a|x|b|y|c', 'a|x|b|2|c'])
    v.undo()
    expect([text('a'), text('b')]).toEqual(['a|x|b|y|c', 'a|1|b|2|c'])
    v.redo()
    v.redo()
    expect([text('a'), text('b')]).toEqual(['a|x|b|2|c', 'a|x|b|2|c'])
    // only the current side is told: the old one is not sent
    expect(w.emitted('change')!.map((e) => e[0])).toEqual(['a\nx\nb\n2\nc', 'a\n1\nb\n2\nc', 'a\nx\nb\n2\nc'])
    w.unmount()
  })
})
