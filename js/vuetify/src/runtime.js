/**
 * runtime.js — the one Vuetify of the page (window.Vuetify), of the version
 * of the workspace (js/package.json, overrides): its framework, its
 * components (the labs' too) and directives — createVuetify registers them
 * all —, its locales (__locale_messages), and its modules by their path in
 * the package (__modules: runtime-modules.json), which the bundles of rvq/js
 * take in place of a Vuetify of their own (vuetify-global.mjs): one theme,
 * one stack of overlays, one version.
 */
// the font of the icons (Material Design Icons): its CSS and its files
// beside the runtime's (vite.config.mjs, mdiFont) — not inlined
import 'vuetify/styles'
import '@/scss/index.scss'

import * as framework from 'vuetify'
import * as components from 'vuetify/components'
import * as labs from 'vuetify/labs/components'
import * as directives from 'vuetify/directives'
import * as locale from 'vuetify/locale'
import * as util from 'vuetify/lib/util/index.js'
import * as propsFactory from 'vuetify/lib/util/propsFactory.js'
import * as color from 'vuetify/lib/composables/color.js'
import * as component from 'vuetify/lib/composables/component.js'
import * as density from 'vuetify/lib/composables/density.js'
import * as theme from 'vuetify/lib/composables/theme.js'
import * as vbtn from 'vuetify/lib/components/VBtn/VBtn.js'

// the modules of the package the bundles import, by their path in it
// (runtime-modules.json: the same, checked by js's tests)
const modules = {
  'lib/framework.js': framework,
  'lib/components/index.js': components,
  'lib/labs/components.js': labs,
  'lib/directives/index.js': directives,
  'lib/locale/index.js': locale,
  'lib/util/index.js': util,
  'lib/util/propsFactory.js': propsFactory,
  'lib/composables/color.js': color,
  'lib/composables/component.js': component,
  'lib/composables/density.js': density,
  'lib/composables/theme.js': theme,
  'lib/components/VBtn/VBtn.js': vbtn,
}

// the components: the labs', a component of the core over a lab's of the
// same name
const all = { ...labs, ...components }

// createVuetify with every component and directive (as the bundle of
// Vuetify's dist), the options over them
function createVuetify(options = {}) {
  return framework.createVuetify({ components: all, directives, ...options })
}

window.Vuetify = {
  ...framework,
  createVuetify,
  components: all,
  directives,
  __modules: modules,
  __locale_messages: locale,
}
