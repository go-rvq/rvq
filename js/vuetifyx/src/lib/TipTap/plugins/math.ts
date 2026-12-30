// The plugin "math" of vx-tiptap-editor: formulas (LaTeX, drawn by KaTeX —
// tiptap's mathematics: span[data-type=inline-math], div[data-type=block-math],
// the HTML x/markup makes of $…$, $$…$$) — its button opens the formula's
// dialog (MathAction: the LaTeX, in the line or on its own, its preview); a
// formula clicked, the same on it.
import {Extension} from '@tiptap/core'
import {BlockMath, InlineMath} from '@tiptap/extension-mathematics'
import katex from 'katex'
import {loadVendor, mathTitle} from '@rvq/mdkit'
import MathAction from '../components/MathAction.vue'
import type {TiptapPlugin} from './index'

// MathButton is the button of the dialog, and the clicks on a formula that
// open it (editor.storage.mdkitMath.open: the button's)
export const MathButton = Extension.create({
  name: 'mdkitMath',
  addStorage() {
    return {open: null as null | ((latex: string, pos: number | null, block: boolean) => void)}
  },
  addOptions() {
    return {
      divider: false,
      spacer: false,
      button: ({editor}: any) => ({component: MathAction, componentProps: {editor}})
    } as any
  }
})

// told is tiptap's node of a formula with its error, when it does not draw,
// in its title (mdkit's math-errors: the page's language, not KaTeX's words)
const told = (node: any, displayMode: boolean) => node.extend({
  addNodeView() {
    const make = (this as any).parent?.()
    return make && ((props: any) => {
      const view = make(props)
      const latex = props.node.attrs.latex || ''
      let error: any = null
      try {
        katex.renderToString(latex, {displayMode, throwOnError: true, strict: 'ignore'})
      } catch (e) {
        error = e
      }
      mathTitle(view.dom, error, latex)
      return view
    })
  }
})

const math: TiptapPlugin = {
  extensions: () => {
    let storage: any = null
    const open = (block: boolean) => (node: any, pos: number) => storage?.open?.(node.attrs.latex, pos, block)
    const button = MathButton.extend({
      onCreate() {
        storage = this.storage
        // KaTeX's styles (its fonts), the page's copy (mdkit-vendor): with no
        // bar too (a text only read)
        loadVendor('katex-css', '').catch(() => {})
      }
    })
    return [
      told(BlockMath, true).configure({onClick: open(true), katexOptions: {displayMode: true, throwOnError: false}}),
      told(InlineMath, false).configure({onClick: open(false), katexOptions: {throwOnError: false}}),
      button
    ]
  }
}

export default math
