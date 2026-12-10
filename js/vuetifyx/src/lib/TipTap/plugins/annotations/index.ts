// The plugin "annotations" of vx-tiptap-editor (go-rvq/rvq#30): the
// annotations of its text (the editor's prop annotations), their marks and
// their panel; what is done to them told by the event "annotation".
import {Annotations} from './extension'
import type {TiptapPlugin} from '../index'

export * from './extension'
export * from './anchor'

const plugin: TiptapPlugin = {
  extensions: (ctx) => ctx.annotations ? [Annotations.configure({
    config: ctx.annotations,
    emit: (e) => ctx.emit?.('annotation', e)
  })] : []
}

export default plugin
