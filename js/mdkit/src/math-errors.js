// Why a formula does not draw, said to who writes it (go-rvq/rvq#43): the
// errors of KaTeX 0.16.47 (ParseError: rawMessage, position, length) in
// Portuguese and English, where in the LaTeX, and — a command it does not
// know — the one meant. Pure: no page, no KaTeX.
//
//   explain(err, latex, lang) → { message, from, to, suggestion }
//
// from, to: the piece of the LaTeX in error (null: not known; from === to,
// at its end); suggestion: what to put in its place ('' none).
import { commands } from './math-commands.js'
import { buttons } from './math-palette.js'

// the commands of the palette, the first suggested
const ofPalette = new Set(buttons.flatMap((x) => x.tpl.match(/\\[A-Za-z]+/g) || []).map((c) => c.slice(1)))

// meant are the names not LaTeX's written as if they were (Portuguese's)
const meant = {
  sen: '\\operatorname{sen}', senh: '\\operatorname{senh}', arcsen: '\\operatorname{arcsen}', arccotg: '\\operatorname{arccotg}',
  mdc: '\\operatorname{mdc}', mmc: '\\operatorname{mmc}', cossec: '\\operatorname{cossec}',
  alfa: '\\alpha', gama: '\\gamma', teta: '\\theta', mi: '\\mu', fi: '\\phi',
  Gama: '\\Gamma', Teta: '\\Theta', Fi: '\\Phi',
  raiz: '\\sqrt', soma: '\\sum', infinito: '\\infty', inf: '\\infty', integral: '\\int', limite: '\\lim', texto: '\\text', vetor: '\\vec',
}

// distance is the edits between a and b (Levenshtein), max + 1 when more
function distance(a, b, max) {
  if (Math.abs(a.length - b.length) > max) return max + 1
  let prev = Array.from({ length: b.length + 1 }, (_, i) => i)
  for (let i = 1; i <= a.length; i++) {
    const row = [i]
    for (let j = 1; j <= b.length; j++) {
      row[j] = Math.min(prev[j] + 1, row[j - 1] + 1, prev[j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1))
    }
    prev = row
  }
  return prev[b.length]
}

/** suggest is the command meant by command (\frc: \frac); '' none like it:
 * the nearest (two edits at most, one in a short name), of the palette
 * first, the same first letter next. */
export function suggest(command) {
  const name = String(command || '').replace(/^\\/, '')
  if (!/^[A-Za-z]+$/.test(name)) return ''
  if (Object.hasOwn(meant, name)) return meant[name]
  const max = name.length < 4 ? 1 : 2
  let best = ''
  let score = Infinity
  for (const c of commands) {
    const d = distance(name, c, max)
    if (d > max) continue
    const s = d * 4 + (ofPalette.has(c) ? 0 : 2) + (c[0] === name[0] ? 0 : 1)
    if (s < score) { best = c; score = s }
  }
  return best && '\\' + best
}

// pieces are the tokens of a LaTeX that open and close: { } \left \right,
// a \{ and a comment not
function pieces(latex) {
  return [...latex.matchAll(/%[^\n]*|\\(?:left|right)(?![A-Za-z])|\\[^]|[{}]/g)]
    .filter((m) => /^([{}]|\\left|\\right)$/.test(m[0]))
}

// unclosed is where the last open not closed is ([from, to)); null, none
function unclosed(latex, open, close) {
  const at = []
  for (const m of pieces(latex)) {
    if (m[0] === open) at.push(m.index)
    else if (m[0] === close) at.pop()
  }
  return at.length ? [at.at(-1), at.at(-1) + open.length] : null
}

const brace = (latex) => unclosed(latex, '{', '}')

// notClosed: a { with no }, at it
const notClosed = (latex) => ({ pt: 'falta fechar esta chave { com }', en: 'this brace { has no closing }', at: brace(latex) })
const extraBrace = { pt: 'há uma chave } sobrando', en: 'there is a } too many' }
const loneRight = { pt: '\\right sem o \\left correspondente', en: '\\right without its \\left' }
const wantsArgument = (latex) => {
  if (brace(latex)) return notClosed(latex)
  const last = (latex.match(/\\[A-Za-z]+(?=[^\\]*$)/) || [])[0]
  return last
    ? { pt: `falta o que vai entre chaves depois de ${last}`, en: `what goes in braces after ${last} is missing` }
    : { pt: 'a fórmula acaba antes da hora: falta um trecho', en: 'the formula ends too soon: a piece is missing' }
}
const cells = { pt: 'na matriz, use & entre as colunas, \\\\ entre as linhas e \\end no fim', en: 'in a matrix, use & between the columns, \\\\ between the rows and \\end at its end' }

// patterns are the messages of KaTeX and what each says: [pattern, (match,
// latex) → { pt, en, at?, find?, suggestion? }] — at the piece of the
// LaTeX, in place of KaTeX's; find, a text of it, when KaTeX does not say.
export const patterns = [
  [/^Undefined control sequence: (.+)$/, (m) => ({
    pt: `o comando ${m[1]} não existe`, en: `there is no command ${m[1]}`, find: m[1], suggestion: suggest(m[1]) })],
  [/^Extra }$/, () => extraBrace],
  [/^Expected 'EOF', got '}'$/, () => extraBrace],
  [/^Expected 'EOF', got '\\right'$/, () => loneRight],
  [/^Expected 'EOF', got '\\end'$/, () => ({ pt: '\\end sem o \\begin correspondente', en: '\\end without its \\begin' })],
  [/^Expected 'EOF', got '&'$/, () => ({
    pt: '& só separa colunas dentro de uma matriz (\\begin…\\end); para escrevê-lo, use \\&',
    en: '& only separates the columns of a matrix (\\begin…\\end); to write it, use \\&' })],
  [/^Expected 'EOF', got '#'$/, () => ({ pt: 'para escrever #, use \\#', en: 'to write #, use \\#', suggestion: '\\#' })],
  [/^Expected 'EOF', got '[\^_]'$/, () => ({
    pt: 'expoente e índice não valem dentro de \\text{…}', en: 'no superscript or subscript inside \\text{…}' })],
  [/^Expected '\\right', got '(.+)'$/, (m, latex) => (brace(latex) ? notClosed(latex) : {
    pt: '\\left sem o \\right correspondente', en: '\\left without its \\right', at: unclosed(latex, '\\left', '\\right') })],
  [/^Expected '}', got '\\right'$/, (m, latex) => (brace(latex) ? notClosed(latex) : loneRight)],
  [/^Expected '}', got '(.+)'$/, (m, latex) => (brace(latex) ? notClosed(latex) : {
    pt: `${m[1]} no lugar errado: falta fechar uma chave antes`, en: `${m[1]} out of place: a brace before it is not closed` })],
  [/^Unexpected end of input in a macro argument/, (m, latex) => wantsArgument(latex)],
  [/^Expected '(.+)', got '(.+)'$/, (m) => ({
    pt: `esperava ${m[1]}, e veio ${end(m[2]).pt}`, en: `${m[1]} expected, ${end(m[2]).en} found` })],
  [/^Double (superscript|subscript)$/, (m) => (m[1] === 'superscript'
    ? { pt: 'dois expoentes seguidos: junte-os entre chaves, x^{ab}', en: 'two superscripts in a row: join them in braces, x^{ab}' }
    : { pt: 'dois índices seguidos: junte-os entre chaves, x_{ab}', en: 'two subscripts in a row: join them in braces, x_{ab}' })],
  [/^Expected group after '\^'$/, () => ({ pt: 'falta o expoente depois de ^', en: 'the superscript after ^ is missing' })],
  [/^Expected group after '_'$/, () => ({ pt: 'falta o índice depois de _', en: 'the subscript after _ is missing' })],
  [/^Expected group after '(.+)'$/, (m) => ({ pt: `falta o que vai depois de ${m[1]}`, en: `what goes after ${m[1]} is missing` })],
  [/^Expected group as argument to '\\(left|right|middle)'$/, (m) => ({
    pt: `falta o delimitador depois de \\${m[1]}: (, [, |, \\{ ou . (nenhum)`, en: `the delimiter after \\${m[1]} is missing: (, [, |, \\{ or . (none)` })],
  [/^Expected group as (?:.*)'(\\.+)'$/, (m) => ({ pt: `falta o que vai entre chaves depois de ${m[1]}`, en: `what goes in braces after ${m[1]} is missing` })],
  [/^Got function '(.+)' with no arguments/, (m) => ({
    pt: `${m[1]} precisa vir entre chaves, com o que vai nele: {${m[1]}{…}}`, en: `${m[1]} must be in braces, with what goes in it: {${m[1]}{…}}` })],
  [/^\\middle without preceding \\left$/, () => ({ pt: '\\middle precisa de um \\left antes', en: '\\middle needs a \\left before it' })],
  [/^(?:Invalid delimiter '(.*)' after '(.+)')$/, (m) => ({
    pt: `${m[1]} não é um delimitador: depois de ${m[2]} vai (, [, |, \\{ ou . (nenhum)`,
    en: `${m[1]} is not a delimiter: after ${m[2]} goes (, [, |, \\{ or . (none)` })],
  [/^(?:Invalid delimiter type|Illegal delimiter)/, () => ({ pt: 'delimitador inválido: use (, [, |, \\{ ou . (nenhum)', en: 'not a delimiter: use (, [, |, \\{ or . (none)' })],
  [/^Expected (?:& or )?\\\\ or \\cr or \\end$/, (m, latex) => {
    const env = unended(latex)
    return env ? { pt: `falta \\end{${env.name}} para fechar a matriz`, en: `\\end{${env.name}} is missing, to close the matrix`, at: env.at } : cells
  }],
  [/^(?:Unknown column alignment: (.+)|Expected l or c or r)$/, () => ({
    pt: 'o alinhamento de cada coluna é l, c ou r: \\begin{array}{lcr}', en: 'the alignment of each column is l, c or r: \\begin{array}{lcr}' })],
  [/^\{subarray\} can contain only one column$/, () => ({ pt: 'subarray aceita uma coluna só', en: 'subarray takes one column only' })],
  [/^Invalid environment name$/, () => ({ pt: 'o nome do ambiente em \\begin{…} é inválido', en: 'the name of the environment in \\begin{…} is not valid' })],
  [/^No such environment: (.+)$/, (m) => ({ pt: `o ambiente \\begin{${m[1]}} não existe`, en: `there is no environment \\begin{${m[1]}}` })],
  [/^Mismatch: \\begin\{(.+)\} matched by \\end\{(.+)\}$/, (m) => ({
    pt: `\\begin{${m[1]}} fechado por \\end{${m[2]}}: os nomes devem ser iguais`, en: `\\begin{${m[1]}} closed by \\end{${m[2]}}: the names must be the same` })],
  [/^Too many tab characters: &$/, () => ({ pt: 'há mais & (colunas) do que o ambiente aceita', en: 'more & (columns) than the environment takes' })],
  [/^\{(.+)\} can be used only in display mode\.$/, (m) => ({
    pt: `o ambiente ${m[1]} só vale com a fórmula em linha própria`, en: `the environment ${m[1]} only works in a formula on a line of its own`, find: `\\begin{${m[1]}}` })],
  [/^(\\.+) valid only within array environment$/, (m) => ({
    pt: `${m[1]} só vale dentro de uma tabela (\\begin{array})`, en: `${m[1]} only works inside a table (\\begin{array})`, find: m[1] })],
  [/^(?:Unsupported|Unexpected) character: '?(.*?)'?$/, (m) => ({
    pt: `o caractere ${m[1]} não é desenhado: use o comando dele (\\alpha em vez de α)`, en: `the character ${m[1]} does not draw: use its command (\\alpha for α)`, find: m[1] })],
  [/^Invalid size: '(.*)'/, (m) => ({
    pt: `tamanho inválido: ${m[1]} (um número e a unidade: 2em, 10pt, 5mm)`, en: `not a size: ${m[1]} (a number and its unit: 2em, 10pt, 5mm)` })],
  [/^Invalid unit: '(.*)'/, (m) => ({ pt: `unidade inválida: ${m[1]} (use pt, em, ex, mm, cm…)`, en: `not a unit: ${m[1]} (use pt, em, ex, mm, cm…)` })],
  [/^Invalid color: '(.*)'$/, (m) => ({ pt: `cor inválida: ${m[1]} (um nome em inglês, red, ou #ff0000)`, en: `not a color: ${m[1]} (a name, red, or #ff0000)` })],
  [/^\\tag works only in display equations$/, () => ({
    pt: '\\tag só vale com a fórmula em linha própria', en: '\\tag only works in a formula on a line of its own', find: '\\tag' })],
  [/^Multiple \\tag$/, () => ({ pt: 'só cabe um \\tag por fórmula', en: 'one \\tag for a formula only', find: '\\tag' })],
  [/^Can't use function '\$' in math mode$/, () => ({ pt: 'tire o $: aqui já é uma fórmula (para escrevê-lo, \\$)', en: 'take the $ out: it is a formula already (to write it, \\$)' })],
  [/^Can't use function '(.+)' in (text|math) mode$/, (m) => (m[2] === 'text'
    ? { pt: `${m[1]} não vale dentro de \\text{…}`, en: `${m[1]} does not work inside \\text{…}` }
    : { pt: `${m[1]} só vale dentro de \\text{…}`, en: `${m[1]} only works inside \\text{…}` })],
  [/^Limit controls must follow a math operator$/, () => ({
    pt: '\\limits vai logo depois de um operador (\\sum, \\int, \\lim)', en: '\\limits goes right after an operator (\\sum, \\int, \\lim)' })],
  [/^only one infix operator per group$/, () => ({ pt: 'só cabe um \\over por grupo: use \\frac{a}{b}', en: 'one \\over for a group only: use \\frac{a}{b}' })],
  [/^\\verb ended by end of line/, () => ({ pt: '\\verb sem o delimitador do fim', en: '\\verb without its closing delimiter', find: '\\verb' })],
  [/^Too many expansions/, () => ({ pt: 'um comando definido em termos dele mesmo não acaba', en: 'a command defined by itself never ends' })],
]

// end is the text of what KaTeX found: EOF, the end of the formula
const end = (s) => (s === 'EOF' ? { pt: 'o fim da fórmula', en: 'the end of the formula' } : { pt: s, en: s })

// unended is the last \begin{…} with no \end; null, none
function unended(latex) {
  const open = []
  for (const m of latex.matchAll(/\\(begin|end)\s*\{([^{}]*)\}/g)) {
    if (m[1] === 'begin') open.push({ name: m[2], at: [m.index, m.index + m[0].length] })
    else open.pop()
  }
  return open.at(-1) || null
}

/** explain is the error err of KaTeX, drawing latex, in lang (pt…: Portuguese;
 * else English); an error of a message not known, KaTeX's own. */
export function explain(err, latex = '', lang = 'pt') {
  const raw = String((err && (err.rawMessage || err.message)) || err || '')
  let at = err && typeof err.position === 'number' ? [err.position, err.position + (err.length || 0)] : null
  // KaTeX's piece of a command has the spaces after it
  if (at) at[1] = at[0] + latex.slice(at[0], at[1]).trimEnd().length
  for (const [re, say] of patterns) {
    const m = re.exec(raw)
    if (!m) continue
    const x = say(m, latex)
    if (x.at) at = x.at
    else if (!at && x.find) {
      const i = latex.lastIndexOf(x.find)
      if (i >= 0) at = [i, i + x.find.length]
    }
    return { message: /^pt/i.test(lang) ? x.pt : x.en, from: at ? at[0] : null, to: at ? at[1] : null, suggestion: x.suggestion || '' }
  }
  return { message: raw, from: at ? at[0] : null, to: at ? at[1] : null, suggestion: '' }
}
