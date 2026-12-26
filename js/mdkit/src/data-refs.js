// The data of a text (go-rvq/rvq#38): a Sheet or a chart of the application
// — a model, not written in the text — referred to on a line of its own
// (x/markup: `[[data:sheet:pub:populacao]]`, its options after), made a
// block marked — .mdkit-data-ref, its kind data-kind, its reference data-ref
// (scope:name), its options data-caption, data-columns, data-max-rows,
// data-size —. In an editor (within [data-mdkit-data-context]: the context
// of its record), the block is a card (its title, its scope, its summary, its
// thumbnail: the SVG of a chart, the first rows of a Sheet), never the
// drawing; out of one (a text read), the drawing, asked of the server.
//
// Where to ask: the page's <meta name="mdkit-data" content="<items>"
// data-search="<search>" data-draw="<draw>"> (the admin's presets_DataItems,
// presets_DataSearch, presets_DataDraw): each a POST of context and ref
// (many: "<kind>:<scope>:<name> <options>") or q and kind.

import { wordsOf } from './config.js'

export const dataRefClass = 'mdkit-data-ref'

// The kinds of data referred to.
export const dataKinds = ['sheet', 'chart']

const scopeRe = /^[a-z][a-z0-9_-]{0,39}$/
const nameRe = /^[a-z][a-z0-9_-]{0,99}$/
const colsRe = /^[\p{L}_][\p{L}\p{N}_]*(,[\p{L}_][\p{L}\p{N}_]*)*$/u

// lineRe is a line of a reference in Markdown (x/markup's dataLineRe)
const lineRe = /^[ ]{0,3}\[\[data:(sheet|chart):([a-z][a-z0-9_-]{0,39}):([a-z][a-z0-9_-]{0,99})((?:\s+[a-z-]+(?:=(?:"[^"\n]*"|[^\s"\]]+))?)*)\s*\]\][ \t]*$/
const optRe = /([a-z-]+)(?:=(?:"([^"\n]*)"|([^\s"\]]+)))?/g

// dataRef is the reference {kind, ref, caption, columns, maxRows, size} of
// its parts, the ones not valid left out; null, kind or ref not valid.
export function dataRef({ kind, ref, caption, columns, maxRows, size } = {}) {
  const [scope, name, more] = String(ref || '').split(':')
  if (!dataKinds.includes(kind) || more !== undefined || !scopeRe.test(scope || '') || !nameRe.test(name || '')) return null
  const r = { kind, ref: scope + ':' + name, caption: '', columns: '', maxRows: 0, size: '' }
  r.caption = String(caption || '').trim().slice(0, 300)
  const cols = Array.isArray(columns) ? columns.join(',') : String(columns || '')
  if (cols.length <= 2000 && colsRe.test(cols)) r.columns = cols
  const n = Number(maxRows)
  if (Number.isInteger(n) && n > 0 && n <= 100000) r.maxRows = n
  if (/^(s|m|l)$/.test(size || '')) r.size = size
  return r
}

// parseDataLine is the reference of a line of Markdown; null, it is not one.
export function parseDataLine(line) {
  const m = lineRe.exec(String(line || '').replace(/[\r\n]+$/, ''))
  if (!m) return null
  const o = {}
  for (const x of m[4].matchAll(optRe)) o[x[1]] = x[2] !== undefined ? x[2] : (x[3] || '')
  return dataRef({ kind: m[1], ref: m[2] + ':' + m[3], caption: o.caption, columns: o.columns, maxRows: o['max-rows'], size: o.size })
}

// dataOptions is the options of r as on its line (after its reference).
function dataOptions(r) {
  let s = ''
  if (r.caption) s += ' caption="' + r.caption.replace(/"/g, "'") + '"'
  if (r.columns) s += ' columns=' + r.columns
  if (r.maxRows) s += ' max-rows=' + r.maxRows
  if (r.size) s += ' size=' + r.size
  return s
}

// dataLine is the line of Markdown of r.
export function dataLine(r) {
  return '[[data:' + r.kind + ':' + r.ref + dataOptions(r) + ']]'
}

// dataPost is r as the server is asked it: "<kind>:<scope>:<name> <options>".
export function dataPost(r) {
  return r.kind + ':' + r.ref + dataOptions(r)
}

// dataAttrs are the attributes of the block of r (x/markup's).
export function dataAttrs(r) {
  const a = { class: dataRefClass, 'data-kind': r.kind, 'data-ref': r.ref }
  if (r.caption) a['data-caption'] = r.caption
  if (r.columns) a['data-columns'] = r.columns
  if (r.maxRows) a['data-max-rows'] = String(r.maxRows)
  if (r.size) a['data-size'] = r.size
  return a
}

// dataRefOf is the reference of a block (an element); null, not a valid one.
export function dataRefOf(el) {
  const g = (k) => el.getAttribute(k) || ''
  return dataRef({ kind: g('data-kind'), ref: g('data-ref'), caption: g('data-caption'), columns: g('data-columns'),
    maxRows: g('data-max-rows'), size: g('data-size') })
}

// dataContext is the context of the data of the text el is in (its editor's
// data-mdkit-data-context: its record's); '', none.
export function dataContext(el) {
  const c = el && el.closest && el.closest('[data-mdkit-data-context]')
  return (c && c.getAttribute('data-mdkit-data-context')) || ''
}

// dataMeta are the addresses of the page's meta (mdkit-data): {items,
// search, draw}; null, none (no provider: the references stay their text).
export function dataMeta(doc = (typeof document !== 'undefined' ? document : null)) {
  const meta = doc && doc.querySelector('meta[name="mdkit-data"]')
  const items = meta && meta.getAttribute('content')
  if (!items) return null
  return { items, search: meta.getAttribute('data-search') || '', draw: meta.getAttribute('data-draw') || '',
    make: meta.getAttribute('data-make') || '' }
}

// post is the answer of url to a POST of params ({k: v | [v]}): its data;
// null, failed.
async function post(url, params) {
  const body = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) for (const x of [].concat(v)) body.append(k, x)
  const res = await fetch(url, { method: 'POST', credentials: 'same-origin', body })
  if (!res.ok) return null
  const out = await res.json().catch(() => null)
  return out && out.data !== undefined ? out.data : out
}

// searchData is what the context ctx has matching q (kind: sheet, chart, ''
// both): {scopes, items}.
export async function searchData(ctx, q, kind = '', meta = dataMeta()) {
  const none = { scopes: [], items: [] }
  if (!meta || !meta.search) return none
  const out = await post(meta.search, { context: ctx, q: q || '', kind: kind || '' }).catch(() => null)
  return out && Array.isArray(out.items) ? { scopes: out.scopes || [], items: out.items } : none
}

// sheetFromTable makes a table of a text a Sheet ("Transformar em Sheet"):
// of the scope, its name and title, the table (Markdown: the table
// builder's): {item} made, or {error}.
export async function sheetFromTable(ctx, { scope, name, title, table }, meta = dataMeta()) {
  if (!meta || !meta.make) return { error: 'no Sheets here' }
  const out = await post(meta.make, { context: ctx, scope, name, title: title || '', table }).catch(() => null)
  return out || { error: 'not made' }
}

// dataItems are the cards of refs (references) of the context ctx, by
// "<kind>:<scope>:<name>".
export async function dataItems(ctx, refs, meta = dataMeta()) {
  if (!meta || !refs.length) return {}
  return (await post(meta.items, { context: ctx, ref: refs.map(dataPost) }).catch(() => null)) || {}
}

// dataDrawings are refs drawn (their HTML, the server's: safe), by their
// post (dataPost).
export async function dataDrawings(ctx, refs, meta = dataMeta()) {
  if (!meta || !meta.draw || !refs.length) return {}
  return (await post(meta.draw, { context: ctx, ref: refs.map(dataPost) }).catch(() => null)) || {}
}

// style is the look of the cards of data, once for the page.
function style() {
  if (typeof document === 'undefined' || document.getElementById('mdkit-data-style')) return
  const st = document.createElement('style')
  st.id = 'mdkit-data-style'
  st.textContent =
    '.' + dataRefClass + '{margin:.75em 0}' +
    '.mdkit-data-card{display:flex;gap:.75rem;align-items:stretch;max-width:40rem;border:1px solid rgba(128,128,128,.35);border-radius:8px;' +
    'overflow:hidden;color:inherit;background:rgba(128,128,128,.04);text-decoration:none}' +
    '.mdkit-data-card.mdkit-data-error{border-style:dashed;border-color:rgba(185,28,28,.5)}' +
    '.mdkit-data-thumb{flex:0 0 9rem;width:9rem;min-height:5.5rem;display:flex;align-items:center;justify-content:center;background:rgba(128,128,128,.08);overflow:hidden}' +
    '.mdkit-data-thumb img{max-width:100%;max-height:6.5rem;display:block;margin:0!important}' +
    '.mdkit-data-thumb .mdi{font-size:2.4rem;color:rgba(37,99,235,.85)}' +
    '.mdkit-data-grid{border-collapse:collapse;font-size:.6rem;line-height:1.15;margin:0!important}' +
    '.mdkit-data-grid td{border:1px solid rgba(128,128,128,.3);padding:1px 3px;max-width:3.2rem;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}' +
    '.mdkit-data-grid tr:first-child td{font-weight:600;background:rgba(128,128,128,.12)}' +
    '.mdkit-data-body{padding:.55rem .75rem .55rem 0;min-width:0;display:flex;flex-direction:column;justify-content:center;gap:.15rem}' +
    '.mdkit-data-head{display:flex;gap:.4rem;align-items:center;min-width:0}' +
    '.mdkit-data-title{font-weight:600;line-height:1.3;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}' +
    '.mdkit-data-scope{font-size:.7em;padding:0 .4em;border-radius:4px;background:rgba(37,99,235,.12);color:rgb(37,99,235);white-space:nowrap}' +
    '.mdkit-data-summary{font-size:.85em;opacity:.75;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}' +
    '.mdkit-data-ref-line{font-size:.72em;opacity:.55;font-family:monospace;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}' +
    '.mdkit-data{margin:1em 0;overflow-x:auto}.mdkit-data svg{max-width:100%;height:auto}' +
    '.mdkit-data-s svg{max-width:20rem}.mdkit-data-m svg{max-width:36rem}'
  document.head.append(st)
}

// thumbSrcOk says src may be a thumbnail's: an address of the site, or an
// SVG in a data address (an image: nothing of it runs).
export function thumbSrcOk(src) {
  return /^\/(?![/\\])/.test(src) || /^data:image\/svg\+xml;base64,[A-Za-z0-9+/=]+$/.test(src)
}

// thumbOf is the thumbnail of item: a chart's SVG (its address, of the
// site, or its data address), a Sheet's grid (its texts as text), else its kind's icon.
function thumbOf(doc, item, kind) {
  const t = doc.createElement('span')
  t.className = 'mdkit-data-thumb'
  const svg = item && String(item.thumbSVG || '')
  if (svg && thumbSrcOk(svg)) {
    const img = doc.createElement('img')
    img.src = svg
    img.alt = ''
    img.loading = 'lazy'
    t.append(img)
    return t
  }
  const g = item && item.thumbGrid
  if (g && Array.isArray(g.rows) && g.rows.length) {
    const table = doc.createElement('table')
    table.className = 'mdkit-data-grid'
    for (const row of g.rows.slice(0, 6)) {
      const tr = doc.createElement('tr')
      for (const c of (row || []).slice(0, 5)) {
        const td = doc.createElement('td')
        td.textContent = String(c == null ? '' : c).slice(0, 24)
        tr.append(td)
      }
      table.append(tr)
    }
    t.append(table)
    return t
  }
  const i = doc.createElement('span')
  i.className = 'mdi ' + (kind === 'chart' ? 'mdi-chart-bar' : 'mdi-table')
  i.setAttribute('aria-hidden', 'true')
  t.append(i)
  return t
}

// drawDataCard makes el the card of r (item: what the server said of it;
// none, its reference alone): its texts as text (never HTML).
export function drawDataCard(el, r, item, words = null) {
  style()
  // the words given, else the page's (config wordsOf)
  if (!words || !Object.keys(words).length) words = wordsOf('data')
  const doc = el.ownerDocument
  const card = doc.createElement('div')
  card.className = 'mdkit-data-card' + (item && item.error ? ' mdkit-data-error' : '')
  card.append(thumbOf(doc, item, r.kind))
  const body = doc.createElement('span')
  body.className = 'mdkit-data-body'
  const head = doc.createElement('span')
  head.className = 'mdkit-data-head'
  const title = doc.createElement('span')
  title.className = 'mdkit-data-title'
  title.textContent = r.caption || (item && item.title) || r.ref
  head.append(title)
  const scope = doc.createElement('span')
  scope.className = 'mdkit-data-scope'
  scope.textContent = (r.kind === 'chart' ? (words.chart || 'Chart') : (words.sheet || 'Sheet')) + ' · ' + r.ref.split(':')[0]
  head.append(scope)
  body.append(head)
  const summary = item ? (item.error || item.summary) : (words.missing || 'Not found')
  if (summary) {
    const s = doc.createElement('span')
    s.className = 'mdkit-data-summary'
    s.textContent = summary
    body.append(s)
  }
  const line = doc.createElement('span')
  line.className = 'mdkit-data-ref-line'
  line.textContent = dataLine(r)
  body.append(line)
  card.append(body)
  el.replaceChildren(card)
  el.setAttribute('data-data', item ? 'card' : 'none')
}

// drawn are the cards and drawings asked, by context and post: a text drawn
// again (a preview) asks nothing again.
const asked = { items: new Map(), draw: new Map() }

// cached is what of refs (of the context ctx) the cache of kind does not
// have, asked of fetch together; then the cached answers, by post.
async function cached(kind, ctx, refs, fetch) {
  const cache = asked[kind]
  const key = (r) => ctx + '\u0000' + dataPost(r)
  const want = refs.filter((r) => !cache.has(key(r)))
  if (want.length) {
    let out = {}
    try {
      out = (await fetch(ctx, want)) || {}
    } catch (e) {
      out = {}
    }
    for (const r of want) cache.set(key(r), (kind === 'items' ? out[r.kind + ':' + r.ref] : out[dataPost(r)]) || null)
  }
  return (r) => cache.get(key(r))
}

// forgetData drops what was asked (a model changed: its card asked again).
export function forgetData() {
  asked.items.clear()
  asked.draw.clear()
}

// dataRefs draws the blocks of references under root not drawn yet: in an
// editor (a context), their cards; out of one, their drawings.
export async function dataRefs(root, meta = dataMeta(), words = null) {
  if (!root || !meta) return
  style()
  const els = [...root.querySelectorAll('.' + dataRefClass + '[data-kind][data-ref]:not([data-data])')]
    .filter((el) => !el.closest('.ProseMirror'))
  if (!els.length) return
  const groups = new Map()
  for (const el of els) {
    el.setAttribute('data-data', 'asked')
    const r = dataRefOf(el)
    if (!r) {
      el.setAttribute('data-data', 'invalid')
      continue
    }
    const editing = !!el.closest('[data-mdkit-data-context]')
    const k = (editing ? 'c' : 'd') + dataContext(el)
    if (!groups.has(k)) groups.set(k, { editing, ctx: dataContext(el), list: [] })
    groups.get(k).list.push({ el, r })
  }
  for (const { editing, ctx, list } of groups.values()) {
    const refs = list.map((x) => x.r)
    if (editing) {
      const of = await cached('items', ctx, refs, (c, rs) => dataItems(c, rs, meta))
      for (const { el, r } of list) drawDataCard(el, r, of(r), words)
    } else {
      const of = await cached('draw', ctx, refs, (c, rs) => dataDrawings(c, rs, meta))
      for (const { el, r } of list) {
        const html = of(r)
        if (html) {
          // the server's drawing (safe: its cells escaped, its SVG the
          // renderer's), in the block's place
          const t = el.ownerDocument.createElement('template')
          t.innerHTML = html
          el.replaceWith(t.content)
        } else el.setAttribute('data-data', 'none')
      }
    }
  }
}

// watchDataRefs draws the blocks of references under root now and as they
// come (once per page).
export function watchDataRefs(root = (typeof document !== 'undefined' ? document.body : null), meta = dataMeta(), words = null) {
  if (!root || !meta || typeof window === 'undefined' || window.__mdkitDataRefs) return
  window.__mdkitDataRefs = true
  let timer = null
  const run = () => {
    clearTimeout(timer)
    timer = setTimeout(() => dataRefs(root, meta, words), 60)
  }
  run()
  new MutationObserver((ms) => {
    if (ms.some((m) => [...m.addedNodes].some((n) => n.nodeType === 1 && (n.matches?.('.' + dataRefClass) || n.querySelector?.('.' + dataRefClass))))) run()
  }).observe(root, { childList: true, subtree: true })
}
