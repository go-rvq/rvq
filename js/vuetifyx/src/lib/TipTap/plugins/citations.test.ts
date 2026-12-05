import {describe, expect, it} from 'vitest'
import {Editor} from '@tiptap/core'
import Document from '@tiptap/extension-document'
import Paragraph from '@tiptap/extension-paragraph'
import Text from '@tiptap/extension-text'
import {tiptapPlugins} from './index'
import {citationText} from './citations'

// The citations: Pandoc's text of one; the node read from the HTML kept
// (span[data-type=citation], its data-*) and written back the same; the
// editor's references in the storage of its button.
describe('tiptap citations', () => {
  it('writes a citation as Pandoc', () => {
    expect(citationText({key: 'silva2020'})).toBe('[@silva2020]')
    expect(citationText({key: 'silva2020', locator: 'p. 23', prefix: 'ver', suffix: 'grifo nosso'}))
      .toBe('[ver @silva2020, p. 23 grifo nosso]')
  })
  it('reads and writes the HTML kept', () => {
    const [p] = tiptapPlugins(['citations'])
    const refs = [{key: 'silva2020', title: 'História do Brasil'}]
    const exts = p.extensions!({t: (k) => k, citations: refs})
    expect(exts.map((e) => e.name)).toEqual(['citation', 'citations'])
    const html = '<p>Como diz <span data-type="citation" data-key="silva2020" data-locator="p. 23">x</span>.</p>'
    const editor = new Editor({extensions: [Document, Paragraph, Text, ...exts], content: html})
    expect(editor.getHTML()).toBe('<p>Como diz <span data-key="silva2020" data-locator="p. 23" data-type="citation" class="citation">[@silva2020, p. 23]</span>.</p>')
    expect((editor.storage as any).citations.items).toEqual(refs)
    editor.destroy()
  })
})
