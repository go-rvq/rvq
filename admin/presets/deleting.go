package presets

import (
	"fmt"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/vue"
	"github.com/go-rvq/rvq/x/perm"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

func (b *ListingBuilder) DeleteFunc(v DeleteFunc) (r *ListingBuilder) {
	b.Deleter = v
	return b
}

func (b *ListingBuilder) WrapDeleteFunc(w func(in DeleteFunc) DeleteFunc) (r *ListingBuilder) {
	b.Deleter = w(b.Deleter)
	return b
}

func (b *ListingBuilder) doDelete(ctx *web.EventContext) (r web.EventResponse, err error) {
	// the response, to what the deleting adds to it (ctx.Resp)
	prev := ctx.Resp
	ctx.Resp = &r
	defer func() { ctx.Resp = prev }()

	if b.mb.deletingDisabled {
		err = perm.PermissionDenied
		return
	}

	pk := ctx.R.FormValue(ParamID)

	if pk == "" {
		ctx.ShowMessage(MustGetMessages(ctx.Context()).ErrEmptyParamID.Error(), "warning")
		return
	}

	var (
		obj     = b.mb.NewModel()
		id      ID
		related = ctx.R.FormValue("cascade") == "true"
	)

	if id, err = b.mb.ParseRecordID(pk); err != nil {
		return
	}

	id.SetTo(obj)
	// the record as it is: its restriction is of its fields (a draft only,
	// …), not of a record made of its id alone
	if err = b.fetchForDeletion(obj, id, ctx); err != nil {
		return
	}

	if related {
		if !b.DeletingWithRelatedRestriction.CanObj(obj, ctx) {
			err = perm.PermissionDenied
			return
		}
	} else if !b.DeletingRestriction.CanObj(obj, ctx) {
		err = perm.PermissionDenied
		return
	}

	if len(pk) > 0 {
		if err = b.Deleter(obj, id, related, ctx); err != nil {
			return
		}
	}

	if ctx.Flash == nil {
		ctx.ShowMessage(MustGetMessages(ctx.Context()).SuccessfullyDeleted)
	}

	web.AppendRunScripts(&r, "closer.show = false; presetsListing?.loader?.go()")

	if postDeleteConfig := ctx.R.URL.Query().Get(ParamPostDeleteCallback); postDeleteConfig != "" {
		cb := web.DecodeCallback(postDeleteConfig)
		web.AppendRunScripts(&r, web.ApplyChangeEvent(cb.Script(), web.Deleted, pk))
		r.ReloadPortals = append(r.ReloadPortals, cb.ReloadPortals...)
	}
	return
}

func (b *ListingBuilder) deleteConfirmation(ctx *web.EventContext) (r web.EventResponse, err error) {
	msgr := MustGetMessages(ctx.Context())
	id := ctx.R.FormValue(ParamID)
	targetPortal := ctx.R.FormValue(ParamTargetPortal)

	var (
		obj           = b.mb.NewModel()
		modelTitle    = b.mb.TTitle(ctx.Context())
		theModelTitle = b.mb.TTheTitle(ctx.Context())
		title         string
		ido           ID
		relatedComp   h.HTMLComponent
		extraQueries  map[string]string
	)

	if ido, err = b.mb.ParseRecordID(id); err != nil {
		return
	}

	ido.SetTo(obj)
	if err = b.fetchForDeletion(obj, ido, ctx); err != nil {
		return
	}

	if b.relatedDeletionConfig != nil {
		rdCtx := &RelatedDeletionContext{
			Builder: b,
			Obj:     obj,
			Context: ctx,
			FormKey: "cascade.value",
		}

		if err = b.relatedDeletionConfig(rdCtx); err != nil {
			return
		}

		if rdCtx.Enabled {
			if !b.DeletingWithRelatedRestriction.CanObj(obj, ctx) {
				err = perm.PermissionDenied
				return
			}

			hint := rdCtx.Description

			if hint == "" {
				hint = msgr.DeleteRelatedHint
			}

			relatedComps := h.HTMLComponents{
				VSwitch().
					Attr("v-model", []byte(rdCtx.FormKey)).
					Color(ColorWarning).
					Label(msgr.DeleteRelated).
					Hint(hint).
					PersistentHint(true),
			}

			if !rdCtx.ShowRelatedDisabled && b.showRelatedItensForDeletionActionFunc != nil {
				portalID := ctx.UID()
				relatedComps = append(relatedComps,
					web.Portal().Name(portalID),
					VBtn(msgr.ShowRelatedItemsTitle).
						Color(ColorInfo).
						Size(SizeSmall).
						Variant(VariantText).
						Attr("@click", web.Plaid().
							EventFunc(actions.ShowRelatedItensForDeletion).
							Query(ParamTargetPortal, portalID).
							Query(ParamID, id).
							URL(ctx.R.URL.EscapedPath()).
							Go()))
			}

			relatedComp = VCard(VCardText(relatedComps))

			if rdCtx.WrapComponent != nil {
				relatedComp = rdCtx.WrapComponent(relatedComp)
			}
			extraQueries = rdCtx.Queries
		} else if !b.DeletingRestriction.CanObj(obj, ctx) {
			err = perm.PermissionDenied
			return
		}
	} else if !b.DeletingRestriction.CanObj(obj, ctx) {
		err = perm.PermissionDenied
		return
	}

	if title, err = b.mb.RecordTitleFetch(obj, ctx); err != nil {
		return
	}

	doDelete := web.Plaid().
		EventFunc(actions.DoDelete).
		Queries(ctx.Queries()).
		Query("cascade", web.Var("cascade.value")).
		URL(ctx.R.URL.EscapedPath())
	for _, name := range sortedKeys(extraQueries) {
		doDelete.Query(name, web.Var(extraQueries[name]))
	}

	// the portal asked, else the admin's dialog
	b.mb.p.Dialog().
		SetValidTargetPortalName(targetPortal).
		Respond(ctx, &r, vue.UserComponent(
			vx.VXDialog().
				Density(DensityCompact).
				Style("max-width: 500px").
				SlotBody(
					VAlert(
						h.RawHTML(msgr.DeleteConfirmationHtml(modelTitle, theModelTitle, title)),
					).Type(TypeWarning).
						Variant(VariantTonal),
					relatedComp,
				).
				ToolbarProps(fmt.Sprintf(`{color:%q}`, ColorError)).
				SlotBottom(h.HTMLComponents{
					VSpacer(),
					VBtn(msgr.Cancel).
						Variant(VariantFlat).
						Class("ml-2").
						On("click", "closer.show = false"),
					VBtn(msgr.Delete).
						Color(ColorError).
						Variant(VariantFlat).
						Theme(ThemeDark).
						Attr("@click", doDelete.Go()),
				}).
				Title(msgr.Delete),
		).ScopeVar("cascade", "{value: false}"))
	return
}

// fetchForDeletion reads the record of id into obj (its id set) by the data
// operator of the model, the restrictions of the deletion then asked of it;
// a model without one keeps obj as it is.
func (b *ListingBuilder) fetchForDeletion(obj any, id ID, ctx *web.EventContext) error {
	do := b.mb.CurrentDataOperator()
	if do == nil {
		return nil
	}
	return do.Fetch(obj, id, ctx)
}
