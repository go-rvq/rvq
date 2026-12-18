// The note of a reference of a footnote in a balloon (mdkit footnoteBalloons):
// of an editor drawn to be read ([data-fn-balloons] sup.mdkit-fn-ref, its
// note the editor's [data-fn-note]) — its title ([^1]) out while shown, back
// after —; none in an editor that edits; of a text drawn (a.footnote-ref).
import {describe, expect, it} from 'vitest'
import {footnoteBalloons} from '@rvq/mdkit'

const over = (el: Element) => el.dispatchEvent(new MouseEvent('mouseover', {bubbles: true}))
const out = (el: Element) => el.dispatchEvent(new MouseEvent('mouseout', {bubbles: true}))
const balloon = () => document.querySelector('.mdkit-fn-balloon')

describe('footnoteBalloons', () => {
  footnoteBalloons()

  it('an editor drawn to be read: its note, its title out a while', () => {
    document.body.innerHTML = `<div data-fn-balloons><div class="ProseMirror">
      <p>Texto<sup class="mdkit-fn-ref" data-fn="1" title="[^1]"></sup></p>
      <div class="footnotes"><ol><li data-fn-note="1"><p>A nota.</p></li></ol></div></div></div>`
    const ref = document.querySelector('sup.mdkit-fn-ref')!
    over(ref)
    expect(balloon()?.textContent).toBe('A nota.')
    expect(ref.getAttribute('title')).toBeNull()
    out(ref)
    expect(balloon()).toBeNull()
    expect(ref.getAttribute('title')).toBe('[^1]')
  })

  it('an editor that edits: none', () => {
    document.body.innerHTML = `<div class="ProseMirror"><p>Texto<sup class="mdkit-fn-ref" data-fn="1" title="[^1]"></sup></p>
      <div class="footnotes"><ol><li data-fn-note="1"><p>A nota.</p></li></ol></div></div>`
    over(document.querySelector('sup.mdkit-fn-ref')!)
    expect(balloon()).toBeNull()
  })

  it('a text drawn: the note of its link', () => {
    document.body.innerHTML = `<p>Texto<sup><a class="footnote-ref" href="#fn-1">1</a></sup></p>
      <ol><li id="fn-1"><p>Outra nota.</p></li></ol>`
    const a = document.querySelector('a.footnote-ref')!
    over(a)
    expect(balloon()?.textContent).toBe('Outra nota.')
    out(a)
  })
})
