// The editor of a content (go-rvq/rvq#37): vx-content-editor is the rich one
// or the Markdown one by its format, its other attributes theirs; the
// structure of a text of Markdown, its headings out of its code.
import {describe, expect, it, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {h} from 'vue'
import {markdownHeadings} from '@/lib/MarkdownEditor/headings'

// the editors themselves (their dependencies) out: what they are given
vi.mock('@/lib/MarkdownEditor/VXMarkdownEditor.vue', () => ({
  default: {name: 'VXMarkdownEditor', inheritAttrs: false, setup: (_: any, {attrs}: any) => () =>
    h('div', {'data-md': '', 'data-label': attrs.label, 'data-preview': attrs.preview})}
}))
vi.mock('@/lib/TipTap/VXTipTapEditor', () => ({
  default: {name: 'VXTipTapEditor', inheritAttrs: false, setup: (_: any, {attrs}: any) => () =>
    h('div', {'data-rich': '', 'data-label': attrs.label})}
}))
const {default: VXContentEditor} = await import('@/lib/ContentEditor/VXContentEditor.vue')

describe('vx-content-editor', () => {
  it('Markdown by its format, its attributes the editor\'s', () => {
    const w = mount(VXContentEditor as any, {props: {format: 'markdown'}, attrs: {label: 'Texto', preview: '/p'}})
    expect(w.find('[data-md]').attributes('data-label')).toBe('Texto')
    expect(w.find('[data-md]').attributes('data-preview')).toBe('/p')
    expect(w.find('[data-rich]').exists()).toBe(false)
  })
  it('rich by default', () => {
    const w = mount(VXContentEditor as any, {attrs: {label: 'Texto'}})
    expect(w.find('[data-rich]').attributes('data-label')).toBe('Texto')
    expect(w.find('[data-md]').exists()).toBe(false)
  })
})

describe('markdownHeadings', () => {
  it('the headings, out of the blocks of code', () => {
    const text = ['# Um', 'texto', '## Dois ##', '```', '# não', '```', '~~~', '## nem', '~~~', '   ### Três', '#sem espaço', '####### sete'].join('\n')
    expect(markdownHeadings(text)).toEqual([
      {level: 1, text: 'Um', line: 0},
      {level: 2, text: 'Dois', line: 2},
      {level: 3, text: 'Três', line: 9}
    ])
  })
})
