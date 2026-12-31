// vx-field-edit: a field of a comparison edited by its own input.
import {describe, expect, it, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {h, nextTick, reactive} from 'vue'
import FieldEdit from '@/lib/compare/FieldEdit.vue'
import {filled, parseText, sameText, writeText} from '@/lib/compare/fieldText'
import '@/lib/__tests__/testutils'

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms))
const input = (get: (s: any) => any, set: (s: any, v: string) => void) => ({
  default: (s: any) => h('input', {value: get(s), onInput: (e: any) => set(s, e.target.value)})
})

describe('vx-field-edit', () => {
  it('a value and its text', () => {
    expect([parseText('', false), parseText('2', false), parseText('2', true), parseText('x', false)]).toEqual([null, 2, '2', 'x'])
    expect([writeText(null, false), writeText('a', false), writeText('a', true), writeText(true, false)]).toEqual(['', '"a"', 'a', 'true'])
    expect(sameText('{"a":1,"b":2}', '{\n"b":2, "a":1}', false)).toBe(true)
  })

  it('bound to a value: kept as text, and changed with it', async () => {
    const edited = reactive<Record<string, any>>({})
    const w = mount(FieldEdit, {props: {edited, name: 'k', value: '"b"', old: '"a"'}, slots: input((s) => s.field.value, (s, v) => { s.field.value = v })})
    await nextTick()
    expect(edited).toEqual({})
    await w.find('input').setValue('c')
    expect(edited.k).toBe('"c"')
    await w.find('[data-field-take]').trigger('click')
    expect(edited.k).toBe('"a"')
    expect((w.find('input').element as HTMLInputElement).value).toBe('a')
    expect(w.find('[data-field-take]').exists()).toBe(false)
  })

  it('a record with nothing is an empty one for its inputs, and nothing is written', async () => {
    const edited = reactive<Record<string, any>>({k: '1'})
    const w = mount(FieldEdit, {props: {edited, name: 'e', kept: 'k', value: '', old: '{"a":"x"}', shown: '{}', oldShown: '{"a":"x"}'},
      slots: input((s) => s.field.value.a ?? '', (s, v) => { s.field.value.a = v })})
    await nextTick()
    expect(edited).toEqual({k: '1'})
    // written in, it is chosen
    await w.find('input').setValue('y')
    expect(edited).toEqual({e: '{"a":"y"}'})
  })

  it('an old value of blanks says it is empty, not its JSON', () => {
    const w = mount(FieldEdit, {props: {name: 'e', value: '{"ID":"1"}', old: '{"ID":""}', oldEmpty: true}, slots: {default: () => h('i')}})
    expect(w.find('[data-diff-empty]').exists()).toBe(true)
    expect(w.text()).not.toContain('{')
  })

  it('what its input sent, dropped out of it: drawn again', async () => {
    const edited = reactive<Record<string, any>>({})
    const redraw = vi.fn()
    mount(FieldEdit, {props: {edited, name: 'e', value: 'b', old: 'a', text: true, pending: 'p', submit: () => {}, redraw},
      slots: input((s) => s.form.x ?? '', (s, v) => { s.form.x = v })})
    edited.p = '{"x":"1"}'
    await nextTick()
    delete edited.p
    await nextTick()
    expect(redraw).toHaveBeenCalledTimes(1)
    edited.e = 'a'
    await nextTick()
    expect(redraw).toHaveBeenCalledTimes(2)
  })

  it('what is not said shows its default, and is not written', async () => {
    const edited = reactive<Record<string, any>>({})
    const w = mount(FieldEdit, {props: {edited, name: 'k', value: '', old: 'false', shown: 'true', oldShown: 'false'},
      slots: input((s) => String(s.field.value), (s, v) => { s.field.value = v === 'true' })})
    await nextTick()
    const el = w.find('input').element as HTMLInputElement
    expect([el.value, edited]).toEqual(['true', {}])
    await w.find('[data-field-take]').trigger('click')
    await nextTick()
    expect([el.value, edited.k]).toEqual(['false', 'false'])
    delete edited.k
    await nextTick()
    expect([el.value, edited]).toEqual(['true', {}])
  })

  it('nothing on this side, no default: empty, not the old value', () => {
    const w = mount(FieldEdit, {props: {edited: reactive({}), name: 'k', value: '', old: '5', oldShown: '5'},
      slots: input((s) => String(s.field.value ?? ''), () => {})})
    expect((w.find('input').element as HTMLInputElement).value).toBe('')
    expect(w.find('[data-field-take]').exists()).toBe(true)
  })

  it('a record is filled for its inputs', () => {
    expect(filled({a: {x: 1}, l: [1]}, {a: {x: 0, y: 2}, l: [], n: {}})).toEqual({a: {x: 1, y: 2}, l: [1], n: {}})
    expect(filled(null, true)).toBe(true)
    expect(filled(false, true)).toBe(false)
  })

  it("of the server's: pending until its text comes", async () => {
    const edited = reactive<Record<string, any>>({})
    const states: any[] = []
    const redraw = vi.fn()
    const w = mount(FieldEdit, {props: {edited, name: 'k', pending: 'p', value: 'b', old: 'a', text: true, redraw, submit: (s: any) => states.push(s)},
      slots: input((s) => s.form.X, (s, v) => { s.form.X = v })})
    await wait(80)
    expect(edited).toEqual({})
    await w.find('input').setValue('c')
    expect(edited.p).toBe('{"X":"c"}')
    await wait(400)
    await w.find('input').setValue('d')
    // the answer of what is no longer there
    states[0].done('C')
    expect(edited).toEqual({p: '{"X":"d"}'})
    await wait(400)
    states[1].done('D')
    await nextTick()
    expect(edited).toEqual({k: 'D'})
    expect(redraw).not.toHaveBeenCalled()
    edited.k = 'other'
    await nextTick()
    expect(redraw).toHaveBeenCalledTimes(1)
  })

  it('shown again as it was before it was edited: asked for as it is now, once', async () => {
    const redraw = vi.fn()
    const edited = reactive<Record<string, any>>({e: 'c'})
    const open = (value: string) => mount(FieldEdit, {props: {edited, name: 'e', value, old: 'a', text: true, pending: 'p', submit: () => {}, redraw}})
    open('b').unmount()
    expect(redraw).toHaveBeenCalledTimes(1)
    // what is drawn of it now, whatever it says
    open('b').unmount()
    expect(redraw).toHaveBeenCalledTimes(1)
    // its tab hidden and shown again
    open('b').unmount()
    expect(redraw).toHaveBeenCalledTimes(2)
    open('c').unmount()
    open('b').unmount()
    expect(redraw).toHaveBeenCalledTimes(3)
    await nextTick()
  })
})
