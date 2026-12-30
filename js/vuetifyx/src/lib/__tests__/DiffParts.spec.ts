// The checkboxes of a comparison: of a change, of a file, of the files that go
// together; and the buttons of the whole text.
import {beforeEach, describe, expect, it} from 'vitest'
import {mount} from '@vue/test-utils'
import {h, nextTick, reactive} from 'vue'
import {DiffMergeView, choose, chosen, draftOf, setDraft, take} from '@gad-lang/git-vuetify/diff'

Range.prototype.getClientRects ??= () => [] as unknown as DOMRectList
const frame = () => new Promise((r) => setTimeout(r, 60))
beforeEach(() => { document.body.innerHTML = '' })

async function open(old: string, current: string, draft?: any) {
  const w = mount(DiffMergeView, {attachTo: document.body, props: {old, current, draft, editable: true, both: true, parts: true} as any})
  await nextTick()
  await frame()
  const boxes = () => [...w.element.querySelectorAll('[data-merge-part]')] as HTMLInputElement[]
  const check = async (i: number, on: boolean) => {
    boxes()[i].checked = on
    boxes()[i].dispatchEvent(new Event('change'))
    await frame()
  }
  const last = (e = 'change') => w.emitted(e)!.at(-1)![0] as any
  return {w, boxes, check, last, v: w.vm as any}
}

describe('DiffMergeView, its parts', () => {
  it('what is not checked is the old, and is still shown', async () => {
    const {w, boxes, check, last} = await open('a\nx\nfirst line\nsecond line\nthird line\ny\nc one\nd two\ne three\nf four', 'a\n1\n2\nfirst line\nsecond line\nthird line\nc one\nd two\ne three\nf four\nz')
    expect(boxes().map((b) => b.checked)).toEqual([true, true, true])
    await check(0, false)
    expect(last()).toBe('a\nx\nfirst line\nsecond line\nthird line\nc one\nd two\ne three\nf four\nz')
    expect(last('draft')).toMatchObject({full: 'a\n1\n2\nfirst line\nsecond line\nthird line\nc one\nd two\ne three\nf four\nz', none: false})
    expect(w.element.querySelectorAll('.vx-merge-off').length).toBe(2)
    await check(1, false)
    await check(2, false)
    expect(last()).toBe('a\nx\nfirst line\nsecond line\nthird line\ny\nc one\nd two\ne three\nf four')
    expect(last('draft').none).toBe(true)
    await check(0, true)
    await check(1, true)
    await check(2, true)
    expect(last()).toBe('a\n1\n2\nfirst line\nsecond line\nthird line\nc one\nd two\ne three\nf four\nz')
    expect(last('draft')).toBeUndefined()
    w.unmount()
  })

  it('none checked is the old, whatever the sides', async () => {
    for (const [a, b] of [['', 'x'], ['x', ''], ['x\ny', 'x'], ['x', 'x\ny'], ['a\n', 'a'], ['a', 'a\n'], ['x\nb', 'b'], ['b', 'x\nb'], ['a\n\nb', 'a\nb'], ['1', '2']]) {
      const {w, boxes, check, last} = await open(a, b)
      for (let i = 0; i < boxes().length; i++) await check(i, false)
      expect([a, b, last()]).toEqual([a, b, a])
      w.unmount()
    }
  })

  it('shown again as it was left; the whole of each side, undone', async () => {
    const one = await open('a\nx\nb\ny', 'a\n1\nb\n2')
    await one.check(1, false)
    const draft = one.last('draft')
    one.w.unmount()
    const {w, boxes, last, v} = await open('a\nx\nb\ny', 'a\n1\nb\ny', draft)
    expect(boxes().map((b) => b.checked)).toEqual([true, false])
    v.replace('a\nx\nb\ny')
    await frame()
    expect([last(), boxes().length]).toEqual(['a\nx\nb\ny', 0])
    v.undo()
    await frame()
    expect([last(), boxes().length]).toEqual(['a\n1\nb\n2', 2])
    w.unmount()
  })
})

describe('what is chosen', () => {
  const f = {old: 'o', new: 'n', editKey: 'e', keepKey: 'k', pendingKey: 'p'}
  it('a file, its parts, each side whole', () => {
    const e = reactive<Record<string, any>>({})
    expect(chosen(e, f)).toBe('on')
    choose(e, f, false)
    expect([chosen(e, f), {...e}]).toEqual(['off', {k: '1'}])
    choose(e, f, true)
    expect([chosen(e, f), {...e}]).toEqual(['on', {}])
    e.p = '{}'
    take(e, f, true)
    expect([chosen(e, f), {...e}]).toEqual(['off', {e: 'o'}])
    choose(e, f, true)
    expect({...e}).toEqual({})
    // some of its parts
    setDraft(e, 'e', 'text', {full: 'typed', off: ['1'], none: false, saved: 's'}, 'o', 'n')
    expect(draftOf(e, 'e', 'text', 'o', 'n')).toBeUndefined()
    e.e = 's'
    expect(chosen(e, f)).toBe('part')
    // (of another file with the same name, none)
    expect(draftOf(e, 'e', 'text', 'o', 'other')).toBeUndefined()
    choose(e, f, true)
    expect([chosen(e, f), {...e}]).toEqual(['on', {e: 'typed'}])
  })
  it('one with no text to edit', () => {
    const e = reactive<Record<string, any>>({}), whole = {old: 'o', new: 'n', keepKey: 'k'}
    take(e, whole, true)
    expect([chosen(e, whole), {...e}]).toEqual(['off', {k: '1'}])
    take(e, whole, false)
    expect({...e}).toEqual({})
  })
})
