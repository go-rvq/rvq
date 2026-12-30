// A folder of the changes: its arrow opens and closes it, a click on its name
// opens its tab — the form of what changed in it, the two versions.
import {beforeEach, describe, expect, it} from 'vitest'
import {mount} from '@vue/test-utils'
import {createVuetify} from 'vuetify'
import {defineComponent, h, nextTick, reactive} from 'vue'
import {DiffBrowser} from '@gad-lang/git-vuetify/diff'

Range.prototype.getClientRects ??= () => [] as unknown as DOMRectList
globalThis.ResizeObserver ??= class { observe() {} unobserve() {} disconnect() {} } as any
const wait = () => new Promise((r) => setTimeout(r, 40))
beforeEach(() => { document.body.innerHTML = '' })

const file = (path: string, more = {}) => ({path, status: 'M', old: 'o', new: 'n', editKey: 'e.' + path, keepKey: 'k.' + path, ...more})
const files = [file('Options/Page/Look/Color'), file('Options/Page/Look/Size'), file('Options/Page/Title'), file('Other/Name')]

async function open(given: Record<string, any> = {}) {
  const edited = reactive<Record<string, any>>({})
  const w = mount(defineComponent({render: () => h('div', {style: 'width:900px;height:600px'}, h(DiffBrowser, {
    files, edited, both: true, parts: true, ordered: true, folders: true, altView: () => true, ...given
  } as any, {view: ({file}: any) => h('div', {'data-view': file.path, 'data-in': String(!!file.inFolder)})}))}), {
    attachTo: document.body, global: {plugins: [createVuetify()]},
  })
  await nextTick()
  await wait()
  const $ = (s: string) => document.querySelector(s) as HTMLElement
  const all = (s: string, a: string) => [...document.querySelectorAll(s)].map((e) => e.getAttribute(a))
  const click = async (s: string) => { $(s).click(); await wait() }
  return {w, edited, $, all, click}
}

describe('a folder of the changes', () => {
  it('its arrow opens and closes it, its name opens its form', async () => {
    const {w, $, all, click} = await open()
    const rows = () => all('.vx-diff-tree-row', 'title')
    expect(rows().length).toBe(8)
    // its arrow: no tab
    await click('[data-diff-dir="Options/Page"] [data-diff-toggle]')
    expect(rows()).toEqual(['Options', 'Options/Page', 'Other', 'Other/Name'])
    expect($('[data-diff-folder]')).toBeNull()
    // its name: its tab, closed as it is
    await click('[data-diff-dir="Options/Page"] .vx-diff-tree-name')
    expect(rows().length).toBe(4)
    expect($('[data-diff-folder]').dataset.diffFolder).toBe('Options/Page')
    expect($('[data-diff-dir="Options/Page"]').className).toContain('vx-diff-tree-active')
    expect(all('[data-diff-folder] [data-view]', 'data-view')).toEqual(files.slice(0, 3).map((f) => f.path))
    expect([...document.querySelectorAll('[data-diff-folder-group]')].map((e) => e.textContent)).toEqual(['Look'])
    await click('[data-diff-dir="Options/Page"] [data-diff-toggle]')
    expect(rows().length).toBe(8)
    w.unmount()
  })

  it('what the page draws of a file is of one tab at a time', async () => {
    const {w, $, all, click} = await open()
    const drawn = () => all('[data-view="Options/Page/Look/Color"]', 'data-in')
    expect(drawn()).toEqual(['false'])
    await click('[data-diff-dir="Options"]')
    expect(drawn()).toEqual(['true'])
    await click('[data-diff-folder] [data-diff-open-file]')
    expect(drawn()).toEqual(['false'])
    expect($('.vx-diff-tree-active').dataset.diffPath).toBe('Options/Page/Look/Color')
    w.unmount()
  })

  it('chosen whole, each side taken', async () => {
    const {w, edited, $, click} = await open()
    await click('[data-diff-dir="Options/Page"]')
    await click('[data-diff-folder] [data-diff-folder-check]')
    expect(Object.keys(edited)).toEqual(files.slice(0, 3).map((f) => f.keepKey))
    await click('[data-diff-folder] [data-diff-take-new]')
    expect({...edited}).toEqual({})
    await click('[data-diff-folder] [data-diff-take-old]')
    expect({...edited}).toEqual(Object.fromEntries(files.slice(0, 3).map((f) => [f.editKey, 'o'])))
    expect($('[data-diff-folder] [data-diff-kept]')).not.toBeNull()
    w.unmount()
  })

  it('without tabs of folders, a click opens and closes it', async () => {
    const {w, $, all, click} = await open({folders: false})
    await click('[data-diff-dir="Options"]')
    expect(all('.vx-diff-tree-row', 'title')).toEqual(['Options', 'Other', 'Other/Name'])
    expect([$('[data-diff-folder]'), $('[data-diff-toggle]')]).toEqual([null, null])
    w.unmount()
  })
})
