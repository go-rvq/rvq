// The formula of a cell in CodeMirror: the bar of the formula of a Sheet of
// gad's formulas (table-builder.js) — highlighted, its brackets closed, the
// place of its error underlined, why shown over it. CM is
// window.RvqCodeMirror, loaded by who calls (not in mdkit's bundle).

/** rangeAt is what is underlined of an error at line and column (from 1) of
 * text: the word there — of the ( of a call, its name —, else one character;
 * at the end, the last one. */
export function rangeAt(text, line, column) {
  const lines = text.split('\n')
  const l = Math.min(Math.max(line, 1), lines.length) - 1
  const start = lines.slice(0, l).reduce((n, s) => n + s.length + 1, 0)
  const s = lines[l]
  let from = Math.min(Math.max(column, 1) - 1, s.length)
  let to = from
  const word = /^[\p{L}\p{N}_$]+/u.exec(s.slice(from))
  const call = s[from] === '(' && /[\p{L}\p{N}_$]+$/u.exec(s.slice(0, from))
  if (word) to = from + word[0].length
  else if (call) from = call.index
  else if (from < s.length) to = from + 1
  else from = Math.max(from - 1, 0)
  return { from: start + from, to: start + to }
}

/** formulaEditor is the editor of the formula text in parent: { text, label,
 * placeholder, onChange(text), onFocus(), onBlur() } → { view, setText(text),
 * mark(error), focus(), destroy() }. Enter writes nothing (Shift+Enter, a
 * line). */
export function formulaEditor(CM, parent, { text = '', label = '', onChange } = {}) {
  let setting = false
  const view = new CM.EditorView({
    parent,
    state: CM.EditorState.create({
      doc: text,
      extensions: [
        CM.keymap.of([
          { key: 'Enter', run: () => true },
          ...CM.closeBracketsKeymap, ...CM.historyKeymap, ...CM.defaultKeymap,
        ]),
        CM.history(),
        CM.drawSelection(),
        CM.bracketMatching(),
        CM.closeBrackets(),
        CM.syntaxHighlighting(CM.defaultHighlightStyle, { fallback: true }),
        CM.languages.gad(),
        CM.EditorView.lineWrapping,
        CM.EditorView.contentAttributes.of({ 'aria-label': label }),
        CM.EditorView.updateListener.of((u) => { if (u.docChanged && !setting && onChange) onChange(u.state.doc.toString()) }),
      ],
    }),
  })
  return {
    view,
    // setText: the text of another cell, or written in the cell; true, it
    // was not the one here
    setText(t) {
      const doc = view.state.doc.toString()
      if (t === doc) return false
      setting = true
      view.dispatch({ changes: { from: 0, to: doc.length, insert: t } })
      setting = false
      return true
    },
    // mark shows the error ({ message, line, column }); null, none
    mark(error) {
      const at = error && error.line
        ? [{ ...rangeAt(view.state.doc.toString(), error.line, error.column), severity: 'error', message: error.message }]
        : []
      view.dispatch(CM.setDiagnostics(view.state, at))
    },
    focus() {
      view.focus()
      view.dispatch({ selection: { anchor: view.state.doc.length } })
    },
    destroy() { view.destroy() },
  }
}
