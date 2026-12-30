package actions

const (
	New  = "presets_New"
	Edit = "presets_Edit"
	// NewForm / EditForm wrap the create/edit form in a single `form` scope
	// (a go-plaid-scope with {$parent: form}) around an inner portal, then run
	// the actual New/Edit event into that portal. The scope is created once by
	// the wrapper, so the inner form (and its list-editor add/remove/sort and
	// validation re-renders) never recreates it.
	NewForm              = "presets_NewForm"
	EditForm             = "presets_EditForm"
	Action               = "presets_Action"
	DeleteConfirmation   = "presets_DeleteConfirmation"
	Update               = "presets_Update"
	Create               = "presets_Create"
	DoAction             = "presets_DoAction"
	DoDelete             = "presets_DoDelete"
	DoBulkAction         = "presets_DoBulkAction"
	DoListingAction      = "presets_DoListingAction"
	DoListingItemAction  = "presets_DoListingItemAction"
	OpenBulkActionDialog = "presets_OpenBulkActionDialog"
	OpenActionDialog     = "presets_OpenActionDialog"
	OpenItemActionDialog = "presets_OpenItemActionDialog"
	NotificationCenter   = "presets_NotificationCenter"
	Detailing            = "presets_Detailing"
	// PageDialog draws a page — of Layout, RecordLayout, RecordIDLayout — in
	// a dialog over another (go-rvq/rvq#46)
	PageDialog = "presets_PageDialog"
	// AskField is what the component of a field asks as its form is edited
	// (FieldContext.AskEvent)
	AskField                    = "presets_AskField"
	ReloadDetail                = "presets_ReloadDetail"
	DetailingContent            = "presets_DetailingContent"
	DoSaveDetailingField        = "presets_Detailing_Field_Save"
	DoEditDetailingField        = "presets_Detailing_Field_Edit"
	DoEditDetailingListField    = "presets_Detailing_List_Field_Edit"
	DoSaveDetailingListField    = "presets_Detailing_List_Field_Save"
	DoDeleteDetailingListField  = "presets_Detailing_List_Field_Delete"
	DoCreateDetailingListField  = "presets_Detailing_List_Field_Create"
	ShowRelatedItensForDeletion = "presets_ShowRelatedItensForDeletion"

	ListData                      = "presets_ListData"
	ReloadList                    = "presets_ReloadList"
	OpenListingDialog             = "presets_OpenListingDialog"
	OpenListingDialogForSelection = "presets_OpenListingDialogForSelection"
	UpdateListingDialog           = "presets_UpdateListingDialog"

	// list editor
	AddRowEvent    = "listEditor_addRowEvent"
	RemoveRowEvent = "listEditor_removeRowEvent"
	// ListEditorLayoutEvent draws the form again in the layout of the
	// browser's width (a phone's: the tables of its list editors as panels)
	ListEditorLayoutEvent = "listEditor_layoutEvent"
	SortEvent             = "listEditor_sortEvent"
)

type OverlayMode string

const (
	Dialog       OverlayMode = "Dialog"
	StartDrawer  OverlayMode = "StartDrawer"
	EndDrawer    OverlayMode = "EndDrawer"
	LeftDrawer   OverlayMode = "LeftDrawer"
	RightDrawer  OverlayMode = "RightDrawer"
	TopDrawer    OverlayMode = "TopDrawer"
	BottomDrawer OverlayMode = "BottomDrawer"
	Content      OverlayMode = "Content"
)

func (m OverlayMode) PortalName() string {
	return "presets_Overlay" + string(m)
}

func (m OverlayMode) ContentPortalName() string {
	return "presets_Overlay" + string(m) + "Content"
}

func (m OverlayMode) CloseScript() string {
	if m == "" {
		return ""
	}
	if m == Dialog {
		return "locals.presets" + string(m) + " = false"
	}
	return "vars.presets" + string(m) + " = false"
}

func (m OverlayMode) String() string {
	return string(m)
}

func (m OverlayMode) Is(o ...OverlayMode) bool {
	for _, i := range o {
		if i == m {
			return true
		}
	}
	return false
}

func (m OverlayMode) IsDrawer() bool {
	return m.Is(LeftDrawer, RightDrawer, TopDrawer, BottomDrawer, StartDrawer, EndDrawer)
}

func (m OverlayMode) IsDialog() bool {
	return m == Dialog
}

func (m OverlayMode) Overlayed() bool {
	return m.IsDrawer() || m.IsDialog()
}

func (m OverlayMode) Up() OverlayMode {
	if m.Overlayed() {
		return Dialog
	}
	return RightDrawer
}
