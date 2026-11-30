import {describe, expect, it} from 'vitest'
import {applyColors, gains, neutral} from '../colors'
import {glColored} from '../colors-gl'

// The preview by WebGL: neutral colors, the image as it is; no WebGL (jsdom
// has none), null — applyColors draws it; the gains the same of applyColors.
describe('colors-gl', () => {
  it('neutral: the same canvas', () => {
    const c = document.createElement('canvas')
    expect(glColored(c, neutral())).toBe(c)
  })
  it('no WebGL: null, the CPU draws it', () => {
    const c = document.createElement('canvas')
    c.width = c.height = 2
    expect(glColored(c, {...neutral(), contrast: 20})).toBeNull()
  })
  it('the gains: the white balance, the temperature, the tint', () => {
    expect(gains(neutral())).toEqual([1, 1, 1])
    const [r, , b] = gains({...neutral(), temperature: 100})
    expect(r).toBeGreaterThan(1)
    expect(b).toBeLessThan(1)
    // applyColors with them: a warm grey goes red
    const px = {width: 1, height: 1, data: new Uint8ClampedArray([100, 100, 100, 255])}
    const out = applyColors(px, {...neutral(), temperature: 100}).data
    expect(out[0]).toBeGreaterThan(out[2])
  })
})
