// The settings of the cards of a text, compared property by property.
import {describe, expect, it} from 'vitest'
import {cellName, configOf, pairsOf, type ConfigWords} from '@/lib/compare/config'
import {sourceBlocks} from '@/lib/compare/sides'
import {asCard, summaryOf} from '@/lib/compare/cards'

// each word its own name
const w = new Proxy({names: {}}, {get: (o: any, k: string) => o[k] ?? k}) as ConfigWords
const said = (a: any, b: any) => configOf(a, b, w).map((p) => [p.file.path, p.file.status, p.file.old, p.file.new])
const copy = (v: any) => JSON.parse(JSON.stringify(v))
const cell = (text: string, attrs = {}) => ({type: 'tableCell', attrs, content: [{type: 'paragraph', content: text ? [{type: 'text', text}] : undefined}]})
const table = (rows: any[][], attrs = {}) => ({type: 'table', attrs, content: rows.map((r) => ({type: 'tableRow', content: r}))})

describe('the settings of a card', () => {
  it('a reference to data, written by its set', () => {
    const a = {type: 'dataRef', attrs: {kind: 'chart', ref: 'x:one', caption: '', columns: 'A', maxRows: 0, size: ''}}
    const b = {type: 'dataRef', attrs: {kind: 'chart', ref: 'x:one', caption: 'Sales', columns: '', maxRows: 5, size: ''}}
    const props = configOf(a, b, w)
    expect(props.map((p) => [p.file.path, p.file.status])).toEqual([['title', 'A'], ['columns', 'D'], ['rows', 'M']].map((x) => x[0] === 'rows' ? ['rows', 'A'] : x))
    props.find((p) => p.file.path === 'rows')!.set!('12')
    expect(b.attrs.maxRows).toBe(12)
  })

  it('a table: its cells by their places, a row put in alone', () => {
    const a = table([[cell('h')], [cell('1')], [cell('2')]], {sheetName: 'S'})
    const b = table([[cell('h')], [cell('new')], [cell('1')], [cell('3', {sheetFormula: '=A2'})]], {sheetName: 'T'})
    expect(said(a, b)).toEqual([
      ['name', 'M', 'S', 'T'], ['cells/row 2', 'A', '', 'new'], ['cells/A4', 'M', '2', '=A2']])
    const c = table([[cell('h')], [cell('9')], [cell('2')]], {sheetName: 'S'})
    configOf(a, c, w)[0].set!('10')
    expect(c.content[1].content[0].content[0].content![0].text).toBe('10')
    expect(cellName(0, 27)).toBe('AB1')
  })

  it('tabs: the same one by its title, the others whole', () => {
    const value = (items: any[]) => ({type: 'mdkitTabs', attrs: {value: {align: 'start', items}}})
    const one = {title: 'One', body: '<p>1</p>', color: '', iconLeft: '', iconRight: ''}
    const a = value([one, {...one, title: 'Two', body: '<p>2</p>'}])
    const b = value([{...one, title: 'Zero', body: '<p>0</p>'}, one, {...one, title: 'Two', body: '<p>3</p>'}])
    expect(said(a, b)).toEqual([
      ['tab 1 · Zero', 'A', '', 'title: Zero\n\n<p>0</p>'], ['tab 3 · Two/content', 'M', '<p>2</p>', '<p>3</p>']])
  })

  it('what is the same gives none', () => {
    const n = table([[cell('h')]], {sheetName: 'S'})
    expect(configOf(n, copy(n), w)).toEqual([])
  })

  it('pairs: by their names, else in their order', () => {
    const d = (ref: string) => ({type: 'dataRef', attrs: {kind: 'sheet', ref}})
    const g = (source: string) => ({type: 'mdkitDiagram', attrs: {source}})
    expect(pairsOf([d('a'), g('x'), d('b')], [d('b'), g('y'), d('c')])).toEqual([{a: 2, b: 0}, {a: 1, b: 1}, {a: 0, b: 2}])
  })
})

describe('the blocks of a source', () => {
  const text = ['text', '```mermaid', 'graph TD', 'A-->B', '```', '', '[[data:chart:post:x caption="C"]]', '', '| a | b |', '|---|---|', '| 1 | 2 |', '',
    '```', '| no | table |', '```', '<div data-type="tabs" data-align="start">', '<div data-type="tab" data-title="T">', '', 'body', '', '</div>', '</div>', 'end'].join('\n')

  it('where each is, what it says', () => {
    expect(sourceBlocks(text).map((b) => [b.node.type, b.from, b.to])).toEqual([
      ['mdkitDiagram', 1, 5], ['dataRef', 6, 7], ['mdTable', 8, 11], ['mdkitTabs', 15, 22]])
  })

  it('written again as they are', () => {
    const lines = text.split('\n')
    for (const b of sourceBlocks(text)) {
      const again = b.write(copy(b.node))
      expect(sourceBlocks(again)[0].node).toEqual(b.node)
      if (b.node.type !== 'mdTable') expect(again).toBe(lines.slice(b.from, b.to).join('\n'))
    }
  })

  it('a table: a cell changed', () => {
    const [a] = sourceBlocks('| a | b |\n|---|---|\n| 1 | 2 |'), [b] = sourceBlocks('| a | b |\n|---|---|\n| 1 | 3 |')
    const props = configOf(a.node, b.node, w)
    expect(props.map((p) => [p.file.path, p.file.old, p.file.new])).toEqual([['cells/B2', '2', '3']])
    props[0].set!('2')
    expect(b.write(b.node)).toBe(a.write(a.node))
  })
})

describe('the cards', () => {
  const words = {video: 'V', embed: 'E'}
  it('of what draws much alone', () => {
    expect(summaryOf('video', {src: 'https://v/x'}, words)).toMatchObject({title: 'V', text: 'https://v/x'})
    const tabs = {name: 'mdkitTabs'}
    expect(asCard(tabs, () => words)).toBe(tabs)
  })
})
