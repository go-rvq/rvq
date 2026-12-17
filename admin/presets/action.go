package presets

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
)

type ActionLinkHandler func(baseModel *ModelBuilder, ctx *web.EventContext, q url.Values, id string)
type ActionOnClickHandler func(ctx *web.EventContext, id string, obj any) string

type ActionType uint8

const (
	ActionTypeListItem ActionType = iota
	ActionTypeList
	ActionTypeDetailing
	ActionTypePage
)

type ListingDoActionOptions struct {
	ListReloadDisabled bool
	Flash              any
}

type PageDoActionOptions struct {
	ReloadPage         bool
	AutoReloadDisabled bool
}

type ActionBuilder struct {
	NameLabel

	p              *Builder
	onClick        ActionOnClickHandler
	buttonCompFunc ButtonComponentFunc
	// buttonObjCompFunc, when set, is the button of the record (ButtonObjCompFunc)
	buttonObjCompFunc           func(ctx *web.EventContext, id string, obj any) h.HTMLComponent
	updateFunc                  ActionUpdateFunc
	compFunc                    ActionComponentFunc
	buildCompFunc               ActionBuildComponentFunc
	wrapButtonFunc              func(old ButtonComponentFunc) ButtonComponentFunc
	fullComponent               bool
	dialogWidth                 string
	buttonColor                 string
	icon                        string
	doBtnLabel                  func(ctx *web.EventContext) string
	enabledFunc                 ActionEnabledFunc
	enabledObjFunc              ActionEnabledObjFunc
	linkHandler                 ActionLinkHandler
	showInList                  bool
	typ                         ActionType
	db                          *DetailingBuilder
	primaryActionPositionBottom bool
	verifier                    func(ctx *web.EventContext) *perm.Verifier
	// trash is where it is available (TrashPolicy)
	trash TrashPolicy
	// permName is the permission it asks (SetPermName); "": its own
	// (ActionPerm of its name)
	permName string
	// noPerm: no permission of its own (NoPerm) — not in the permissions;
	// it asks its parent's
	noPerm bool
	// toolbar: a button of the detailing's toolbar (ToolbarButton)
	toolbar     bool
	toolbarLook ActionToolbarLookFunc
	// inline: an icon of the row of the listing, at the left of its menu,
	// not in it (Inline)
	inline bool
	// formRedraw decodes the form of the action and changes it — a row added
	// to a list, a refresh — for it to be drawn again, not done
	// (ActionFormBuilder, go-rvq/rvq#17)
	formRedraw func(id string, ctx *web.EventContext) error
}

const (
	// ParamActionFormAddRow is the key of the list of the form of an action
	// its + adds a row to: the action draws its form again with it, not
	// done.
	ParamActionFormAddRow = "presets_actionFormAddRow"
	// ParamActionFormRefresh asks the form of an action drawn again with what
	// it has — changed by its Refresh (ActionFormBuilder) —, not done.
	ParamActionFormRefresh = "presets_actionFormRefresh"
)

// FormRefresh is the click that draws the form of the action again — its
// values decoded, changed by its Refresh (ActionFormBuilder) —, not done:
// a choice that fills the form, a total computed again. Its queries go
// to the Refresh (ctx.R.FormValue).
func (b *ActionBuilder) FormRefresh(ctx *web.EventContext) *web.VueEventTagBuilder {
	return web.Plaid().
		MergeQuery(true).
		URL(actionRequestURI(ctx.R)).
		EventFunc(b.doEvent()).
		Query(ParamActionFormRefresh, "1")
}

// doEvent is the event that does the action, by its type.
func (b *ActionBuilder) doEvent() string {
	switch b.typ {
	case ActionTypeList:
		return actions.DoListingAction
	case ActionTypeListItem:
		return actions.DoListingItemAction
	}
	return actions.DoAction
}

// actionRequestURI is the URI of r without the add-row of a list
// (ParamActionFormAddRow): the action done, or the + again, from the form
// drawn by one.
func actionRequestURI(r *http.Request) string {
	u := *r.URL
	q := u.Query()
	if !q.Has(ParamActionFormAddRow) && !q.Has(ParamActionFormRefresh) {
		return r.RequestURI
	}
	q.Del(ParamActionFormAddRow)
	q.Del(ParamActionFormRefresh)
	u.RawQuery = q.Encode()
	return u.RequestURI()
}

// ActionToolbarLookFunc is the look of the button of an action in the
// detailing's toolbar by the record: its icon and its title.
type ActionToolbarLookFunc func(obj any, ctx *web.EventContext) (icon, title string)

func Action(p *Builder, name string) *ActionBuilder {
	return &ActionBuilder{p: p, NameLabel: NameLabel{name: name}}
}

func getAction(actions []*ActionBuilder, name string) *ActionBuilder {
	for _, f := range actions {
		if f.name == name {
			return f
		}
	}
	return nil
}

func (b *ActionBuilder) Builder() *Builder {
	return b.p
}

func (b *ActionBuilder) String() string {
	return b.name
}

func (b *ActionBuilder) Type() ActionType {
	return b.typ
}

func (b *ActionBuilder) Label(v string) (r *ActionBuilder) {
	b.label = v
	return b
}

func (b *ActionBuilder) Icon(v string) *ActionBuilder {
	b.icon = v
	return b
}

func (b *ActionBuilder) SetI18nLabel(i18nLabel func(ctx context.Context) string) *ActionBuilder {
	b.NameLabel.SetI18nLabel(i18nLabel)
	return b
}

// SetI18nDescription sets what the action does, in the language of the
// request (RequestDescription).
func (b *ActionBuilder) SetI18nDescription(f func(ctx context.Context) string) *ActionBuilder {
	b.NameLabel.SetI18nDescription(f)
	return b
}

// ButtonCompFunc defines the components of the button area.
func (b *ActionBuilder) ButtonCompFunc(v ButtonComponentFunc) (r *ActionBuilder) {
	b.buttonCompFunc = v
	return b
}

func (b *ActionBuilder) WrapButtonFunc(v func(old ButtonComponentFunc) ButtonComponentFunc) *ActionBuilder {
	b.wrapButtonFunc = v
	return b
}

// ButtonObjCompFunc makes the button of the action of the record id (obj)
// whole — a link of its own, say (a page opened in a dialog, its middle
// click a tab) —, in place of the button that runs the action.
func (b *ActionBuilder) ButtonObjCompFunc(f func(ctx *web.EventContext, id string, obj any) h.HTMLComponent) *ActionBuilder {
	b.buttonObjCompFunc = f
	return b
}

func (b *ActionBuilder) OnClick(f ActionOnClickHandler) *ActionBuilder {
	b.onClick = f
	return b
}

// UpdateFunc defines event when the button is clicked.
func (b *ActionBuilder) UpdateFunc(v ActionUpdateFunc) (r *ActionBuilder) {
	b.updateFunc = v
	return b
}

func (b *ActionBuilder) WrapUpdateFunc(f func(old ActionUpdateFunc) ActionUpdateFunc) *ActionBuilder {
	b.updateFunc = f(b.updateFunc)
	return b
}

// ComponentFunc defines the components in dialog of button click.
func (b *ActionBuilder) ComponentFunc(v ActionComponentFunc) (r *ActionBuilder) {
	b.compFunc = v
	return b
}

func (b *ActionBuilder) BuildComponentFunc(f ActionBuildComponentFunc) (r *ActionBuilder) {
	b.buildCompFunc = f
	return b
}

func (b *ActionBuilder) SetDialogWidth(v string) (r *ActionBuilder) {
	b.dialogWidth = v
	return b
}

// SetButtonColor defines the color of default button if buttonCompFunc is not defined.
func (b *ActionBuilder) SetButtonColor(v string) (r *ActionBuilder) {
	b.buttonColor = v
	return b
}

func (b *ActionBuilder) SetFullComponent(v bool) (r *ActionBuilder) {
	b.fullComponent = v
	return b
}

func (b *ActionBuilder) SetDoBtnLabel(f func(ctx *web.EventContext) string) *ActionBuilder {
	b.doBtnLabel = f
	return b
}

func (b *ActionBuilder) DoBtnLabel(ctx *web.EventContext) string {
	if b.doBtnLabel != nil {
		return b.doBtnLabel(ctx)
	}
	return MustGetMessages(ctx.Context()).Update
}

func (b *ActionBuilder) SetEnabled(f ActionEnabledFunc) *ActionBuilder {
	b.enabledFunc = f
	return b
}

func (b *ActionBuilder) GetEnabled() ActionEnabledFunc {
	return b.enabledFunc
}

func (b *ActionBuilder) WrapEnabled(f func(old ActionEnabledFunc) ActionEnabledFunc) *ActionBuilder {
	return b.SetEnabled(f(b.enabledFunc))
}

func (b *ActionBuilder) IsEnabled(id string, ctx *web.EventContext) (ok bool, err error) {
	if b.enabledFunc == nil {
		return true, nil
	}
	return b.enabledFunc(id, ctx)
}

func (b *ActionBuilder) GetEnabledObj() ActionEnabledObjFunc {
	return b.enabledObjFunc
}

func (b *ActionBuilder) SetEnabledObj(f ActionEnabledObjFunc) *ActionBuilder {
	b.enabledObjFunc = f
	return b
}

func (b *ActionBuilder) WrapEnabledObj(f func(old ActionEnabledObjFunc) ActionEnabledObjFunc) *ActionBuilder {
	return b.SetEnabledObj(f(b.enabledObjFunc))
}

// ToolbarButton shows the action — of a detailing, of no form — as a button
// of the detailing's toolbar, beside its edit, out of its menu: a click does
// it, with no dialog, and the detail is shown again. look, when given, is its
// icon and title by the record (a toggle's, say); else the action's.
func (b *ActionBuilder) ToolbarButton(look ActionToolbarLookFunc) *ActionBuilder {
	b.toolbar, b.toolbarLook = true, look
	return b
}

// IsToolbarButton says whether the action is a button of the detailing's
// toolbar (ToolbarButton).
func (b *ActionBuilder) IsToolbarButton() bool { return b.toolbar }

// Inline makes the action of a record an icon button of its row in the
// listing, at the left of its menu (and not in it): its icon, its title the
// tooltip; the click does what the item of the menu would (its dialog).
func (b *ActionBuilder) Inline(v bool) *ActionBuilder {
	b.inline = v
	return b
}

// IsInline says whether the action is an icon of the row (Inline).
func (b *ActionBuilder) IsInline() bool { return b.inline }

func (b *ActionBuilder) ShowInList() *ActionBuilder {
	b.showInList = true
	return b
}

func (b *ActionBuilder) SetShowInList(v bool) *ActionBuilder {
	b.showInList = v
	return b
}

func (b *ActionBuilder) SetVerifier(v func(ctx *web.EventContext) *perm.Verifier) *ActionBuilder {
	b.verifier = v
	return b
}

func (b *ActionBuilder) PrimaryActionPositionBottom(v bool) *ActionBuilder {
	b.primaryActionPositionBottom = v
	return b
}

func (b *ActionBuilder) IsEnabledObj(obj any, id string, ctx *web.EventContext) (ok bool, err error) {
	if b.enabledObjFunc == nil {
		return true, nil
	}
	return b.enabledObjFunc(obj, id, ctx)
}

// enabledFor says the action is enabled for the record obj (its id): by
// its id (SetEnabled) and by the record (SetEnabledObj) — what a menu or a
// button of the record offers it by.
func (b *ActionBuilder) enabledFor(obj any, id string, ctx *web.EventContext) (bool, error) {
	if ok, err := b.IsEnabled(id, ctx); err != nil || !ok {
		return ok, err
	}
	return b.IsEnabledObj(obj, id, ctx)
}

func (b *ActionBuilder) RequestTitle(mb *ModelBuilder, ctx context.Context) (label string) {
	label = b.labelKey
	if label == "" {
		if b.i18nLabel != nil {
			return b.i18nLabel(ctx)
		}

		label = b.name
	}
	if mb == nil {
		// an action of a page: no model to translate it
		return HumanizeString(label)
	}

	return i18n.Translate(mb.ActionTranslator(), ctx, label)
}

// RequestDescription is what the action does, in the language of ctx: its
// SetI18nDescription, or the "<Model>_Action_<Name>_Desc" of the model's
// actions; "" when there is none.
func (b *ActionBuilder) RequestDescription(mb *ModelBuilder, ctx context.Context) string {
	if b.i18nDescription != nil {
		return b.i18nDescription(ctx)
	}
	if mb == nil {
		return ""
	}
	key := b.labelKey
	if key == "" {
		key = b.name
	}
	return i18n.TranslateD(mb.KeyFormatTranslatorD("%s_Action_%s", true), nil, ctx, key+"_Desc")
}

func (b *ActionBuilder) LinkHandler() ActionLinkHandler {
	return b.linkHandler
}

func (b *ActionBuilder) SetLinkHandler(linkHandler ActionLinkHandler) *ActionBuilder {
	b.linkHandler = linkHandler
	return b
}

func (b *ActionBuilder) form(baseModel *ModelBuilder, id string, ctx *web.EventContext) (comp h.HTMLComponent, err error) {
	if comp, err = b.Form(baseModel, id, actions.OverlayMode(ctx.Param(ParamOverlay)), ctx); err != nil {
		return
	}
	comp = web.Scope(comp).FormInit()
	return
}

func (b *ActionBuilder) View(baseModel *ModelBuilder, id string, ctx *web.EventContext) (err error) {
	if b.verifier != nil {
		if b.verifier(ctx).Denied() {
			return perm.PermissionDenied
		}
	}
	if !b.trashAllows(baseModel, id, ctx) {
		return ErrActionNotAllowed
	}

	if b.linkHandler != nil {
		q := ctx.R.URL.Query()
		q.Del("__execute_event__")
		q.Del("actionOpen")

		b.linkHandler(baseModel, ctx, q, id)
		return
	}

	var comp h.HTMLComponent
	if comp, err = b.form(baseModel, id, ctx); err != nil {
		return
	}

	p := b.p
	if p == nil {
		p = baseModel.p
	}
	p.Dialog(b.dialogWidth).
		SetValidTargetPortalName(ctx.R.FormValue(ParamTargetPortal)).
		Respond(ctx, ctx.Resp, comp)
	return
}

func (b *ActionBuilder) Do(baseModel *ModelBuilder, id string, ctx *web.EventContext) (success bool, err error) {
	if b.verifier != nil {
		if b.verifier(ctx).Denied() {
			return false, perm.PermissionDenied
		}
	}
	if !b.trashAllows(baseModel, id, ctx) {
		return false, ErrActionNotAllowed
	}

	if b.enabledFunc != nil {
		var ok bool
		if ok, err = b.IsEnabled(id, ctx); err != nil {
			return
		}
		if !ok {
			err = ErrActionNotAllowed
			return
		}
	}
	if b.enabledObjFunc != nil {
		var obj any
		if obj, err = b.db.Fetch(id, ctx); err != nil {
			return
		}

		var ok bool
		if ok, err = b.IsEnabledObj(obj, id, ctx); err != nil {
			return
		} else if !ok {
			err = ErrActionNotAllowed
			return
		}
	}

	// the + of a list of its form, a refresh: the form changed, again
	if b.formRedraw != nil && (ctx.R.FormValue(ParamActionFormAddRow) != "" || ctx.R.FormValue(ParamActionFormRefresh) != "") {
		if err = b.formRedraw(id, ctx); err != nil {
			return
		}
		err = b.respondForm(baseModel, id, ctx)
		return
	}

	switch b.typ {
	case ActionTypePage:
		ctx.WithData(&PageDoActionOptions{})
	case ActionTypeList, ActionTypeListItem:
		ctx.WithData(&ListingDoActionOptions{})
	}

	if err = b.updateFunc(id, ctx); err != nil {
		if verr, _ := err.(*web.ValidationErrors); verr != nil {
			// the form again with its errors — of its fields too: not done
			ctx.Flash = verr
			err = nil
		} else {
			return
		}
	}

	if ctx.W.Writed() {
		return
	}

	if ctx.Flash != nil {
		switch ctx.Flash.(type) {
		case string, *FlashMessage, FlashMessages:
			goto done
		default:
			err = b.respondForm(baseModel, id, ctx)
		}
		return
	} else {
		ctx.Flash = MustGetMessages(ctx.Context()).SuccessfullyExecutedAction
	}
done:
	if IsActionPage(ctx.R) {
		if IsErrorFlash(ctx.Flash) {
			// it says it failed: the page of the action stays, the message
			// shown
			ShowMessage(ctx.Resp, ctx.Flash)
			return
		}
		// done on the page of the action: to what it is of, the message
		// shown there
		success = true
		ctx.Resp.PushState = web.Location(url.Values{}).URL(ctx.R.URL.Path)
		if ctx.Flash != nil {
			ShowMessage(ctx.Resp, ctx.Flash)
		}
		return
	}
	success = true

	switch b.typ {
	case ActionTypeDetailing:
		switch ctx.R.FormValue(ParamToolbarAction) {
		case "overlay":
			// the button of the toolbar of an overlay: the detail stays open
			// (the button shows it again), the listing behind it refreshed
			ctx.Resp.AppendRunScript("presetsListing?.loader?.go()")
		case "page":
			// of a page: the page shown again — its toolbar too —; done in
			// the action's own dialog (an action of the menu), it closed.
			// The page comes by the reload of the push state, a request of
			// its own whose layout is new: the message goes by the flash
			// cookie, which that reload reads, else it was lost.
			if ctx.Resp.PushState == nil {
				ctx.Resp.PushState = web.Location(url.Values{})
			}
			WithEventHandlerWrapperNoFlash(ctx)
			if IsInDialog(ctx) {
				ctx.Resp.AppendRunScript("closer.show = false")
			}
		default:
			// An update func that already chose where to go keeps its choice:
			// an action that moves the record — to another locale, say —
			// leaves the current URL pointing at a record that is no longer
			// there.
			if !IsInDialog(ctx) && ctx.Resp.PushState == nil {
				ctx.Resp.PushState = web.Location(url.Values{})
			}
			ctx.Resp.AppendRunScript("closer.show = false; presetsListing?.loader?.go()")
		}
	case ActionTypePage:
		data := ctx.Data().(*PageDoActionOptions)
		if data.ReloadPage {
			WithEventHandlerWrapperNoFlash(ctx)
			ctx.Resp.AppendRunScript("window.location.href = window.location.href")
		} else {
			if !data.AutoReloadDisabled && !IsInDialog(ctx) {
				ctx.Resp.PushState = web.Location(url.Values{})
			}
			ctx.Resp.AppendRunScript("closer.show = false")
		}
	case ActionTypeList, ActionTypeListItem:
		data := ctx.Data().(*ListingDoActionOptions)

		if isInDialogFromQuery(ctx) {
			ctx.Resp.AppendRunScript("closer.show = false")
		}

		if !data.ListReloadDisabled {
			ctx.Resp.AppendRunScript("presetsListing?.loader?.go()")
		}
	}

	// the message gone by the flash cookie (the page reloaded shows it): not
	// shown here too, twice
	if noFlash, _ := ctx.ContextValue(CtxEventHandlerWrapperNoFlash).(bool); ctx.Flash != nil && !noFlash {
		ShowMessage(ctx.Resp, ctx.Flash)
	}

	return
}

func (b *ActionBuilder) Form(mb *ModelBuilder, id string, overlay actions.OverlayMode, ctx *web.EventContext) (comp h.HTMLComponent, err error) {
	var cb *ContentComponentBuilder
	if cb, comp, err = b.content(mb, id, overlay, ctx); err != nil || comp != nil {
		return
	}
	return cb.BuildOverlay(), nil
}

// content is what the form of the action shows: its content, or the whole
// component of a full component action (comp).
func (b *ActionBuilder) content(mb *ModelBuilder, id string, overlay actions.OverlayMode, ctx *web.EventContext) (cb *ContentComponentBuilder, comp h.HTMLComponent, err error) {
	if b.fullComponent {
		comp, err = b.compFunc(id, ctx)
		return
	}

	var body h.HTMLComponent

	if b.compFunc != nil {
		if body, err = b.compFunc(id, ctx); err != nil {
			return
		}
	}

	cb = &ContentComponentBuilder{
		Overlay: &ContentComponentBuilderOverlay{
			Mode:  overlay,
			Width: b.dialogWidth,
		},
		Context: ctx,
		Title:   b.RequestTitle(mb, ctx.Context()),
		Body:    body,
	}

	if b.updateFunc != nil {
		click := web.Plaid().
			MergeQuery(true).
			URL(actionRequestURI(ctx.R))

		switch b.typ {
		case ActionTypeList:
			click.EventFunc(actions.DoListingAction)
		case ActionTypeListItem:
			// of the rows of the listing (ListingBuilder.ItemAction): its
			// own, not the detail's
			click.EventFunc(actions.DoListingItemAction)
		case ActionTypePage, ActionTypeDetailing:
			click.EventFunc(actions.DoAction)
		}

		btn := VBtn("").
			Color("primary").
			Title(b.DoBtnLabel(ctx)).
			Variant(VariantFlat).
			Attr(":disabled", "isFetching").
			Attr(":loading", "isFetching").
			Icon(true).
			Density("comfortable").
			Children(VIcon("mdi-chevron-right")).
			Attr("@click", click.Go())

		if b.primaryActionPositionBottom {
			cb.BottomActions = append(cb.BottomActions, btn)
		} else {
			cb.PrimaryAction = btn
		}
	}

	if b.buildCompFunc != nil {
		if err = b.buildCompFunc(id, ctx, cb); err != nil {
			return
		}
	}

	if ctx.Flash != nil {
		cb.Notice(ctx.Flash)
		ctx.Flash = nil
	}
	return
}

// PermName is the permission of the action: its own, "!publish"
// (ActionPerm), unless set (SetPermName).
func (b *ActionBuilder) PermName() string {
	if b.noPerm {
		if b.typ == ActionTypeList {
			return PermList
		}
		return PermGet
	}
	if b.permName != "" {
		return b.permName
	}
	return ActionPerm(b.name)
}

// NoPerm takes the action out of the permissions: it is no permission of
// the tree (the roles, the permission sets, the documentation do not show
// it), and it asks its parent's, not one of its name — of an action of a
// record (the detailing, a row of the listing), reading the record
// (PermGet); of the listing, listing (PermList); of a page, the page. For an
// action that only shows what its parent shows (a dialog); what else it
// asks, its verifier (SetVerifier) and its enabled (SetEnabled,
// SetEnabledObj) say.
func (b *ActionBuilder) NoPerm() *ActionBuilder {
	b.noPerm = true
	return b
}

// HasPerm says the action is a permission of its own (not NoPerm).
func (b *ActionBuilder) HasPerm() bool { return !b.noPerm }

// SetPermName sets the permission the action asks — a verb of the record,
// say ("@restore") —, in place of its own ("!restore").
func (b *ActionBuilder) SetPermName(v string) *ActionBuilder {
	b.permName = v
	return b
}

func (b *ActionBuilder) BuildButton(defaultBtnBuilder ButtonComponentFunc, onclick *web.VueEventTagBuilder, id string, obj any, ctx *web.EventContext) h.HTMLComponent {
	if b.buttonObjCompFunc != nil {
		return b.buttonObjCompFunc(ctx, id, obj)
	}
	var (
		btnf = b.buttonCompFunc
		oc   = &OnClick{
			Builder: onclick,
		}
	)

	if btnf == nil {
		btnf = defaultBtnBuilder
	}

	if b.onClick != nil {
		oc.Raw = b.onClick(ctx, id, obj)
	}

	if b.wrapButtonFunc != nil {
		btnf = b.wrapButtonFunc(btnf)
	}

	return btnf(ctx, oc)
}

func BuildMenuItemCompomentsOfActions(sharedPortal string, ctx *web.EventContext, mb *ModelBuilder, id string, obj any, actionBuilders ...*ActionBuilder) (items []*VListItemBuilder, errors h.HTMLComponents) {
	return buildMenuItemsOfActions(sharedPortal, ctx, mb, id, obj, nil, actionBuilders...)
}

// buildMenuItemsOfActions is BuildMenuItemCompomentsOfActions, with what
// each item's click also says (query: the detail's page, ParamToolbarAction).
func buildMenuItemsOfActions(sharedPortal string, ctx *web.EventContext, mb *ModelBuilder, id string, obj any, query func(*web.VueEventTagBuilder), actionBuilders ...*ActionBuilder) (items []*VListItemBuilder, errors h.HTMLComponents) {
	errors = forEachActionOf(sharedPortal, ctx, mb, id, obj, query, actionBuilders, func(action *ActionBuilder, onclick *web.VueEventTagBuilder) {
		btn := action.BuildButton(func(ctx *web.EventContext, onclick *OnClick) h.HTMLComponent {
			return VListItem(
				h.If(
					action.icon != "", web.Slot(
						VIcon(action.icon),
					).Name("prepend"),
				),
				VListItemTitle(h.Text(action.RequestTitle(mb, ctx.Context()))),
			).Attr("@click", onclick.String())
		}, onclick, id, obj, ctx)

		if li, _ := btn.(*VListItemBuilder); li != nil {
			items = append(items, li)
		} else {
			items = append(items, VListItem(btn))
		}
	})
	return
}

// buildInlineButtonsOfActions are the icons of the row of the record id of
// the actions (Inline): the click of each one, its item's of the menu.
func buildInlineButtonsOfActions(sharedPortal string, ctx *web.EventContext, mb *ModelBuilder, id string, obj any, actionBuilders ...*ActionBuilder) (btns h.HTMLComponents) {
	errors := forEachActionOf(sharedPortal, ctx, mb, id, obj, nil, actionBuilders, func(action *ActionBuilder, onclick *web.VueEventTagBuilder) {
		btns = append(btns, action.BuildButton(func(ctx *web.EventContext, onclick *OnClick) h.HTMLComponent {
			title := action.RequestTitle(mb, ctx.Context())
			// the icon a child: the tooltip, another (a VBtn with children
			// draws them, not its icon)
			return VBtn("").Icon(true).Variant(VariantText).Size(SizeSmall).
				Children(VIcon(cmp.Or(action.icon, "mdi-play")), VTooltip().Activator("parent").Location("top").Text(title)).
				Attr("aria-label", title, "data-row-action", action.name).
				// not the click of the row (it opens the record)
				Attr("@click.stop", onclick.String())
		}, onclick, id, obj, ctx))
	})
	return append(errors, btns...)
}

// forEachActionOf calls do with each of the actions available for the record
// id (its permission, the trash, enabled) and its click.
func forEachActionOf(sharedPortal string, ctx *web.EventContext, mb *ModelBuilder, id string, obj any, query func(*web.VueEventTagBuilder), actionBuilders []*ActionBuilder, do func(action *ActionBuilder, onclick *web.VueEventTagBuilder)) (errors h.HTMLComponents) {
	// a record of the trash: only the actions available there
	inTrash := InTrash(ctx) || mb.IsDeleted(obj)
	for _, action := range actionBuilders {
		if mb.permissioner.ReqObjectActioner(ctx.R, obj, action.PermName()).Denied() || !action.trash.Available(inTrash) {
			continue
		}

		if ok, err := action.enabledFor(obj, id, ctx); err != nil {
			errors = append(errors, VAlert(h.Text(fmt.Sprintf("Action %q: enabled: %v", action.RequestTitle(mb, ctx.Context()), err))).Color("error"))
		} else if !ok {
			continue
		}

		// an action of the listing's rows: its own dialog (the detail's,
		// the others)
		event := actions.Action
		if action.typ == ActionTypeListItem {
			event = actions.OpenItemActionDialog
		}
		onclick := web.Plaid().
			EventFunc(event).
			Query(ParamID, id).
			Query(ParamAction, action.name).
			Query(ParamTargetPortal, sharedPortal).
			Query(ParamOverlay, actions.Dialog).
			URL(mb.Info().ListingHrefCtx(ctx))
		if query != nil {
			query(onclick)
		}
		do(action, onclick)
	}
	return
}

func (b *ListingBuilder) Action(name string) (r *ActionBuilder) {
	if r = getAction(b.actions, name); r != nil {
		return
	}

	r = &ActionBuilder{
		db:  b.mb.detailing,
		typ: ActionTypeList,
	}
	r.name = name
	b.actions = append(b.actions, r)
	return
}

func (b *ListingBuilder) ItemAction(name string) (r *ActionBuilder) {
	if r = getAction(b.itemActions, name); r != nil {
		return
	}

	r = &ActionBuilder{
		db:  b.mb.detailing,
		typ: ActionTypeListItem,
	}
	r.name = name
	b.itemActions = append(b.itemActions, r)
	return
}

func (b *ListingBuilder) AppendItemAction(actions ...*ActionBuilder) *ListingBuilder {
	b.itemActions = append(b.itemActions, actions...)
	return b
}

func (b *DetailingBuilder) Action(name string) (r *ActionBuilder) {
	if r = getAction(b.actions, name); r != nil {
		return r
	}
	r = &ActionBuilder{
		typ: ActionTypeDetailing,
		db:  b,
	}
	r.name = name
	b.actions = append(b.actions, r)
	return
}

// GetAction returns the detailing action named name, or nil when it is not
// registered (unlike Action, it never creates one).
func (b *DetailingBuilder) GetAction(name string) *ActionBuilder {
	return getAction(b.actions, name)
}

// GetActions returns the listing's record-level actions (read-only).
func (b *ListingBuilder) GetActions() []*ActionBuilder { return b.actions }

// GetBulkActions returns the listing's bulk actions (read-only).
func (b *ListingBuilder) GetBulkActions() []*BulkActionBuilder { return b.bulkActions }

// GetItemActions returns the listing's per-item actions (read-only).
func (b *ListingBuilder) GetItemActions() []*ActionBuilder { return b.itemActions }

// GetActions returns the detailing's actions (read-only).
func (b *DetailingBuilder) GetActions() []*ActionBuilder { return b.actions }

// respondForm draws the form of the action again — with its errors, or a row
// added to a list —: in its page, else in its dialog.
func (b *ActionBuilder) respondForm(baseModel *ModelBuilder, id string, ctx *web.EventContext) (err error) {
	var comp h.HTMLComponent
	if IsActionPage(ctx.R) {
		if comp, err = b.PageComponent(baseModel, id, ctx); err != nil {
			return
		}
		ctx.Resp.UpdatePortal(ActionPagePortalName, comp)
		return
	}
	if comp, err = b.form(baseModel, id, ctx); err != nil {
		return
	}
	p := b.p
	if p == nil {
		p = baseModel.p
	}
	p.DialogPortal(ctx.Param(ParamTargetPortal), b.dialogWidth).Respond(ctx, ctx.Resp, comp)
	return
}
