// The panels Notes and Citations of the rich text editor (go-rvq/rvq#37):
// the footnotes by their numbers — their text, how many references, a
// reference with no text and a note with no reference told —, the citations
// with their names (unavailable in red); followed as the text changes; a
// row clicked, the place in the text selected; ✎ the builder or the dialog
// on it.
import {afterEach, describe, expect, it} from 'vitest'
import {h, nextTick} from 'vue'
import {Editor} from '@tiptap/core'
import Document from '@tiptap/extension-document'
import Paragraph from '@tiptap/extension-paragraph'
import Text from '@tiptap/extension-text'
import {tiptapPlugins} from '@/lib/TipTap/plugins'
import NotesPanel from '@/lib/TipTap/components/NotesPanel.vue'
import CitationsPanel from '@/lib/TipTap/components/CitationsPanel.vue'
import {mountTemplate} from '@/lib/__tests__/testutils'

const ticks = async (n = 3) => { for (let i = 0; i < n; i++) await nextTick() }

let editor: Editor | null = null
afterEach(() => editor?.destroy())

const make = (names: string[], content: string, ctx: Record<string, any> = {}) => {
  const exts = tiptapPlugins(names).flatMap((p) => p.extensions!({t: (k: string) => k, ...ctx} as any))
  editor = new Editor({element: document.createElement('div'), extensions: [Document, Paragraph, Text, ...exts], content})
  return editor
}

// goldmark's: sup > a.footnote-ref, div.footnotes > ol > li#fn:label
const notesHTML = '<p>Um<sup id="fnref:a"><a href="#fn:a" class="footnote-ref">1</a></sup> dois<sup id="fnref:b"><a href="#fn:b" class="footnote-ref">2</a></sup>' +
  ' três<sup id="fnref1:a"><a href="#fn:a" class="footnote-ref">1</a></sup></p>' +
  '<div class="footnotes"><ol><li id="fn:a"><p>A <b>nota</b> um. <img src="x" onerror="window.__fnXSS=1"></p></li><li id="fn:z"><p>Solta.</p></li></ol></div>'

describe('the panels Notes and Citations', () => {
  it('the notes: numbers, texts, references; clicked, edited, followed', async () => {
    const ed = make(['footnotes'], notesHTML)
    const opened: any[] = []
    ;(ed.storage as any).mdkitFootnotes.open = (label?: string, pos?: number | null) => opened.push([label, pos])
    const w = mountTemplate({render: () => h(NotesPanel, {editor: ed as any})} as any, {})
    await ticks()
    const rows = w.findAll('[data-note]')
    expect(rows.map((r) => r.attributes('data-note'))).toEqual(['a', 'b', 'z'])
    expect(rows[0].text()).toContain('A nota um.')
    expect(rows[0].find('[data-note-refs]').attributes('data-note-refs')).toBe('2')
    // b: no text; z: no reference
    expect(rows[1].find('[data-note-no-text]').exists()).toBe(true)
    expect(rows[2].find('[data-note-no-ref]').exists()).toBe(true)
    // the HTML of a note is never run
    await new Promise((r) => setTimeout(r, 20))
    expect((window as any).__fnXSS).toBeUndefined()

    // clicked: its first reference selected
    await rows[1].trigger('click')
    expect((ed.state.selection as any).node?.attrs.label).toBe('b')
    // ✎: the builder on it (its reference); a note with no reference, on it alone
    await rows[0].find('[data-note-edit]').trigger('click')
    await rows[2].trigger('click')
    expect(opened).toEqual([['a', 3], ['z', null]])

    // followed: a reference taken out
    let bPos = -1
    ed.state.doc.descendants((n, pos) => { if (n.type.name === 'footnoteRef' && n.attrs.label === 'b') bPos = pos })
    ed.chain().setNodeSelection(bPos).deleteSelection().run()
    await ticks()
    expect(w.findAll('[data-note]').map((r) => r.attributes('data-note'))).toEqual(['a', 'z'])
  })

  it('the citations: their names, unavailable in red; clicked, edited', async () => {
    const ed = make(['citations'], '<p>Como diz <span data-type="citation" data-key="silva2020" data-locator="p. 23">x</span>' +
      ' e <span data-type="citation" data-key="gone">y</span>.</p>',
    {citations: [{key: 'silva2020', title: 'História'}], citationTitles: {silva2020: {title: 'Silva (2020)'}}})
    const opened: any[] = []
    ;(ed.storage as any).citations.open = (a: any, pos: number | null) => opened.push([a.key, pos])
    const w = mountTemplate({render: () => h(CitationsPanel, {editor: ed as any})} as any, {})
    await ticks()
    let rows = w.findAll('[data-citation-row]')
    expect(rows.map((r) => r.find('.v-list-item-title').text())).toEqual(['Silva (2020), p. 23', '[@gone]'])
    // its name came: unavailable, red, why in its tooltip
    ed.commands.setCitationTitles({gone: {title: 'Gone', state: 'unavailable', hint: 'removed'}})
    await ticks()
    rows = w.findAll('[data-citation-row]')
    expect(rows[1].find('.v-list-item-title').text()).toBe('Gone')
    expect(rows[1].find('.v-list-item-title').classes()).toContain('text-error')
    expect(rows[1].find('.v-list-item-title').attributes('title')).toBe('removed')
    await rows[1].trigger('click')
    expect((ed.state.selection as any).node?.attrs.key).toBe('gone')
    await rows[0].find('[data-citation-edit]').trigger('click')
    expect(opened).toEqual([['silva2020', 10]])
  })

  it('none: told', async () => {
    const ed = make(['footnotes', 'citations'], '<p>a</p>')
    const w = mountTemplate({render: () => [h(NotesPanel, {editor: ed as any}), h(CitationsPanel, {editor: ed as any})]} as any, {})
    await ticks()
    expect(w.find('[data-vx-notes]').text()).toBe('No footnotes yet.')
    expect(w.find('[data-vx-citations]').text()).toBe('No citations yet.')
  })
})
