// The button ⛶ of vx-tiptap-editor's bar (go-rvq/rvq#37): the editor in its
// studio (EditorStudio: the whole screen, its panels in a dock), in place
// of the bar's fullscreen.
import type {GeneralOptions} from 'vuetify-pro-tiptap'
import {Extension} from '@tiptap/core'

import StudioActionButton from '../components/StudioActionButton.vue'

export interface StudioOptions extends GeneralOptions<StudioOptions> {
  /** onOpen opens the studio */
  onOpen?: () => void
}

export default Extension.create<StudioOptions>({
  name: 'studio',
  addOptions() {
    return {
      divider: false,
      spacer: false,
      button: ({editor, extension}) => ({
        component: StudioActionButton,
        componentProps: {editor, onOpen: extension.options.onOpen}
      })
    }
  }
})
