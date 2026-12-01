// vuetify-global.mjs — the plugin of the builds of rvq/js that take the
// page's Vuetify (window.Vuetify, js/vuetify/src/runtime.js) in place of a
// copy of their own: an import of vuetify or of a module of it becomes the
// runtime's module of the same file (window.Vuetify.__modules, its names
// read there: syntheticNamedExports); its styles, nothing (the runtime's
// CSS). A module the runtime does not have fails the build — added to
// runtime-modules.json and src/runtime.js, and js/vuetify built again.
// Of the build only: the tests take Vuetify itself.
import { readFileSync } from 'node:fs'

export const runtimeModules = JSON.parse(readFileSync(new URL('./runtime-modules.json', import.meta.url), 'utf8'))

const PREFIX = '\0rvq-vuetify:'
const NOTHING = '\0rvq-vuetify-nothing'
const PKG = '/node_modules/vuetify/'

export function vuetifyGlobal() {
  return {
    name: 'rvq-vuetify-global',
    enforce: 'pre',
    apply: 'build',
    async resolveId(id, importer, opts) {
      if (id !== 'vuetify' && !id.startsWith('vuetify/')) return null
      const r = await this.resolve(id, importer, { ...opts, skipSelf: true })
      if (!r) this.error(`vuetify: ${id} not found (from ${importer})`)
      const file = r.id.split('?')[0].replace(/\\/g, '/')
      const at = file.lastIndexOf(PKG)
      if (at < 0) return null
      const rel = file.slice(at + PKG.length)
      if (/\.(css|s[ac]ss)$/.test(rel)) return NOTHING
      return PREFIX + rel
    },
    load(id) {
      if (id === NOTHING) return 'export default {}'
      if (!id.startsWith(PREFIX)) return null
      const rel = id.slice(PREFIX.length)
      if (!runtimeModules.includes(rel)) {
        this.error(`vuetify: ${rel} is not of the page's Vuetify — add it to js/vuetify/runtime-modules.json and src/runtime.js, and build js/vuetify`)
      }
      const key = JSON.stringify(rel)
      return {
        code: `const m = window.Vuetify && window.Vuetify.__modules && window.Vuetify.__modules[${key}]
if (!m) throw new Error("rvq: the page's Vuetify has no " + ${key} + " (js/vuetify, loaded before)")
export default m
`,
        syntheticNamedExports: true,
      }
    },
  }
}
