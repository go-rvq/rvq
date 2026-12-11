import {describe, expect, it} from 'vitest'
import {Editor} from '@tiptap/core'
import Document from '@tiptap/extension-document'
import Paragraph from '@tiptap/extension-paragraph'
import Text from '@tiptap/extension-text'
import {Annotations, type Annotation, type AnnotationEvent} from './extension'
import {makeAnchor} from './anchor'

// A suggestion accepted: its change applied to the text by the editor —
// struck, deleted; an insertion, inserted; a replacement, replaced —, the
// application told; never by who may not resolve, nor in annotate only.
describe('annotation suggestions', () => {
  const make = (can: any = {resolve: true}, only = false) => {
    const events: AnnotationEvent[] = []
    const editor = new Editor({extensions: [Document, Paragraph, Text, Annotations.configure({
      config: {items: [], user: {id: 'u', name: 'U', color: ''}, can, only}, emit: (e) => events.push(e)
    })], content: '<p>O tema muito antigo.</p>'})
    const at = (s: string, point = false) => {
      const i = editor.state.doc.textContent.indexOf(s) + 1
      return makeAnchor(editor.state.doc, i, point ? i : i + s.length)
    }
    const items: Annotation[] = [
      {id: 's', kind: 'strike', status: 'open', anchor: at('muito '), author: {id: 'a', name: 'A', color: ''}},
      {id: 'i', kind: 'insert', status: 'open', suggestion: 'novo ', anchor: at('tema', true), author: {id: 'a', name: 'A', color: ''}},
      {id: 'r', kind: 'replace', status: 'open', suggestion: 'velho', anchor: at('antigo'), author: {id: 'a', name: 'A', color: ''}}
    ]
    editor.commands.setAnnotations({items, user: {id: 'u', name: 'U', color: ''}, can, only})
    return {editor, events}
  }

  it('applies each and tells', async () => {
    const {editor, events} = make()
    expect(editor.commands.acceptAnnotation('s')).toBe(true)
    expect(editor.commands.acceptAnnotation('i')).toBe(true)
    expect(editor.commands.acceptAnnotation('r')).toBe(true)
    expect(editor.state.doc.textContent).toBe('O novo tema velho.')
    await new Promise((r) => setTimeout(r, 10))
    expect(events.map((e) => e.action + ':' + e.id)).toEqual(['accept:s', 'accept:i', 'accept:r'])
    editor.destroy()
  })

  it('not by who may not resolve, nor in annotate only', async () => {
    for (const [can, only] of [[{}, false], [{resolve: true}, true]] as const) {
      const {editor, events} = make(can, only)
      expect(editor.commands.acceptAnnotation('s')).toBe(false)
      expect(editor.state.doc.textContent).toBe('O tema muito antigo.')
      await new Promise((r) => setTimeout(r, 10))
      expect(events).toEqual([])
      editor.destroy()
    }
  })
})
