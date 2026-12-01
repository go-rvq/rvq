// Plugins
import Components from 'unplugin-vue-components/vite'
import Vue from '@vitejs/plugin-vue'
import Vuetify, {transformAssetUrls} from 'vite-plugin-vuetify'

// Utilities
import {defineConfig} from 'vite'
import {fileURLToPath, URL} from 'node:url'
import {readFileSync} from 'node:fs'

// the version of Vuetify built (the workspace's: js/package.json, overrides)
const vuetifyVersion = JSON.parse(readFileSync(new URL('./node_modules/vuetify/package.json', import.meta.url), 'utf8')).version

// mdiFont puts the font of the icons (@mdi/font) beside the runtime: its
// files in vuetify/assets (served by x/ui/vuetify), its CSS first in
// index.css, its addresses /vuetify/assets/… — a library's build would
// inline them (7 MB of CSS).
function mdiFont() {
  const dir = new URL('./node_modules/@mdi/font/', import.meta.url)
  return {
    name: 'rvq-mdi-font',
    apply: 'build',
    // after the CSS of the bundle is made (vite:css-post)
    enforce: 'post',
    generateBundle(_, bundle) {
      for (const ext of ['eot', 'ttf', 'woff', 'woff2']) {
        this.emitFile({
          type: 'asset',
          fileName: `vuetify/assets/materialdesignicons-webfont.${ext}`,
          source: readFileSync(new URL(`fonts/materialdesignicons-webfont.${ext}`, dir)),
        })
      }
      const css = readFileSync(new URL('css/materialdesignicons.css', dir), 'utf8')
        .replace(/url\(("?)\.\.\/fonts\//g, 'url($1/vuetify/assets/')
      const index = bundle['vuetify/assets/index.css']
      if (!index) this.error('no vuetify/assets/index.css to put the icons\' CSS in')
      index.source = css + '\n' + index.source
    },
  }
}

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [
    Vue({
      template: { transformAssetUrls }
    }),
    // https://github.com/vuetifyjs/vuetify-loader/tree/master/packages/vite-plugin#readme
    Vuetify({
      styles: {
        configFile: 'src/scss/_vuetify.scss',
      },
    }),
    Components(),
    mdiFont(),
  ],
  define: { 'process.env': {} },
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    },
    extensions: [
      '.js',
      '.json',
      '.jsx',
      '.mjs',
      '.ts',
      '.tsx',
      '.vue',
    ],
  },
  server: {
    port: 3000,
  },
  // the page's one Vuetify (src/runtime.js: window.Vuetify, its modules for
  // the bundles of rvq/js, vuetify-global.mjs): vuetify/vuetify.js, its CSS
  // vuetify/assets/index.css (the fonts of the icons beside it); the version
  // of Vuetify in its first line (checked by js's tests)
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    lib: {
      entry: fileURLToPath(new URL('./src/runtime.js', import.meta.url)),
      formats: ['iife'],
      name: '__rvqVuetifyRuntime',
      fileName: () => 'vuetify/vuetify.js',
    },
    cssCodeSplit: false,
    rollupOptions: {
      external: ['vue'],
      output: {
        globals: {
          vue: 'Vue'
        },
        banner: `/*! rvq: the page's Vuetify ${vuetifyVersion} */`,
        assetFileNames: (a) => (a.name || '').endsWith('.css') ? 'vuetify/assets/index.css' : 'vuetify/assets/[name].[ext]',
      }
    },
  }
})
