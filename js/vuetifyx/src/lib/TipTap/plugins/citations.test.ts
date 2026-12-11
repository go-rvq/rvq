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

// A citation as a link of the content (go-rvq/rvq#31): typed or pasted as
// text of a key known (or of a prefix) it becomes a citation; drawn with
// its name, asked of the application, unavailable in red; its HTML kept as
// before.
import {parseCitation, citationLabel} from './citations'
describe('tiptap citations, named', () => {
  it('reads a citation as text', () => {
    expect(parseCitation('ver @pub:abc/sec:x#ff, p. 3')).toMatchObject({key: 'pub:abc/sec:x#ff', prefix: 'ver', locator: 'p. 3', suffix: ''})
    expect(parseCitation('@silva2020, grifo nosso')).toMatchObject({key: 'silva2020', locator: '', suffix: 'grifo nosso'})
    expect(parseCitation('@a; @b')).toBeNull()
    expect(parseCitation('sem chave')).toBeNull()
    expect(citationLabel({key: 'k', locator: 'p. 3', prefix: 'ver'}, {title: 'Livro'})).toBe('ver Livro, p. 3')
    expect(citationLabel({key: 'k'})).toBe('[@k]')
  })

  it('asks the names, draws them, the HTML kept', async () => {
    const [p] = tiptapPlugins(['citations'])
    const asked: string[][] = []
    const exts = p.extensions!({t: (k) => k, citations: [{key: 'silva2020', title: 'História'}], citationPrefixes: ['pub:', 'sec:'],
      emit: (name, keys) => { if (name === 'citations') asked.push(keys) }})
    const html = '<p>A <span data-type="citation" data-key="pub:x" data-locator="p. 3">x</span> e ' +
      '<span data-type="citation" data-key="sec:y" data-intext="1">y</span>.</p>'
    const editor = new Editor({extensions: [Document, Paragraph, Text, ...exts], content: html})
    await new Promise((r) => setTimeout(r, 200))
    expect(asked).toEqual([['pub:x', 'sec:y']])
    expect(editor.view.dom.textContent).toBe('A [@pub:x, p. 3] e @sec:y.')
    editor.commands.setCitationTitles({'pub:x': {title: '📖 Livro › Cap. 1'}, 'sec:y': {title: '??', state: 'unavailable', hint: 'nenhuma'}})
    expect(editor.view.dom.textContent).toBe('A 📖 Livro › Cap. 1, p. 3 e ⚠ ??.')
    const bad = editor.view.dom.querySelector('.vx-citation--unavailable') as HTMLElement
    expect(bad.title).toBe('nenhuma')
    // the HTML kept: the code, as before
    expect(editor.getHTML()).toContain('data-key="sec:y" data-intext="1" data-type="citation" class="citation">@sec:y</span>')
    editor.destroy()
  })

  it('turns text into citations: typed, pasted; not of unknown keys', () => {
    const [p] = tiptapPlugins(['citations'])
    const exts = p.extensions!({t: (k) => k, citations: [{key: 'silva2020', title: 'H'}], citationPrefixes: ['sec:']})
    const editor = new Editor({extensions: [Document, Paragraph, Text, ...exts], content: '<p></p>'})
    const type = (s: string) => {
      for (const ch of s) {
        const {from, to} = editor.state.selection
        const handled = editor.view.someProp('handleTextInput', (f: any) => f(editor.view, from, to, ch))
        if (!handled) editor.view.dispatch(editor.state.tr.insertText(ch, from, to))
      }
    }
    type('Ver [@silva2020, p. 2] e @sec:raizes ok [@outro]')
    const keys: string[] = []
    editor.state.doc.descendants((n) => { if (n.type.name === 'citation') keys.push(n.attrs.key + (n.attrs.intext ? ':in' : '')) })
    expect(keys).toEqual(['silva2020', 'sec:raizes:in'])
    expect(editor.getText()).toContain('[@outro]')
    editor.destroy()
  })
})

// The old texts: their citations written as text of keys known (or of a
// prefix) become citations once the editor is made; the others stay.
import {convertCitations} from './citations'
describe('tiptap citations, the old texts', () => {
  it('converts the citations written as text', async () => {
    const [p] = tiptapPlugins(['citations'])
    const exts = p.extensions!({t: (k) => k, citations: [{key: 'silva2020', title: 'H'}], citationPrefixes: ['pub:', 'sec:']})
    const html = '<p>Obra [ver @silva2020, p. 2] e [@pub:abc/sec:x#ff] e @sec:raizes, mas [@outro] e email@sec:no.</p>'
    const editor = new Editor({extensions: [Document, Paragraph, Text, ...exts], content: html})
    await new Promise((r) => setTimeout(r, 20))
    const keys: string[] = []
    editor.state.doc.descendants((n) => { if (n.type.name === 'citation') keys.push(n.attrs.key + (n.attrs.intext ? ':in' : '') + (n.attrs.locator ? '|' + n.attrs.locator : '')) })
    expect(keys).toEqual(['silva2020|p. 2', 'pub:abc/sec:x#ff', 'sec:raizes:in'])
    expect(editor.getText()).toContain('[@outro]')
    expect(editor.getText()).toContain('email@sec:no')
    expect(convertCitations(editor)).toBe(0)
    editor.destroy()
  })
})
