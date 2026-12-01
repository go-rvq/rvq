BUN ?= bun

.PHONY: build
build:
	$(BUN) install
	$(BUN) run build
	$(MAKE) vue
	cp assets/* dist

# The page's Vue (window.Vue): the one of the workspace (js/package.json,
# overrides — the version every package of rvq/js builds with; js's tests
# check it), from its package, never another.
.PHONY: vue
vue:
	cp node_modules/vue/dist/vue.global.js dist/vue.global.dev.js
	cp node_modules/vue/dist/vue.global.prod.js dist/vue.global.prod.js

get:
	wget https://unpkg.com/vue-i18n@11 -O assets/vue-i18n.js
