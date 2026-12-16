// Plugins
import Components from 'unplugin-vue-components/vite'
import {Vuetify3Resolver} from 'unplugin-vue-components/resolvers'
import Vue from '@vitejs/plugin-vue'
import Vuetify, {transformAssetUrls} from 'vite-plugin-vuetify'
import ViteFonts from 'unplugin-fonts/vite'
import {resolve} from 'path'
import vueJsx from '@vitejs/plugin-vue-jsx'

import svgLoader from 'vite-svg-loader';

// Utilities
import {defineConfig, loadEnv} from 'vite'
import {fileURLToPath, URL} from 'node:url'
import {existsSync, realpathSync} from 'node:fs'
import {vuetifyGlobal} from '../vuetify/vuetify-global.mjs'

// The diff browser (<vx-diff-browser>) is gad's git-vuetify's (web/git-vuetify,
// src/diff): from the source of a gad checkout — GAD_DIR, or the one beside
// this workspace —, as js/gadide has the IDE.
const gadDir = resolve(process.env.GAD_DIR || resolve(__dirname, '../../../../../../../gade/src/github.com/gad-lang/gad'))
const gadDiff = resolve(gadDir, 'web/git-vuetify/src/diff/index.ts')
// the structure of a gad source as a tree (<vx-gad-code>): the IDE's too
const gadStructure = resolve(gadDir, 'web/ide-vuetify/src/structure/index.ts')
// the edges panes are resized by (<vx-gad-code>, <vx-codemirror>'s help)
const gadResize = resolve(gadDir, 'web/git-vuetify/src/resize/index.ts')
// the strips of fixed buttons around the editors (vx-tiptap-editor's panels,
// go-rvq/rvq#37): the IDE's, without its dockview
const gadDock = resolve(gadDir, 'web/ide-vuetify/src/dock/strips-index.ts')
// the one tiptap (its core, its ProseMirror) of the bundle: vuetifyx's own
const tiptapCore = realpathSync(resolve(__dirname, 'node_modules/@tiptap/core/dist/index.js'))
const tiptapPm = realpathSync(resolve(__dirname, 'node_modules/@tiptap/pm'))
// the ProseMirror of tiptap's pm, for the packages that import it by its own
// names (prosemirror-tables: its column resizing's decorations)
const prosemirror = (name: string) => realpathSync(resolve(tiptapPm, '../..', name, 'dist/index.js'))
if (!existsSync(gadDiff)) throw new Error(`vuetifyx: no ${gadDiff} (set GAD_DIR to a gad checkout with its submodules)`)

// https://vitejs.dev/config/
export default ({command, mode}) => {
  process.env = {...process.env, ...loadEnv(mode, process.cwd())};
  return defineConfig({
    build: {
      // minify: false,
      outDir: 'dist',
      emptyOutDir: true,
      lib: {
        entry: resolve(__dirname, 'src/lib/main.ts'),
        formats: ['umd'],
        name: 'vuetifyxjs'
      },
      copyPublicDir: false,
      rollupOptions: {
        // Vuetify: the page's (vuetifyGlobal), never a copy of its own; Vue
        // and vue-i18n: the page's globals (window.Vue, window.VueI18n:
        // corejs's) — a copy of vue-i18n would be another version
        external: ['vue', 'vue-i18n'],
        output: {
          assetFileNames: (assetInfo) => {
            return 'vuetifyxjs.css'
          },
          globals: {
            vue: 'Vue',
            'vue-i18n': 'VueI18n'
          }
        }
      },
      cssCodeSplit: false,
    },

    publicDir: './src/demo/public',

    plugins: [
      svgLoader(),
      Vue({
        template: { transformAssetUrls }
      }),
      vueJsx(),
      // the build: Vuetify the page's (window.Vuetify, js/vuetify) — one
      // theme, one stack of overlays, one version —, its components of the
      // templates from it (Components, Vuetify3Resolver: vuetify/components)
      vuetifyGlobal(),
      // the demo and the tests: Vuetify itself, its components imported
      // (autoImport) — in the build it would import a copy of them
      // https://github.com/vuetifyjs/vuetify-loader/tree/master/packages/vite-plugin#readme
      ...(command === 'build' ? [] : [Vuetify({
        autoImport: { labs: true },
        styles: {
          configFile: 'src/styles/settings.scss',
        },
      })]),
      Components({
        dts: true,
        dirs: ['src/demo/components', 'src/lib'],
        resolvers: [Vuetify3Resolver()],
        include: [/\.vue$/]

      }),
      ViteFonts({
        google: {
          families: [{
            name: 'Roboto',
            styles: 'wght@100;300;400;500;700;900'
          }]
        }
      })//,
      //tsconfigPaths()
    ],
    define: { 'process.env': {} },
    css: {
      preprocessorOptions: {
        scss: {
          // additionalData: `@use "@/styles/settings.scss" as settings;`, // Adjust path as needed
        },
      },
    },
    resolve: {
      alias: [
        {find: '@gad-lang/git-vuetify/diff', replacement: gadDiff},
        {find: '@gad-lang/ide-vuetify/structure', replacement: gadStructure},
        {find: '@gad-lang/git-vuetify/resize', replacement: gadResize},
        {find: '@gad-lang/ide-vuetify/dock', replacement: gadDock},
        // <rvq-portal> and the compilation of templates: the portal package's
        // source (js/portal)
        {find: '@rvq/portal', replacement: resolve(__dirname, '../portal/src/index.ts')},
        // the orientation of an image (turn, mirror): the image editor's source
        // (js/image-editor), of the camera
        {find: '@rvq/image-editor/orient', replacement: resolve(__dirname, '../image-editor/src/core/orient.ts')},
        // the editors of a text and their builders (the plugins of the
        // TipTap, the MarkdownBuilder): the mdkit package's source (js/mdkit)
        {find: '@rvq/mdkit', replacement: resolve(__dirname, '../mdkit/src/index.js')},
        // one tiptap, one ProseMirror for every importer — vuetify-pro-tiptap
        // has copies of its own (its node_modules), mdkit the workspace's —:
        // a plugin, a decoration, a node of one are the editor's (dedupe
        // left the nested copies)
        {find: /^@tiptap\/core$/, replacement: tiptapCore},
        {find: /^@tiptap\/pm\/(.+)$/, replacement: tiptapPm + '/dist/$1/index.js'},
        ...['view', 'state', 'model', 'transform'].map((n) => ({find: new RegExp(`^prosemirror-${n}$`), replacement: prosemirror('prosemirror-' + n)})),
        {find: '@', replacement: fileURLToPath(new URL('./src', import.meta.url))}
      ],
      // one of each — the gad source's imports resolved here, not in its
      // node_modules: CodeMirror's state fields need it, Vuetify's provides
      dedupe: ['vue', 'vuetify', '@tiptap/core', '@tiptap/pm', '@codemirror/state', '@codemirror/view', '@codemirror/language',
        '@codemirror/autocomplete', '@codemirror/lint', '@codemirror/commands', '@codemirror/merge',
        '@codemirror/theme-one-dark', '@codemirror/lang-css', '@codemirror/lang-go', '@codemirror/lang-html',
        '@codemirror/lang-javascript', '@codemirror/lang-json',
        'dockview-vue', 'dockview-core', '@gad-lang/codemirror-gad'],
      extensions: [
        '.js',
        '.json',
        '.jsx',
        '.mjs',
        '.ts',
        '.tsx',
        '.vue'
      ]
    },
    server: {
      port: parseInt(process.env.VITE_PORT || '3000'),
      host: process.env.VITE_HOST === 'true',
      allowedHosts: true
    }
  })
}
