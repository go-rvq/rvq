// The palette of the formula panel (go-rvq/rvq#37, step 7): buttons to write
// a formula without knowing LaTeX — each one a symbol drawn by KaTeX (label),
// the template it puts at the cursor of the LaTeX (tpl: its gaps \square, the
// cursor at the first, Tab to the next; a selection wraps into the first),
// its name in Portuguese and English, the words that find it, and an example
// of its use. Data, not code: the guide of the formulas (user docs,
// guides/text-editors/04-formulas) is generated from them (bun
// scripts/formulas-guide.js), so no button goes unexplained.
//
// Only what KaTeX 0.16.47 draws (its "Supported Functions", copied under
// admin/userdocs/user_docs/_sources/katex/v0.16.47).

/** The gap of a template: drawn as □, Tab goes to the next. */
export const GAP = '\\square'

/** The tabs of the palette, in order: their key and names. */
export const tabs = [
  { key: 'basic', pt: 'Básico', en: 'Basic' },
  { key: 'fractions', pt: 'Frações e raízes', en: 'Fractions and roots' },
  { key: 'greek', pt: 'Grego', en: 'Greek' },
  { key: 'relations', pt: 'Relações', en: 'Relations' },
  { key: 'arrows', pt: 'Setas', en: 'Arrows' },
  { key: 'sets', pt: 'Conjuntos e lógica', en: 'Sets and logic' },
  { key: 'calculus', pt: 'Cálculo', en: 'Calculus' },
  { key: 'matrices', pt: 'Matrizes', en: 'Matrices' },
  { key: 'functions', pt: 'Funções', en: 'Functions' },
  { key: 'accents', pt: 'Acentos', en: 'Accents' },
  { key: 'ready', pt: 'Fórmulas prontas', en: 'Ready formulas' },
]

const G = GAP
// b is a button: tab, label (drawn), template, Portuguese, English, words,
// example
const b = (tab, label, tpl, pt, en, kw = '', ex = '') => ({ tab, label, tpl, pt, en, kw, ex })
// sym is a button of a symbol alone (its label its template)
const sym = (tab, latex, pt, en, kw = '') => b(tab, latex, latex, pt, en, kw)

/** The buttons, by tab. */
export const buttons = [
  // Básico
  b('basic', '\\frac{a}{b}', `\\frac{${G}}{${G}}`, 'Fração — a sobre b', 'Fraction — a over b', 'dividir divisão', '\\frac{1}{2}'),
  b('basic', '\\sqrt{x}', `\\sqrt{${G}}`, 'Raiz quadrada', 'Square root', 'radical', '\\sqrt{2}'),
  b('basic', 'x^{n}', `${G}^{${G}}`, 'Potência', 'Power', 'expoente elevado sobrescrito superscript exponent', 'x^{2}'),
  b('basic', 'x_{n}', `${G}_{${G}}`, 'Índice', 'Subscript', 'subscrito índice', 'a_{1}'),
  b('basic', '\\left( x \\right)', `\\left( ${G} \\right)`, 'Parênteses que crescem', 'Growing parentheses', 'parentesis', '\\left( \\frac{a}{b} \\right)'),
  b('basic', '\\left[ x \\right]', `\\left[ ${G} \\right]`, 'Colchetes que crescem', 'Growing brackets', 'colchete', '\\left[ \\frac{a}{b} \\right]'),
  b('basic', '\\left\\{ x \\right\\}', `\\left\\{ ${G} \\right\\}`, 'Chaves que crescem', 'Growing braces', 'chave', '\\left\\{ a, b \\right\\}'),
  b('basic', '\\left| x \\right|', `\\left| ${G} \\right|`, 'Valor absoluto', 'Absolute value', 'módulo modulus', '\\left| -3 \\right| = 3'),
  sym('basic', '\\pm', 'Mais ou menos', 'Plus or minus', 'mais menos'),
  sym('basic', '\\times', 'Vezes', 'Times', 'multiplicação multiplication'),
  sym('basic', '\\div', 'Dividido por', 'Divided by', 'divisão division'),
  sym('basic', '\\cdot', 'Ponto (multiplicação)', 'Dot (multiplication)', 'produto'),
  sym('basic', '\\infty', 'Infinito', 'Infinity', 'infinity'),
  sym('basic', '\\%', 'Por cento', 'Percent', 'porcentagem percent'),
  // Frações e raízes
  b('fractions', '\\frac{a}{b}', `\\frac{${G}}{${G}}`, 'Fração', 'Fraction', 'dividir', '\\frac{x+1}{2}'),
  b('fractions', '\\tfrac{a}{b}', `\\tfrac{${G}}{${G}}`, 'Fração pequena', 'Small fraction', 'pequena texto', '\\tfrac{1}{2}'),
  b('fractions', 'a/b', `${G}/${G}`, 'Fração em linha', 'Fraction in the line', 'barra', '1/2'),
  b('fractions', '\\sqrt[n]{x}', `\\sqrt[${G}]{${G}}`, 'Raiz n-ésima', 'n-th root', 'radical índice', '\\sqrt[3]{8} = 2'),
  b('fractions', '\\sqrt[3]{x}', `\\sqrt[3]{${G}}`, 'Raiz cúbica', 'Cube root', 'cúbica', '\\sqrt[3]{27}'),
  b('fractions', '\\binom{n}{k}', `\\binom{${G}}{${G}}`, 'Binomial (combinação)', 'Binomial (combination)', 'combinação coeficiente', '\\binom{5}{2} = 10'),
  // Grego
  ...[['alpha', 'alfa'], ['beta', 'beta'], ['gamma', 'gama'], ['delta', 'delta'], ['epsilon', 'épsilon'], ['theta', 'teta'],
    ['lambda', 'lambda'], ['mu', 'mi'], ['pi', 'pi'], ['sigma', 'sigma'], ['phi', 'fi'], ['omega', 'ômega']]
    .map(([en, pt]) => sym('greek', '\\' + en, pt, en, 'grego greek letra letter')),
  ...[['Gamma', 'Gama'], ['Delta', 'Delta'], ['Theta', 'Teta'], ['Lambda', 'Lambda'], ['Pi', 'Pi'], ['Sigma', 'Sigma'], ['Phi', 'Fi'], ['Omega', 'Ômega']]
    .map(([en, pt]) => sym('greek', '\\' + en, pt + ' (maiúscula)', en + ' (capital)', 'grego greek maiúscula capital')),
  // Relações
  sym('relations', '=', 'Igual', 'Equal', 'igual'),
  sym('relations', '\\neq', 'Diferente', 'Not equal', 'diferente desigual'),
  sym('relations', '\\approx', 'Aproximadamente', 'Approximately', 'aproximado'),
  sym('relations', '\\equiv', 'Equivalente (idêntico)', 'Equivalent (identical)', 'congruente idêntico'),
  sym('relations', '<', 'Menor que', 'Less than', 'menor'),
  sym('relations', '>', 'Maior que', 'Greater than', 'maior'),
  sym('relations', '\\leq', 'Menor ou igual', 'Less than or equal', 'menor igual'),
  sym('relations', '\\geq', 'Maior ou igual', 'Greater than or equal', 'maior igual'),
  sym('relations', '\\propto', 'Proporcional', 'Proportional', 'proporção'),
  sym('relations', '\\sim', 'Semelhante', 'Similar', 'til'),
  // Setas
  sym('arrows', '\\to', 'Seta para a direita (tende a)', 'Right arrow (tends to)', 'seta direita tende'),
  sym('arrows', '\\leftarrow', 'Seta para a esquerda', 'Left arrow', 'seta esquerda'),
  sym('arrows', '\\leftrightarrow', 'Seta dupla', 'Double arrow', 'seta ambos'),
  sym('arrows', '\\Rightarrow', 'Implica', 'Implies', 'implicação seta dupla'),
  sym('arrows', '\\Leftarrow', 'É implicado por', 'Is implied by', 'implicação'),
  sym('arrows', '\\Leftrightarrow', 'Se e somente se', 'If and only if', 'equivalência sse iff'),
  sym('arrows', '\\mapsto', 'Leva a (função)', 'Maps to', 'mapeia função'),
  // Conjuntos e lógica
  sym('sets', '\\in', 'Pertence', 'Element of', 'pertence elemento'),
  sym('sets', '\\notin', 'Não pertence', 'Not an element of', 'não pertence'),
  sym('sets', '\\subset', 'Contido', 'Subset', 'subconjunto contido'),
  sym('sets', '\\subseteq', 'Contido ou igual', 'Subset or equal', 'subconjunto'),
  sym('sets', '\\cup', 'União', 'Union', 'união'),
  sym('sets', '\\cap', 'Interseção', 'Intersection', 'interseção'),
  sym('sets', '\\emptyset', 'Conjunto vazio', 'Empty set', 'vazio'),
  sym('sets', '\\mathbb{N}', 'Naturais', 'Natural numbers', 'naturais conjunto'),
  sym('sets', '\\mathbb{Z}', 'Inteiros', 'Integers', 'inteiros conjunto'),
  sym('sets', '\\mathbb{Q}', 'Racionais', 'Rationals', 'racionais conjunto'),
  sym('sets', '\\mathbb{R}', 'Reais', 'Reals', 'reais conjunto'),
  sym('sets', '\\mathbb{C}', 'Complexos', 'Complex numbers', 'complexos conjunto'),
  sym('sets', '\\forall', 'Para todo', 'For all', 'qualquer todo'),
  sym('sets', '\\exists', 'Existe', 'There exists', 'existe'),
  sym('sets', '\\neg', 'Não (negação)', 'Not (negation)', 'negação'),
  sym('sets', '\\land', 'E (lógico)', 'And (logical)', 'conjunção e'),
  sym('sets', '\\lor', 'Ou (lógico)', 'Or (logical)', 'disjunção ou'),
  // Cálculo
  b('calculus', '\\lim_{x \\to a}', `\\lim_{${G} \\to ${G}} ${G}`, 'Limite', 'Limit', 'limite tende', '\\lim_{x \\to 0} \\frac{\\sin x}{x} = 1'),
  b('calculus', '\\frac{d}{dx}', `\\frac{d}{d${G}} ${G}`, 'Derivada', 'Derivative', 'derivada', '\\frac{d}{dx} x^{2} = 2x'),
  b('calculus', '\\frac{\\partial f}{\\partial x}', `\\frac{\\partial ${G}}{\\partial ${G}}`, 'Derivada parcial', 'Partial derivative', 'parcial derivada', '\\frac{\\partial f}{\\partial y}'),
  b('calculus', '\\int f', `\\int ${G} \\, d${G}`, 'Integral', 'Integral', 'integral', '\\int x \\, dx = \\frac{x^{2}}{2} + C'),
  b('calculus', '\\int_{a}^{b}', `\\int_{${G}}^{${G}} ${G} \\, d${G}`, 'Integral definida', 'Definite integral', 'integral definida limites', '\\int_{0}^{1} x \\, dx = \\frac{1}{2}'),
  b('calculus', '\\sum_{i=1}^{n}', `\\sum_{${G}}^{${G}} ${G}`, 'Somatório', 'Summation', 'soma somatório sigma', '\\sum_{i=1}^{n} i = \\frac{n(n+1)}{2}'),
  b('calculus', '\\prod_{i=1}^{n}', `\\prod_{${G}}^{${G}} ${G}`, 'Produtório', 'Product', 'produto produtório pi', '\\prod_{i=1}^{n} i = n!'),
  sym('calculus', '\\nabla', 'Nabla (gradiente)', 'Nabla (gradient)', 'gradiente'),
  sym('calculus', '\\partial', 'Parcial', 'Partial', 'parcial'),
  // Matrizes
  b('matrices', '\\begin{pmatrix} a & b \\\\ c & d \\end{pmatrix}', `\\begin{pmatrix} ${G} & ${G} \\\\ ${G} & ${G} \\end{pmatrix}`,
    'Matriz 2×2 (parênteses)', 'Matrix 2×2 (parentheses)', 'matriz', '\\begin{pmatrix} 1 & 0 \\\\ 0 & 1 \\end{pmatrix}'),
  b('matrices', '\\begin{bmatrix} a & b & c \\\\ d & e & f \\\\ g & h & i \\end{bmatrix}',
    `\\begin{bmatrix} ${G} & ${G} & ${G} \\\\ ${G} & ${G} & ${G} \\\\ ${G} & ${G} & ${G} \\end{bmatrix}`,
    'Matriz 3×3 (colchetes)', 'Matrix 3×3 (brackets)', 'matriz', ''),
  b('matrices', '\\begin{vmatrix} a & b \\\\ c & d \\end{vmatrix}', `\\begin{vmatrix} ${G} & ${G} \\\\ ${G} & ${G} \\end{vmatrix}`,
    'Determinante 2×2', 'Determinant 2×2', 'determinante', '\\begin{vmatrix} a & b \\\\ c & d \\end{vmatrix} = ad - bc'),
  b('matrices', '\\begin{cases} x & \\text{se } a \\\\ y & \\text{se } b \\end{cases}',
    `\\begin{cases} ${G} & \\text{se } ${G} \\\\ ${G} & \\text{se } ${G} \\end{cases}`,
    'Casos (função por partes)', 'Cases (piecewise)', 'casos partes chave sistema', '|x| = \\begin{cases} x & \\text{se } x \\geq 0 \\\\ -x & \\text{se } x < 0 \\end{cases}'),
  b('matrices', '\\left\\{ \\begin{aligned} x + y &= 2 \\\\ x - y &= 0 \\end{aligned} \\right.',
    `\\left\\{ \\begin{aligned} ${G} &= ${G} \\\\ ${G} &= ${G} \\end{aligned} \\right.`,
    'Sistema de equações', 'System of equations', 'sistema equações chave', ''),
  // Funções
  sym('functions', '\\sin', 'Seno (inglês)', 'Sine', 'seno'),
  sym('functions', '\\operatorname{sen}', 'Seno', 'Sine (Portuguese)', 'seno'),
  sym('functions', '\\cos', 'Cosseno', 'Cosine', 'cosseno'),
  sym('functions', '\\tan', 'Tangente (inglês)', 'Tangent', 'tangente'),
  sym('functions', '\\operatorname{tg}', 'Tangente', 'Tangent (Portuguese)', 'tangente'),
  b('functions', '\\log_{b} x', `\\log_{${G}} ${G}`, 'Logaritmo na base b', 'Logarithm base b', 'logaritmo log', '\\log_{2} 8 = 3'),
  sym('functions', '\\ln', 'Logaritmo natural', 'Natural logarithm', 'logaritmo natural neperiano'),
  sym('functions', '\\exp', 'Exponencial', 'Exponential', 'exponencial'),
  sym('functions', '\\max', 'Máximo', 'Maximum', 'máximo'),
  sym('functions', '\\min', 'Mínimo', 'Minimum', 'mínimo'),
  // Acentos
  b('accents', '\\bar{x}', `\\bar{${G}}`, 'Barra (média)', 'Bar (mean)', 'barra média', '\\bar{x} = \\frac{1}{n} \\sum x_{i}'),
  b('accents', '\\hat{x}', `\\hat{${G}}`, 'Chapéu', 'Hat', 'chapéu circunflexo estimador'),
  b('accents', '\\vec{v}', `\\vec{${G}}`, 'Vetor', 'Vector', 'vetor seta'),
  b('accents', '\\dot{x}', `\\dot{${G}}`, 'Ponto (derivada no tempo)', 'Dot (time derivative)', 'ponto'),
  b('accents', '\\overbrace{a+b}^{n}', `\\overbrace{${G}}^{${G}}`, 'Chave por cima', 'Brace above', 'chave sobre'),
  b('accents', '\\underbrace{a+b}_{n}', `\\underbrace{${G}}_{${G}}`, 'Chave por baixo', 'Brace below', 'chave sob'),
  b('accents', '\\text{texto}', '\\text{texto}', 'Texto dentro da fórmula', 'Text in the formula', 'texto palavras', 'v = \\frac{d}{t} \\text{ (velocidade)}'),
  // Fórmulas prontas
  b('ready', 'x = \\frac{-b \\pm \\sqrt{b^2 - 4ac}}{2a}', 'x = \\frac{-b \\pm \\sqrt{b^2 - 4ac}}{2a}', 'Bhaskara', 'Quadratic formula', 'bhaskara segundo grau raízes equação quadrática'),
  b('ready', 'a^2 + b^2 = c^2', 'a^2 + b^2 = c^2', 'Pitágoras', 'Pythagoras', 'pitágoras triângulo hipotenusa'),
  b('ready', '\\bar{x} = \\frac{1}{n} \\sum_{i=1}^{n} x_i', '\\bar{x} = \\frac{1}{n} \\sum_{i=1}^{n} x_i', 'Média', 'Mean', 'média aritmética'),
  b('ready', '\\sigma = \\sqrt{\\frac{1}{n} \\sum_{i=1}^{n} (x_i - \\bar{x})^2}', '\\sigma = \\sqrt{\\frac{1}{n} \\sum_{i=1}^{n} (x_i - \\bar{x})^2}',
    'Desvio padrão', 'Standard deviation', 'desvio padrão variância'),
  b('ready', 'M = C (1 + i)^t', 'M = C (1 + i)^t', 'Juros compostos', 'Compound interest', 'juros montante capital'),
  b('ready', 'A = \\pi r^2', 'A = \\pi r^2', 'Área do círculo', 'Area of a circle', 'área círculo raio'),
]

/** gaps is how many gaps (\square) a LaTeX has. */
export function gaps(latex) {
  return (String(latex || '').match(/\\square(?![A-Za-z])/g) || []).length
}

/** fold is a text without accents, lower case (for the search). */
const fold = (s) => String(s || '').normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()

/** search is the buttons whose names or words have every word of q. */
export function search(q) {
  const words = fold(q).split(/\s+/).filter((w) => w)
  if (!words.length) return []
  return buttons.filter((x) => {
    const hay = fold([x.pt, x.en, x.kw, x.label].join(' '))
    return words.every((w) => hay.includes(w))
  })
}

/** insert puts the template tpl in text at the selection [from, to): the text
 * selected into its first gap; the selection after it — its next gap, else
 * the end of what was put. */
export function insert(text, from, to, tpl) {
  const sel = text.slice(from, to)
  let put = tpl
  if (sel && put.includes(GAP)) put = put.replace(GAP, sel)
  const out = text.slice(0, from) + put + text.slice(to)
  const gap = nextGap(out, from)
  if (gap && gap[0] < from + put.length) return { text: out, from: gap[0], to: gap[1] }
  return { text: out, from: from + put.length, to: from + put.length }
}

/** nextGap is the gap after at ([from, to)); null, none. */
export function nextGap(text, at) {
  const re = /\\square(?![A-Za-z])/g
  re.lastIndex = at
  const m = re.exec(text)
  return m ? [m.index, m.index + m[0].length] : null
}

/** prevGap is the gap before at ([from, to)); null, none. */
export function prevGap(text, at) {
  const re = /\\square(?![A-Za-z])/g
  let found = null
  let m
  while ((m = re.exec(text)) && m.index < at) found = [m.index, m.index + m[0].length]
  return found
}
