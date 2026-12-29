// The windows of the tools of the Markdown editor (mdkit, go-rvq/rvq#37): in
// a panel of the host when it gives openTool — the tool's …Panel, the props
// of its dialog, the args of open —, else its dialog.
import {describe, expect, it} from 'vitest'
import {MarkdownEditor, TableBuilderPanel, LinkPickerPanel} from '@rvq/mdkit'

const ctx = (openTool: any) => {
  const opened: any[] = []
  const c: any = {
    openTool, preview: '/preview', canImage: true, imageText: () => '', renderHTML: () => '', footnotePick: () => '',
    words: {table: 'Tabela', footnote: 'Notas'}, barWords: {link: 'Link'}, cardWords: {button: 'Card'},
    linkWords: {title: 'L'}, blockWords: {editorGuide: 'Guia'}, widgetWords: {buttons: 'Botões', tabs: 'Abas'},
    helpWords: {}, helpHref: '', selfEditor: {}, tabEditorProps: {},
    $refs: {links: {open: (...a: any[]) => opened.push(['dialog', ...a])}}
  }
  const m = (MarkdownEditor as any).methods
  c.toolOf = m.toolOf.bind(c)
  c.win = m.win.bind(c)
  return {c, opened}
}

describe('the windows of the tools of the Markdown editor', () => {
  it('in a panel of the host', () => {
    const calls: any[] = []
    const {c} = ctx((t: any, ...args: any[]) => calls.push([t, ...args]))
    const done = () => {}
    c.win('links', {href: 'x'}, done)
    expect(calls.length).toBe(1)
    const [t, attrs, cb] = calls[0]
    expect(t.id).toBe('md-link')
    expect(t.component).toBe(LinkPickerPanel)
    expect(t.props).toEqual({words: {title: 'L'}, targets: false, icons: true})
    expect(attrs).toEqual({href: 'x'})
    expect(cb).toBe(done)
    c.win('tables', null, done)
    expect(calls[1][0].component).toBe(TableBuilderPanel)
    expect(calls[1][0].label).toBe('Tabela')
    expect(typeof calls[1][0].props.footnote).toBe('function')
    for (const ref of ['footnotes', 'cards', 'blocks', 'help', 'buttons', 'tabs']) {
      expect(c.toolOf(ref)).not.toBeNull()
    }
  })
  it('no host: its dialog', () => {
    const {c, opened} = ctx(null)
    c.win('links', {href: 'x'})
    expect(opened).toEqual([['dialog', {href: 'x'}]])
  })
})
