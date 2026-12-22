import {describe, expect, it} from 'vitest'
import {Editor} from '@tiptap/core'
import Document from '@tiptap/extension-document'
import Paragraph from '@tiptap/extension-paragraph'
import Text from '@tiptap/extension-text'
import {tiptapPlugins} from './index'
import {byNameOf, fieldText, filterGroups, type TipTapFieldGroup} from './fields'

// The fields (go-rvq/rvq#45): the node read from the HTML kept
// (span[data-field]) and written back, its text the label; a name not of
// the list kept; the menu's filter; inserted (the "{" typed out); the
// preview, the samples — the document unchanged.
const groups: TipTapFieldGroup[] = [
  {label: 'Página', fields: [{name: 'page.number', label: 'Nº da página', sample: '12'}, {name: 'page.total', label: 'Total de páginas', sample: '180'}]},
  {label: 'Documento', fields: [{name: 'doc.title', label: 'Título', hint: 'o título curto', sample: 'Fundamentos'}]}
]

const editorOf = (content: string) => {
  const [p] = tiptapPlugins(['fields'])
  const exts = p.extensions!({t: (k) => k, fields: groups})
  return {exts, editor: new Editor({extensions: [Document, Paragraph, Text, ...exts], content})}
}

describe('tiptap fields', () => {
  it('reads and writes the HTML kept, its text the label', () => {
    const {exts, editor} = editorOf('<p>Página <span data-field="page.number">x</span> de <span data-field="page.total"></span></p>')
    expect(exts.map((e) => e.name)).toEqual(['field', 'fields'])
    expect(editor.getHTML()).toBe('<p>Página <span data-field="page.number" class="tt-field">Nº da página</span> de ' +
      '<span data-field="page.total" class="tt-field">Total de páginas</span></p>')
    expect(editor.getText()).toBe('Página {page.number} de {page.total}')
  })
  it('keeps a name not of the list', () => {
    const {editor} = editorOf('<p><span data-field="sign.reviewer">Revisor</span></p>')
    expect(editor.getHTML()).toBe('<p><span data-field="sign.reviewer" class="tt-field">sign.reviewer</span></p>')
  })
  it('filters the groups by label, hint or name', () => {
    expect(filterGroups(groups, 'total').map((g) => g.fields.map((f) => f.name))).toEqual([['page.total']])
    expect(filterGroups(groups, 'CURTO')[0].fields[0].name).toBe('doc.title')
    expect(filterGroups(groups, 'nada')).toEqual([])
    expect(filterGroups(groups, '')).toBe(groups)
  })
  it('inserts a field, the "{" typed before it out', () => {
    const {editor} = editorOf('<p>Pág {</p>')
    editor.commands.setTextSelection(editor.state.doc.content.size - 1)
    editor.commands.insertField('page.number', true)
    expect(editor.getHTML()).toBe('<p>Pág <span data-field="page.number" class="tt-field">Nº da página</span></p>')
    editor.commands.insertField('doc.title')
    expect(editor.getText()).toBe('Pág {page.number}{doc.title}')
  })
  it('shows the samples in the preview, the document unchanged', () => {
    const {editor} = editorOf('<p><span data-field="page.number"></span></p>')
    const before = editor.getHTML()
    const s = (editor.storage as any).fields
    expect(fieldText('page.number', s)).toBe('Nº da página')
    editor.commands.setFieldsPreview(true)
    expect(fieldText('page.number', s)).toBe('12')
    expect(fieldText('nope', s)).toBe('nope')
    expect(editor.getHTML()).toBe(before)
  })
  it('takes another list of fields', () => {
    const {editor} = editorOf('<p><span data-field="x.y"></span></p>')
    editor.commands.setFields([{label: 'X', fields: [{name: 'x.y', label: 'Ípsilon'}]}])
    expect((editor.storage as any).fields.byName['x.y'].label).toBe('Ípsilon')
    expect(byNameOf(groups)['doc.title'].sample).toBe('Fundamentos')
  })
})
