// The blocks of a text the page draws (x/markup): its formulas —
// span[data-type=inline-math], div[data-type=block-math], their LaTeX in
// data-latex — by KaTeX, its diagrams — pre > code.language-mermaid — by
// Mermaid, its code — pre > code.language-* — by Prism (code.js), at once
// and as more come (a preview, a comment drawn); KaTeX and
// Mermaid loaded only when there is one to draw, from where the page's meta
// says — <meta name="mdkit-vendor" content='{"katex": {"src", "local",
// "integrity"}, "katex-css": …, "mermaid": …}'>: the CDN, else the app's copy
// (rvq js/api/vendor) —. What is in an editor (contenteditable) is its own.

import { drawCode, codeSel } from './code.js'
import { drawButtons, drawTabs, buttonsSel, tabsSel, printDetails, widgetStyle } from './widgets.js'

const mathSel = '[data-type="inline-math"][data-latex],[data-type="block-math"][data-latex]'
// a fence that shows a source (pre[data-fence]: a guide's) is not drawn
const diagramSel = 'pre:not([data-fence]) > code.language-mermaid'

// vendorOf is the assets of the page's meta (mdkit-vendor); {} none.
export function vendorOf(doc = (typeof document !== 'undefined' ? document : null)) {
  const meta = doc && doc.querySelector('meta[name="mdkit-vendor"]')
  try {
    return (meta && JSON.parse(meta.getAttribute('content') || '{}')) || {}
  } catch (e) {
    return {}
  }
}

const loading = {}

// load is the asset name loaded once — a script (its global then there) or a
// stylesheet —: its CDN, else its copy.
export function load(name, global, assets = vendorOf()) {
  if (global && typeof window !== 'undefined' && window[global]) return Promise.resolve(window[global])
  if (loading[name]) return loading[name]
  const a = assets[name]
  if (!a) return Promise.reject(new Error('mdkit: no asset ' + name))
  loading[name] = new Promise((resolve, reject) => {
    const style = !global
    const add = (src, integrity, onerror) => {
      const el = document.createElement(style ? 'link' : 'script')
      if (style) {
        el.rel = 'stylesheet'
        el.href = src
      } else {
        el.src = src
      }
      if (integrity) {
        el.integrity = integrity
        el.crossOrigin = 'anonymous'
      }
      el.onload = () => resolve(global ? window[global] : true)
      el.onerror = onerror
      document.head.append(el)
    }
    add(a.src, a.integrity, () => (a.local ? add(a.local, '', () => reject(new Error('mdkit: ' + name + ' not loaded'))) : reject(new Error('mdkit: ' + name))))
  })
  return loading[name]
}

// own says el is what a page draws: not in an editor (one read only too:
// tiptap's, ProseMirror)
export const own = (el) => !el.closest('[contenteditable="true"],.ProseMirror')

// renderMath draws latex in el by katex; one that does not draw, as much of
// it as KaTeX can (its command in red), and its error returned (null none).
export function renderMath(katex, latex, el, displayMode) {
  try {
    katex.render(latex, el, { displayMode, throwOnError: true })
    return null
  } catch (e) {
    katex.render(latex, el, { displayMode, throwOnError: false })
    return e
  }
}

// mathTitle tells the error of the formula drawn in el in its title, in the
// page's language — by the editors' bundle (math-errors.js:
// window.__mdkitMathErrors), where it is; not there (a page only read),
// KaTeX's own. No error: the title it gave taken out.
export function mathTitle(el, error, latex) {
  const explain = typeof window !== 'undefined' && window.__mdkitMathErrors
  if (!error || !explain) {
    if (el.hasAttribute('data-math-error')) {
      el.removeAttribute('data-math-error')
      el.removeAttribute('title')
    }
    return
  }
  const { message } = explain(error, latex, document.documentElement.lang || 'pt')
  el.title = message
  el.setAttribute('data-math-error', '')
  const own = el.querySelector('.katex-error')
  if (own) own.title = message
}

// drawMath draws the formulas under root not drawn yet.
export async function drawMath(root, assets = vendorOf()) {
  const els = [...root.querySelectorAll(mathSel)].filter((el) => !el.hasAttribute('data-drawn') && own(el))
  if (!els.length) return
  els.forEach((el) => el.setAttribute('data-drawn', 'asked'))
  let katex
  try {
    load('katex-css', '', assets).catch(() => {})
    katex = await load('katex', 'katex', assets)
  } catch (e) {
    els.forEach((el) => el.setAttribute('data-drawn', 'none'))
    return
  }
  for (const el of els) {
    try {
      const latex = el.getAttribute('data-latex') || ''
      mathTitle(el, renderMath(katex, latex, el, el.getAttribute('data-type') === 'block-math'), latex)
      el.setAttribute('data-drawn', 'drawn')
    } catch (e) {
      el.setAttribute('data-drawn', 'error')
    }
  }
}

let diagrams = 0

// diagramStyle: a diagram drawn takes no letter spacing of where it is (a
// card's text has some): Mermaid sized its labels without it.
function diagramStyle() {
  if (typeof document === 'undefined' || document.getElementById('mdkit-diagram-style')) return
  const st = document.createElement('style')
  st.id = 'mdkit-diagram-style'
  st.textContent = '.mdkit-diagram,.mdkit-diagram-edit{letter-spacing:normal}'
  document.head.append(st)
}

// drawDiagrams draws the diagrams under root not drawn yet: each code made
// its picture (an svg in div.mdkit-diagram, its source kept); one that does
// not draw stays code.
export async function drawDiagrams(root, assets = vendorOf()) {
  const codes = [...root.querySelectorAll(diagramSel)].filter((c) => !c.hasAttribute('data-drawn') && own(c))
  if (!codes.length) return
  codes.forEach((c) => c.setAttribute('data-drawn', 'asked'))
  diagramStyle()
  let mermaid
  try {
    mermaid = await load('mermaid', 'mermaid', assets)
    if (!mermaid.__mdkit) {
      const dark = typeof matchMedia !== 'undefined' && matchMedia('(prefers-color-scheme: dark)').matches
      mermaid.initialize({ startOnLoad: false, securityLevel: 'strict', theme: dark ? 'dark' : 'default' })
      mermaid.__mdkit = true
    }
  } catch (e) {
    codes.forEach((c) => c.setAttribute('data-drawn', 'none'))
    return
  }
  for (const code of codes) {
    const source = code.textContent || ''
    try {
      const { svg } = await mermaid.render('mdkit-diagram-' + (++diagrams), source)
      const div = document.createElement('div')
      div.className = 'mdkit-diagram'
      div.setAttribute('data-source', source)
      div.innerHTML = svg
      code.parentElement.replaceWith(div)
    } catch (e) {
      code.setAttribute('data-drawn', 'error')
      code.parentElement.classList.add('mdkit-diagram-error')
    }
  }
}

// drawBlocks draws the formulas, the diagrams, the code, the buttons and
// the tabs under root.
export function drawBlocks(root, assets = vendorOf()) {
  drawTabs(root, assets)
  return Promise.all([drawMath(root, assets), drawDiagrams(root, assets), drawCode(root, assets), drawButtons(root, assets)])
}

// watchBlocks draws the blocks under root now and as they come (once per
// page).
export function watchBlocks(root = (typeof document !== 'undefined' ? document.body : null), assets = vendorOf()) {
  if (!root || typeof window === 'undefined' || window.__mdkitBlocks || !Object.keys(assets).length) return
  window.__mdkitBlocks = true
  // printed, the sections that fold open (their cards) and the look of
  // the widgets there (its print rules)
  printDetails(root)
  widgetStyle()
  let timer = null
  const run = () => {
    clearTimeout(timer)
    timer = setTimeout(() => drawBlocks(root, assets), 60)
  }
  run()
  new MutationObserver((ms) => {
    if (ms.some((m) => [...m.addedNodes].some((n) => n.nodeType === 1 && (n.matches?.(mathSel + ',' + diagramSel + ',pre,' + buttonsSel + ',' + tabsSel) ||
      n.querySelector?.(mathSel + ',' + diagramSel + ',' + codeSel + ',' + buttonsSel + ',' + tabsSel))))) run()
  }).observe(root, { childList: true, subtree: true })
}
