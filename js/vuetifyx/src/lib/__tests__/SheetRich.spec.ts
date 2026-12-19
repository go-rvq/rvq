// A Sheet in the rich text editor (go-rvq/rvq#37): its formulas
// (data-formula on the cells) and its options (data-* on the table) kept by
// the editor's table, read and written the same.
import {afterEach, describe, expect, it} from 'vitest'
import {Editor} from '@tiptap/core'
import Document from '@tiptap/extension-document'
import Paragraph from '@tiptap/extension-paragraph'
import Text from '@tiptap/extension-text'
import {Table, TableCell, TableHeader, TableRow} from '@tiptap/extension-table'
import {TableBuilderButton} from '@/lib/TipTap/plugins/tables'

let editor: Editor | null = null
afterEach(() => editor?.destroy())

describe('a Sheet in the rich text editor', () => {
  it('keeps its formulas and its options', () => {
    const html = '<table data-formulas="gad" data-name="Vendas" data-pinned=""><tbody><tr><th>v</th></tr>' +
      '<tr><td data-formula="=sum(col(&quot;v&quot;))">10</td></tr></tbody></table>'
    editor = new Editor({element: document.createElement('div'),
      extensions: [Document, Paragraph, Text, Table, TableRow, TableHeader, TableCell, TableBuilderButton], content: html})
    const out = editor.getHTML()
    expect(out).toContain('data-formulas="gad"')
    expect(out).toContain('data-name="Vendas"')
    expect(out).toContain('data-pinned=""')
    expect(out).toContain('data-formula="=sum(col(&quot;v&quot;))"')
    expect(out).toContain('<p>10</p>')
  })
})
