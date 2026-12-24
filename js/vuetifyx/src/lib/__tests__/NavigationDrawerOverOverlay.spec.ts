import { afterEach, describe, expect, it } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'
import { VLayout } from 'vuetify/components'

import NavigationDrawer from '../NavigationDrawer.vue'
import { mountTemplate } from '@/lib/__tests__/testutils'

// A temporary drawer opened while an overlay is open (a dialog: a page in a
// dialog, go-rvq/rvq#46) comes over it, its scrim between them; with none,
// the layout's z-index.
describe('a floating drawer over an open dialog', () => {
  afterEach(() => {
    document.querySelectorAll('[data-test-overlay]').forEach((e) => e.remove())
    document.documentElement.classList.remove('overflow-hidden', 'overflow-y-hidden')
  })

  function page(open: ReturnType<typeof ref<boolean>>) {
    const Page = defineComponent({
      setup() {
        return () =>
          h(VLayout, () =>
            h(
              NavigationDrawer,
              {
                temporary: true,
                modelValue: open.value,
                'onUpdate:modelValue': (v: boolean) => (open.value = v)
              },
              () => h('div', 'x')
            )
          )
      }
    })
    return mountTemplate(Page, {})
  }


  it('over the top overlay, its scrim under it', async () => {
    const overlay = document.createElement('div')
    overlay.className = 'v-overlay v-overlay--active'
    overlay.style.zIndex = '2400'
    overlay.setAttribute('data-test-overlay', '')
    document.body.appendChild(overlay)
    const open = ref(false)
    const w = page(open)
    open.value = true
    await nextTick()
    await nextTick()
    expect(w.find('.vx-navigation-drawer').attributes('style')).toContain('z-index: 2402')
    // its scrim by its class and the variable of their parent
    const navEl = w.find('.vx-navigation-drawer')
    expect(navEl.classes()).toContain('vx-navigation-drawer--over')
    expect((navEl.element.parentElement as HTMLElement).style.getPropertyValue('--vx-drawer-over-scrim-z')).toBe('2401')
    open.value = false
    await nextTick()
    await nextTick()
    expect(w.find('.vx-navigation-drawer').attributes('style')).not.toContain('z-index: 2402')
    w.unmount()
  })

  it('not over a message (a snackbar), a tooltip, a menu', async () => {
    for (const cls of ['v-snackbar', 'v-tooltip', 'v-menu']) {
      const overlay = document.createElement('div')
      overlay.className = 'v-overlay v-overlay--active ' + cls
      overlay.style.zIndex = '1000000'
      overlay.setAttribute('data-test-overlay', '')
      document.body.appendChild(overlay)
    }
    const open = ref(false)
    const w = page(open)
    open.value = true
    await nextTick()
    await nextTick()
    expect(w.find('.vx-navigation-drawer').attributes('style') || '').not.toContain('z-index: 1000002')
    expect(w.find('.vx-navigation-drawer').classes()).not.toContain('vx-navigation-drawer--over')
    w.unmount()
  })

  it('with no overlay, the layout\'s', async () => {
    const open = ref(false)
    const w = page(open)
    open.value = true
    await nextTick()
    await nextTick()
    expect(w.find('.vx-navigation-drawer').attributes('style')).not.toContain('z-index: 2402')
    w.unmount()
  })
})
