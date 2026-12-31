package presets

import (
	"log"
	"net/http"

	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/corejs"
	"github.com/go-rvq/rvq/web/printer"
	"github.com/go-rvq/rvq/x/perm"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/go-rvq/rvq/x/ui/vuetifyx"
	"go.uber.org/zap"
)

func (b *Builder) MuxSetup(f func(prefix string, r *http.ServeMux)) *Builder {
	b.muxSetup = append(b.muxSetup, f)
	return b
}

func (b *Builder) SetupRoutes(mux *http.ServeMux) {
	if routesDebug {
		b.logger.Info("initializing mux for", zap.Reflect("models", modelNames(b.models)), zap.String("prefix", b.prefix))
	}

	ub := b.builder
	// the page of each group of the menu with no page of its own: its index
	b.setupGroupPages()
	b.registerAssetsService()

	assets := b.ServicePath(AssetsService)
	mainJSPath := assets + "/main.js"
	mux.Handle("GET "+mainJSPath,
		ub.PacksHandler("text/javascript",
			web.ComponentsPack(corejs.RegisterComponentWithDefaults(Vuetify())),
			JSComponentsPack(),
			vuetifyx.JSComponentsPack(),
			web.JSComponentsPack(),
		),
	)

	if routesDebug {
		log.Println("mounted url:", mainJSPath)
	}

	vueJSPath := assets + "/vue.js"
	mux.Handle("GET "+vueJSPath,
		ub.PacksHandler("text/javascript",
			web.JSVueComponentsPack(),
		),
	)

	mux.Handle("GET "+assets+"/main.css",
		ub.PacksHandler("text/css",
			web.ComponentsPack(fixLayoutCSS),
			vuetifyx.CSSComponentsPack(),
			web.StdContentStyles(),
		),
	)

	HandleMaterialDesignIcons(assets, mux)

	if routesDebug {
		log.Println("mounted url:", vueJSPath)
	}

	for _, ea := range b.extraAssets {
		fullPath := b.extraFullPath(ea)
		mux.Handle("GET "+fullPath, ub.PacksHandler(
			ea.contentType,
			ea.body,
		))

		if routesDebug {
			log.Println("mounted url:", fullPath)
		}
	}

	homeURL := b.prefix

	if homeURL == "" {
		homeURL = "/{$}"
	}

	mux.Handle(
		homeURL,
		b.Wrap(b.layoutFunc(b.getHomePageFunc(), b.homePageLayoutConfig)),
	)

	b.pagesRegistrator.
		Build().
		SetupRoutes(mux, func(pattern string, ph *PageHandler) {
			if routesDebug {
				log.Printf("mounted url: %s\n", pattern)
			}
		})

	for _, m := range b.models {
		m.SetupRoutes(mux)
	}

	b.setupServices(mux)

	for _, f := range b.muxSetup {
		f(b.prefix, mux)
	}

	// b.handler = mux
	// Handle 404
	b.mux = mux
	b.handler = b.middleware(mux)
}

func (b *Builder) middleware(handler http.Handler) http.Handler {
	notFoundHandler := b.Wrap(b.layoutFunc(b.getNotFoundPageFunc(), b.notFoundPageLayoutConfig))
	return printer.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedResponse := &wrapedResponseWriter{web.WrapResponseWriter(w)}
		handler.ServeHTTP(capturedResponse, r)
		if capturedResponse.StatusCode() == http.StatusNotFound {
			if !b.skipNotFoundHandler(r) {
				// If no other handler wrote to the response, assume 404 and write our custom response.
				notFoundHandler.ServeHTTP(&forcedStatusWriter{ResponseWriter: w, code: http.StatusNotFound}, r)
			}
		}
	}))
}

func (b *Builder) AddWrapHandler(key string, f func(in http.Handler) (out http.Handler)) {
	b.wrapHandlers[key] = f
}

func (b *Builder) WrapModel(m *ModelBuilder, pf web.PageFunc) http.Handler {
	hd := b.Wrap(pf, func(p *web.PageBuilder) {
		if m == nil {
			return
		}
		m.registerDefaultEventFuncs()
		p.MergeHub(m.EventsHub.Wrap(WrapEventHandler))
	})
	if m == nil {
		return hd
	}
	return m.guarded(hd)
}

func (b *Builder) Wrap(pf web.PageFunc, doPage ...DoPageBuilder) http.Handler {
	p := b.builder.Page(pf)

	for _, f := range doPage {
		f(p)
	}

	handlers := b.I18n().EnsureLanguage(p)

	for _, wrapHandler := range b.wrapHandlers {
		handlers = wrapHandler(handlers)
	}

	return handlers
}

type EventHandlerWrapper struct {
	web.EventHandler
}

func (w *EventHandlerWrapper) Handle(ctx *web.EventContext) (r web.EventResponse, err error) {
	r, err = w.EventHandler.Handle(ctx)
	if ctx.W.Writed() {
		return
	}

	var msgs FlashMessages
	if err != nil {
		if err == perm.PermissionDenied {
			err = MustGetMessages(ctx.Context()).ErrPermissionDenied
		}
		msgs.Append(NewFlashMessage(err))
		err = nil
	} else {
		msgs = GetFlashMessages(ctx)
		if ctx.Flash != nil {
			msgs.Append(NewFlashMessages(ctx.Flash)...)
		}
	}

	if v, ok := ctx.ContextValue(CtxEventHandlerWrapperNoFlash).(bool); !ok || !v {
		RespondFlash(&r, msgs)
		if r.PushState != nil {
			// the page the push state loads replaces this one: the message
			// shown in it (a code shown once with it, never in a cookie)
			for _, pu := range r.UpdatePortals {
				if pu.Name == FlashPortalName {
					pu.AfterPushState = true
				}
			}
		}
	} else {
		if len(msgs) > 0 {
			ctx.Flash = msgs
			// on "/": the page that reads it deletes it on the same path —
			// the default path, the event's, was not always the page's, and
			// the message came back in other pages
			web.RespondFlashCookie(web.FlashCookieName, "/", []byte{}, ctx, &web.PageResponse{})
		}
	}
	return
}

func WrapEventHandler(wh web.EventHandler) web.EventHandler {
	if hw, ok := wh.(*EventHandlerWrapper); ok {
		return hw
	}
	return &EventHandlerWrapper{EventHandler: wh}
}
