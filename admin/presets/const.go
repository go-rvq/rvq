package presets

import (
	"net/http"
	"strings"
)

const (
	// PermModule is the scope of the admin — its resources begin with
	// "admin:" ("admin:admin/:roles:<7>:@edit")
	PermModule = "admin"
	// The permissions of a resource — the last part of the resource asked,
	// "admin:site/:seo/:seo_config:<7>:@edit" —: an "@", then its name; an
	// action is a "!" and its name ("…:<7>:!publish", ActionPerm).
	PermList              = "@list"
	PermGet               = "@get"
	PermCreate            = "@create"
	PermUpdate            = "@edit"
	PermDelete            = "@delete"
	PermDeleteWithRelated = "@delete_with_related"
	// PermTrash browses the deleted records of a listing — the tab of its
	// trash ("admin:posts:@trash"); PermRestore brings a record of it back
	// ("admin:posts:<7>:@restore")
	PermTrash   = "@trash"
	PermRestore = "@restore"

	PermActions         = "action"
	PermDoListingAction = "do_listing_action"
	PermBulkActions     = "bulk_action"
)

var PermRead = []string{PermList, PermGet}

// params
const (
	ParamID               = "id"
	ParamSelectedID       = "selected_id"
	ParamAction           = "action"
	ParamOverlay          = "overlay"
	ParamOverlayUpdateID  = "overlay_update_id"
	ParamBulkActionName   = "bulk_action"
	ParamSelectedIds      = "selected_ids"
	ParamListingQueries   = "presets_listing_queries"
	ParamAfterDeleteEvent = "presets_after_delete_event"
	ParamPortalID         = "portal_id"
	ParamTargetPortal     = "target_portal"
	// ParamContinue asks a creation to go on to the edit of the record made, in
	// the same dialog, drawer or page (SaveContinueBtn).
	ParamContinue = "continue"
	// ParamToolbarAction says an action is done by its button of the
	// detailing's toolbar (ActionBuilder.ToolbarButton), and where the detail
	// is: "overlay" — it stays open, the button shows it again, the listing
	// behind it refreshed —, or "page" — the page shown again (also an
	// action of the menu of a detail that is a page).
	ParamToolbarAction = "presets_toolbar_action"
	// ParamCloserProvided tells the responder that the caller already provides the
	// overlay's `closer` (a form host owns it, see FormHost), so the response must
	// NOT wrap its content in a new closer scope — otherwise it would create a
	// child closer and closing it would no longer destroy the host's form.
	ParamCloserProvided = "presets_closer_provided"

	// ParamCloserRef carries HOW to address the caller's closer from anywhere —
	// `vars.$presetsCreating`, say. A host whose state is on `vars` can send it,
	// and then the overlay does not have to be rendered inside the host's own
	// portal to reach the closer: a drawer can go to the layout's portal, which
	// is the only place it sizes itself against the whole window.
	ParamCloserRef                 = "presets_closer_ref"
	ParamPostChangeCallback        = "presets_post_change_callback"
	ParamPostDeleteCallback        = "presets_post_delete_callback"
	ParamPostExecuteActionCallback = "presets_post_execute_action_callback"
	ParamActionsDisabled           = "actions_disabled"
	ParamMustResult                = "must_result"
	ParamListingEncoder            = "presets_listingEncoder"
	ParamRenderBreadcrumbs         = "presets_renderBreadcrumbs"
	ParamsItemTextKey              = "presets_itemTextKey"

	// list editor
	ParamAddRowFormKey      = "listEditor_AddRowFormKey"
	ParamRemoveRowFormKey   = "listEditor_RemoveRowFormKey"
	ParamIsStartSort        = "listEditor_IsStartSort"
	ParamSortSectionFormKey = "listEditor_SortSectionFormKey"
	ParamSortResultFormKey  = "listEditor_SortResultFormKey"
)

func PermFromRequest(r *http.Request) string {
	method := r.FormValue("_method")
	if method == "" {
		method = r.Method
	}
	return PermFromHttpMethod(method)
}

// PermFromHttpMethod is the permission of a page asked by method: "@" and
// the method, "@get", "@post", "@put", "@patch", "@delete" (a HEAD, or none,
// "@get").
func PermFromHttpMethod(method string) string {
	switch method = strings.ToUpper(method); method {
	case "", http.MethodHead:
		return PermGet
	default:
		return "@" + strings.ToLower(method)
	}
}

// PageHttpMethods are the methods a page answers when it names none.
var PageHttpMethods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
