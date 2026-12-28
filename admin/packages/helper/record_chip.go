package helper

import (
	"path"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// RecordOpenEvent is the event that opens the detail of a record of mb — at
// detailHref, its address (ModelInfo.DetailingHref: "<listing>/<id>", or the
// one of SetDetailingHrefFunc) — in a dialog over whatever is open (a page, a
// drawer, a form, which keeps what was typed): the Detailing event of the
// listing of the address, with id (the record's, or a web.Var of it). The
// chip of a record chosen, read only (the select of a dialog), and RecordChip
// open by it.
func RecordOpenEvent(detailHref string, id any) *web.VueEventTagBuilder {
	return recordOpenEvent(path.Dir(detailHref), actions.Detailing, id)
}

func recordOpenEvent(listingHref, event string, id any) *web.VueEventTagBuilder {
	return web.Plaid().URL(listingHref).
		EventFunc(event).
		Query(presets.ParamID, id).
		Query(presets.ParamOverlay, actions.Dialog).
		Query(presets.ParamTargetPortal, actions.Dialog.PortalName())
}

// RecordChip is the chip of the record id of mb, text its title — the chip
// of a record chosen of a ModelSelectorBuilder read only (the select of a
// dialog in the detail), for a detail or a form that shows the record this
// one belongs to (the convention: presets/docs/conventions.md). Its click
// opens the record's detail — else its form — in a dialog
// (RecordOpenEvent); its link (the middle click: a new tab) is the address
// of its detail (ModelInfo.DetailingHref, which follows
// SetDetailingHrefFunc). Its parents: parents, else the request's cut to
// mb's depth. Without read permission on the record, or nothing to open, its
// title alone (no click). The builder given back is still the caller's to
// set (size, color, icon).
func RecordChip(ctx *web.EventContext, mb *presets.ModelBuilder, id model.ID, text string, parents ...model.ID) *v.VChipBuilder {
	if len(parents) == 0 {
		parents = presets.ParentsModelID(ctx.R)
		if n := len(mb.Parents()); len(parents) > n {
			parents = parents[:n]
		}
	}
	// the title text alone (v-pre: not a Vue template)
	chip := v.VChip(h.Span(text).Attr("v-pre", true)).Variant(v.VariantTonal).Attr("base-color", "primary")
	if id.IsZero() || mb.Permissioner().Reader(ctx.R, id, parents...).Denied() {
		return chip
	}
	info := mb.Info()
	var href string
	var open *web.VueEventTagBuilder
	switch {
	case info.HasDetailing():
		if href = info.DetailingHref(id.String(), parents...); href != "" {
			open = RecordOpenEvent(href, id.String())
		}
	case !mb.EditingDisabled():
		href = info.EditingHref(id.String(), parents...)
		open = recordOpenEvent(info.ListingHref(parents...), actions.EditForm, id.String())
	}
	if open == nil {
		return chip
	}
	return chip.Href(href).Class("cursor-pointer").
		Attr("@click.prevent", open.Go())
}
