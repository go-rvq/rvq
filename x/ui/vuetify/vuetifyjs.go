package vuetify

import (
	"io/fs"
	"net/http"
	"strings"

	rvqjs "github.com/go-rvq/rvq/js"
	"github.com/go-rvq/rvq/web"
)

// JSComponentsPack is the page's one Vuetify (js/vuetify, src/runtime.js):
// window.Vuetify — createVuetify with every component (the labs' too) and
// directive, its locales (__locale_messages) and the modules the bundles of
// rvq/js take of it (__modules) —, of the version of the workspace of
// rvq/js (its tests check it). Loaded before those bundles.
func JSComponentsPack() web.ComponentsPack {
	return web.ComponentsPackBuilder(func(ctx *web.ComponentsPackBuilderContext) {
		FS, _ := fs.Sub(rvqjs.Vuetify, "vuetify/dist/vuetify")
		ctx.AppendFile(FS, "vuetify.js")
	})
}

// CSSComponentsPack is its CSS (the admin's settings of Vuetify, the font of
// the icons), the font's files served by HandleMaterialDesignIcons.
func CSSComponentsPack() web.ComponentsPack {
	v, err := rvqjs.Vuetify.ReadFile("vuetify/dist/vuetify/assets/index.css")
	if err != nil {
		panic(err)
	}
	return web.ComponentsPack(append(v, ';'))
}

func fontEot() web.ComponentsPack {
	v, err := rvqjs.Vuetify.ReadFile("vuetify/dist/vuetify/assets/materialdesignicons-webfont.eot")
	if err != nil {
		panic(err)
	}
	return web.ComponentsPack(v)
}

func fontTtf() web.ComponentsPack {
	v, err := rvqjs.Vuetify.ReadFile("vuetify/dist/vuetify/assets/materialdesignicons-webfont.ttf")
	if err != nil {
		panic(err)
	}
	return web.ComponentsPack(v)
}

func fontWoff2() web.ComponentsPack {
	v, err := rvqjs.Vuetify.ReadFile("vuetify/dist/vuetify/assets/materialdesignicons-webfont.woff2")
	if err != nil {
		panic(err)
	}
	return web.ComponentsPack(v)
}

func fontWoff() web.ComponentsPack {
	v, err := rvqjs.Vuetify.ReadFile("vuetify/dist/vuetify/assets/materialdesignicons-webfont.woff")
	if err != nil {
		panic(err)
	}
	return web.ComponentsPack(v)
}

type muxer interface {
	Handle(pattern string, handler http.Handler)
}

func HandleMaterialDesignIcons(prefix string, mux muxer) {
	mux.Handle(prefix+"/vuetify/assets/index.css", web.PacksHandler(
		"text/css",
		web.ComponentsPack(
			strings.ReplaceAll(string(CSSComponentsPack()), "/vuetify/assets/materialdesignicons", prefix+"/vuetify/assets/materialdesignicons")),
	))
	mux.Handle(prefix+"/vuetify/assets/materialdesignicons-webfont.eot", web.PacksHandler("application/vnd.ms-fontobject",
		fontEot()))
	mux.Handle(prefix+"/vuetify/assets/materialdesignicons-webfont.ttf", web.PacksHandler("font/ttf", fontTtf()))
	mux.Handle(prefix+"/vuetify/assets/materialdesignicons-webfont.woff", web.PacksHandler("font/woff", fontWoff()))
	mux.Handle(prefix+"/vuetify/assets/materialdesignicons-webfont.woff2", web.PacksHandler("font/woff2", fontWoff2()))
}

const initVuetify = `(app, vueOptions) => app.use(Vuetify.createVuetify({{vuetifyOpts}}))`

const defaultVuetifyOpts = `{
  icons: {
    // defaultSet: 'md', // 'mdi' || 'mdiSvg' || 'md' || 'fa' || 'fa4'
  },
  locale: {
    messages: {
		'pt-BR': window.Vuetify.__locale_messages.pt,
		...window.Vuetify.__locale_messages
	}
  },
  theme: {
	themes: {
	  rvq: {
		dark: false,
		colors: {
		  primary:   "#3E63DD",
		  secondary: "#5B6471",
		  accent:    "#82B1FF",
		  error:     "#82B1FF",
		  info:      "#0091FF",
		  success:   "#30A46C",
		  warning:   "#F76808",
		}
	  },
	},
  },
}`

var vuetifyOpts string

func ChangeVuetifyOpts(opts string) {
	vuetifyOpts = opts
}

func Vuetify() string {
	if vuetifyOpts == "" {
		vuetifyOpts = defaultVuetifyOpts
	}
	return strings.NewReplacer("{{vuetifyOpts}}", vuetifyOpts).
		Replace(initVuetify)
}
