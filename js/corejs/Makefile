BUN ?= bun

.PHONY: build
build:
	$(BUN) install
	$(BUN) run build
	$(MAKE) vue

# The page's Vue and vue-i18n (window.Vue, window.VueI18n): the ones of the
# workspace (js/package.json, overrides — the versions every package of
# rvq/js builds with; js's tests check them), from their packages, never
# others; the dev builds for RVQ_WEB_VUE_DEBUG.
.PHONY: vue
vue:
	cp node_modules/vue/dist/vue.global.js dist/vue.global.dev.js
	cp node_modules/vue/dist/vue.global.prod.js dist/vue.global.prod.js
	cp node_modules/vue-i18n/dist/vue-i18n.global.js dist/vue-i18n.dev.js
	cp node_modules/vue-i18n/dist/vue-i18n.global.prod.js dist/vue-i18n.js
