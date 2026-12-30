// vx-editor-compare: two versions of a text, each in its own editor — the
// changes, and a change taken to each side.
import {afterEach, describe, expect, it} from 'vitest'
import {mount} from '@vue/test-utils'
import {defineComponent, h, inject, nextTick} from 'vue'
import {Editor} from '@tiptap/core'
import Document from '@tiptap/extension-document'
import Paragraph from '@tiptap/extension-paragraph'
import Text from '@tiptap/extension-text'
import {Bold} from '@tiptap/extension-bold'
import {UndoRedo} from '@tiptap/extensions'
import EditorCompare from '@/lib/compare/EditorCompare.vue'
import {diffKeys, pointsOf, spacers} from '@/lib/compare/diff'
import {CompareMarks, changesOf, compareSlotKey, tiptapSide} from '@/lib/compare/sides'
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
})
