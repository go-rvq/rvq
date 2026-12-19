// bun scripts/formulas-guide.js [--check]: the tables of the guide of the
// formulas (rvq user docs, guides/text-editors/04-formulas, en and pt-BR)
// made of the palette of the formula panel (src/math-palette.js) — a section
// for each tab: the symbol drawn, its LaTeX, its name, an example —, written
// between the marks <!-- palette:begin --> and <!-- palette:end --> of each
// README. --check: fails (exit 1) when a README is not as the palette makes it.
import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { buttons, tabs } from '../src/math-palette.js'

const here = dirname(fileURLToPath(import.meta.url))
const docs = join(here, '../../../admin/userdocs/user_docs')
export const guides = { 'pt-BR': join(docs, 'pt-BR/guides/text-editors/04-formulas/README.md'), en: join(docs, 'en/guides/text-editors/04-formulas/README.md') }

const BEGIN = '<!-- palette:begin -->'
const END = '<!-- palette:end -->'

// a cell of a GFM table: its pipes escaped
const cell = (s) => String(s).replace(/\|/g, '\\|')
// attr is a text as the value of an attribute in a cell of GFM: its \ and
// | as entities (a backslash escape of Markdown would eat the \ of \{, a |
// would split the cell)
const attr = (s) => String(s).replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;')
  .replace(/\\/g, '&#92;').replace(/\|/g, '&#124;')
// math is a formula drawn by the page (the editors' HTML: KaTeX)
const math = (latex) => `<span data-type="inline-math" data-latex="${attr(latex)}"></span>`
// code is the LaTeX as written (a code span)
const code = (latex) => '`` ' + cell(latex) + ' ``'

/** tables is the generated part of the guide in lang ('pt-BR', 'en'). */
export function tables(lang) {
  const pt = lang.startsWith('pt')
  const head = pt ? '| Símbolo | LaTeX | Nome | Exemplo |' : '| Symbol | LaTeX | Name | Example |'
  const out = []
  for (const t of tabs) {
    out.push('### ' + (pt ? t.pt : t.en), '', head, '|---|---|---|---|')
    for (const x of buttons.filter((b) => b.tab === t.key)) {
      const ex = x.ex ? math(x.ex) + '<br>' + code(x.ex) : ''
      out.push(`| ${math(x.label)} | ${code(x.tpl)} | ${cell(pt ? x.pt : x.en)} | ${ex} |`)
    }
    out.push('')
  }
  return out.join('\n').trimEnd()
}

/** fill is the README text with its generated part as tables(lang) makes it. */
export function fill(text, lang) {
  const i = text.indexOf(BEGIN)
  const j = text.indexOf(END)
  if (i < 0 || j < i) throw new Error('formulas-guide: no marks in the guide ' + lang)
  return text.slice(0, i + BEGIN.length) + '\n' + tables(lang) + '\n' + text.slice(j)
}

if (import.meta.main) {
  const check = process.argv.includes('--check')
  let stale = false
  for (const [lang, file] of Object.entries(guides)) {
    const text = readFileSync(file, 'utf8')
    const next = fill(text, lang)
    if (next === text) continue
    if (check) {
      console.error('formulas-guide: ' + file + ' is not as the palette makes it (bun scripts/formulas-guide.js)')
      stale = true
    } else {
      writeFileSync(file, next)
      console.log('wrote ' + file)
    }
  }
  if (stale) process.exit(1)
}
