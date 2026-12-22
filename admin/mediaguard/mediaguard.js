// window.rvqMediaGuard: the check of files in the browser (mediaguard, its
// WebAssembly) before they are sent — the server checks them again, always.
// Its base, its limits: set by the server (Install).
;(function () {
  if (window.rvqMediaGuard) return
  const base = __BASE__
  const limits = __LIMITS__
  const words = {
    pt: {
      'too-big': 'arquivo grande demais',
      'svg-invalid': 'SVG inválido',
      'svg-doctype': 'SVG com DOCTYPE ou entidades',
      'svg-script': 'SVG com script',
      'svg-event': 'SVG com evento',
      'svg-foreign': 'SVG com HTML embutido',
      'svg-external': 'SVG com referência externa',
      'svg-elements': 'SVG com elementos demais',
      'svg-depth': 'SVG aninhado demais',
      pixels: 'imagem grande demais para desenhar',
      'image-invalid': 'imagem inválida',
      'archive-invalid': 'arquivo compactado inválido',
      'archive-too-many': 'arquivos demais no compactado',
      'archive-too-big': 'compactado grande demais descompactado',
      'archive-path': 'caminho para fora do compactado',
      'archive-size-lies': 'tamanho declarado falso',
      unavailable: 'não foi possível verificar no navegador'
    },
    en: {
      'too-big': 'file too big',
      'svg-invalid': 'invalid SVG',
      'svg-doctype': 'SVG with a DOCTYPE or entities',
      'svg-script': 'SVG with a script',
      'svg-event': 'SVG with an event',
      'svg-foreign': 'SVG with embedded HTML',
      'svg-external': 'SVG with an external reference',
      'svg-elements': 'SVG with too many elements',
      'svg-depth': 'SVG nested too deep',
      pixels: 'image too big to draw',
      'image-invalid': 'invalid image',
      'archive-invalid': 'invalid archive',
      'archive-too-many': 'too many files in the archive',
      'archive-too-big': 'archive too big unpacked',
      'archive-path': 'a path out of the archive',
      'archive-size-lies': 'a false declared size',
      unavailable: 'could not be checked in the browser'
    }
  }
  const lang = () => ((document.documentElement.lang || navigator.language || 'en').toLowerCase().startsWith('pt') ? 'pt' : 'en')

  // check: the reports of files (File, Blob with a name), in order — a
  // worker of its own, ended after; null, when the browser cannot check
  // (the server checks them all the same)
  function check(files) {
    files = Array.from(files || [])
    if (!files.length) return Promise.resolve([])
    if (typeof Worker === 'undefined' || typeof WebAssembly === 'undefined') return Promise.resolve(null)
    return new Promise(done => {
      let w
      try {
        w = new Worker(base + 'worker.js')
      } catch (_) {
        return done(null)
      }
      const end = v => {
        w.terminate()
        done(v)
      }
      w.onmessage = e => end(e.data && e.data.reports ? e.data.reports : null)
      w.onerror = () => end(null)
      w.postMessage({base, limits, files})
    })
  }

  // message: the words of a problem ({code, path, detail})
  function message(p) {
    const t = words[lang()]
    let s = t[p.code] || p.code
    if (p.detail) s += ' (' + p.detail + ')'
    if (p.path) s = p.path + ': ' + s
    return s
  }

  // hashes: the SHA-256 of each file (hex), to ask the server what it has
  // already (crypto.subtle; null when there is none)
  async function hashes(files) {
    if (!(window.crypto && crypto.subtle)) return null
    const out = []
    for (const f of Array.from(files || [])) {
      const d = await crypto.subtle.digest('SHA-256', await f.arrayBuffer())
      out.push(Array.from(new Uint8Array(d), b => b.toString(16).padStart(2, '0')).join(''))
    }
    return out
  }

  window.rvqMediaGuard = {base, limits, check, message, hashes}
})()
