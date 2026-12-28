// bun test: the errors of KaTeX 0.16.47 said in Portuguese and English
// (math-errors.js) — each pattern by a formula that makes KaTeX give it: its
// message, its piece of the LaTeX —, the command meant.
import { expect, test } from 'bun:test'
import katex from 'katex'
import { commands } from './math-commands.js'
import { explain, patterns, suggest } from './math-errors.js'

// (bun writes the accents of a raw template as \u00E3: read back)
const r = (s) => String.raw(s).replace(/\\u([0-9A-Fa-f]{4})/g, (_, x) => String.fromCharCode(parseInt(x, 16)))
function errorOf(latex, displayMode = false) {
  try {
    katex.renderToString(latex, { displayMode, throwOnError: true, strict: 'ignore' })
  } catch (e) {
    return e
  }
  throw new Error('it draws: ' + latex)
}

// [latex, Portuguese, English, the piece told ('' its end; null not known), suggestion, on a line of its own]
const cases = [
  [r`x + \frc{a}{b}`, r`o comando \frc não existe`, r`there is no command \frc`, r`\frc`, r`\frac`],
  [r`\alfa + 1`, r`o comando \alfa não existe`, r`there is no command \alfa`, r`\alfa`, r`\alpha`],
  [r`\sen x`, r`o comando \sen não existe`, r`there is no command \sen`, r`\sen`, r`\operatorname{sen}`],
  [r`\text{a \xyzwk}`, r`\xyzwk não existe`, r`no command \xyzwk`, r`\xyzwk`],
  [r`\sqrt{a}}`, 'chave } sobrando', 'a } too many', '}'],
  [r`{a`, 'falta fechar esta chave', 'no closing }', '{'],
  [r`\frac{a}{b`, 'falta fechar esta chave', 'no closing }', '{'],
  [r`\left( \frac{a}{b \right)`, 'falta fechar esta chave', 'no closing }', '{'],
  [r`\begin{pmatrix} {a & b \end{pmatrix}`, 'falta fechar esta chave', 'no closing }', '{'],
  [r`\frac{a}`, r`depois de \frac`, r`after \frac is missing`, ''],
  [r`\sqrt`, r`depois de \sqrt`, r`after \sqrt is missing`, ''],
  ['x^a^b', 'dois expoentes', 'two superscripts', '^'],
  ['x_a_b', 'dois índices', 'two subscripts', '_'],
  ['x^', 'falta o expoente', 'superscript after ^ is missing', '^'],
  ['x_', 'falta o índice', 'subscript after _ is missing', '_'],
  [r`\left( x`, r`\left sem o \right`, r`\left without its \right`, r`\left`],
  [r`x \right)`, r`\right sem o \left`, r`\right without its \left`, r`\right`],
  [r`\left( x \right`, r`delimitador depois de \right`, r`delimiter after \right`, ''],
  [r`\left x`, 'x não é um delimitador', 'x is not a delimiter', 'x'],
  [r`\middle| x`, r`\middle precisa de um \left`, r`\middle needs a \left`, '|'],
  [r`\begin{pmatrix} a & b`, r`falta \end{pmatrix}`, r`\end{pmatrix} is missing`, r`\begin{pmatrix}`],
  [r`\begin{pmatrix}a}\end{pmatrix}`, 'na matriz, use &', 'in a matrix, use &', '}'],
  [r`\begin{pmatrix} a \end{matrix}`, r`fechado por \end{matrix}`, r`closed by \end{matrix}`, r`\end`],
  [r`\end{pmatrix}`, r`\end sem o \begin`, r`\end without its \begin`, r`\end`],
  [r`\begin{foo} a \end{foo}`, r`o ambiente \begin{foo} não existe`, r`no environment \begin{foo}`, '{foo}'],
  [r`\begin{array}{q} a \end{array}`, 'l, c ou r', 'l, c or r', 'q'],
  ['a & b', '& só separa colunas', '& only separates', '&'],
  ['# x', r`use \#`, r`use \#`, '#', r`\#`],
  [r`\text{a^2}`, r`dentro de \text`, r`inside \text`, '^'],
  [r`\rule{abc}{1em}`, 'tamanho inválido: abc', 'not a size: abc', '{abc}'],
  [r`\rule{1zz}{1em}`, 'unidade inválida: zz', 'not a unit: zz', '{1zz}'],
  [r`\textcolor{lilás}{x}`, 'cor inválida: lilás', 'not a color: lilás'],
  [r`x \tag{1}`, r`\tag só vale`, r`\tag only works`, r`\tag`],
  [r`x \tag{1}\tag{2}`, r`um \tag por fórmula`, r`one \tag`, r`\tag`, '', true],
  ['$x$', 'tire o $', 'take the $ out', '$'],
  [r`\begin{align} a \end{align}`, 'align só vale', 'align only works', r`\begin{align}`],
  [r`\hline`, r`\hline só vale`, r`\hline only works`, r`\hline`],
  [r`x \limits_a`, r`\limits vai logo depois`, r`\limits goes right after`, r`\limits`],
  [r`a \over b \over c`, r`um \over por grupo`, r`one \over`],
  ['a \x01', 'o caractere', 'the character', '\x01'],
  [r`\verb|a`, r`\verb sem`, r`\verb without`, r`\verb`],
  [r`\newcommand{\a}{\a}\a`, 'dele mesmo', 'by itself', null],
]

test('each error: its message in pt and en, its piece of the LaTeX', () => {
  for (const [latex, pt, en, piece, suggestion = '', block] of cases) {
    const err = errorOf(latex, block)
    const x = explain(err, latex, 'pt-BR')
    expect(x.message, latex).toContain(pt)
    expect(explain(err, latex, 'en').message, latex).toContain(en)
    expect(x.suggestion, latex).toBe(suggestion)
    if (piece === null) expect(x.from, latex).toBe(null)
    else if (piece === '') expect([x.from, x.to], latex).toEqual([latex.length, latex.length])
    else if (piece) expect(latex.slice(x.from, x.to), latex).toBe(piece)
    // told by a pattern, not by KaTeX's words
    expect(patterns.some(([re]) => re.test(err.rawMessage)), latex + ': ' + err.rawMessage).toBe(true)
  }
})

test('the suggestion put in place draws', () => {
  for (const latex of [r`\frc{a}{b}`, r`\alfa`, r`\sen x`, r`\teta`, '# x']) {
    const x = explain(errorOf(latex), latex)
    const fixed = latex.slice(0, x.from) + x.suggestion + latex.slice(x.to)
    expect(() => katex.renderToString(fixed, { throwOnError: true }), fixed).not.toThrow()
  }
})

test('the brace not closed: the last open, not \\{ nor a comment\'s', () => {
  const latex = r`\{ a^{2 + \frac{1}{2} % {` + '\n'
  const x = explain(errorOf(latex), latex)
  expect(x.from).toBe(latex.indexOf('^{') + 1)
})

test('a message not known: KaTeX\'s own; its place kept', () => {
  expect(explain({ rawMessage: 'Something new', position: 2, length: 3 }, 'abcdef')).toEqual({ message: 'Something new', from: 2, to: 5, suggestion: '' })
  expect(explain(new Error('no page'), 'x')).toEqual({ message: 'no page', from: null, to: null, suggestion: '' })
})

test('the command meant', () => {
  expect(suggest('\\sqr')).toBe('\\sqrt')
  expect(suggest('\\bta')).toBe('\\beta')
  expect(suggest('\\geqq1')).toBe('')
  expect(suggest('\\constructor')).toBe('')
  expect(suggest('\\qwertyuiop')).toBe('')
  expect(commands.length).toBeGreaterThan(400)
})
