// The windows of the tools of the Markdown editor (mdkit, go-rvq/rvq#37): in
// a panel of the host when it gives openTool — the tool's …Panel, the props
// of its dialog, the args of open —, else its dialog.
import {describe, expect, it, vi} from 'vitest'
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
  c.hidden = () => false
  return {c, opened}
}

describe('the windows of the tools of the Markdown editor', () => {
  it('in a panel of the host', () => {
    const calls: any[] = []
    const {c} = ctx((t: any, ...args: any[]) => calls.push([t, ...args]))
    const done = vi.fn()
    c.win('links', {href: 'x'}, done)
    expect(calls.length).toBe(1)
    const [t, attrs, cb] = calls[0]
    expect(t.id).toBe('md-link')
    expect(t.component).toBe(LinkPickerPanel)
    expect(t.props).toEqual({words: {title: 'L'}, targets: false, icons: true})
    expect(attrs).toEqual({href: 'x'})
    cb({href: 'y'})
    expect(done).toHaveBeenCalledWith({href: 'y'})
    c.win('tables', null, done)
    expect(calls[1][0].component).toBe(TableBuilderPanel)
    expect(calls[1][0].label).toBe('Tabela')
    expect(typeof calls[1][0].props.footnote).toBe('function')
    for (const ref of ['footnotes', 'cards', 'blocks', 'help', 'buttons', 'tabs']) {
      expect(c.toolOf(ref)).not.toBeNull()
    }
  })
  it('done with its panel expanded over the box: drawn and focused once shown', () => {
    const calls: any[] = []
    const {c} = ctx((_: any, ...args: any[]) => calls.push(args))
    const m = (MarkdownEditor as any).methods
    const box = {offsetWidth: 300}
    const cm = {getWrapperElement: () => box, refresh: vi.fn(), focus: vi.fn()}
    c.mde = {codemirror: cm}
    c.hidden = m.hidden.bind(c)
    const resized = (w: number) => { box.offsetWidth = w; m.resized.call(c) }
    resized(200)
    expect(cm.refresh).not.toHaveBeenCalled()
    c.win('links', {}, () => {})
    resized(0)
    calls[0][1]({})
    resized(200)
    expect(cm.refresh).toHaveBeenCalledTimes(1)
    expect(cm.focus).toHaveBeenCalledTimes(1)
    // closed with nothing done: drawn, the focus left where it is
    resized(0)
    resized(200)
    expect(cm.refresh).toHaveBeenCalledTimes(2)
    expect(cm.focus).toHaveBeenCalledTimes(1)
  })
  it('no host: its dialog', () => {
    const {c, opened} = ctx(null)
    c.win('links', {href: 'x'})
    expect(opened).toEqual([['dialog', {href: 'x'}]])
  })
})
