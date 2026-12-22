// The worker of a check of files (mediaguard): mediaguard.wasm loaded once
// for it, each file checked as it is asked — its bytes read here, never on
// the page —; ended by the page after one check (its memory given back).
/* global importScripts, Go, rvqMediaGuardCheck */
let ready = null

function load(base) {
  if (!ready) {
    importScripts(base + 'wasm_exec.js')
    const go = new Go()
    ready = WebAssembly.instantiateStreaming(fetch(base + 'mediaguard.wasm'), go.importObject).then(r => {
      go.run(r.instance)
      return new Promise(done => {
        const wait = () => (self.rvqMediaGuardReady ? done() : setTimeout(wait, 5))
        wait()
      })
    })
  }
  return ready
}

self.onmessage = async e => {
  const {base, limits, files} = e.data
  try {
    await load(base)
    const out = []
    for (const f of files) {
      const big = /\.(zip|docx|odt|tar|tgz|gz)$/i.test(f.name) ? limits.maxArchive : limits.maxFile
      if (f.size > big) {
        // too big: never read
        out.push({name: f.name, size: f.size, problems: [{code: 'too-big'}]})
        continue
      }
      const data = new Uint8Array(await f.arrayBuffer())
      out.push(JSON.parse(rvqMediaGuardCheck(f.name, data, JSON.stringify(limits))))
    }
    self.postMessage({reports: out})
  } catch (err) {
    self.postMessage({error: String(err)})
  }
}
