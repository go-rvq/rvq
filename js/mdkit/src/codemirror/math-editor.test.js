// bun test: what closes a delimiter written in the LaTeX of the formula
// panel (math-editor.js).
import { expect, test } from 'bun:test'
import { closing } from './math-editor.js'

test('\\left and \\{ closed; a line break and an escaped backslash not', () => {
  expect(closing('a \\left', '(')).toBe('\\right)')
  expect(closing('\\left', '[')).toBe('\\right]')
  expect(closing('\\left', '|')).toBe('\\right|')
  expect(closing('\\left\\', '{')).toBe('\\right\\}')
  expect(closing('a \\', '{')).toBe('\\}')
  // \\{ is a line break and a group; \\left, a line break and the word
  expect(closing('a \\\\', '{')).toBe(null)
  expect(closing('\\\\left', '(')).toBe(null)
  expect(closing('\\\\\\left', '(')).toBe('\\right)')
  expect(closing('a ', '(')).toBe(null)
  expect(closing('\\frac', '{')).toBe(null)
  expect(closing('a', '|')).toBe(null)
})
