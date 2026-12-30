// The differences of two lists of keys (the blocks of a text, its lines, its
// words), by CodeMirror's diff: each key a character.
import {diff} from '@codemirror/merge'

export interface Chunk {
  fromA: number
  toA: number
  fromB: number
  toB: number
}

// the characters a key may be: not a surrogate, which is half of one
const maxKeys = 0xd800

export function diffKeys(a: string[], b: string[]): Chunk[] {
  const ids = new Map<string, number>()
  const chars = (keys: string[]) => {
    let s = ''
    for (const k of keys) {
      let id = ids.get(k)
      if (id === undefined) ids.set(k, (id = ids.size))
      s += String.fromCharCode(id)
    }
    return s
  }
  const sa = chars(a), sb = chars(b)
  // too many to tell apart: one change
  if (ids.size >= maxKeys) return [{fromA: 0, toA: a.length, fromB: 0, toB: b.length}]
  const out: Chunk[] = []
  for (const c of diff(sa, sb)) {
    const last = out[out.length - 1]
    if (last && last.toA === c.fromA && last.toB === c.fromB) {
      last.toA = c.toA
      last.toB = c.toB
    } else out.push({fromA: c.fromA, toA: c.toA, fromB: c.fromB, toB: c.toB})
  }
  return out
}

// Point is a pair of blocks (by index) that stand at the same height; gap:
// what is over them is of one side only.
export interface Point {
  a: number
  b: number
  gap: boolean
}

export interface Space {
  height: number
  gap: boolean
}

// pointsOf are the pairs of two texts of na and nb blocks: the start and the
// end of each change, and each block the same — drawn otherwise where it is
// edited, it may have another height.
export function pointsOf(chunks: Chunk[], na: number, nb: number): Point[] {
  const out: Point[] = []
  let a = 0, b = 0
  const same = (to: number) => {
    for (; a < to; a++, b++) out.push({a, b, gap: false})
  }
  for (const c of chunks) {
    same(c.fromA)
    out.push({a: c.fromA, b: c.fromB, gap: false}, {a: c.toA, b: c.toB, gap: true})
    a = c.toA
    b = c.toB
  }
  same(Math.min(na, a + nb - b))
  return out
}

// spacers is what goes before the blocks of each side (by index) for each pair
// of points to be at the same height; topA, topB: where a block is with none.
export function spacers(points: Point[], topA: (i: number) => number, topB: (i: number) => number) {
  const a = new Map<number, Space>(), b = new Map<number, Space>()
  const add = (m: Map<number, Space>, i: number, height: number, gap: boolean) => {
    const was = m.get(i)
    m.set(i, {height: (was?.height || 0) + height, gap: gap || !!was?.gap})
  }
  let accA = 0, accB = 0
  for (const p of points) {
    const d = topA(p.a) + accA - (topB(p.b) + accB)
    if (Math.abs(d) < 1) continue
    if (d < 0) {
      add(a, p.a, -d, p.gap)
      accA -= d
    } else {
      add(b, p.b, d, p.gap)
      accB += d
    }
  }
  return {a, b}
}
