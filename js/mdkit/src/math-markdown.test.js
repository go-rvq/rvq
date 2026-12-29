import { expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { diagramAt, diagramEdit, diagrams, formulas, mathAt, mathEdit } from './math-markdown.js'

const cases = JSON.parse(readFileSync(new URL('../../../x/markup/testdata/math.json', import.meta.url), 'utf8'))

test('the formulas of a text: as the server draws them (x/markup)', () => {
  expect(cases.length).toBeGreaterThan(20)
  for (const c of cases) {
    expect([c.name, formulas(c.text).map(({ latex, block }) => ({ latex, block }))]).toEqual([c.name, c.formulas])
  }
})

test('the one at the cursor, or around what is chosen', () => {
  const text = 'a $x$ b\n\n$$\ny\n$$\n\nc'
  expect(mathAt(text, 0)).toBeNull()
  for (const at of [2, 3, 5]) expect(mathAt(text, at).latex).toBe('x')
  expect(mathAt(text, 1, 6).latex).toBe('x')
  expect(mathAt(text, 0, 6)).toBeNull()
  expect(mathAt(text, 12)).toMatchObject({ latex: 'y', block: true, form: 'lines', from: 9, to: 16 })
  expect(mathAt('$a$$`b`$', 3).latex).toBe('b')
})

// write is text with value in the place of the | (or of the formula at it)
const write = (marked, value) => {
  const at = marked.indexOf('|')
  const text = marked.replace('|', '')
  const there = mathAt(text, at)
  const e = mathEdit(text, there ? there.from : at, there ? there.to : at, value, there)
  return text.slice(0, e.from) + e.insert + text.slice(e.to)
}
const own = (text) => ({ text, block: true })
const line = (text) => ({ text, block: false })

test('a new one', () => {
  expect(write('a | b', line('x'))).toBe('a $x$ b')
  expect(write('a |', line('x\n+ y % why\n+ z'))).toBe('a $x + y + z$')
  expect(write('a |2', line('x'))).toBe('a $x$ 2')
  expect(write('a \\|', line('x'))).toBe('a \\ $x$')
  expect(write('a |', line('\\text{$y$}'))).toBe('a $`\\text{$y$}`$')
  // read as money otherwise: on a line of its own
  expect(write('for $5, (|)', line('x'))).toBe('for $5, (\n\n$$\nx\n$$\n\n)')
  expect(write('a |', line('\\text{$`$}'))).toBe('a \n\n$$\n\\text{$`$}\n$$\n')
  expect(write('|', own('x'))).toBe('$$\nx\n$$\n')
  expect(write('a | b', own('x'))).toBe('a \n\n$$\nx\n$$\n\n b')
  expect(write('|', own('a\n$$\nb'))).toBe('```math\na\n$$\nb\n```\n')
})

test('one there: its way of writing kept, another kind', () => {
  expect(write('a $x|$ b', line('y'))).toBe('a $y$ b')
  expect(write('a $`x|`$ b', line('y'))).toBe('a $`y`$ b')
  expect(write('$$x|$$\nb', own('y'))).toBe('$$y$$\nb')
  expect(write('$$x|$$\nb', own('y\nz'))).toBe('$$\ny\nz\n$$\nb')
  expect(write('$$\nx|\n$$\n\nb', own('y'))).toBe('$$\ny\n$$\n\nb')
  expect(write('~~~ math\nx|\n~~~', own('y'))).toBe('~~~ math\ny\n~~~')
  expect(write('$$\nx|\n$$\n\nb', line('y'))).toBe('$y$\n\nb')
  expect(write('a $x|$', own('y'))).toBe('a \n\n$$\ny\n$$')
})

test('out', () => {
  expect(write('a $x|$ b', null)).toBe('a  b')
  expect(write('a\n\n$$\nx|\n$$\n\nb', null)).toBe('a\n\nb')
})

test('the diagrams of a text: as the server reads them (x/markup)', () => {
  const those = JSON.parse(readFileSync(new URL('../../../x/markup/testdata/diagrams.json', import.meta.url), 'utf8'))
  for (const c of those) expect([c.name, diagrams(c.text).map((d) => d.source)]).toEqual([c.name, c.diagrams])
})

test('a diagram written: a new one, the one there, out', () => {
  const draw = (marked, value) => {
    const i = marked.indexOf('|')
    const text = marked.replace('|', '')
    const there = diagramAt(text, i)
    const e = diagramEdit(text, there ? there.from : i, there ? there.to : i, value && { text: value }, there)
    return text.slice(0, e.from) + e.insert + text.slice(e.to)
  }
  expect(draw('|', 'pie')).toBe('```mermaid\npie\n```\n')
  expect(draw('a | b', 'pie')).toBe('a \n\n```mermaid\npie\n```\n\n b')
  expect(draw('a\n\n```mermaid\np|ie\n```\n\nb', 'graph TD\n  A')).toBe('a\n\n```mermaid\ngraph TD\n  A\n```\n\nb')
  expect(draw('~~~ mermaid wide\np|ie\n~~~', 'gantt\n~~~')).toBe('~~~~ mermaid wide\ngantt\n~~~\n~~~~')
  expect(draw('a\n\n```mermaid\np|ie\n```\n\nb', null)).toBe('a\n\nb')
  expect(diagramAt('a\n\n```js\nx\n```', 9)).toBeNull()
})
