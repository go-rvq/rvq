// The windows of the buttons of pro-tiptap (Link, Image, Video) and the
// preview in the panel of the editor's host (go-rvq/rvq#37): the click on
// the button opens the tool in the right panel, its actions in the host's
// header; Apply changes the text where the cursor was; without a host, the
// dialog of before.
import {afterEach, beforeAll, describe, expect, it} from 'vitest'
import {defineComponent, h, markRaw, nextTick} from 'vue'
import {Editor} from '@tiptap/core'
import Document from '@tiptap/extension-document'
import Paragraph from '@tiptap/extension-paragraph'
import Text from '@tiptap/extension-text'
import Link from '@tiptap/extension-link'
import {EditorPanels} from '@/lib/TipTap/EditorPanels'
import {linkOpener, PreviewPanel, toolDialog} from '@/lib/TipTap/components/toolDialogs'
import {mountTemplate} from '@/lib/__tests__/testutils'
import {tiptapPlugins} from '@/lib/TipTap/plugins'
import CitationAction from '@/lib/TipTap/components/CitationAction.vue'

const ticks = async (n = 6) => { for (let i = 0; i < n; i++) await nextTick() }

let editor: Editor | null = null
afterEach(() => editor?.destroy())

beforeAll(() => {
  if (window.localStorage) return
  const data = new Map<string, string>()
  Object.defineProperty(window, 'localStorage', {
    configurable: true,
    value: {
      getItem: (k: string) => (data.has(k) ? data.get(k)! : null),
      setItem: (k: string, v: string) => void data.set(k, String(v)),
      removeItem: (k: string) => void data.delete(k),
      clear: () => data.clear()
    }
  })
})

// the fallback: the dialog of before
const Fallback = defineComponent({render: () => h('div', {'data-fallback': ''}, 'dialog')})
const LinkTool = toolDialog(Fallback, linkOpener)

// a button of the bar: the dialogComponent as its child (activator parent)
const button = (ed: Editor) => h('button', {class: 'v-btn', 'data-btn': 'link'}, [h(LinkTool, {editor: ed})])

describe('tool dialogs', () => {
  it('the link in the panel of the host: applied on the text chosen', async () => {
    const ed = editor = new Editor({element: document.createElement('div'), extensions: [Document, Paragraph, Text, Link],
      content: '<p>hello world</p>'})
    ed.commands.setTextSelection({from: 7, to: 12})
    const w = mountTemplate({
      render: () => h(EditorPanels, {panels: [], storageKey: 'test.tools'}, {default: () => button(ed)})
    } as any, {})
    await ticks()
    expect(w.find('[data-fallback]').exists()).toBe(false)
    await w.find('[data-btn="link"]').trigger('click')
    await ticks()
    expect(w.find('[data-extra-open="link"]').attributes('data-open')).toBe('true')
    // the cursor moved while the panel is open: Apply on the text chosen
    ed.commands.setTextSelection(1)
    await w.find('[data-link-panel] [data-link-href] input').setValue('https://example.com/')
    await w.find('[data-ep-header="link"] [data-link-apply]').trigger('click')
    await ticks()
    expect(ed.getHTML()).toContain('hello <a target="_blank" rel="noopener noreferrer nofollow" href="https://example.com/">world</a>')
    expect(w.find('[data-extra-open="link"]').exists()).toBe(false)

    // on the link: Remove takes it out
    ed.commands.setTextSelection(9)
    await w.find('[data-btn="link"]').trigger('click')
    await ticks()
    expect((w.find('[data-link-panel] [data-link-href] input').element as HTMLInputElement).value).toBe('https://example.com/')
    await w.find('[data-ep-header="link"] [data-link-remove]').trigger('click')
    await ticks()
    expect(ed.getHTML()).toBe('<p>hello world</p>')
  })

  it('without a host: the dialog of before', async () => {
    const ed = editor = new Editor({element: document.createElement('div'), extensions: [Document, Paragraph, Text, Link], content: '<p>a</p>'})
    const w = mountTemplate({render: () => button(ed)} as any, {})
    await ticks()
    expect(w.find('[data-fallback]').exists()).toBe(true)
    expect(w.find('[data-tool-dialog]').exists()).toBe(false)
  })

  it('the preview in the panel: the slot drawn while open', async () => {
    const Preview = markRaw(defineComponent({props: {editor: Object}, render: () => h('div', {'data-x': 'preview'}, 'the preview')}))
    const w = mountTemplate({
      render: () => h(EditorPanels, {panels: [], storageKey: 'test.tools', ref: 'host'}, {default: () => h('div', 'text')})
    } as any, {})
    await ticks()
    const host: any = (w.vm as any).$refs.host
    await host.tool({id: 'preview', label: 'Preview', icon: 'mdi-eye', component: PreviewPanel, props: {title: 'Preview', component: Preview}})
    await ticks()
    expect(w.find('[data-preview-panel] [data-x="preview"]').text()).toBe('the preview')
    expect(w.find('[data-ep-header="preview"] [data-ep-title]').text()).toBe('Preview')
    await w.find('[data-ep-close="preview"]').trigger('click')
    await ticks()
    expect(w.find('[data-x="preview"]').exists()).toBe(false)
  })

  it('the citation in the panel: inserted where the cursor was; changed, removed', async () => {
    const exts = tiptapPlugins(['citations']).flatMap((p) => p.extensions!({t: (k: string) => k,
      citations: [{key: 'silva2020', title: 'História'}]} as any))
    const ed = editor = new Editor({element: document.createElement('div'), extensions: [Document, Paragraph, Text, ...exts],
      content: '<p>Como diz o autor.</p>'})
    const w = mountTemplate({
      render: () => h(EditorPanels, {panels: [], storageKey: 'test.tools'}, {default: () => h(CitationAction, {editor: ed as any})})
    } as any, {})
    await ticks()
    const open = (ed.storage as any).citations.open
    ed.commands.setTextSelection(9)
    open({key: 'silva2020', locator: 'p. 2'})
    await ticks()
    expect(w.find('[data-extra-open="citation"]').attributes('data-open')).toBe('true')
    expect((w.find('[data-citation-panel] [data-citation-locator] input').element as HTMLInputElement).value).toBe('p. 2')
    // the cursor moved meanwhile: inserted where it was
    ed.commands.setTextSelection(1)
    await w.find('[data-ep-header="citation"] [data-citation-apply]').trigger('click')
    await ticks()
    expect(ed.getHTML()).toBe('<p>Como diz<span data-key="silva2020" data-locator="p. 2" data-type="citation" class="citation">[@silva2020, p. 2]</span> o autor.</p>')

    // the one there: changed, then removed
    open({key: 'silva2020', locator: 'p. 2'}, 9)
    await ticks()
    await w.find('[data-citation-panel] [data-citation-locator] input').setValue('p. 9')
    await w.find('[data-ep-header="citation"] [data-citation-apply]').trigger('click')
    await ticks()
    expect(ed.getHTML()).toContain('data-locator="p. 9"')
    open({key: 'silva2020', locator: 'p. 9'}, 9)
    await ticks()
    await w.find('[data-ep-header="citation"] [data-citation-remove]').trigger('click')
    await ticks()
    expect(ed.getHTML()).toBe('<p>Como diz o autor.</p>')
  })
})
