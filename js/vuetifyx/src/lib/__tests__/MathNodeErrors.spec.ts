// The formulas in the rich text editor of the admin (the plugin math): one
// that does not draw says why in its title, in the page's language
// (go-rvq/rvq#43); changed, its own again.
import {afterEach, describe, expect, it} from 'vitest'
import {Editor} from '@tiptap/core'
import Document from '@tiptap/extension-document'
import Paragraph from '@tiptap/extension-paragraph'
import Text from '@tiptap/extension-text'
import math from '@/lib/TipTap/plugins/math'

let editor: Editor | null = null
afterEach(() => {
  editor?.destroy()
  document.documentElement.lang = ''
})

describe('a formula of the text in error', () => {
  it('its title says why; none once right; its HTML the same', () => {
    document.documentElement.lang = 'pt-BR'
    editor = new Editor({
      element: document.createElement('div'),
      extensions: [Document, Paragraph, Text, ...(math as any).extensions({})],
      content: '<p>a <span data-type="inline-math" data-latex="x^2^3"></span></p>' +
        '<div data-type="block-math" data-latex="\\alfa"></div><div data-type="block-math" data-latex="x \\tag{1}"></div>'
    })
    const el = (sel: string) => editor!.view.dom.querySelector(sel) as HTMLElement
    expect(el('[data-type="inline-math"]').title).toContain('dois expoentes')
    expect(el('.katex-error').title).toContain('dois expoentes')
    const [unknown, tagged] = [...editor.view.dom.querySelectorAll('[data-type="block-math"]')] as HTMLElement[]
    expect(unknown.title).toContain('\\alfa não existe')
    // on a line of its own, \tag draws
    expect(tagged.title).toBe('')
    expect(tagged.querySelector('.katex-display .tag')).not.toBeNull()
    const html = editor.getHTML()
    expect(html).toContain('data-latex="x^2^3"')
    expect(html).not.toContain('title=')
    let pos = -1
    editor.state.doc.descendants((n, p) => { if (n.type.name === 'inlineMath') pos = p })
    ;(editor.commands as any).updateInlineMath({latex: 'x^{23}', pos})
    expect(el('[data-type="inline-math"]').title).toBe('')
  })
})
