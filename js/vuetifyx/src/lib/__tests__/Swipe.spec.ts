import { expect, it } from 'vitest'

import Swipe from '../Swipe.vue'
import { mountTemplate } from '@/lib/__tests__/testutils'

// jsdom has no PointerEvent: a mouse event of its name
const pointer = (type: string, x: number, y = 0) => new MouseEvent(type, { clientX: x, clientY: y, button: 0, bubbles: true })

// swiped past its threshold to a side: that side's event; short of it, none;
// a vertical move, none (a scroll); a side with no action, not swiped to; a
// click after a swipe not a click
it('vx-swipe: the side swiped to, past the threshold', async () => {
  const wrapper = mountTemplate(Swipe, { rightIcon: 'mdi-archive', leftIcon: 'mdi-delete' })
  const content = wrapper.find('.vx-swipe__content').element as HTMLElement
  const swipe = async (to: number, y = 0) => {
    content.dispatchEvent(pointer('pointerdown', 0))
    content.dispatchEvent(pointer('pointermove', to / 2, y / 2))
    content.dispatchEvent(pointer('pointermove', to, y))
    content.dispatchEvent(pointer('pointerup', to, y))
    await wrapper.vm.$nextTick()
  }
  const sw = () => wrapper.findComponent(Swipe)
  await swipe(100)
  expect(sw().emitted('swipe-right')?.length).toBe(1)
  await swipe(-100)
  expect(sw().emitted('swipe-left')?.length).toBe(1)
  await swipe(30)
  expect(sw().emitted('swipe-right')?.length).toBe(1)
  await swipe(10, 100)
  expect(sw().emitted('swipe-right')?.length).toBe(1)

  const one = mountTemplate(Swipe, { rightIcon: 'mdi-archive' })
  const c = one.find('.vx-swipe__content').element as HTMLElement
  c.dispatchEvent(pointer('pointerdown', 0))
  c.dispatchEvent(pointer('pointermove', -50))
  c.dispatchEvent(pointer('pointermove', -100))
  c.dispatchEvent(pointer('pointerup', -100))
  expect(one.findComponent(Swipe).emitted('swipe-left')).toBeUndefined()
})
