// The anchor of an annotation of a text (go-rvq/rvq#30): where it is, out
// of the document — W3C Web Annotation's TextPositionSelector and
// TextQuoteSelector —, found again when the text changed: by its position
// in the same revision; else by its quote and the text around it (the
// nearest to where it was); else none (loose: the panel says so).
import type {Node as PMNode} from '@tiptap/pm/model'

/** Anchor is where an annotation is: from == to, a point. */
export interface Anchor {
  from: number
  to: number
  /** quote is the text annotated ('' a point) */
  quote: string
  /** prefix and suffix are the text before and after it */
  prefix: string
  suffix: string
  /** revision is the text's when it was made (the application's) */
  revision?: string
}

/** Range is where an anchor is now. */
export interface Range {
  from: number
  to: number
}

/** CONTEXT is how much text before and after an anchor keeps. */
export const CONTEXT = 32

// a segment of the text of a document: its offset in the text, its position
// in the document, its length
interface Segment {
  start: number
  pos: number
  len: number
}

/** TextIndex is the text of a document — its blocks one a line, an atom
 * one character — and where each piece of it is. */
export interface TextIndex {
  text: string
  segs: Segment[]
}

/** indexDoc is the text of doc and where each piece of it is. */
export function indexDoc(doc: PMNode): TextIndex {
  let text = ''
  const segs: Segment[] = []
  let blocks = 0
  doc.descendants((node, pos) => {
    if (node.isBlock && node.isTextblock) {
      // a line a block: a new line before each but the first
      if (blocks++) text += '\n'
      return true
    }
    if (node.isText) {
      segs.push({start: text.length, pos, len: node.text!.length})
      text += node.text
      return false
    }
    if (node.isInline && node.isLeaf) {
      segs.push({start: text.length, pos, len: 1})
      text += '￼'
      return false
    }
    return true
  })
  return {text, segs}
}

/** posAt is the position in the document of the offset of the text of ix
 * (an end: after the piece before it). */
export function posAt(ix: TextIndex, offset: number, end = false): number {
  for (const s of ix.segs) {
    if (offset < s.start + s.len || (end && offset === s.start + s.len)) {
      return s.pos + Math.max(0, offset - s.start)
    }
  }
  const last = ix.segs[ix.segs.length - 1]
  return last ? last.pos + last.len : 0
}

/** offsetAt is the offset in the text of ix of the position pos. */
export function offsetAt(ix: TextIndex, pos: number): number {
  let best = 0
  for (const s of ix.segs) {
    if (pos < s.pos) break
    best = s.start + Math.min(pos - s.pos, s.len)
  }
  return best
}

/** makeAnchor is the anchor of from…to of doc (of revision). */
export function makeAnchor(doc: PMNode, from: number, to: number, revision?: string): Anchor {
  const ix = indexDoc(doc)
  const a = offsetAt(ix, from), b = offsetAt(ix, to)
  return {
    from, to,
    quote: ix.text.slice(a, b),
    prefix: ix.text.slice(Math.max(0, a - CONTEXT), a),
    suffix: ix.text.slice(b, b + CONTEXT),
    revision
  }
}

// common is how many characters a and b have in common from their ends
// (dir -1: their ends; 1: their starts)
function common(a: string, b: string, dir: 1 | -1): number {
  let n = 0
  while (n < a.length && n < b.length) {
    const x = dir > 0 ? a[n] : a[a.length - 1 - n]
    const y = dir > 0 ? b[n] : b[b.length - 1 - n]
    if (x !== y) break
    n++
  }
  return n
}

// occurrences are the offsets of s in text
function occurrences(text: string, s: string): number[] {
  const out: number[] = []
  if (!s) return out
  for (let i = text.indexOf(s); i >= 0; i = text.indexOf(s, i + 1)) out.push(i)
  return out
}

/** resolveAnchor is where a is in doc now (its revision, revision): null,
 * not found (loose). */
export function resolveAnchor(doc: PMNode, a: Anchor, revision?: string): Range | null {
  const size = doc.content.size
  if (revision && a.revision === revision && a.from <= a.to && a.to <= size &&
    doc.textBetween(a.from, a.to, '\n', '￼') === a.quote) {
    return {from: a.from, to: a.to}
  }
  const ix = indexDoc(doc)
  const was = offsetAt(ix, Math.min(a.from, size))
  // each place it may be: its context in common, the nearest to where it was
  const score = (start: number, end: number) =>
    common(ix.text.slice(Math.max(0, start - CONTEXT), start), a.prefix, -1) +
    common(ix.text.slice(end, end + CONTEXT), a.suffix, 1) -
    Math.abs(start - was) / 10000
  let best: {start: number, end: number, score: number} | null = null
  const consider = (start: number, end: number) => {
    const s = score(start, end)
    if (!best || s > best.score) best = {start, end, score: s}
  }
  if (a.quote) {
    for (const i of occurrences(ix.text, a.quote)) consider(i, i + a.quote.length)
  } else {
    // a point: between the end of its prefix and the start of its suffix
    const head = a.prefix.slice(-16), tail = a.suffix.slice(0, 16)
    if (head || tail) {
      for (const i of occurrences(ix.text, head + tail)) consider(i + head.length, i + head.length)
      if (!best && head) for (const i of occurrences(ix.text, head)) consider(i + head.length, i + head.length)
      if (!best && tail) for (const i of occurrences(ix.text, tail)) consider(i, i)
    }
  }
  if (!best) return null
  const b = best as {start: number, end: number}
  const from = posAt(ix, b.start, b.start === b.end)
  return {from, to: b.start === b.end ? from : posAt(ix, b.end, true)}
}
