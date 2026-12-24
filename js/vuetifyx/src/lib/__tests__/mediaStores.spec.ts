import {describe, expect, it} from 'vitest'
import {toDisplay, toStored, type MediaStore} from '../TipTap/components/mediaStores'

const local: MediaStore = {name: 'local', title: 'Local', list: '/a/list', put: '/a/put', display: '/admin/!mediastore/local/cHViPTE/file/'}

describe('mediaStores', () => {
  it('shows a reference at its display address, keeps it back', () => {
    const stored = '<p><img src="store:local/img/capa de livro.png" alt="x"></p><p><img src="/system/a.png"></p>'
    const shown = toDisplay(stored, [local])
    expect(shown).toContain('src="/admin/!mediastore/local/cHViPTE/file/img/capa%20de%20livro.png"')
    expect(shown).toContain('src="/system/a.png"')
    expect(toStored(shown, [local])).toBe(stored)
  })
  it('leaves what is no store\'s as it is', () => {
    expect(toDisplay('<img src="store:other/a.png">', [local])).toBe('<img src="store:other/a.png">')
    expect(toStored('<img src="/x.png">', [local])).toBe('<img src="/x.png">')
    expect(toDisplay(null, [local])).toBe(null)
  })
  it('never lets a path decoded close the attribute', () => {
    const shown = '<img src="/admin/!mediastore/local/cHViPTE/file/a%22%20onerror%3D%22alert(1).png">'
    const back = toStored(shown, [local])
    expect(back).toBe('<img src="store:local/a&quot; onerror=&quot;alert(1).png">')
    expect(back).not.toContain('" onerror')
  })
})
