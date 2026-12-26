// The reference to data of the rich text editor (tiptap, go-rvq/rvq#38): a
// block, whole (atom), a Sheet or a chart of the application — its kind, its
// reference (scope:name) and the options of how it is shown —; its HTML the
// one x/markup makes of `[[data:…]]` — div.mdkit-data-ref —, read back from
// it. Editable, it is its card (its title, its scope, its summary, its
// thumbnail: asked of the server, in the context of the editor), with a bin
// that takes it out; read only, its drawing.
import { Node } from '@tiptap/core'
import { dataAttrs, dataContext, dataDrawings, dataItems, dataMeta, dataRef, dataRefClass, dataRefOf, drawDataCard } from './data-refs.js'

// style is the look of a reference in an editor, once for the page.
function style() {
  if (typeof document === 'undefined' || document.getElementById('mdkit-data-edit-style')) return
  const st = document.createElement('style')
  st.id = 'mdkit-data-edit-style'
  st.textContent = '.mdkit-data-edit{position:relative;margin:.75em 0}' +
    '.mdkit-data-edit>.' + dataRefClass + '{margin:0}' +
    '.mdkit-data-edit.ProseMirror-selectednode .mdkit-data-card{outline:2px solid #3b82f6}' +
    '.mdkit-data-bin{position:absolute;top:.35rem;left:min(40rem,100%);transform:translateX(-2.1rem);width:1.7rem;height:1.7rem;border:0;' +
    'border-radius:50%;background:rgba(255,255,255,.9);color:#b91c1c;cursor:pointer;font-size:1rem;line-height:1.7rem;box-shadow:0 1px 3px rgba(0,0,0,.25)}' +
    '.mdkit-data-bin:hover{background:#fee2e2}'
  document.head.append(st)
}

// refOf is the reference of the attributes of a node.
const refOf = (a) => dataRef({ kind: a.kind, ref: a.ref, caption: a.caption, columns: a.columns, maxRows: a.maxRows, size: a.size })

export const DataRef = Node.create({
  name: 'dataRef',
  group: 'block',
  atom: true,
  draggable: true,
  selectable: true,

  addOptions() {
    return {
      // the words of its card (sheet, chart, missing) and its bin (remove)
      words: {},
    }
  },

  addAttributes() {
    return {
      kind: { default: 'sheet' },
      ref: { default: '' },
      caption: { default: '' },
      columns: { default: '' },
      maxRows: { default: 0 },
      size: { default: '' },
    }
  },

  parseHTML() {
    return [{
      tag: 'div.' + dataRefClass + '[data-kind][data-ref]',
      getAttrs: (el) => dataRefOf(el) || false,
    }]
  },

  renderHTML({ node }) {
    const r = refOf(node.attrs)
    if (!r) return ['div', {}, '']
    return ['div', dataAttrs(r), r.kind + ':' + r.ref]
  },

  addCommands() {
    return {
      // insertDataRef puts the reference r ({kind, ref, …}) at the cursor
      // (after a block chosen whole, not over it)
      insertDataRef: (r) => ({ state, commands }) => {
        const attrs = dataRef(r)
        if (!attrs) return false
        const node = { type: this.name, attrs }
        const { selection } = state
        return selection.node ? commands.insertContentAt(selection.to, node) : commands.insertContent(node)
      },
    }
  },

  addNodeView() {
    return ({ node, editor, getPos }) => {
      style()
      const words = this.options.words || {}
      const r = refOf(node.attrs)
      const dom = document.createElement('div')
      dom.className = 'mdkit-data-edit'
      const block = document.createElement('div')
      if (r) for (const [k, v] of Object.entries(dataAttrs(r))) block.setAttribute(k, v)
      block.setAttribute('data-data', 'editor')
      block.textContent = r ? r.kind + ':' + r.ref : ''
      dom.append(block)
      const meta = dataMeta()
      if (r && meta) {
        // in the DOM first: its context is its editor's
        queueMicrotask(async () => {
          const ctx = dataContext(dom) || dataContext(editor.view.dom)
          if (editor.isEditable) {
            const items = await dataItems(ctx, [r], meta).catch(() => ({}))
            drawDataCard(block, r, items[r.kind + ':' + r.ref] || null, words)
          } else {
            const out = await dataDrawings(ctx, [r], meta).catch(() => ({}))
            const html = Object.values(out)[0]
            if (html) {
              // the server's drawing (safe: its cells escaped, its SVG the
              // renderer's)
              const t = document.createElement('template')
              t.innerHTML = html
              block.replaceChildren(t.content)
            }
          }
        })
      }
      if (editor.isEditable) {
        const bin = document.createElement('button')
        bin.type = 'button'
        bin.className = 'mdkit-data-bin'
        bin.title = words.remove || 'Remove'
        bin.setAttribute('data-data-remove', '')
        bin.textContent = '🗑'
        bin.addEventListener('mousedown', (e) => e.preventDefault())
        bin.addEventListener('click', () => {
          const pos = getPos()
          if (typeof pos === 'number') editor.chain().focus().deleteRange({ from: pos, to: pos + node.nodeSize }).run()
        })
        dom.append(bin)
      }
      return {
        dom,
        // the card drawn in it is not the editor's
        ignoreMutation: () => true,
        stopEvent: (e) => !!(e.target && e.target.closest && e.target.closest('.mdkit-data-bin')),
      }
    }
  },
})
