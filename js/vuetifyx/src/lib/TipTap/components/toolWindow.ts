// useToolWindow: how a tool of the bar of vx-tiptap-editor opens its window
// (go-rvq/rvq#37) — in a panel of the editor's host (EditorPanels: the
// right one, not modal) when it has one, else in its dialog (mdkit's
// dialogOf). Either way open(…args) as the form's; the result is the shell
// opened (its form(): the form drawn).
import {inject, type Ref} from 'vue'
import {EditorPanelsKey, type EditorTool} from '../EditorPanels'

export function useToolWindow(dialog: Ref<any>, tool: () => EditorTool) {
  const host = inject(EditorPanelsKey, null)
  return async (...args: any[]) => {
    if (host) return host.tool(tool(), ...args)
    await dialog.value?.open(...args)
    return dialog.value
  }
}
