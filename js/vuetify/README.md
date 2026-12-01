# js/vuetify — the page's one Vuetify

The admin's page has **one Vue, one vue-i18n and one Vuetify**, of the version of the
workspace of `rvq/js` (`js/package.json`, `overrides`): one theme, one stack
of overlays (a dialog opened from a dialog is above it, and has the focus),
one version.

## The runtime

`bun run build` (`make dist`) makes `dist/vuetify/vuetify.js` from
`src/runtime.js`: `window.Vuetify`, with

- `createVuetify`, which registers every component (the labs' too) and
  directive — the admin's `x/ui/vuetify` calls it;
- `components`, `directives`, the framework's composables (`useTheme`…);
- `__locale_messages`: Vuetify's locales;
- `__modules`: the modules of the package the bundles of `rvq/js` import, by
  their path in it (`runtime-modules.json`).

Its CSS is `dist/vuetify/assets/index.css`: the admin's settings
(`src/scss/_vuetify.scss`), its overrides (`src/scss/index.scss`) and the
font of the icons (Material Design Icons, its files beside it). Its first
line says the version of Vuetify.

## The other bundles: `vuetify-global.mjs`

A bundle of `rvq/js` (vuetifyx, gadide…) never carries Vuetify. Its build
has the plugin `vuetifyGlobal()` (from `../vuetify/vuetify-global.mjs`): an
import of `vuetify` or of a module of it becomes the runtime's module of the
same file (`window.Vuetify.__modules`), its styles nothing. A module the
runtime does not have fails the build: add it to `runtime-modules.json` and
to `src/runtime.js`, and build this package again. The tests (vitest) take
Vuetify itself.

The page loads this runtime before those bundles (`x/ui/vuetify`'s
`JSComponentsPack`).

## Vue and vue-i18n

`window.Vue` and `window.VueI18n` are `corejs`'s `dist/vue.global.*.js` and
`dist/vue-i18n*.js`, copied from the packages of the workspace
(`make -C ../corejs vue`), never downloaded; their production builds, the
dev ones with `RVQ_WEB_VUE_DEBUG`. A bundle takes them as globals
(`external`: `vue`, `vue-i18n`), never a copy.

## The lock

`js/versions_test.go` (in `go test ./...`, so in the hook of a commit)
fails when

- a `package.json` of `rvq/js` declares `vue`, `vue-i18n` or `vuetify` of a
  version other than the workspace's (exact), or installs another;
- the page's Vue, vue-i18n (`corejs/dist`) or Vuetify
  (`dist/vuetify/vuetify.js`) is of another version;
- a bundle (`*/dist/*.js`) carries a Vuetify or a vue-i18n of its own;
- a module of `runtime-modules.json` is not in `src/runtime.js`.

To change the version: `overrides` of `js/package.json` and the
`package.json` of every package, `bun install` (in `js/` and `js/gadide`),
then build this package, `corejs` (`make vue`) and the bundles.
