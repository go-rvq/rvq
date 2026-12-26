// bun test (site/components): the table of the table builder.
import { expect, test } from 'bun:test'
import * as T from './table-model.js'

const filled = () => {
  const t = T.create(3, 3)
  t.cells = [['A', 'B', 'C'], ['1', '2', '3'], ['4', '5', '6']]
  return t
}

test('GFM: a header, no merge; its alignment, pipes escaped', () => {
  const t = filled()
  t.aligns = ['', 'center', 'right']
  t.cells[1][0] = 'a|b'
  expect(T.toMarkdown(t)).toBe('| A | B | C |\n| --- | :-: | --: |\n| a\\|b | 2 | 3 |\n| 4 | 5 | 6 |')
  const back = T.fromMarkdown(T.toMarkdown(t).split('\n'))
  expect(back.cells).toEqual(t.cells)
  expect(back.aligns).toEqual(t.aligns)
})

test('merged cells: HTML, read back the same', () => {
  const t = filled()
  expect(T.merge(t, 0, 0, 0, 1)).toBe(true)
  expect(t.cells[0][0]).toBe('A B')
  expect(T.merge(t, 1, 2, 2, 2)).toBe(true)
  const html = T.toMarkdown(t)
  expect(html).toContain('<th colspan="2">A B</th>')
  expect(html).toContain('<td rowspan="2">3 6</td>')
  expect(html).not.toContain('<td>6</td>')
  const back = T.fromHTML(html)
  expect(back.merges).toEqual(t.merges)
  expect(back.cells).toEqual(t.cells)
  expect(back.header).toBe(true)
})

test('no header: HTML; each cell its Markdown, read back the same', () => {
  const t = filled()
  t.header = false
  t.cells[0][0] = '**x** & `a<b`'
  t.cells[0][1] = ''
  const html = T.toMarkdown(t)
  expect(html).not.toContain('<thead>')
  expect(html).toContain('<td>\n\n**x** & `a<b`\n\n</td>')
  expect(html).toContain('<td>4</td>')
  expect(html).toContain('<td></td>')
  expect(T.fromHTML(html).cells).toEqual(t.cells)
})

test('GFM: the lines of a cell by <br>, read back', () => {
  const t = filled()
  t.cells[1][1] = '**one**\ntwo'
  expect(T.toMarkdown(t)).toContain('| **one**<br>two |')
  expect(T.fromMarkdown(T.toMarkdown(t).split('\n')).cells[1][1]).toBe('**one**\ntwo')
})

test('the HTML of another: its tags made Markdown', () => {
  const t = T.fromHTML('<table><tr><td><strong>B</strong> <em>i</em> <code>c</code> <a href="https://e.com">l</a><br>x &amp; y</td></tr></table>')
  expect(t.cells[0][0]).toBe('**B** _i_ `c` [l](https://e.com)\nx & y')
})

test('a selection grows to the merges it touches', () => {
  const t = filled()
  T.merge(t, 0, 1, 1, 2)
  expect(T.span(t, 0, 0, 0, 1)).toEqual({ r1: 0, c1: 0, r2: 1, c2: 2 })
  // a merge within a merge: one
  T.merge(t, 0, 0, 2, 2)
  expect(t.merges).toEqual([{ r: 0, c: 0, rs: 3, cs: 3 }])
  expect(T.unmerge(t, 1, 1)).toBe(true)
  expect(t.merges).toEqual([])
})

test('rows and columns in and out; the merges follow', () => {
  const t = filled()
  T.merge(t, 0, 0, 1, 0)
  T.insertRow(t, 1) // within the merge: it grows
  expect(t.merges[0]).toEqual({ r: 0, c: 0, rs: 3, cs: 1 })
  T.insertRow(t, 0) // above: it moves
  expect(t.merges[0]).toEqual({ r: 1, c: 0, rs: 3, cs: 1 })
  expect(t.rows).toBe(5)
  T.removeRow(t, 1) // its first row: its text goes down
  expect(t.merges[0]).toEqual({ r: 1, c: 0, rs: 2, cs: 1 })
  expect(t.cells[1][0]).toBe('A 1')
  T.removeRow(t, 1)
  expect(t.merges).toEqual([]) // one cell: no merge
  T.insertCol(t, 1)
  expect(t.cols).toBe(4)
  expect(t.aligns.length).toBe(4)
  T.removeCol(t, 1)
  expect(t.cells[1]).toEqual(['A 1', '2', '3'])
  const one = T.create(1, 1)
  T.removeRow(one, 0)
  T.removeCol(one, 0)
  expect([one.rows, one.cols]).toEqual([1, 1])
})

test('the table under the cursor', () => {
  const lines = ['text', '| A | B |', '| --- | --- |', '| 1 | 2 |', '', '<table>', '<tr><td colspan="2">x</td></tr>', '</table>', 'after']
  const g = T.tableAt(lines, 3)
  expect([g.from, g.to, g.table.cells[1][1]]).toEqual([1, 3, '2'])
  const h = T.tableAt(lines, 6)
  expect([h.from, h.to, h.table.merges.length]).toEqual([5, 7, 1])
  expect(T.tableAt(lines, 0)).toBe(null)
  expect(T.tableAt(lines, 8)).toBe(null)
})

test('the widths of the columns: HTML (col width), read back; with a column in and out', () => {
  const t = filled()
  t.widths = ['120', '', '']
  let html = T.toMarkdown(t)
  expect(html.startsWith('<table>\n<colgroup><col width="120"><col><col></colgroup>')).toBe(true)
  expect(T.fromHTML(html).widths).toEqual(['120', '', ''])
  t.widths = ['50%', '25%', '25%']
  html = T.toMarkdown(t)
  expect(html.startsWith('<table width="100%">')).toBe(true)
  expect(T.fromHTML(html).widths).toEqual(['50%', '25%', '25%'])
  T.insertCol(t, 1)
  expect(t.widths).toEqual(['50%', '', '25%', '25%'])
  T.removeCol(t, 0)
  expect(t.widths).toEqual(['', '25%', '25%'])
  // no width: GFM again
  t.widths = ['', '', '']
  expect(T.toMarkdown(t).startsWith('|')).toBe(true)
  // a table of before: its widths
  expect(T.normalize({ rows: 1, cols: 2, cells: [['a', 'b']], merges: [], header: true, aligns: [''] }).widths).toEqual(['', ''])
})

test('the rich text editor\'s table: from its HTML (colwidth), to it', () => {
  const html = '<table style="min-width: 100px"><colgroup><col style="width: 150px"><col style="min-width: 25px"></colgroup><tbody>' +
    '<tr><th colspan="1" rowspan="1" colwidth="150"><p>A <strong>b</strong></p></th><th colspan="1" rowspan="1"><p>B</p></th></tr>' +
    '<tr><td colspan="2" rowspan="1"><p>x</p></td></tr></tbody></table>'
  const t = T.fromHTML(html)
  expect(t.cells).toEqual([['A **b**', 'B'], ['x', '']])
  expect(t.header).toBe(true)
  expect(t.merges).toEqual([{ r: 1, c: 0, rs: 1, cs: 2 }])
  expect(t.widths).toEqual(['150', ''])
  t.aligns[1] = 'center'
  // a part of the table: no width (fluid); pixels, its colwidth
  t.widths = ['50%', '']
  const bold = (s) => s.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
  expect(T.toRichHTML(t, bold)).toBe('<table><tbody><tr><th colspan="1" rowspan="1"><p>A <strong>b</strong></p></th>' +
    '<th colspan="1" rowspan="1" align="center"><p>B</p></th></tr>' +
    '<tr><td colspan="2" rowspan="1"><p>x</p></td></tr></tbody></table>')
  t.widths = ['300', '']
  expect(T.toRichHTML(t, bold)).toContain('<td colspan="2" rowspan="1" colwidth="300,0">')
})

test('fluid, or not and placed: its class; GFM only fluid', () => {
  const t = filled()
  expect(t.fluid).toBe(true)
  expect(T.toMarkdown(t).startsWith('|')).toBe(true)
  t.fluid = false
  t.position = 'center'
  const html = T.toMarkdown(t)
  expect(html.startsWith('<table class="mdkit-fit mdkit-center">')).toBe(true)
  const back = T.fromHTML(html)
  expect([back.fluid, back.position]).toEqual([false, 'center'])
  expect(T.toRichHTML(t, (s) => s).startsWith('<table class="mdkit-fit mdkit-center"><tbody>')).toBe(true)
  expect(T.fromHTML('<table><tr><td>a</td></tr></table>').fluid).toBe(true)
  expect(T.normalize({ rows: 1, cols: 1, cells: [['a']], merges: [], header: true, aligns: [''] }).fluid).toBe(true)
})

test('a cell placed on its own: across and up and down, HTML, read back', () => {
  const t = T.create(2, 2)
  t.cells = [['A', 'B'], ['x', 'y']]
  t.aligns[1] = 'right'
  expect(T.gfm(t)).toBe(true)
  t.halign[1][1] = 'center'
  t.valign[1][0] = 'bottom'
  expect(T.gfm(t)).toBe(false)
  const html = T.toMarkdown(t)
  expect(html).toContain('<th align="right">B</th>')
  expect(html).toContain('<td valign="bottom">x</td>')
  expect(html).toContain('<td align="center">y</td>')
  const back = T.fromHTML(html)
  expect(back.aligns).toEqual(['', ''])
  expect(back.halign).toEqual([['', 'right'], ['', 'center']])
  expect(back.valign).toEqual([['', ''], ['bottom', '']])
  // the rich text editor's: on the cell
  expect(T.toRichHTML(t, (s) => s)).toContain('<td colspan="1" rowspan="1" valign="bottom"><p>x</p></td>')
  // a style (another editor's) read as well
  const st = T.fromHTML('<table><tr><td style="text-align: center; vertical-align: middle">a</td><td>b</td></tr></table>')
  expect(st.aligns[0]).toBe('center') // all of its column's: the column's
  expect(st.valign[0][0]).toBe('middle')
  // rows and columns put in and taken out keep the grids as the cells
  T.insertRow(back, 1)
  T.insertCol(back, 0)
  expect(back.valign[2]).toEqual(['', 'bottom', ''])
  T.removeCol(back, 0)
  T.removeRow(back, 1)
  expect(back.valign).toEqual([['', ''], ['bottom', '']])
  // merged: the first cell's kept
  T.merge(back, 1, 0, 1, 1)
  expect(back.halign[1]).toEqual(['', ''])
  expect(back.valign[1]).toEqual(['bottom', ''])
})

test('CSV: its separator detected or chosen, quotes, line breaks', () => {
  expect(T.detectSeparator('a;b;c\n1;2;3')).toBe(';')
  expect(T.detectSeparator('a\tb\n1\t2')).toBe('\t')
  expect(T.detectSeparator('a,b\n"1,5",2')).toBe(',')
  expect(T.detectSeparator('a|b|c\n1|2|3')).toBe('|')
  expect(T.parseCSV('a,"b, c","d ""e"""\n1,"two\nlines",3\n\n')).toEqual([['a', 'b, c', 'd "e"'], ['1', 'two\nlines', '3']])
  expect(T.parseCSV('a;b,c\n1;2', ';')).toEqual([['a', 'b,c'], ['1', '2']])
  expect(T.parseCSV('a::b\n1::2', '::')).toEqual([['a', 'b'], ['1', '2']])
})

test('clipboard: a spreadsheet\'s HTML (Excel) or its text; pasted from a cell, the table grown', () => {
  const excel = '<html><body><!--StartFragment--><table><col width=64><tr height=20><td class=xl65 height=20>Nome</td><td>Valor&nbsp;1</td></tr>' +
    '<tr><td>a</td><td align=right>10</td></tr></table><!--EndFragment--></body></html>'
  const x = T.fromClipboard(excel, 'Nome\tValor 1\na\t10')
  expect(x.cells).toEqual([['Nome', 'Valor 1'], ['a', '10']])
  expect(x.halign[1][1]).toBe('right')
  const csv = T.fromClipboard('', 'x;y;z\n1;2;3')
  expect(csv.rows).toBe(2)
  expect(csv.cols).toBe(3)
  const t = T.create(2, 2)
  t.cells[0][0] = 'keep'
  T.merge(t, 1, 0, 1, 1)
  T.paste(t, csv, 1, 1)
  expect(t.rows).toBe(3)
  expect(t.cols).toBe(4)
  expect(t.cells[0][0]).toBe('keep')
  expect(t.cells[1].slice(1)).toEqual(['x', 'y', 'z'])
  expect(t.cells[2].slice(1)).toEqual(['1', '2', '3'])
  expect(t.merges).toEqual([])
  expect(t.halign.length).toBe(3)
  expect(t.widths.length).toBe(4)
})

// The formulas (go-rvq/rvq#37): a cell of = is one, its value apart; in GFM
// <!--=formula-->value and the options in a comment before the table; in
// HTML and in the rich text editor's, data-formula and the table's data-*.
const withFormulas = () => {
  const t = T.create(3, 2)
  t.cells = [['valor', 'qtd'], ['10', '2'], ['=SUM(T[valor])', '=B2*2']]
  t.values[2] = ['10', '4']
  return t
}

test('formulas in GFM: the comment, the value; read back', () => {
  const t = withFormulas()
  const md = T.toMarkdown(t)
  expect(md).toBe('| valor | qtd |\n| --- | --- |\n| 10 | 2 |\n| <!--=SUM(T[valor])-->10 | <!--=B2*2-->4 |')
  const back = T.fromMarkdown(md.split('\n'))
  expect(back.cells).toEqual(t.cells)
  expect(back.values[2]).toEqual(['10', '4'])
  expect(T.hasFormulas(back)).toBe(true)
  expect(T.valueAt(back, 2, 1)).toBe('4')
})

test('formulas: the options in the comment before the table; tableAt reads them', () => {
  const t = withFormulas()
  Object.assign(t, { formulas: 'gad', name: 'Vendas', colNames: ['v', 'q'], pinned: true })
  t.cells[2][1] = '=x-->y'
  const md = T.toMarkdown(t)
  const lines = ('texto\n\n' + md + '\n\nfim').split('\n')
  expect(lines[2]).toBe('<!--table formulas=gad name=Vendas cols=v,q pinned-->')
  const at = T.tableAt(lines, 5)
  expect(at.from).toBe(2)
  expect(at.table).toMatchObject({ formulas: 'gad', name: 'Vendas', colNames: ['v', 'q'], pinned: true })
  expect(at.table.cells[2][1]).toBe('=x-->y')
})

test('formulas in HTML and in the rich text editor: data-formula, the table data-*', () => {
  const t = withFormulas()
  t.merges = [{ r: 0, c: 0, rs: 1, cs: 2 }] // HTML: a merge
  t.name = 'T2'
  const html = T.toHTML(t)
  expect(html).toContain('<table data-name="T2">')
  expect(html).toContain('<td data-formula="=SUM(T[valor])">10</td>')
  const back = T.fromHTML(html)
  expect(back.cells[2]).toEqual(['=SUM(T[valor])', '=B2*2'])
  expect(back.values[2]).toEqual(['10', '4'])
  expect(back.name).toBe('T2')
  const rich = T.toRichHTML(withFormulas(), (s) => s)
  expect(rich).toContain('data-formula="=B2*2"><p>4</p>')
})

test('formulas: rows and columns put or taken out keep their values; mapFormulas', () => {
  const t = withFormulas()
  T.insertRow(t, 1)
  expect(t.values[3]).toEqual(['10', '4'])
  T.insertCol(t, 0)
  expect(t.values[3]).toEqual(['', '10', '4'])
  expect(t.colNames.length).toBe(3)
  T.mapFormulas(t, (s) => s.replace('B2', 'C3'))
  expect(t.cells[3][2]).toBe('=C3*2')
  expect(T.isFormula('=')).toBe(false)
  expect(T.isFormula(' =A1')).toBe(true)
})

test('collapsed: in the comment of GFM, data-collapsed in HTML; read back', () => {
  const t = T.create(2, 1)
  t.cells = [['h'], ['1']]
  t.collapsed = true
  const md = T.toMarkdown(t)
  expect(md.split('\n')[0]).toBe('<!--table collapsed-->')
  expect(T.tableAt(md.split('\n'), 2).table.collapsed).toBe(true)
  const back = T.fromHTML(T.toRichHTML(t, (s) => s))
  expect(T.toRichHTML(t, (s) => s)).toContain(' data-collapsed>')
  expect(back.collapsed).toBe(true)
  expect(T.normalize(T.create(1, 1)).collapsed).toBe(false)
})

// The numeric entities of an HTML table read: a formula's quotes and
// brackets (as a dynamic Sheet unlinked writes them).
test('fromHTML reads numeric entities', () => {
  const t = T.fromHTML('<table><tr><th>a</th><th>b</th></tr><tr><td>1</td><td data-formula="=&#91;@a&#93;&amp;&#34;x&#34;">1x</td></tr></table>')
  expect(t.cells[1][1]).toBe('=[@a]&"x"')
})
