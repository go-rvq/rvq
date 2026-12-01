package web

// @snippet_begin(PackrSample)
import (
	"io/fs"

	rvqjs "github.com/go-rvq/rvq/js"
	"github.com/go-rvq/rvq/x/osenv"
)

func JSComponentsPack() ComponentsPack {
	return ComponentsPackFromFile(rvqjs.CoreJS, "corejs/dist/index.js")
}

var webVueDebug = osenv.GetBool("RVQ_WEB_VUE_DEBUG", "Use dev vue.js javascript source code to debug vue components", false)

// JSVueComponentsPack is the page's Vue and vue-i18n (window.Vue,
// window.VueI18n), of the versions of the workspace of rvq/js (corejs's
// make vue; js's tests check them): their production builds, their dev ones
// with RVQ_WEB_VUE_DEBUG.
func JSVueComponentsPack() ComponentsPack {
	return ComponentsPackBuilder(func(ctx *ComponentsPackBuilderContext) {
		vue, i18n := "vue.global.prod.js", "vue-i18n.js"
		if webVueDebug {
			vue, i18n = "vue.global.dev.js", "vue-i18n.dev.js"
		}
		box, _ := fs.Sub(rvqjs.CoreJS, "corejs/dist")
		ctx.AppendFile(box, vue)
		ctx.AppendFile(box, i18n)
	})
}

// @snippet_end
