// bun test: the references to data — a line read back, its options, the block's attributes.
import { describe, expect, test } from 'bun:test'
import { dataAttrs, dataLine, dataPost, dataRef, parseDataLine } from './data-refs.js'

describe('data refs', () => {
  test('a line of Markdown read back, its options', () => {
    const r = parseDataLine('[[data:chart:global:inflacao caption="Inflação anual" size=m max-rows=12 columns=ano,variação]]')
    expect(r).toEqual({ kind: 'chart', ref: 'global:inflacao', caption: 'Inflação anual', columns: 'ano,variação', maxRows: 12, size: 'm' })
    expect(dataLine(r)).toBe('[[data:chart:global:inflacao caption="Inflação anual" columns=ano,variação max-rows=12 size=m]]')
    expect(dataPost(r)).toBe('chart:global:inflacao caption="Inflação anual" columns=ano,variação max-rows=12 size=m')
  })
  test('not a reference', () => {
    expect(parseDataLine('[[data:table:pub:x]]')).toBeNull()
    expect(parseDataLine('text [[data:sheet:pub:x]]')).toBeNull()
    expect(dataRef({ kind: 'sheet', ref: 'pub:x:y' })).toBeNull()
    expect(dataRef({ kind: 'sheet', ref: 'Pub:x' })).toBeNull()
  })
  test('options not valid left out', () => {
    const r = dataRef({ kind: 'sheet', ref: 'pub:populacao', size: 'xl', maxRows: -1, columns: 'a b' })
    expect(r).toEqual({ kind: 'sheet', ref: 'pub:populacao', caption: '', columns: '', maxRows: 0, size: '' })
    expect(dataAttrs(r)).toEqual({ class: 'mdkit-data-ref', 'data-kind': 'sheet', 'data-ref': 'pub:populacao' })
  })
})
