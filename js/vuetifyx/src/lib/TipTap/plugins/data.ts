// The plugin "data" of vx-tiptap-editor (go-rvq/rvq#38): rvq mdkit's
// references to data — a Sheet or a chart of the application, on a line of
// its own, shown as its card (its thumbnail, its title, its scope, its
// summary) in the editor and drawn where the text is read —: its button opens
// the panel Dados (the Sheets and the charts of the context of the text,
// found as one types). Where the page has no data (no meta mdkit-data), no
// button.
import {Extension} from '@tiptap/core'
import {DataRef, dataMeta} from '@rvq/mdkit'
import DataRefAction from '../components/DataRefAction.vue'
import {mdkitWords} from '@/lib/locale/mdkit'
import type {TiptapPlugin} from './index'

export const DataRefButton = Extension.create({
  name: 'mdkitDataRefs',
  addOptions() {
    return {
      divider: false,
      spacer: false,
      button: ({editor}: any) => ({component: DataRefAction, componentProps: {editor}})
    } as any
  }
})

const data: TiptapPlugin = {
  extensions: ({t}) => [DataRef.configure({words: mdkitWords(t).data}), ...(dataMeta() ? [DataRefButton] : [])]
}

export default data
