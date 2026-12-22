package presets

import (
	"fmt"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// What a plain click on a link opens over the page — the dialog of a record
// (its detail's), of a listing, of a page (an iframe) —, the link itself the
// rest: the middle button, Ctrl or Cmd open it in a new tab
// (Breadcrumb.Click, ui.OpenDetail).

// DetailDialogEvent is the event that opens the detail of the record id (its
// parents parentsID) in a dialog — the one a row of its listing opens.
func (mb *ModelBuilder) DetailDialogEvent(id string, parentsID ...ID) *web.VueEventTagBuilder {
	return web.Plaid().
		EventFunc(actions.Detailing).
		URL(mb.Info().ListingHref(parentsID...)).
		Query(ParamID, id).
		Query(ParamTargetPortal, actions.Dialog.PortalName()).
		Query(ParamOverlay, actions.Dialog.String())
}

// DetailDialogClick is the JavaScript of DetailDialogEvent.
func (mb *ModelBuilder) DetailDialogClick(id string, parentsID ...ID) string {
	return mb.DetailDialogEvent(id, parentsID...).Go()
}

// ListingDialogClick is the JavaScript that opens the listing of the model
// (under parentsID) in a dialog.
func (mb *ModelBuilder) ListingDialogClick(parentsID ...ID) string {
	return web.Plaid().
		EventFunc(actions.OpenListingDialog).
		URL(mb.Info().ListingHref(parentsID...)).
		Query(ParamOverlay, actions.Dialog.String()).
		Go()
}

// listingClick is the click of a step of a trail to the listing of mb
// (under parentsID): its dialog; of a page of its own (ListingBuilder.PageFunc)
// an iframe; none to who may not list it (the link answers it).
func (mb *ModelBuilder) listingClick(ctx *web.EventContext, parentsID ...ID) string {
	if mb.permissioner.Lister(ctx.R, parentsID...).Denied() {
		return ""
	}
	if mb.listing != nil && mb.listing.pageFunc != nil {
		return FrameDialogClick(mb.Info().ListingHref(parentsID...), mb.TTitlePlural(ctx.Context()))
	}
	return mb.ListingDialogClick(parentsID...)
}

// detailClick is the click of a step of a trail to the record id of mb
// (under parentsID), label its title: the dialog of its detail; of a page of
// its own (DetailingBuilder.PageFunc) an iframe; none of a model of no detail,
// to who may not read it.
func (mb *ModelBuilder) detailClick(ctx *web.EventContext, id, label string, parentsID ...ID) string {
	if !mb.hasDetailing || mb.detailingDisabled {
		return ""
	}
	mid, err := mb.ParseRecordID(id)
	if err != nil || mb.permissioner.Reader(ctx.R, mid, parentsID...).Denied() {
		return ""
	}
	if mb.detailing != nil && mb.detailing.pageFunc != nil {
		return FrameDialogClick(mb.Info().DetailingHref(id, parentsID...), label)
	}
	return mb.DetailDialogClick(id, parentsID...)
}

// FrameDialogClick is the JavaScript that opens the page href in the
// dialog of the layout (frameDialog), title its title: the page whole, in
// an iframe — a page has no dialog of its own.
func FrameDialogClick(href, title string) string {
	return fmt.Sprintf("vars.presetsFrame = {show: true, src: %s, title: %s}", h.JSONString(href), h.JSONString(title))
}

// frameDialog is the dialog of the layout of a page opened over it
// (FrameDialogClick): an iframe of the name of an embedded admin
// (EmbeddedWindowName: its menu closed, the room the page's); drawn as it
// opens, gone as it closes.
func frameDialog() h.HTMLComponent {
	return vx.VXDialog(
		h.Iframe().
			Name(EmbeddedWindowName).
			Attr("v-if", "vars.presetsFrame.show").
			Attr(":src", "vars.presetsFrame.src").
			Attr(":title", "vars.presetsFrame.title").
			Style("height: 100%; width: 100%; border: none; display: block"),
	).
		Closable(true).
		Expandable(true).
		Density(DensityCompact).
		Attr(":title", "vars.presetsFrame.title").
		Attr("width", "90%").
		Attr("height", "90%").
		Attr("v-model", "vars.presetsFrame.show").
		Attr("data-presets-frame-dialog", true)
}
