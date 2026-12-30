// What is underlined of the error of a formula (formula-editor.js).
import { expect, test } from 'bun:test'
import { rangeAt } from './formula-editor.js'

test('the error of a formula underlines what is at its place', () => {
  const at = (text, line, column) => {
    const { from, to } = rangeAt(text, line, column)
    return text.slice(from, to)
  }
  expect(at('=nada + 1', 1, 2)).toBe('nada')
  expect(at('="é😀" + ação', 1, 10)).toBe('ação')
  expect(at('=1 + cell("zz")', 1, 10)).toBe('cell')
  expect(at('=1 + (', 1, 6)).toBe('(')
  // the end: its last character
  expect(at('=1 +', 1, 5)).toBe('+')
  expect(at('=(() => {\n return nada\n})()', 2, 9)).toBe('nada')
  // out of it: its last line
  expect(at('=1 +', 9, 99)).toBe('+')
  expect(at('', 1, 1)).toBe('')
})
