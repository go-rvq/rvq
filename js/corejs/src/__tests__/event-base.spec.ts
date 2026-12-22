import {describe, expect, it, vi} from 'vitest'
import {mountTemplate} from './testutils'
import {flushPromises} from '@vue/test-utils'

// go-plaid-event-base: the events of what is in it of no address of their
// own go to its url, its query with them (go-rvq/rvq#46)
describe('go-plaid-event-base', () => {
  it('its events of no address go to its url', async () => {
    const urls: string[] = []
    global.fetch = vi.fn().mockImplementation((url: string) => {
      urls.push(url)
      return Promise.resolve(new Response(JSON.stringify({})))
    })
    const wrapper = mountTemplate(`
      <div>
        <go-plaid-event-base url="/admin/page" :query='{portal_id: "dlg--page"}' v-slot="{ plaid }">
          <go-plaid-portal :visible="true" portal-name="inner" :loader='plaid().eventFunc("load")'></go-plaid-portal>
          <button id="in" @click='plaid().eventFunc("hello").go()'></button>
          <button id="own" @click='plaid().eventFunc("hello").url("/admin/other").go()'></button>
        </go-plaid-event-base>
        <button id="out" @click='plaid().eventFunc("hello").go()'></button>
      </div>`)
    await flushPromises()
    for (const id of ['in', 'own', 'out']) {
      await wrapper.find('#' + id).trigger('click')
      await flushPromises()
    }
    // the portal's loader, of its slot's plaid
    expect(urls[0]).toEqual('/admin/page?__execute_event__=load&portal_id=dlg--page')
    expect(urls[1]).toEqual('/admin/page?__execute_event__=hello&portal_id=dlg--page')
    expect(urls[2]).toEqual('/admin/other?__execute_event__=hello')
    expect(urls[3]).not.toContain('portal_id')
  })
})
