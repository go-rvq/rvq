import {describe, expect, it} from 'vitest'
import {Schema} from '@tiptap/pm/model'
import {indexDoc, makeAnchor, posAt, resolveAnchor} from './anchor'
import {safeColor} from './extension'

// a document of paragraphs
const schema = new Schema({
  nodes: {
    doc: {content: 'block+'},
    paragraph: {group: 'block', content: 'inline*'},
    text: {group: 'inline'},
    atom: {group: 'inline', inline: true, atom: true}
  }
})
const doc = (...ps: string[]) => schema.node('doc', null, ps.map((p) => schema.node('paragraph', null, p ? [schema.text(p)] : [])))
// where s is in d (its n-th), as positions
const find = (d: any, s: string, n = 0) => {
  const ix = indexDoc(d)
  let i = -1
  for (let k = 0; k <= n; k++) i = ix.text.indexOf(s, i + 1)
  return {from: posAt(ix, i), to: posAt(ix, i + s.length, true)}
}
const text = (d: any, r: {from: number, to: number} | null) => r && d.textBetween(r.from, r.to)

// The anchor of an annotation: its quote and its context; found by its
// position in the same revision, by its quote and context when the text
// changed (the right one of many), a point between its context; none when
// its text is gone.
describe('annotation anchors', () => {
  it('indexes the text: a line a block, an atom a character', () => {
    const d = schema.node('doc', null, [
      schema.node('paragraph', null, [schema.text('ab'), schema.node('atom'), schema.text('c')]),
      schema.node('paragraph', null, [schema.text('de')])])
    expect(indexDoc(d).text).toBe('ab￼c\nde')
  })

  it('keeps the quote and the context', () => {
    const d = doc('O tema é antigo e importante.', 'Outro parágrafo.')
    const r = find(d, 'antigo')
    const a = makeAnchor(d, r.from, r.to, 'r1')
    expect(a).toMatchObject({quote: 'antigo', prefix: 'O tema é ', suffix: ' e importante.\nOutro parágrafo.', revision: 'r1'})
    expect(resolveAnchor(d, a, 'r1')).toEqual(r)
  })

  it('finds it again when the text changed: the right one of many', () => {
    const d = doc('Um caso. Outro caso, o segundo. Fim.')
    const r = find(d, 'caso', 1)
    const a = makeAnchor(d, r.from, r.to, 'r1')
    const d2 = doc('Prefácio novo.', 'Um caso. Outro caso, o segundo. Fim.')
    const at = resolveAnchor(d2, a, 'r2')
    expect(text(d2, at)).toBe('caso')
    expect(at).toEqual(find(d2, 'caso', 1))
  })

  it('a point: between its context', () => {
    const d = doc('Antes do ponto depois.')
    const r = find(d, 'depois')
    const a = makeAnchor(d, r.from, r.from, 'r1')
    expect(a.quote).toBe('')
    const d2 = doc('Linha nova.', 'Antes do ponto depois.')
    const at = resolveAnchor(d2, a, 'r2')!
    expect(at.from).toBe(at.to)
    expect(at.from).toBe(find(d2, 'depois').from)
  })

  it('none when its text is gone', () => {
    const d = doc('Um texto que some.')
    const r = find(d, 'some')
    const a = makeAnchor(d, r.from, r.to, 'r1')
    expect(resolveAnchor(doc('Tudo outro.'), a, 'r2')).toBeNull()
  })
})

// The colour of an author: a colour only reaches the style of a mark.
describe('annotation colours', () => {
  it('keeps colours, drops anything else', () => {
    expect(safeColor('#1e88e5')).toBe('#1e88e5')
    expect(safeColor('rgb(1, 2, 3)')).toBe('rgb(1, 2, 3)')
    expect(safeColor('hsl(10 20% 30%)')).toBe('hsl(10 20% 30%)')
    for (const bad of ['red; background: url(//x)', '#fff;position:fixed', 'expression(alert(1))', '', undefined]) {
      expect(safeColor(bad as any)).toBe('#ffb300')
    }
  })
})
