package presets

import (
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/js"
	"github.com/go-rvq/rvq/web/vue"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"

	. "github.com/go-rvq/rvq/x/ui/vuetify"
)

type FlashMessage = web.FlashMessage

type FlashMessages = web.FlashMessages

// NewFlashMessages are the messages of msg (web.NewFlashMessages).
func NewFlashMessages(msg any, color ...string) FlashMessages {
	return web.NewFlashMessages(msg, color...)
}

// NewFlashMessage is the message of msg (web.NewFlashMessage).
func NewFlashMessage(msg any, color ...string) *FlashMessage {
	return web.NewFlashMessage(msg, color...)
}

// What an event says to the user goes in its ctx.Flash (ctx.ShowMessage,
// ctx.ShowError) and is drawn once, by the EventHandlerWrapper, in the portal
// FlashPortalName — the root's of the application (corejs), which the page
// replaced by a reload or a push state does not take with it. Nothing else
// draws a message of the server: vars.presetsMessage, the snackbar of the
// layouts, is of what is born in the browser (a request that failed, a file
// refused as it is dropped).

// PageFlash is the message that comes with the page (ctx.Flash: the one of
// the cookie, of the event before), taken from ctx: every layout has it.
func PageFlash(ctx *web.EventContext) h.HTMLComponent {
	flash := renderFlash(ctx.Flash)
	ctx.Flash = nil
	return flash
}

// flashShown marks the errors of ctx.Flash as shown where the event drew them
// (its form, its dialog): not in the portal too.
func flashShown(ctx *web.EventContext) {
	ctx.WithContextValue(ctxFlashShown, ctx.Flash)
}

// isFlashShown says flashShown was called for the ctx.Flash of now.
func isFlashShown(ctx *web.EventContext) bool {
	verr, ok := ctx.Flash.(*web.ValidationErrors)
	if !ok || verr == nil {
		return false
	}
	shown, _ := ctx.ContextValue(ctxFlashShown).(*web.ValidationErrors)
	return shown == verr
}

// flashError is the error the flash says (IsErrorFlash): the errors of a
// form as they are, a message as a global error.
func flashError(flash any) *web.ValidationErrors {
	if verr, ok := flash.(*web.ValidationErrors); ok {
		return verr
	}
	var texts []string
	for _, m := range NewFlashMessages(flash) {
		if m == nil {
			continue
		}
		if m.Text != "" {
			texts = append(texts, m.Text)
		} else if m.HtmlText != "" {
			texts = append(texts, m.HtmlText)
		}
	}
	verr := &web.ValidationErrors{}
	verr.GlobalError(strings.Join(texts, "\n"))
	return verr
}

func respondFlash(r *web.EventResponse, msg any) {
	if comp := renderFlash(msg); comp != nil {
		r.UpdatePortal(FlashPortalName, comp)
	}
}

func renderFlash(msg any, color ...string) h.HTMLComponent {
	if msg == nil {
		return nil
	}

	switch t := msg.(type) {
	case []*FlashMessage:
		return renderFlash(FlashMessages(t))
	case FlashMessages:
		if len(t) == 0 {
			return nil
		}
		var comps h.HTMLComponents
		for _, msg := range t {
			comps = append(comps, renderFlash(msg))
		}
		return comps
	}

	var (
		m       = web.NewFlashMessage(msg, color...)
		comps   h.HTMLComponents
		actions h.HTMLComponents
		flash   = js.Object{"show": true}
	)

	if m.Text == "" {
		if len(m.HtmlText) == 0 {
			return nil
		}

	}

	if m.Color == "" {
		m.Color = "success"
	}

	snack := VSnackbar().Location("top").
		Color(m.Color).
		ZIndex(2000000).
		Attr("v-model", "flash.show")

	if m.Persistent {
		// until it is closed
		snack.Timeout(-1)
	} else {
		if m.Duration == 0 {
			m.Duration = 5
			if m.Color == "error" {
				m.Duration *= 2
			}
		}
		snack.Timeout(m.Duration * 1000)
	}

	comps = append(comps, snack)

	if m.Detail != nil {
		flash["detail"] = false

		if d, _ := web.Unscoped(m.Detail).(*vx.VXDialogBuilder); d != nil {
			d.
				Expandable(true).
				Closable(true).
				VModel("flash.detail").
				Density(DensityCompact)
			comps = append(comps, m.Detail)
		} else {
			comps = append(comps, vx.VXDialog().
				SlotBody(m.Detail).
				VModel("flash.detail").
				Expandable(true).
				Closable(true).
				Width("400").
				Density(DensityCompact))
		}

		actions = append(actions, VBtn("").Variant("text").
			Attr("@click", "flash.detail = true").
			Children(VIcon("mdi-information")))
	}

	if !m.NotClosable {
		actions = append(actions, VBtn("").Variant("text").
			Attr("@click", "flash.show = false").
			Children(VIcon("mdi-close")))
	}

	if len(actions) > 0 {
		actions = h.HTMLComponents{web.Slot(actions...).Name("actions")}
	}

	var text h.HTMLComponent
	if len(m.Text) > 0 {
		text = h.Text(m.Text)
	} else {
		text = h.RawHTML(m.HtmlText)
	}

	if m.Body != nil {
		// the body, below the text: in the message itself
		text = h.Div(h.Div(text), h.Div(m.Body).Class("mt-2").Attr("data-flash-body", true))
	}

	snack.TagBuilder.Children(text, actions)
	// snack is already in comps (added above); rendering append(comps, snack)
	// would emit the snackbar — and thus its text — twice.
	return vue.UserComponent(comps...).Scope("flash", flash)
}
