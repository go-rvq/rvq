// The calculation of the Sheets in the browser (go-rvq/rvq#37): the wasm of
// rvq's x/sheet — Excel's style (sheet-wasm, about 1 MB) or with gad's too
// (sheetgad-wasm, about 5 MB) — loaded on demand, the first time a Sheet
// asks it (the table builder waits for it, its loading on), from where the
// page's meta mdkit-vendor says (Go's wasm_exec.js first). Once loaded:
//
//	engine.evaluate({ style, name, header, columns, cells, now }) → { values, errors, places, error }
//	engine.rewrite(src, 'rows' | 'cols', at, count) → src
//	engine.renameColumn(src, old, new) → src
//
// A failure (no network) is not kept: the next asking tries again.
import { load, vendorOf } from './blocks.js'

const loading = {}

// engineOf is the engine of window.RvqSheet.
function engineOf(rs) {
  return {
    styles: [...(rs.styles || [])],
    evaluate(req) {
      try {
        return JSON.parse(rs.evaluate(JSON.stringify(req)))
      } catch (e) {
        return { error: String(e && e.message || e) }
      }
    },
    rewrite: (src, axis, at, count) => rs.rewrite(src, axis, at, count) ?? src,
    renameColumn: (src, old, name) => rs.renameColumn(src, old, name) ?? src,
  }
}

// has says the page's calculation has the style.
const has = (style) => typeof window !== 'undefined' && window.RvqSheet && [...(window.RvqSheet.styles || [])].includes(style)

// loadSheet is the engine of the Sheets of the style ('sheet', 'gad'): the
// wasm downloaded once, the first time it is asked.
export function loadSheet(style = 'sheet', assets = vendorOf()) {
  if (has(style)) return Promise.resolve(engineOf(window.RvqSheet))
  const name = style === 'gad' ? 'sheetgad-wasm' : 'sheet-wasm'
  if (!loading[name]) {
    loading[name] = (async () => {
      const Go = await load('sheet-exec', 'Go', assets)
      const a = assets[name]
      if (!a) throw new Error('mdkit: no asset ' + name)
      const url = a.local || a.src
      const go = new Go()
      const ready = new Promise((resolve) => window.addEventListener('rvq-sheet-ready', resolve, { once: true }))
      let inst
      if (WebAssembly.instantiateStreaming) {
        try {
          inst = await WebAssembly.instantiateStreaming(fetch(url), go.importObject)
        } catch (e) {
          inst = null // a server of another type: by its bytes
        }
      }
      if (!inst) {
        const res = await fetch(url)
        if (!res.ok) throw new Error('mdkit: ' + name + ' ' + res.status)
        inst = await WebAssembly.instantiate(await res.arrayBuffer(), go.importObject)
      }
      // it runs while the page lives (it serves the calculation)
      go.run(inst.instance)
      await ready
      if (!has(style)) throw new Error('mdkit: ' + name + ' has no style ' + style)
      return engineOf(window.RvqSheet)
    })().catch((e) => {
      delete loading[name]
      throw e
    })
  }
  return loading[name]
}
