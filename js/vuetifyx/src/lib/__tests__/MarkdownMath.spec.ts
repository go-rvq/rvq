// The formula panel of the Markdown editor (go-rvq/rvq#51): Σ opens the
// formula under the cursor, or a new one of what is chosen; its place kept
// while the text changes; one step of the history.
import {describe, expect, it, vi} from 'vitest'
import {BlockPanel, MarkdownEditor} from '@rvq/mdkit'
import {createRequire} from 'node:module'
import {realpathSync} from 'node:fs'

// EasyMDE's CodeMirror (5): its document alone, no page
const mdkit = createRequire(realpathSync('../mdkit/package.json'))
const CodeMirror = createRequire(realpathSync(mdkit.resolve('easymde')))('codemirror')

// the | is the cursor; two, what is chosen
function editor(marked: string, open = 'openMath') {
  const [a, b] = [marked.indexOf('|'), marked.lastIndexOf('|')]
  const cm: any = new CodeMirror.Doc(marked.split('|').join(''))
  cm.focus = vi.fn()
  cm.setSelection(cm.posFromIndex(a), cm.posFromIndex(b === a ? a : b - 1))
  const c: any = {mde: {codemirror: cm}, blockWords: {formula: 'Fórmula'}, win: vi.fn()}
  for (const m of ['openMath', 'openDiagram', 'openBlock']) c[m] = (MarkdownEditor as any).methods[m].bind(c)
  c[open]()
  const [ref, kind, value, done] = c.win.mock.calls[0]
  return {c, cm, ref, kind, value, done}
}

describe('the formula panel of the Markdown editor', () => {
  it('a new one, where the cursor is; the cursor after it', () => {
    const {cm, ref, kind, value, done} = editor('a | b')
    expect([ref, kind]).toEqual(['blocks', 'math'])
    expect(value).toEqual({text: '', block: false})
    done({text: 'x^2', block: false})
    expect(cm.getValue()).toBe('a $x^2$ b')
    expect(cm.getCursor()).toMatchObject({line: 0, ch: 7})
    expect(cm.focus).toHaveBeenCalled()
  })

  it('what is chosen in it, on a line of its own when of more than one', () => {
    const one = editor('a |x + 1| b')
    expect(one.value).toEqual({text: 'x + 1', block: false})
    one.done({text: 'x + 1', block: false})
    expect(one.cm.getValue()).toBe('a $x + 1$ b')
    expect(editor('|x\n+ 1|').value).toEqual({text: 'x\n+ 1', block: true})
  })

  it('the one under the cursor: changed, its way kept; another kind; out', () => {
    const at = 'a $`x|`$ b'
    const e = editor(at)
    expect(e.value).toEqual({text: 'x', block: false, there: true})
    e.done({text: 'y', block: false})
    expect(e.cm.getValue()).toBe('a $`y`$ b')
    e.cm.undo()
    expect(e.cm.getValue()).toBe('a $`x`$ b')
    const own = editor(at)
    own.done({text: 'y', block: true})
    expect(own.cm.getValue()).toBe('a \n\n$$\ny\n$$\n\n b')
    const out = editor(at)
    out.done(null)
    expect(out.cm.getValue()).toBe('a  b')
  })

  it('the text changed meanwhile: its place followed; out of it, a new one', () => {
    const e = editor('a $x|$ b')
    e.cm.replaceRange('before\n\n', {line: 0, ch: 0})
    e.done({text: 'y', block: false})
    expect(e.cm.getValue()).toBe('before\n\na $y$ b')
    const gone = editor('a $x|$ b')
    gone.cm.replaceRange('', {line: 0, ch: 2}, {line: 0, ch: 5})
    gone.done({text: 'y', block: false})
    expect(gone.cm.getValue()).toBe('a $y$ b')
    const anew = editor('a $x|$ b')
    anew.cm.setValue('c')
    anew.done({text: 'y', block: false})
    expect(anew.cm.getValue()).toBe('$y$c')
  })

  it('cancelled: the text as it was, no mark kept once opened again', () => {
    const {c, cm} = editor('a $x|$ b')
    c.openMath()
    expect(cm.getValue()).toBe('a $x$ b')
    expect(cm.getAllMarks().length).toBe(1)
  })

  it('in a panel of the host', () => {
    const c: any = {blockWords: {formula: 'Fórmula'}, words: {}, preview: ''}
    const t = (MarkdownEditor as any).methods.toolOf.call(c, 'blocks')
    expect([t.id, t.label, t.component]).toEqual(['md-formula', 'Fórmula', BlockPanel])
    const d = (MarkdownEditor as any).methods.toolOf.call({...c, blockWords: {diagram: 'Diagrama'}}, 'blocks', 'diagram')
    expect([d.id, d.label, d.component]).toEqual(['md-diagram', 'Diagrama', BlockPanel])
  })

  it('a diagram: new, of what is chosen; the one under the cursor changed, out', () => {
    const one = editor('a\n\n|', 'openDiagram')
    expect([one.ref, one.kind, one.value]).toEqual(['blocks', 'diagram', {text: '', block: false}])
    one.done({text: 'pie', block: false})
    expect(one.cm.getValue()).toBe('a\n\n```mermaid\npie\n```\n')
    expect(editor('|graph TD\n  A|', 'openDiagram').value.text).toBe('graph TD\n  A')
    const at = '```mermaid\np|ie\n```\n\nb'
    const e = editor(at, 'openDiagram')
    expect(e.value).toEqual({text: 'pie', block: true, there: true})
    e.cm.replaceRange('before\n\n', {line: 0, ch: 0})
    e.done({text: 'gantt', block: true})
    expect(e.cm.getValue()).toBe('before\n\n```mermaid\ngantt\n```\n\nb')
    const out = editor(at, 'openDiagram')
    out.done(null)
    expect(out.cm.getValue()).toBe('b')
  })
})
