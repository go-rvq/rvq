// The reference to data of the rich text editor (tiptap, go-rvq/rvq#38): a
// block, whole (atom), a Sheet or a chart of the application — its kind, its
// reference (scope:name) and the options of how it is shown —; its HTML the
// one x/markup makes of `[[data:…]]` — div.mdkit-data-ref —, read back from
// it. Editable, it is its card (its title, its scope, its summary, its
// thumbnail: asked of the server, in the context of the editor), with a bin
// that takes it out; read only, its drawing.
import { Node } from '@tiptap/core'
import { DOMSerializer } from '@tiptap/pm/model'
import { fromHTML, toMarkdown } from './table-model.js'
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
    '.mdkit-data-bin:hover{background:#fee2e2}' +
    '.mdkit-data-gear{position:absolute;top:.35rem;left:min(40rem,100%);transform:translateX(-4rem);width:1.7rem;height:1.7rem;border:0;' +
    'border-radius:50%;background:rgba(255,255,255,.9);color:#374151;cursor:pointer;font-size:1rem;line-height:1.7rem;box-shadow:0 1px 3px rgba(0,0,0,.25)}' +
    '.mdkit-data-opts{display:flex;flex-wrap:wrap;gap:.5rem;align-items:end;max-width:40rem;margin-top:.4rem;padding:.5rem;border:1px solid rgba(128,128,128,.35);border-radius:8px;font-size:.85em}' +
    '.mdkit-data-opts label{display:flex;flex-direction:column;gap:.15rem}' +
    '.mdkit-data-opts input,.mdkit-data-opts select{border:1px solid rgba(128,128,128,.5);border-radius:4px;padding:.15rem .35rem;font:inherit;color:inherit;background:transparent}' +
    '.mdkit-data-opts button{border:0;border-radius:4px;padding:.3rem .7rem;background:#2563eb;color:#fff;cursor:pointer}'
  document.head.append(st)
}

// dataTableAt is the table around the cursor of the editor (tiptap), to be
// made a Sheet: {from, to, html, markdown — the table builder's: its
// formulas, its values, its options —}; null, none.
export function dataTableAt(editor) {
  const { $from } = editor.state.selection
  for (let d = $from.depth; d > 0; d--) {
    const node = $from.node(d)
    if (node.type.name === 'table') {
      const from = $from.before(d)
      const div = document.createElement('div')
      div.append(DOMSerializer.fromSchema(editor.schema).serializeNode(node))
      const t = fromHTML(div.innerHTML)
      return { from, to: from + node.nodeSize, html: div.innerHTML, markdown: t ? toMarkdown(t) : '' }
    }
  }
  return null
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
      // cards: its card where it is only read too (a comparison), not its drawing
      cards: false,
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
      // replaceWithDataRef puts the reference r in place of from…to (a table
      // made a Sheet)
      replaceWithDataRef: (r, from, to) => ({ commands }) => {
        const attrs = dataRef(r)
        if (!attrs) return false
        return commands.insertContentAt({ from, to }, { type: this.name, attrs })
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
          if (editor.isEditable || this.options.cards) {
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
      if (editor.isEditable && r) {
        // its options (caption, columns, rows, size): a form under the card,
        // applied to the node
        const gear = document.createElement('button')
        gear.type = 'button'
        gear.className = 'mdkit-data-gear'
        gear.title = words.options || 'Options'
        gear.setAttribute('data-data-options', '')
        gear.textContent = '⚙'
        gear.addEventListener('mousedown', (e) => e.preventDefault())
        gear.addEventListener('click', () => {
          const open = dom.querySelector('.mdkit-data-opts')
          if (open) return open.remove()
          const form = document.createElement('div')
          form.className = 'mdkit-data-opts'
          form.setAttribute('data-data-options-form', '')
          const field = (name, label, value, attrs = {}) => {
            const l = document.createElement('label')
            l.append(label)
            const i = document.createElement('input')
            i.name = name
            i.value = value
            for (const [k, v] of Object.entries(attrs)) i.setAttribute(k, v)
            l.append(i)
            form.append(l)
            return i
          }
          const caption = field('caption', words.caption || 'Caption', r.caption, { size: 24 })
          const columns = field('columns', words.columns || 'Columns', r.columns, { size: 16, placeholder: 'A,B' })
          const rows = field('maxRows', words.maxRows || 'Rows', r.maxRows || '', { type: 'number', min: 1, style: 'width:5rem' })
          const sl = document.createElement('label')
          sl.append(words.size || 'Size')
          const size = document.createElement('select')
          for (const [v, t] of [['', '—'], ['s', 'S'], ['m', 'M'], ['l', 'L']]) {
            const o = document.createElement('option')
            o.value = v
            o.textContent = t
            o.selected = v === r.size
            size.append(o)
          }
          sl.append(size)
          form.append(sl)
          const apply = document.createElement('button')
          apply.type = 'button'
          apply.textContent = words.apply || 'Apply'
          apply.addEventListener('click', () => {
            const pos = getPos()
            const next = dataRef({ kind: r.kind, ref: r.ref, caption: caption.value, columns: columns.value.replace(/\s*,\s*/g, ','),
              maxRows: rows.value, size: size.value })
            if (typeof pos === 'number' && next) {
              editor.view.dispatch(editor.state.tr.setNodeMarkup(pos, undefined, next))
              editor.commands.focus()
            }
          })
          form.append(apply)
          dom.append(form)
          caption.focus()
        })
        dom.append(gear)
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
        // its buttons and its form are not the editor's
        stopEvent: (e) => !!(e.target && e.target.closest && e.target.closest('.mdkit-data-bin, .mdkit-data-gear, .mdkit-data-opts')),
      }
    }
  },
})
