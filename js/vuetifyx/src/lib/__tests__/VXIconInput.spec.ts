import {describe, expect, it} from 'vitest'
import {searchIcons} from '../VXIconInput'

// The search of the icons: every word typed (spaces or hyphens), the
// prefix aside; the name itself first, then the ones starting with it, the
// shorter first.
describe('searchIcons', () => {
  const icons = ['arrow-left', 'arrow-left-bold', 'home', 'home-outline', 'account-home', 'web', 'web-box']
  it('every word', () => {
    expect(searchIcons(icons, 'arrow left')).toEqual(['arrow-left', 'arrow-left-bold'])
    expect(searchIcons(icons, 'left-bold')).toEqual(['arrow-left-bold'])
  })
  it('the closest first', () => {
    expect(searchIcons(icons, 'home')).toEqual(['home', 'home-outline', 'account-home'])
    expect(searchIcons(icons, 'mdi-web')).toEqual(['web', 'web-box'])
  })
  it('nothing typed: all', () => {
    expect(searchIcons(icons, '  ')).toEqual(icons)
  })
  it('none', () => {
    expect(searchIcons(icons, 'zzz')).toEqual([])
  })
})
