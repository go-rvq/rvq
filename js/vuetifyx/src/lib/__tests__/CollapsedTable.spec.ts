// A table collapsed in the rich text editor (go-rvq/rvq#37): a card, no DOM
// of its cells — its title, size, formulas, the start of its header —; Open
// in the builder, Show here (never written), Do not collapse; whole in an
// editor not editable and annotating only; an item of the Structure.
import {afterEach, describe, expect, it} from 'vitest'
import {h, nextTick} from 'vue'
import {Editor} from '@tiptap/core'
import Document from '@tiptap/extension-document'
import Paragraph from '@tiptap/extension-paragraph'
import Text from '@tiptap/extension-text'
import {Table, TableCell, TableHeader, TableRow} from '@tiptap/extension-table'
import {TableBuilderButton} from '@/lib/TipTap/plugins/tables'
import {tableView} from '@/lib/TipTap/components/collapsedTable'
import StructurePanel from '@/lib/TipTap/components/StructurePanel.vue'
import {mountTemplate} from '@/lib/__tests__/testutils'

let editor: Editor | null = null
afterEach(() => editor?.destroy())

const words = () => ({table: 'Table', sheet: 'Sheet', rowsCols: '{rows} × {cols}', formulas: '{n} formulas', pinned: 'fixed',
  open: 'Open', show: 'Show here', uncollapse: 'Do not collapse'})

const html = '<p>a</p><table data-collapsed="" data-name="Vendas"><tbody><tr><th><p>valor</p></th><th><p>qtd</p></th></tr>' +
  '<tr><td><p>10</p></td><td data-formula="=A2*2"><p>20</p></td></tr></tbody></table><p>b</p>'

function make(opts: {editable?: boolean, whole?: boolean} = {}) {
  const opened: number[] = []
  const el = document.createElement('div')
  document.body.append(el)
  editor = new Editor({element: el, editable: opts.editable ?? true, content: html,
    extensions: [Document, Paragraph, Text, TableRow, TableHeader, TableCell, TableBuilderButton,
      Table.configure({resizable: true, View: tableView({whole: !!opts.whole, words, open: (_v, pos) => opened.push(pos)}) as any})]})
  return {el, opened}
}

describe('a table collapsed in the editor', () => {
  it('a card, no cells; open, show here (not written), do not collapse', async () => {
    const {el, opened} = make()
    const card = el.querySelector('[data-collapsed-table]') as HTMLElement
    expect(card).not.toBeNull()
    expect(el.querySelector('td, th')).toBeNull()
    expect(card.textContent).toContain('Sheet Vendas')
    expect(el.querySelector('[data-collapsed-summary]')!.textContent).toBe('2 × 2 · 1 formulas — valor, qtd')
    ;(el.querySelector('[data-collapsed-open]') as HTMLElement).click()
    expect(opened).toEqual([3])
    // show here: whole, the HTML as before
    ;(el.querySelector('[data-collapsed-show]') as HTMLElement).click()
    await nextTick()
    expect(el.querySelector('[data-collapsed-table]')).toBeNull()
    expect(el.querySelectorAll('td').length).toBe(2)
    expect(editor!.getHTML()).toContain('data-collapsed=""')
    expect(editor!.getHTML()).not.toContain('vxShown')
  })

  it('do not collapse: the attribute out', async () => {
    const {el} = make()
    ;(el.querySelector('[data-collapsed-uncollapse]') as HTMLElement).click()
    await nextTick()
    expect(el.querySelector('[data-collapsed-table]')).toBeNull()
    expect(editor!.getHTML()).not.toContain('data-collapsed')
  })

  it('whole in an editor only read, or annotating only (whole)', () => {
    const m = make({editable: false, whole: true})
    expect(m.el.querySelector('[data-collapsed-table]')).toBeNull()
    expect(m.el.querySelectorAll('td').length).toBe(2)
  })

  it('an item of the Structure', async () => {
    make()
    const w = mountTemplate({render: () => h(StructurePanel, {editor: editor as any})} as any, {})
    await nextTick()
    expect(w.find('[data-structure-table]').text()).toContain('Sheet Vendas')
  })
})
