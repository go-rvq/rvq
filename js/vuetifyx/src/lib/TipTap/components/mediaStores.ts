// The stores of media of an editor (rvq admin/mediastore): a text refers to
// a file of one by "store:<name>/<path>" — of no address of the admin —; the
// editor shows it at the store's display base and keeps it as its reference
// (toDisplay, toStored). A file sent to a store: checked by the page's guard
// first (window.rvqMediaGuard: refused, never sent), not sent when the store
// has its bytes already (has), else put.

export interface MediaStore {
  name: string
  title: string
  list: string
  put: string
  has?: string
  display: string
}

export interface StoreItem {
  path: string
  name: string
  alt?: string
  src: string
  url: string
  thumb?: string
  width?: number
  height?: number
  existed?: boolean
}

const reEscape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

const encodePath = (p: string) => p.split('/').map(encodeURIComponent).join('/')

const decodePath = (p: string) => {
  try {
    return p.split('/').map(decodeURIComponent).join('/')
  } catch (_) {
    return p
  }
}

// attrEscape: a text put back in an attribute of the HTML (a path decoded
// may hold a quote: never closes the attribute)
const attrEscape = (s: string) =>
  s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/'/g, '&#39;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

// toDisplay: the references of the stores (src="store:<name>/<path>") at
// their display addresses
export function toDisplay(html: any, stores: MediaStore[]): any {
  if (typeof html !== 'string' || !stores.length || !html.includes('store:')) return html
  for (const s of stores) {
    const re = new RegExp('(src=["\'])store:' + reEscape(s.name) + '/([^"\']*)', 'g')
    html = html.replace(re, (_m: string, q: string, p: string) => q + s.display + encodePath(p))
  }
  return html
}

// toStored: the display addresses of the stores back as their references
export function toStored(html: any, stores: MediaStore[]): any {
  if (typeof html !== 'string' || !stores.length) return html
  for (const s of stores) {
    if (!html.includes(s.display)) continue
    const re = new RegExp('(src=["\'])' + reEscape(s.display) + '([^"\'?#]*)', 'g')
    html = html.replace(re, (_m: string, q: string, p: string) => q + 'store:' + s.name + '/' + attrEscape(decodePath(p)))
  }
  return html
}

// StoreError is a file a store did not take: why, in the page's words
export class StoreError extends Error {}

async function sha256(f: Blob): Promise<string | null> {
  const g = (window as any).rvqMediaGuard
  if (!g || !g.hashes) return null
  const hs = await g.hashes([f])
  return hs && hs[0]
}

// putTo: the file sent to the store s — checked first by the page's guard,
// its hash asked (the store has it: its item, not sent) —; the item kept.
export async function putTo(s: MediaStore, file: File): Promise<StoreItem> {
  const g = (window as any).rvqMediaGuard
  if (g) {
    const reps = await g.check([file])
    const r = reps && reps[0]
    if (r && r.problems && r.problems.length) throw new StoreError(r.problems.map((p: any) => g.message(p)).join('; '))
  }
  if (s.has) {
    const h = await sha256(file)
    if (h) {
      const res = await fetch(s.has, {method: 'POST', credentials: 'same-origin', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({hashes: [h]})})
      if (res.ok) {
        const have = (await res.json()).have || {}
        if (have[h]) return {...have[h], existed: true}
      }
    }
  }
  const fd = new FormData()
  fd.append('file', file, file.name || 'image.png')
  const res = await fetch(s.put, {method: 'POST', credentials: 'same-origin', body: fd})
  if (!res.ok) throw new StoreError(await res.text())
  const out = await res.json()
  if (out.items && out.items.length) return out.items[0]
  const ref = out.refused && out.refused[0]
  if (ref) throw new StoreError(ref.problems && ref.problems.length && g ? ref.problems.map((p: any) => g.message(p)).join('; ') : ref.error || 'refused')
  throw new StoreError('refused')
}

// listOf: the items of the store s (q searched; offset, limit)
export async function listOf(s: MediaStore, q: string, offset: number, limit = 48): Promise<{items: StoreItem[], total: number}> {
  const u = s.list + '?q=' + encodeURIComponent(q || '') + '&offset=' + offset + '&limit=' + limit
  const res = await fetch(u, {credentials: 'same-origin'})
  if (!res.ok) throw new StoreError(await res.text())
  return res.json()
}
