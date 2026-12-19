// bun test: the palette of the formula panel — every label, template and
// example drawn by KaTeX 0.16.47 (the editors' version); its tabs known;
// the gaps, the search, the insertion.
import { expect, test } from 'bun:test'
import katex from 'katex'
import * as P from './math-palette.js'

test('KaTeX is the editors\' version', () => {
  expect(katex.version).toBe('0.16.47')
})

test('every label, template and example draws', () => {
  for (const x of P.buttons) {
    for (const latex of [x.label, x.tpl, x.ex].filter((s) => s)) {
      expect(() => katex.renderToString(latex, { throwOnError: true, strict: 'error' }), `${x.pt}: ${latex}`).not.toThrow()
    }
    expect(P.tabs.some((t) => t.key === x.tab)).toBe(true)
    expect(x.pt && x.en).toBeTruthy()
  }
  // every tab has buttons
  for (const t of P.tabs) expect(P.buttons.some((x) => x.tab === t.key)).toBe(true)
})

test('gaps, search, insert, next and previous gap', () => {
  expect(P.gaps('\\frac{\\square}{\\square}')).toBe(2)
  expect(P.gaps('\\squared')).toBe(0)
  expect(P.search('maior igual').map((x) => x.label)).toContain('\\geq')
  expect(P.search('raiz cubica').map((x) => x.label)).toContain('\\sqrt[3]{x}')
  expect(P.search('')).toEqual([])
  // at the cursor: the first gap chosen
  let r = P.insert('a + ', 4, 4, '\\frac{\\square}{\\square}')
  expect(r.text).toBe('a + \\frac{\\square}{\\square}')
  expect(r.text.slice(r.from, r.to)).toBe('\\square')
  expect(r.from).toBe(10)
  // a selection wrapped into the first gap; the next one chosen
  r = P.insert('x + 1', 0, 1, '\\frac{\\square}{\\square}')
  expect(r.text).toBe('\\frac{x}{\\square} + 1')
  expect(r.from).toBe(9)
  // no gap: the cursor after
  r = P.insert('', 0, 0, '\\pi')
  expect([r.from, r.to]).toEqual([3, 3])
  const t = '\\frac{\\square}{\\square}'
  expect(P.nextGap(t, 13)).toEqual([15, 22])
  expect(P.prevGap(t, 15)).toEqual([6, 13])
  expect(P.prevGap(t, 6)).toBeNull()
})

test('the guide of the formulas is as the palette makes it (bun scripts/formulas-guide.js)', async () => {
  const { guides, fill } = await import('../scripts/formulas-guide.js')
  const { readFileSync } = await import('node:fs')
  for (const [lang, file] of Object.entries(guides)) {
    const text = readFileSync(file, 'utf8')
    expect(fill(text, lang) === text, file).toBe(true)
    // every button there
    for (const x of P.buttons) expect(text.includes(x.tpl.replace(/\|/g, '\\|')), x.tpl).toBe(true)
  }
})
