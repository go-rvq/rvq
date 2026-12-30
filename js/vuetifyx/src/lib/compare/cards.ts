// The nodes of a rich text that load another page — a video, a page inside —
// as cards in a comparison: what they are and their address; their settings are
// compared by themselves (config.ts). The tables and the data have cards of
// their own; the diagrams, the tabs, the buttons are drawn (sides.ts: in a
// frame).
import {tables} from '@rvq/mdkit'
import type {NodeView} from '@tiptap/pm/view'

export interface CardWords {
  video: string
  embed: string
}

/** summaryOf is the title, the icon and the line of a node, by its JSON. */
export function summaryOf(type: string, attrs: any, w: CardWords) {
  const video = type === 'video'
  return {title: video ? w.video : w.embed, icon: video ? 'mdi-video-outline' : 'mdi-application-brackets-outline', text: String(attrs.src || '')}
}

/** asCard is the extension with the card as its view, when it is one of those;
 * the data's, its card even where only read. */
export function asCard(ext: any, words: () => CardWords): any {
  if (ext?.name === 'dataRef') return ext.configure({cards: true})
  if (!['video', 'iframe'].includes(ext?.name)) return ext
  return ext.extend({
    addNodeView() {
      return ({node}: any): NodeView => {
        let current = node
        const dom = document.createElement('div')
        dom.className = 'vx-collapsed-table'
        dom.contentEditable = 'false'
        dom.setAttribute('data-compare-card', node.type.name)
        const draw = () => {
          const s = summaryOf(current.type.name, current.attrs, words())
          const el = (tag: string, cls: string, text = '') => {
            const e = document.createElement(tag)
            e.className = cls
            e.textContent = text
            return e
          }
          const body = el('div', 'vx-collapsed-table__body')
          body.append(el('div', 'vx-collapsed-table__title', s.title), el('div', 'vx-collapsed-table__summary', s.text))
          dom.replaceChildren(el('span', 'vx-collapsed-table__icon mdi ' + s.icon), body)
        }
        draw()
        return {
          dom,
          ignoreMutation: () => true,
          update(n: any) {
            if (n.type !== current.type) return false
            current = n
            draw()
            return true
          }
        }
      }
    }
  })
}

/** cardName is what a node of settings is called (t, the page's words). */
export function cardName(n: any, t: (key: string) => string): string {
  const a = n.attrs || {}
  const words: Record<string, string> = {
    mdkitButtons: 'mdkitWidgetsButtons', mdkitTabs: 'mdkitWidgetsTabs', mdkitDiagram: 'mdkitBlocksDiagram', blockMath: 'mdkitBlocksFormula',
    inlineMath: 'mdkitBlocksFormula', linkCard: 'mdkitCardTitle', image: 'cameraImage', video: 'diffVideo', iframe: 'diffEmbed'
  }
  switch (n.type) {
    case 'table':
      return [t(/"sheetFormula":"/.test(JSON.stringify(n)) ? 'editorCollapsedSheet' : 'editorCollapsedTable'), a.sheetName].filter(Boolean).join(' ')
    case 'mdTable':
      return [t(tables.hasFormulas(n.table) ? 'editorCollapsedSheet' : 'editorCollapsedTable'), n.table.name].filter(Boolean).join(' ')
    case 'dataRef':
      return t(a.kind === 'chart' ? 'mdkitDataChart' : 'mdkitDataSheet') + ' ' + (a.caption || a.ref)
  }
  return words[n.type] ? t(words[n.type]) : n.type
}
