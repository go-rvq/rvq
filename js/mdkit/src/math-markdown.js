// The formulas of a text in Markdown (go-rvq/rvq#51): where each is, and one
// written — for the formula panel of the Markdown editor. Which are formulas
// is as the server reads them (rvq x/markup/math.go; the same cases in the
// tests of both: x/markup/testdata/math.json): $…$ and $`…`$ in the line;
// $$…$$ alone on a line, $$ lines around it and a ```math fence, of its own;
// out of code, not \$, not money ($5 and $10). Its diagrams too: the ```mermaid
// fences (x/markup/testdata/diagrams.json).

const fenceOpen = /^ {0,3}(`{3,}|~{3,})/
const mathFence = /^( {0,3})((`{3,}|~{3,})[ \t]*math[ \t]*)$/
const diagramFence = /^( {0,3})((`{3,}(?=[^`]*$)|~{3,})[ \t]*mermaid(?:[ \t].*)?)$/
const ownLine = /^( {0,3})\$\$(.*\S.*)\$\$[ \t]*$/
const inline = /\$`([^`\n]+)`\$|\$([^\s$](?:[^$\n]*[^\s$\\])?)\$/g

// closes says whether line closes the fence (its mark, as long or more)
const closes = (line, fence) => {
  const t = line.replace(/^ +/, '')
  let n = 0
  while (t[n] === fence[0]) n++
  return n >= fence.length && !t.slice(n).trim()
}

// codeRanges are the pieces of text that are code: its fences, its `spans`
function codeRanges(text) {
  const out = []
  let fence = ''
  let start = 0
  let pos = 0
  for (const line of text.split('\n')) {
    const end = Math.min(pos + line.length + 1, text.length)
    if (!fence) {
      const m = fenceOpen.exec(line)
      if (m) { fence = m[1]; start = pos }
    } else if (closes(line, fence)) {
      out.push([start, end])
      fence = ''
    }
    pos = end
  }
  if (fence) out.push([start, text.length])
  const fences = [...out]
  const ticks = [...text.matchAll(/`+/g)].filter((m) => !within(fences, m.index))
  for (let i = 0; i < ticks.length; i++) {
    const j = ticks.findIndex((m, k) => k > i && m[0].length === ticks[i][0].length)
    if (j < 0) continue
    out.push([ticks[i].index, ticks[j].index + ticks[j][0].length])
    i = j
  }
  return out
}

const within = (ranges, i) => ranges.some(([a, b]) => i >= a && i < b)

// blocks are the formulas of their own of text
function blocks(text) {
  const lines = text.split('\n')
  const starts = []
  let pos = 0
  for (const l of lines) {
    starts.push(pos)
    pos += l.length + 1
  }
  const out = []
  // from the line i (after its indent) to the end of j, the LaTeX between
  const add = (i, j, indent, form, latex, open) => out.push({
    from: starts[i] + indent, to: starts[j] + lines[j].length, latex: latex.trim(), block: true, form, ...(open ? { open } : {}),
  })
  let fence = ''
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    if (fence) {
      if (closes(line, fence)) fence = ''
      continue
    }
    let m = mathFence.exec(line)
    if (m) {
      let j = i + 1
      while (j < lines.length && !closes(lines[j], m[3])) j++
      add(i, Math.min(j, lines.length - 1), m[1].length, 'fence', lines.slice(i + 1, j).join('\n'), m[2].trimEnd())
      i = j
      continue
    }
    m = fenceOpen.exec(line)
    if (m) {
      fence = m[1]
      continue
    }
    m = ownLine.exec(line)
    if (m) {
      add(i, i, m[1].length, 'line', m[2])
      continue
    }
    if (line.trim() === '$$') {
      const j = lines.findIndex((l, k) => k > i && l.trim() === '$$')
      if (j > 0) {
        add(i, j, line.indexOf('$'), 'lines', lines.slice(i + 1, j).join('\n'))
        i = j
      }
    }
  }
  return out
}

/** formulas are the formulas of text, in its order: { from, to (offsets,
 * their marks in), latex, block, form: 'dollar' | 'tick' | 'line' | 'lines'
 * | 'fence', open: the first line of a fence }. */
export function formulas(text) {
  const own = blocks(text)
  // the inline ones, out of those
  let rest = text
  for (const b of own) rest = rest.slice(0, b.from) + rest.slice(b.from, b.to).replace(/[^\n]/g, ' ') + rest.slice(b.to)
  const code = codeRanges(rest)
  const out = [...own]
  for (const m of rest.matchAll(inline)) {
    const to = m.index + m[0].length
    if (within(code, m.index) || rest[m.index - 1] === '\\' || /[0-9]/.test(rest[to] || '')) continue
    out.push({ from: m.index, to, latex: m[1] ?? m[2], block: false, form: m[1] === undefined ? 'dollar' : 'tick' })
  }
  return out.sort((a, b) => a.from - b.from)
}

// at is the one of all with from…to of text (the cursor, or what is chosen)
// in it; null, none
function at(all, text, from, to) {
  // what is chosen, without the spaces around it
  while (from < to && /\s/.test(text[from])) from++
  while (to > from && /\s/.test(text[to - 1])) to--
  const those = all.filter((f) => from >= f.from && to <= f.to)
  // between two, the one after the cursor
  return those[those.length - 1] || null
}

/** mathAt is the formula of text with from…to (the cursor, or what is
 * chosen) in it; null, none. */
export const mathAt = (text, from, to = from) => at(formulas(text), text, from, to)

/** diagrams are the diagrams of text, in its order: { from, to (offsets, its
 * fence in), source, block: true, form: 'fence', open: its first line }. */
export function diagrams(text) {
  const lines = text.split('\n')
  const out = []
  let pos = 0
  let fence = ''
  let own = null
  lines.forEach((line, i) => {
    const end = pos + line.length
    if (!fence) {
      const m = diagramFence.exec(line)
      const f = m ? m[3] : (fenceOpen.exec(line) || [])[1]
      // `code` that starts a line: no fence
      if (f && !(f[0] === '`' && line.trimStart().slice(f.length).includes('`'))) fence = f
      if (m) own = { from: pos + m[1].length, line: i, open: m[2].trimEnd() }
    } else if (closes(line, fence) || i === lines.length - 1) {
      if (own) {
        const to = closes(line, fence) ? i : i + 1
        out.push({ from: own.from, to: end, source: lines.slice(own.line + 1, to).join('\n').replace(/^(?:[ \t]*\n)+|\s+$/g, ''),
          block: true, form: 'fence', open: own.open })
      }
      fence = ''
      own = null
    }
    pos = end + 1
  })
  return out
}

/** diagramAt is the diagram of text with from…to in it; null, none. */
export const diagramAt = (text, from, to = from) => at(diagrams(text), text, from, to)

// oneLine is the LaTeX in one line: a comment ends with its line, so out
const oneLine = (latex) => latex.split('\n').map((l, i, all) => (i < all.length - 1 ? l.replace(/(^|[^\\])%.*$/, '$1') : l).trim())
  .filter((l) => l).join(' ')

// ownText is a formula of its own as the one there was (its fence, its
// $$ on a line), else between $$ lines
function ownText(latex, there) {
  const lines = latex.split('\n')
  if (there && there.form === 'line' && lines.length === 1) return '$$' + latex + '$$'
  if ((there && there.form === 'fence') || lines.some((l) => l.trim() === '$$')) {
    const open = (there && there.open) || '```math'
    let mark = /^(`+|~+)/.exec(open)[0]
    const rest = open.slice(mark.length)
    while (lines.some((l) => closes(l, mark))) mark += mark[0]
    return mark + rest + '\n' + latex + '\n' + mark
  }
  return '$$\n' + latex + '\n$$'
}

/** mathEdit is how text changes for value — { text: the LaTeX, block }; null,
 * the formula out — to be in the place of from…to: { from, to, insert,
 * cursor (after it) }. there: the formula that was there (mathAt), its way of
 * writing kept; a formula in the line that would not be read as it is (a $ in
 * it, money before it) is written another way, the last on a line of its own. */
export function mathEdit(text, from, to, value, there = null) {
  if (!value) return outEdit(text, from, to, there)
  const before = text.slice(0, from)
  const after = text.slice(to)
  if (!value.block) {
    const latex = oneLine(value.text)
    const forms = [['$', '$'], ['$`', '`$']]
    if (there && there.form === 'tick') forms.reverse()
    for (const [open, close] of forms) {
      const lead = /[\\$]$/.test(before) ? ' ' : ''
      const insert = lead + open + latex + close + (/^[0-9$]/.test(after) ? ' ' : '')
      const at = from + lead.length
      const end = at + open.length + latex.length + close.length
      const read = formulas(before + insert + after).find((f) => f.from === at && f.to === end)
      if (read && read.latex === latex) return { from, to, insert, cursor: end }
    }
  }
  return ownEdit(text, from, to, ownText(value.text.trim(), there && there.block ? there : null), there)
}

/** diagramEdit is how text changes for value — { text: the Mermaid source };
 * null, the diagram out — to be in the place of from…to, as mathEdit. there:
 * the diagram that was there (diagramAt), the first line of its fence kept. */
export function diagramEdit(text, from, to, value, there = null) {
  if (!value) return outEdit(text, from, to, there)
  const open = (there && there.open) || '```mermaid'
  return ownEdit(text, from, to, ownText(value.text.trim(), { form: 'fence', open }), there)
}

// outEdit takes from…to out: one of its own, a blank line after it too
function outEdit(text, from, to, there) {
  if (there && there.block) to += /^\n{0,2}/.exec(text.slice(to))[0].length
  return { from, to, insert: '', cursor: from }
}

// ownEdit puts own in the place of from…to, on lines of its own
function ownEdit(text, from, to, own, there) {
  const lead = text.slice(0, from).split('\n').pop().trim() ? '\n\n' : ''
  const rest = text.slice(to).split('\n', 1)[0].trim()
  return { from, to, insert: lead + own + (rest ? '\n\n' : there ? '' : '\n'), cursor: from + lead.length + own.length }
}
