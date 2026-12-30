// vx-editor-compare: two versions of a text, each in its own editor — the
// changes, and a change taken to each side.
import {afterEach, describe, expect, it} from 'vitest'
import {mount} from '@vue/test-utils'
import {defineComponent, h, inject, nextTick, reactive, watch} from 'vue'
import {Editor} from '@tiptap/core'
import Document from '@tiptap/extension-document'
import Paragraph from '@tiptap/extension-paragraph'
import Text from '@tiptap/extension-text'
import {Bold} from '@tiptap/extension-bold'
import {UndoRedo} from '@tiptap/extensions'
import EditorCompare from '@/lib/compare/EditorCompare.vue'
import {diffKeys, pointsOf, spacers} from '@/lib/compare/diff'
import {CompareMarks, changesOf, compareSlotKey, tiptapSide} from '@/lib/compare/sides'
import {inToolbar} from '@/lib/TipTap/toolbar'
import VXMarkdownEditor from '@/lib/MarkdownEditor/VXMarkdownEditor.vue'
import '@/lib/__tests__/testutils'

const editors: Editor[] = []
afterEach(() => editors.splice(0).forEach((e) => e.destroy()))
const make = (content: string) => {
  const e = new Editor({element: document.body.appendChild(document.createElement('div')), content, extensions: [Document, Paragraph, Text, Bold, UndoRedo, CompareMarks]})
  editors.push(e)
  return e
}
const frame = () => new Promise((r) => setTimeout(r, 60))

describe('the differences', () => {
  it('by keys, and the spacers of their pairs', () => {
    expect(diffKeys(['a', 'b', 'c'], ['a', 'x', 'y', 'c'])).toEqual([{fromA: 1, toA: 2, fromB: 1, toB: 3}])
    expect(diffKeys(['a'], ['a'])).toEqual([])
    expect(pointsOf([{fromA: 1, toA: 2, fromB: 1, toB: 3}], 3, 4).map((p) => [p.a, p.b, p.gap])).toEqual(
      [[0, 0, false], [1, 1, false], [2, 3, true], [2, 3, false]])
    // b is 10 high, x and y 30: c waits 20 on the left
    const a = [0, 10, 20], b = [0, 10, 25, 40]
    const sp = spacers(pointsOf([{fromA: 1, toA: 2, fromB: 1, toB: 3}], 3, 4), (i) => a[i], (i) => b[i])
    expect([[...sp.a], [...sp.b]]).toEqual([[[2, {height: 20, gap: true}]], []])
  })

  it('of rich texts: their blocks, and the words of them', () => {
    const a = make('<p>same</p><p>one old word</p><p>x</p>'), b = make('<p>same</p><p>one <strong>new</strong> word</p>')
    const {chunks, marksA, marksB} = changesOf(tiptapSide(() => a), tiptapSide(() => b))
    expect(chunks).toEqual([{fromA: 1, toA: 3, fromB: 1, toB: 2}])
    const text = (e: Editor, [from, to]: [number, number]) => e.state.doc.textBetween(from, to)
    expect(text(a, marksA[0].words[0])).toBe('old')
    expect(text(b, marksB[0].words[0])).toBe('new')
  })
})

// an editor of a side
const boxes = (content: string) => defineComponent({
  setup() {
    const slot = inject(compareSlotKey)!
    const e = make(content)
    e.on('transaction', ({transaction}) => { if (transaction.docChanged) slot.changed() })
    slot.ready(tiptapSide(() => e))
    return () => h('span')
  }
})
const Old = boxes('<p>one</p><p>same</p>'), New = boxes('<p>1</p><p>same</p><p>last</p>')

describe('vx-editor-compare', () => {
  it('a side with nothing written, only read, says so', async () => {
    const Empty = boxes('<p></p>')
    const show = async (editable: boolean, a: any, b: any) => {
      const w = mount({render: () => h(EditorCompare, {editable}, {old: () => h(a), current: () => h(b)})} as any,
        {attachTo: document.body, global: {stubs: {VBtn: {template: '<button><slot/></button>'}, VIcon: true}}})
      await nextTick()
      await frame()
      const n = [...w.element.querySelectorAll('[data-diff-empty]')].map((e) => e.parentElement!.dataset.compareSide)
      w.unmount()
      return n
    }
    expect(await show(true, Empty, New)).toEqual(['old'])
    expect(await show(false, New, Empty)).toEqual(['new'])
    expect(await show(true, New, Empty)).toEqual([])
  })

  it('takes a change of a rich text to each side', async () => {
    const w = mount({
      components: {EditorCompare},
      render: () => h(EditorCompare, {editable: true}, {
        old: () => h(Old), current: () => h(New)
      })
    } as any, {attachTo: document.body, global: {stubs: {VBtn: {template: '<button><slot/></button>'}, VIcon: true}}})
    await nextTick()
    await frame()
    const [a, b] = editors
    expect(b.view.dom.querySelectorAll('.vx-compare-changed').length).toBe(2)
    const press = async (s: string) => {
      ;(w.element.querySelector(s) as HTMLElement).click()
      await frame()
    }
    expect(w.element.querySelectorAll('[data-compare-to-new]').length).toBe(2)
    await press('[data-compare-to-new]')
    expect(b.getHTML()).toBe('<p>one</p><p>same</p><p>last</p>')
    expect(w.element.querySelectorAll('[data-compare-to-new]').length).toBe(1)
    await press('[data-compare-to-old]')
    expect(a.getHTML()).toBe('<p>one</p><p>same</p><p>last</p>')
    expect(w.element.querySelectorAll('[data-compare-to-new]').length).toBe(0)
    await press('[data-compare-undo-old]')
    expect(a.getHTML()).toBe('<p>one</p><p>same</p>')
    // the marks are no change of the text
    expect(b.can().undo()).toBe(true)
    b.commands.undo()
    expect(b.getHTML()).toBe('<p>1</p><p>same</p><p>last</p>')
    expect(b.can().undo()).toBe(false)
    w.unmount()
  })

  it('small editors: the history of a bar that names it; compared with none', () => {
    expect(['base-kit', 'vxCompareMarks', 'bold', 'undoRedo', 'italic'].filter((n) => inToolbar(n, ['bold', 'history'])))
      .toEqual(['base-kit', 'vxCompareMarks', 'bold', 'undoRedo'])
    expect(inToolbar('undoRedo', ['bold'])).toBe(false)
    expect(inToolbar('undoRedo', [])).toBe(true)
    const e = new Editor({element: document.createElement('div'), content: '<p>a</p>', extensions: [Document, Paragraph, Text]})
    editors.push(e)
    const side = tiptapSide(() => e)
    e.commands.insertContent('b')
    expect(side.steps()).toBe(0)
    side.undo()
    expect(e.getText()).toContain('b')
  })

  it('of Markdown: each in its editor, by its lines', async () => {
    const box = {width: 0, height: 0, top: 0, left: 0, right: 0, bottom: 0}
    Range.prototype.getBoundingClientRect ??= () => box as any
    Range.prototype.getClientRects ??= () => [] as any
    let text = '# T\n\n2'
    const w = mount({
      render: () => h(EditorCompare, {editable: true}, {
        old: () => h(VXMarkdownEditor, {modelValue: '# T\n\n1\nend'}),
        current: () => h(VXMarkdownEditor, {modelValue: text, 'onUpdate:modelValue': (v: string) => (text = v)})
      })
    } as any, {attachTo: document.body, global: {stubs: {VBtn: true, VIcon: true, VDialog: true}}})
    await nextTick()
    await frame()
    expect(w.element.querySelectorAll('[data-compare-to-new]').length).toBe(1)
    ;(w.element.querySelector('[data-compare-to-new]') as HTMLElement).click()
    await frame()
    expect(text).toBe('# T\n\n1\nend')
    expect(w.element.querySelectorAll('[data-compare-to-new]').length).toBe(0)
    w.unmount()
  })

  it('its parts, by checkboxes: what is not checked is the old in what is kept', async () => {
    const Bound = defineComponent({
      props: ['modelValue'], emits: ['update:modelValue'],
      setup(p, {emit}) {
        const slot = inject(compareSlotKey)!
        const e = make(p.modelValue)
        e.on('update', () => emit('update:modelValue', e.getHTML()))
        e.on('transaction', ({transaction}) => { if (transaction.docChanged) slot.changed() })
        watch(() => p.modelValue, (v) => { if (v !== e.getHTML()) e.commands.setContent(v, {emitUpdate: true}) })
        slot.ready(tiptapSide(() => e, {textOf: (html) => html}))
        return () => h('span')
      }
    })
    const old = '<p>one</p><p>same</p>', value = '<p>1</p><p>same</p><p>last</p>'
    const edited = reactive<Record<string, any>>({k: '1'})
    const open = async () => {
      const w = mount({render: () => h(EditorCompare, {editable: true, edited, name: 'e', kept: 'k', old, value}, {
        old: () => h(Bound, {modelValue: old}),
        current: ({side}: any) => h(Bound, {modelValue: side.value, 'onUpdate:modelValue': (v: string) => (side.value = v)})
      })} as any, {attachTo: document.body, global: {stubs: {VBtn: true, VIcon: true}}})
      await nextTick()
      await frame()
      return w
    }
    let w = await open()
    const boxes = () => [...w.element.querySelectorAll('[data-compare-part]')] as HTMLInputElement[]
    const press = async (s: string, i = 0) => { (w.element.querySelectorAll(s)[i] as HTMLElement).click(); await frame() }
    expect(boxes().map((b) => b.checked)).toEqual([true, true])
    await press('[data-compare-part]')
    expect({...edited}).toEqual({e: '<p>one</p><p>same</p><p>last</p>'})
    expect(editors.at(-1)!.getHTML()).toBe(value)
    // another view and back: as it was left
    w.unmount()
    w = await open()
    expect(boxes().map((b) => b.checked)).toEqual([false, true])
    // written in, checked; the other stays
    editors.at(-1)!.commands.insertContentAt(1, 'x')
    await frame()
    expect(boxes().map((b) => b.checked)).toEqual([true, true])
    expect(edited.e).toBe('<p>x1</p><p>same</p><p>last</p>')
    await press('[data-compare-take-old]')
    expect([edited.e, boxes().length]).toEqual([old, 0])
    await press('[data-compare-take-new]')
    expect([{...edited}, boxes().length]).toEqual([{}, 2])
    // all of the revision again, with a part not checked
    await press('[data-compare-part]', 1)
    expect(edited.e).toBe('<p>1</p><p>same</p>')
    await press('[data-compare-take-new]')
    expect([{...edited}, boxes().every((b) => b.checked)]).toEqual([{}, true])
    w.unmount()
  })
})
