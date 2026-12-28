// The LaTeX of a formula in CodeMirror (go-rvq/rvq#43): the editor of the
// formula panel expanded (block-dialog.js) — its commands, braces, numbers
// and comments highlighted, ( [ { and \left( closed as they are written, the
// pair of the brace at the cursor shown, its lines numbered; the gaps of
// the palette drawn as □, Tab and Shift+Tab between them; the place of the
// error underlined and in the margin. CM is window.RvqCodeMirror, loaded by
// who calls (not in mdkit's bundle).
import { GAP, nextGap, prevGap } from '../math-palette.js'

// mathGaps draws each \square of the LaTeX as □: one piece for the cursor
export function mathGaps(CM) {
  class Gap extends CM.WidgetType {
    eq() { return true }
    toDOM() {
      const el = document.createElement('span')
      el.className = 'mdkit-gap'
      el.textContent = '□'
      el.title = GAP
      return el
    }
    ignoreEvent() { return false }
  }
  const find = new CM.MatchDecorator({
    regexp: /\\square(?![A-Za-z])/g,
    decoration: CM.Decoration.replace({ widget: new Gap() }),
  })
  return CM.ViewPlugin.fromClass(class {
    constructor(view) { this.gaps = find.createDeco(view) }
    update(u) { this.gaps = find.updateDeco(u, this.gaps) }
  }, {
    decorations: (v) => v.gaps,
    provide: (plugin) => CM.EditorView.atomicRanges.of((view) => view.plugin(plugin)?.gaps || CM.Decoration.none),
  })
}

// jumpGap goes to the next gap of the view (dir 1), or the one before (-1);
// none there, false: Tab as it is
export function jumpGap(view, dir) {
  const { main } = view.state.selection
  const text = view.state.doc.toString()
  const g = dir > 0 ? nextGap(text, main.to) : prevGap(text, main.from)
  if (!g) return false
  view.dispatch({ selection: { anchor: g[0], head: g[1] }, scrollIntoView: true })
  return true
}

// the delimiters of \left and the ones \right closes them with
const rights = { '(': ')', '[': ']', '|': '|', '{': '\\}' }

/** closing is what goes after the cursor when typed is written after before:
 * \left( asks \right), \{ asks \}; null, not one of these. */
export function closing(before, typed) {
  const slashes = /\\*$/.exec(before)[0].length
  if (typed === '{') {
    if (slashes % 2 === 0) return null
    return /\\left\\$/.test(before) ? '\\right\\}' : '\\}'
  }
  if (rights[typed] && /(^|[^\\])(\\\\)*\\left$/.test(before)) return '\\right' + rights[typed]
  return null
}

// closeDelimiters writes what closing says, the selection between
function closeDelimiters(CM) {
  return CM.EditorView.inputHandler.of((view, from, to, typed) => {
    if (view.composing || view.state.readOnly) return false
    const close = closing(view.state.sliceDoc(Math.max(0, from - 24), from), typed)
    if (close === null) return false
    const inside = view.state.sliceDoc(from, to)
    view.dispatch({
      changes: { from, to, insert: typed + inside + close },
      selection: { anchor: from + typed.length, head: from + typed.length + inside.length },
      userEvent: 'input.type', scrollIntoView: true,
    })
    return true
  })
}

/** mathEditor is the editor of a LaTeX in parent: { text, from, to (its
 * selection), label, onChange(text), onApply() (Ctrl+Enter) } → { view,
 * selection(), select(from, to), setText(text), mark(error), destroy() }. */
export function mathEditor(CM, parent, { text = '', from = 0, to = from, label = 'LaTeX', onChange, onApply } = {}) {
  const view = new CM.EditorView({
    parent,
    state: CM.EditorState.create({
      doc: text,
      selection: { anchor: from, head: to },
      extensions: [
        CM.keymap.of([
          { key: 'Tab', run: (v) => jumpGap(v, 1), shift: (v) => jumpGap(v, -1) },
          { key: 'Mod-Enter', stopPropagation: true, run: () => { if (onApply) onApply(); return true } },
          ...CM.closeBracketsKeymap, ...CM.historyKeymap, ...CM.defaultKeymap,
        ]),
        CM.history(),
        CM.lineNumbers(),
        CM.lintGutter(),
        CM.drawSelection(),
        CM.bracketMatching(),
        closeDelimiters(CM),
        // not the quotes: x' is a prime
        CM.EditorState.languageData.of(() => [{ closeBrackets: { brackets: ['(', '[', '{'] } }]),
        CM.closeBrackets(),
        CM.syntaxHighlighting(CM.defaultHighlightStyle, { fallback: true }),
        CM.languages.latex(),
        mathGaps(CM),
        CM.EditorView.lineWrapping,
        CM.EditorView.contentAttributes.of({ 'aria-label': label }),
        CM.EditorView.updateListener.of((u) => { if (u.docChanged && onChange) onChange(u.state.doc.toString()) }),
      ],
    }),
  })
  return {
    view,
    selection() {
      const { main } = view.state.selection
      return { from: main.from, to: main.to }
    },
    select(a, b) {
      const n = view.state.doc.length
      view.dispatch({ selection: { anchor: Math.min(a, n), head: Math.min(b, n) }, scrollIntoView: true })
      view.focus()
    },
    setText(t) {
      const doc = view.state.doc.toString()
      if (t !== doc) view.dispatch({ changes: { from: 0, to: doc.length, insert: t } })
    },
    // mark shows the error ({ message, from, to }: math-errors.js) at its
    // place, one at the end of the LaTeX on its last character; null, none
    mark(error) {
      const n = view.state.doc.length
      const at = error && error.from !== null && n
        ? [{ from: Math.min(error.from, error.from === error.to ? n - 1 : n), to: Math.min(Math.max(error.to, 1), n), severity: 'error', message: error.message }]
        : []
      view.dispatch(CM.setDiagnostics(view.state, at))
    },
    destroy() { view.destroy() },
  }
}
