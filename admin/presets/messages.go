package presets

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-rvq/rvq/x/i18n"
)

func MustGetMessages(ctx context.Context) *Messages {
	return i18n.MustGetModuleMessages(ctx, CoreI18nModuleKey, DefaultMessages).(*Messages)
}

type TimeFormatMessages struct {
	Date     string `i18n:"hint='How a date is written, as a Go layout: the reference date 2006-01-02 written the way wanted.'"`
	Time     string `i18n:"hint='How a time is written, as a Go layout: the reference time 15:04:05 Z07:00 written the way wanted.'"`
	DateTime string `i18n:"label='Date and time', hint='How a date with its time is written, as a Go layout (reference 2006-01-02 15:04:05 Z07:00).'"`
}

type StrMap map[string]string

func (m StrMap) Get(key string) string {
	return m[key]
}

func (m StrMap) Set(pair ...string) {
	if len(pair)%2 != 0 {
		panic("pairs must have pairs")
	}
	for i := 0; i < len(pair); i += 2 {
		m[pair[i]] = pair[i+1]
	}
}

func (m StrMap) Update(pair ...string) {
	if len(pair)%2 != 0 {
		panic("pairs must have pairs")
	}

	for i := 0; i < len(pair); i += 2 {
		m[pair[i]] = pair[i+1]
	}
}

func (m StrMap) Merge(other StrMap) {
	for k, v := range other {
		m[k] = v
	}
}

type PrinterOptionsMessages struct {
	Title          string `i18n:"hint='Title of the print options.'"`
	Print          string `i18n:"hint='Button that prints.'"`
	WithHeaders    string `i18n:"hint='Option that prints the headers.'"`
	WithoutHeaders string `i18n:"hint='Option that prints without the headers.'"`
	Preview        string `i18n:"hint='Title of the preview of a print.'"`
}

type Messages struct {
	ModuleDescription          string `i18n:"hint='Says what the module is, for whoever translates its texts.'"`
	SuccessfullyUpdated        string `i18n:"hint='Shown once a record was saved.'"`
	SuccessfullyCreated        string `i18n:"hint='Shown once a record was created.'"`
	SaveAndContinueEditing     string `i18n:"hint='Button of the form of a new record: saves it and goes on to its edit, in the same place.'"`
	SuccessfullyDeleted        string `i18n:"hint='Shown once a record was deleted.'"`
	SuccessfullyExecutedAction string `i18n:"hint='Shown once an action ran.'"`
	Search                     string `i18n:"hint='Placeholder of the search of a listing.'"`
	TheFemaleTitle             string `i18n:"label='The (feminine)', hint='A title with its article, for a feminine noun.', fields=(;'%s'='the title')"`
	TheMaleTitle               string `i18n:"label='The (masculine)', hint='A title with its article, for a masculine noun.', fields=(;'%s'='the title')"`

	YouAreHere string `i18n:"hint='Label of the breadcrumb (where the user is).'"`
	// BreadcrumbOpenOver is the title of a step of the breadcrumb that opens
	// over the page with Ctrl (a plain click goes to it)
	BreadcrumbOpenOver string `i18n:"hint='The title of a step of the breadcrumb: Ctrl+click opens it over the page.'"`
	New                string `i18n:"hint='Button that creates a record.'"`
	// NewFemale is New of a feminine model: the last step of the trail of
	// its form of a new record (NewLabel)
	NewFemale                          string `i18n:"label='New (feminine)', hint='The last step of the breadcrumb of the form of a new record of a feminine model.'"`
	Update                             string `i18n:"hint='Button that saves a record.'"`
	Execute                            string `i18n:"hint='Button that runs an action.'"`
	Delete                             string `i18n:"hint='Button that deletes a record.'"`
	DeleteRelated                      string `i18n:"hint='Option that deletes the related records too.'"`
	DeleteRelatedHint                  string `i18n:"label='Delete related: hint', hint='Hint of the option that deletes the related records too.'"`
	ShowRelatedItemsTitle              string `i18n:"hint='Button that shows the records related to the one being deleted.'"`
	RelatedItemsForDeletionActionTitle string `i18n:"label='Related items for deletion', hint='Title of the records deleted along with a record.'"`
	Edit                               string `i18n:"hint='Button that opens the form of a record.'"`
	FormTitle                          string `i18n:"hint='Title of a form with no other.'"`
	OK                                 string `i18n:"hint='Button that confirms.'"`
	Cancel                             string `i18n:"hint='Button that closes without doing anything.'"`
	// the confirmation of closing a form with changes not saved
	DiscardChangesTitle                        string                 `i18n:"label='Discard changes: title', hint='Title of the confirmation of closing a form whose values changed and were not saved.'"`
	DiscardChangesText                         string                 `i18n:"label='Discard changes: text', hint='Text of the confirmation of closing a form with changes not saved.'"`
	DiscardChanges                             string                 `i18n:"label='Discard changes: discard', hint='Button that closes the form, its changes lost.'"`
	KeepEditing                                string                 `i18n:"label='Discard changes: keep editing', hint='Button that goes back to the form, its changes kept.'"`
	Clear                                      string                 `i18n:"hint='Button that empties a field.'"`
	Create                                     string                 `i18n:"hint='Button that saves a new record.'"`
	DeleteConfirmationTextTemplate             string                 `i18n:"label='Delete confirmation', hint='Asks to confirm a deletion.', fields=(;'{the_model}'='the model, with its article', '{title}'='the record\\'s title')"`
	CreatingFemaleObjectTitleTemplate          string                 `i18n:"label='New record title (feminine)', hint='Title of the creation of a record of a feminine model.', fields=(;'{modelName}'='the model')"`
	EditingTitleTemplate                       string                 `i18n:"label='Editing title', hint='Title of the form of a record.', fields=(;'{modelName}'='the model')"`
	CreatingObjectTitleTemplate                string                 `i18n:"label='New record title', hint='Title of the creation of a record.', fields=(;'{modelName}'='the model')"`
	EditingObjectTitleTemplate                 string                 `i18n:"label='Editing record title', hint='Title of the form of a record.', fields=(;'{modelName}'='the model', '{id}'='the record')"`
	ListingObjectTitleTemplate                 string                 `i18n:"label='Listing title', hint='Title of a listing.', fields=(;'{modelName}'='the model')"`
	DetailingObjectTitleTemplate               string                 `i18n:"label='Detail title', hint='Title of the detail of a record.', fields=(;'{modelName}'='the model', '{id}'='the record')"`
	FiltersDateInTheLast                       string                 `i18n:"label='Date: in the last', hint='Date filter operator: within the last days or months.'"`
	FiltersDateEquals                          string                 `i18n:"label='Date: equals', hint='Date filter operator: on the day.'"`
	FiltersDateBetween                         string                 `i18n:"label='Date: between', hint='Date filter operator: between two days.'"`
	FiltersDateIsAfter                         string                 `i18n:"label='Date: after', hint='Date filter operator: after the day.'"`
	FiltersDateIsAfterOrOn                     string                 `i18n:"label='Date: on or after', hint='Date filter operator: on or after the day.'"`
	FiltersDateIsBefore                        string                 `i18n:"label='Date: before', hint='Date filter operator: before the day.'"`
	FiltersDateIsBeforeOrOn                    string                 `i18n:"label='Date: on or before', hint='Date filter operator: on or before the day.'"`
	FiltersDateDays                            string                 `i18n:"label='Date: days', hint='Unit of the date filter: days.'"`
	FiltersDateMonths                          string                 `i18n:"label='Date: months', hint='Unit of the date filter: months.'"`
	FiltersDateAnd                             string                 `i18n:"label='Date: and', hint='Word between the two days of a range.'"`
	PaginationRowsPerPage                      string                 `i18n:"label='Rows per page', hint='Label of how many records a page of a listing shows.'"`
	PaginationPageInfo                         string                 `i18n:"label='Page info', hint='Which records the page shows.', fields=(;'{currPageStart}'='the first record', '{currPageEnd}'='the last record', '{total}'='how many there are')"`
	PaginationPage                             string                 `i18n:"label='Page', hint='Label before the page number.'"`
	PaginationOfPage                           string                 `i18n:"label='Of pages', hint='After the page number.', fields=(;'{total}'='how many pages there are')"`
	ListingNoRecordToShow                      string                 `i18n:"label='No records', hint='Shown when a listing is empty.'"`
	ListingSelectedCountNotice                 string                 `i18n:"label='Selected count', hint='How many records are selected.', fields=(;'{count}'='the number')"`
	ListingClearSelection                      string                 `i18n:"label='Clear selection', hint='Link that unselects every record.'"`
	ListingSelectionDone                       string                 `i18n:"label='Done', hint='Button of a listing opened to choose several records: gives the marked ones to who opened it.'"`
	DetailingOpenLink                          string                 `i18n:"label='Open', hint='A link to the detail of a record: opens it in a dialog; its address may be copied.'"`
	ListingSelectionSelected                   string                 `i18n:"label='Selected', hint='Tab of a listing opened to choose several records: the marked ones; {count} is how many.', fields=(;'{count}'='the number')"`
	ListingViewTable                           string                 `i18n:"label='Table', hint='The view of a listing as a table (its columns), in its switcher of views.'"`
	ListingViewList                            string                 `i18n:"label='List', hint='The view of a listing as a list (the titles of its records), in its switcher of views.'"`
	ListingSelectionReplacing                  string                 `i18n:"label='Replacing: {title}', hint='Top of a listing opened to choose the one that replaces another chosen; {title} is the one replaced.', fields=(;'{title}'='the record replaced')"`
	ListingSelectionChoose                     string                 `i18n:"label='Choose', hint='Tab of a listing opened to choose several records: the listing, where they are marked.'"`
	ListingSelectAll                           string                 `i18n:"label='Select all', hint='Top of a list opened to choose several records: marks (or unmarks) all of its page.'"`
	BulkActionNoAvailableRecords               string                 `i18n:"label='Bulk action: none possible', hint='Shown when no selected record can take the action.'"`
	BulkActionSelectedIdsProcessNoticeTemplate string                 `i18n:"label='Bulk action: some impossible', hint='Shown when some selected records cannot take the action.', fields=(;'{ids}'='those records')"`
	ConfirmDialogPromptTitle                   string                 `i18n:"label='Confirmation title', hint='Title of a confirmation dialog.'"`
	ConfirmDialogPromptText                    string                 `i18n:"label='Confirmation text', hint='Question of a confirmation dialog.'"`
	Language                                   string                 `i18n:"hint='Label of a language.'"`
	Theme                                      string                 `i18n:"hint='Item of the menu of the user that turns the theme light or dark.'"`
	MenuToggle                                 string                 `i18n:"hint='Title of the button of the top bar that opens and closes the side menu.'"`
	MoreActions                                string                 `i18n:"hint='Title of the button of the bar of the page that opens its menu of more actions.'"`
	NotificationsTitle                         string                 `i18n:"hint='Title of the bell of the top bar (the notifications): its name read aloud, its label in a menu.'"`
	CollapseMenu                               string                 `i18n:"hint='Button at the foot of the main menu that shows its icons alone.'"`
	Reload                                     string                 `i18n:"hint='Button beside the search of a listing that loads it again.'"`
	SearchAdmin                                string                 `i18n:"hint='The search of the top bar of the admin (the field, its placeholder).'"`
	SearchHint                                 string                 `i18n:"hint='Under the field of the search of the admin, before anything is typed.'"`
	SearchNoResults                            string                 `i18n:"hint='The search of the admin found nothing.'"`
	SearchMenu                                 string                 `i18n:"hint='Title of the items of the menu among the results of the search of the admin.'"`
	SwitchedNoAccess                           string                 `i18n:"hint='Notice on the home of an account the user switched to, whose user may not see the page they were on.'"`
	Filter                                     string                 `i18n:"hint='Button beside the search of a listing that shows or hides its filters.'"`
	ExpandMenu                                 string                 `i18n:"hint='Button of the main menu, as its icons alone, that shows it whole again.'"`
	Colon                                      string                 `i18n:"hint='The colon put after a label, as the language writes it.'"`
	NotFoundPageNotice                         string                 `i18n:"label='Page not found', hint='Shown when the page asked for does not exist.'"`
	AddRow                                     string                 `i18n:"hint='Button that adds a row to a list.'"`
	ListEditorDeletedItem                      string                 `i18n:"label='List: removed item', hint='Mark of an item removed from a list, before saving.'"`
	ListEditorRevertDeletion                   string                 `i18n:"label='List: undo', hint='Button that brings back an item removed from a list.'"`
	ListEditorRemoveItem                       string                 `i18n:"label='List: remove', hint='Button that removes an item from a list.'"`
	ListEditorActions                          string                 `i18n:"label='List: actions', hint='Title of the actions column of a list.'"`
	PleaseSelectRecord                         string                 `i18n:"hint='Shown when an action needs a record and none was selected.'"`
	MenuRecordSelect                           string                 `i18n:"hint='Chip of the item of a model in the side menu with no record chosen (MenuRecordSelector).'"`
	MenuRecordChange                           string                 `i18n:"hint='Hint of the chip of a record chosen in the side menu; title of its dialog.', fields=(;'%s'='the name of the model, in the singular, lower case')"`
	MenuRecordSearch                           string                 `i18n:"hint='Placeholder of the search of the dialog that chooses the record of the side menu.'"`
	MenuRecordNone                             string                 `i18n:"hint='Shown in the dialog that chooses the record of the side menu when none is found.'"`
	MenuRecordRequired                         string                 `i18n:"hint='Error: the dialog that chooses the record of the side menu was confirmed with none.'"`
	MenuRecordList                             string                 `i18n:"hint='Item of the side menu that lists the records of a model whose record is chosen in the menu.', fields=(;'%s'='the name of the model, in the plural, lower case')"`
	MenuRecordClear                            string                 `i18n:"hint='Button at the right of the chip of the record chosen in the side menu that clears the choice.'"`
	PrinterOptions                             PrinterOptionsMessages `i18n:"hint='The words of the print options.'"`
	BulkActionConfirmationTextTemplate         string                 `i18n:"type=html, label='Bulk action: confirmation', hint='Asks to confirm an action on the selected records (HTML).', fields=(;'{Action}'='the action', '{count}'='how many records')"`

	TimeFormats TimeFormatMessages `i18n:"hint='How times and dates are written.'"`

	Common StrMap `i18n:"hint='Labels of the fields every model may have, by the field\\'s name (CreatedAt, Title…): what a field is called when its model says nothing.'"`

	Error               string           `i18n:"hint='Title of an error.'"`
	ErrEmptyParamID     i18n.ErrorString `i18n:"label='Empty ID', hint='Error when a record was asked for without its id.'"`
	ErrPermissionDenied i18n.ErrorString `i18n:"hint='Error when the user may not do what was asked.'"`
	ErrFieldRequired    i18n.ErrorString `i18n:"hint='Error of a required field left empty.'"`
	ErrIconName         string           `i18n:"hint='Error of a field of an icon whose value is not the name of one (mdi-…).'"`

	// Optimistic locking of the edit form (see record_stamp.go).
	// ErrRecordChangedBy takes the author's name and e-mail.
	// ErrRecordChangedUnknownWhen is for a model with no UpdatedAt: the state
	// hash says the record moved, and nothing says when or by whom.
	ErrRecordChanged            string           `i18n:"hint='Error when someone else saved the record after the form was opened.', fields=(;'%s'='when it was saved')"`
	ErrRecordChangedBy          string           `i18n:"hint='Error when someone else saved the record after the form was opened.', fields=(;'%[1]s'='who saved it', '%[2]s'='their account', '%[3]s'='when it was saved')"`
	ErrRecordChangedUnknownWhen i18n.ErrorString `i18n:"hint='Error when someone else saved the record after the form was opened, when not known.'"`
	ErrRecordStampMissing       i18n.ErrorString `i18n:"hint='Error of a form too old to be saved.'"`

	CopiedToClipboard   string `i18n:"hint='Shown once something was copied.'"`
	PermSetReaders      string `i18n:"hint='Title of the set of permissions readers: to see.'"`
	PermSetReadersDesc  string `i18n:"hint='What the set readers gives.'"`
	PermSetAuthors      string `i18n:"hint='Title of the set of permissions authors.'"`
	PermSetAuthorsDesc  string `i18n:"hint='What the set authors gives.'"`
	PermSetRemovers     string `i18n:"hint='Title of the set of permissions removers.'"`
	PermSetRemoversDesc string `i18n:"hint='What the set removers gives.'"`
	PermSetEditors      string `i18n:"hint='Title of the set of permissions editors.'"`
	PermSetEditorsDesc  string `i18n:"hint='What the set editors gives.'"`
	PermSetManagers     string `i18n:"hint='Title of the set of permissions managers.'"`
	PermSetManagersDesc string `i18n:"hint='What the set managers gives.'"`

	// the services (Service): their titles, routes, how they are reached
	ServiceAssetsTitle    string `i18n:"hint='Title of the service of the admin’s assets (its stable paths).'"`
	ServiceAssetsDesc     string `i18n:"hint='What the service of the admin’s assets serves.'"`
	RouteAssetsMainJS     string `i18n:"hint='What the route of the pages’ script gives.'"`
	RouteAssetsVueJS      string `i18n:"hint='What the route of Vue gives.'"`
	RouteAssetsMainCSS    string `i18n:"hint='What the route of the pages’ style gives.'"`
	RouteAssetsVuetify    string `i18n:"hint='What the route of Vuetify’s assets gives.'"`
	RouteAssetsExtra      string `i18n:"hint='What the route of a package’s asset gives.'"`
	ServiceLoginTitle     string `i18n:"hint='Title of the service of the login dialog.'"`
	ServiceLoginDesc      string `i18n:"hint='What the service of the login dialog serves.'"`
	RouteLoginDialog      string `i18n:"hint='What the route of the login dialog gives.'"`
	RouteLoginDone        string `i18n:"hint='What the route where the login lands gives.'"`
	ServiceGadcodeTitle   string `i18n:"hint='Title of the service of the Gad code editor.'"`
	ServiceGadcodeDesc    string `i18n:"hint='What the service of the Gad code editor serves.'"`
	RouteGadcodeFormat    string `i18n:"hint='What the route that formats code gives.'"`
	RouteGadcodeOutline   string `i18n:"hint='What the route of the code’s outline gives.'"`
	RouteGadcodeDoc       string `i18n:"hint='What the route of a symbol’s documentation gives.'"`
	ServiceUserDocsTitle  string `i18n:"hint='Title of the service of the user documentation’s pictures.'"`
	ServiceUserDocsDesc   string `i18n:"hint='What the service of the user documentation serves.'"`
	RouteUserDocsAsset    string `i18n:"hint='What the route of a document’s picture gives.'"`
	ServiceAuthPublic     string `i18n:"hint='How a service’s route is reached: by anyone.'"`
	ServiceAuthSession    string `i18n:"hint='How a service’s route is reached: the admin’s login.'"`
	ServiceAuthSignedLink string `i18n:"hint='How a service’s route is reached: a link signed for the user.'"`
	ServiceAuthAccessKey  string `i18n:"hint='How a service’s route is reached: an access key.'"`
	ServiceAuthToken      string `i18n:"hint='How a service’s route is reached: a token given by the service.'"`
	ServiceAuthBasic      string `i18n:"hint='How a service’s route is reached: HTTP Basic (login and password, or an access key).'"`
	// the button of the tabs of a group of fields (FieldsGroup.TabsSwitchable)
	TabsVertical   string `i18n:"hint='Button of a group of tabs: puts the tabs at the side (vertical).'"`
	TabsHorizontal string `i18n:"hint='Button of a group of tabs: puts the tabs on top (horizontal).'"`
}

// FormatDateTime writes an instant the way this language does. Falls back to a
// readable layout when the messages carry none — Format("") returns "".
func (msgr *Messages) FormatDateTime(t time.Time) string {
	layout := msgr.TimeFormats.DateTime
	if layout == "" {
		layout = "2006-01-02 15:04:05 Z07:00"
	}
	return t.Format(layout)
}

// RecordChangedMessage is the stale-record message: WHEN the record was changed
// and, when the application could load it, by WHOM.
func (msgr *Messages) RecordChangedMessage(name, email string, at time.Time) string {
	when := msgr.FormatDateTime(at)
	if name == "" && email == "" {
		return fmt.Sprintf(msgr.ErrRecordChanged, when)
	}
	return fmt.Sprintf(msgr.ErrRecordChangedBy, name, email, when)
}

func (msgr *Messages) TheTitle(female bool, title string, args ...string) string {
	if female {
		return fmt.Sprintf(msgr.TheFemaleTitle, title)
	}
	return fmt.Sprintf(msgr.TheMaleTitle, title)
}

func (msgr *Messages) DeleteConfirmationText(model, theModelTitle, title string) string {
	return strings.NewReplacer("{model}", model, "{the_model}", theModelTitle, "{title}", title).
		Replace(msgr.DeleteConfirmationTextTemplate)
}

func (msgr *Messages) DeleteConfirmationHtml(model, theModelTitle, title string) string {
	return strings.NewReplacer("{model}", model, "{the_model}", theModelTitle, "{title}", "<b>"+title+"</b>").
		Replace(msgr.DeleteConfirmationTextTemplate)
}

func (msgr *Messages) EditingTitle(label string) string {
	return strings.NewReplacer("{modelName}", label).
		Replace(msgr.EditingTitleTemplate)
}

// NewLabel is New of a model — NewFemale of a feminine one —: the last step
// of the trail of its form of a new record.
func (msgr *Messages) NewLabel(female bool) string {
	if female && msgr.NewFemale != "" {
		return msgr.NewFemale
	}
	return msgr.New
}

func (msgr *Messages) CreatingObjectTitle(modelName string, female bool) string {
	tmpl := msgr.CreatingObjectTitleTemplate
	if female && msgr.CreatingFemaleObjectTitleTemplate != "" {
		tmpl = msgr.CreatingFemaleObjectTitleTemplate
	}
	return strings.NewReplacer("{modelName}", modelName).
		Replace(tmpl)
}

func (msgr *Messages) EditingObjectTitle(label string, name string) string {
	return strings.NewReplacer("{id}", name, "{modelName}", label).
		Replace(msgr.EditingObjectTitleTemplate)
}

func (msgr *Messages) ListingObjectTitle(label string) string {
	return strings.NewReplacer("{modelName}", label).
		Replace(msgr.ListingObjectTitleTemplate)
}

func (msgr *Messages) DetailingObjectTitle(label string, name string) string {
	return strings.NewReplacer("{id}", name, "{modelName}", label).
		Replace(msgr.DetailingObjectTitleTemplate)
}

func (msgr *Messages) BulkActionSelectedIdsProcessNotice(ids string) string {
	return strings.NewReplacer("{ids}", ids).
		Replace(msgr.BulkActionSelectedIdsProcessNoticeTemplate)
}

func (msgr *Messages) BulkActionConfirmationText(action string, count string) string {
	return strings.NewReplacer("{Action}", action, "{count}", count).
		Replace(msgr.BulkActionConfirmationTextTemplate)
}

func (msgr *Messages) ListingSelectedCountNoticeText(count int) string {
	return strings.NewReplacer("{count}", fmt.Sprint(count)).
		Replace(msgr.ListingSelectedCountNotice)
}

var Messages_en_US = &Messages{
	ModuleDescription:                  "The words of every page of the admin: listing, editing, filters, actions and dialogs.",
	YouAreHere:                         "You Are Here",
	BreadcrumbOpenOver:                 "Ctrl+click: open over the page",
	SuccessfullyUpdated:                "Successfully Updated",
	SuccessfullyExecutedAction:         "Successfully executed action",
	SuccessfullyCreated:                "Successfully Created",
	SaveAndContinueEditing:             "Save and keep editing",
	SuccessfullyDeleted:                "Successfully Deleted",
	Search:                             "Search",
	New:                                "New",
	NewFemale:                          "New",
	Update:                             "Update",
	Execute:                            "Execute",
	Delete:                             "Delete",
	DeleteRelated:                      "Delete Related",
	DeleteRelatedHint:                  "Delete all related records",
	ShowRelatedItemsTitle:              "Show related items",
	RelatedItemsForDeletionActionTitle: "Related Items For Deletion",
	Edit:                               "Edit",
	FormTitle:                          "Form",
	OK:                                 "OK",
	Cancel:                             "Cancel",
	DiscardChangesTitle:                "Discard the changes?",
	DiscardChangesText:                 "The form has changes not saved. Closing it, they are lost.",
	DiscardChanges:                     "Discard",
	KeepEditing:                        "Keep editing",
	Clear:                              "Clear",
	Create:                             "Create",
	DeleteConfirmationTextTemplate:     "Are you sure you want to delete {the_model}: {title}?",
	CreatingObjectTitleTemplate:        "New {modelName}",
	CreatingFemaleObjectTitleTemplate:  "New {modelName}",
	EditingTitleTemplate:               "Editing {modelName}",
	EditingObjectTitleTemplate:         "Editing {modelName} {id}",
	ListingObjectTitleTemplate:         "Listing {modelName}",
	DetailingObjectTitleTemplate:       "{modelName} {id}",
	FiltersDateInTheLast:               "is in the last",
	FiltersDateEquals:                  "is equal to",
	FiltersDateBetween:                 "is between",
	FiltersDateIsAfter:                 "is after",
	FiltersDateIsAfterOrOn:             "is on or after",
	FiltersDateIsBefore:                "is before",
	FiltersDateIsBeforeOrOn:            "is before or on",
	FiltersDateDays:                    "days",
	FiltersDateMonths:                  "months",
	FiltersDateAnd:                     "and",
	PaginationRowsPerPage:              "Rows per page: ",
	ListingNoRecordToShow:              "No records to show",
	ListingSelectedCountNotice:         "{count} records are selected. ",
	ListingClearSelection:              "clear selection",
	ListingSelectionDone:               "Done",
	DetailingOpenLink:                  "Open",
	ListingSelectionSelected:           "Selected ({count})",
	ListingSelectionChoose:             "Choose",
	ListingSelectAll:                   "Select all",
	ListingSelectionReplacing:          "Replacing: {title}",
	ListingViewTable:                   "Table",
	ListingViewList:                    "List",
	BulkActionNoAvailableRecords:       "None of the selected records can be executed with this action.",
	BulkActionSelectedIdsProcessNoticeTemplate: "Partially selected records cannot be executed with this action: {ids}.",
	ConfirmDialogPromptText:                    "Are you sure?",
	Language:                                   "Language",
	Theme:                                      "Theme",
	MenuToggle:                                 "Open or close the menu",
	MoreActions:                                "More actions",
	NotificationsTitle:                         "Notifications",
	CollapseMenu:                               "Collapse menu",
	Reload:                                     "Reload",
	SearchAdmin:                                "Search the admin",
	SearchHint:                                 "Type at least 2 letters: the pages of the menu and the records.",
	SearchNoResults:                            "Nothing found.",
	SearchMenu:                                 "Menu",
	SwitchedNoAccess:                           "This account may not see the page you were on: here is its home.",
	Filter:                                     "Filters",
	ExpandMenu:                                 "Expand menu",
	Colon:                                      ":",
	NotFoundPageNotice:                         "Sorry, the requested page cannot be found. Please check the URL.",
	PleaseSelectRecord:                         "Please select a record",
	AddRow:                                     "Add Row",
	ListEditorDeletedItem:                      "Removed item",
	ListEditorRevertDeletion:                   "Undo",
	ListEditorRemoveItem:                       "Remove",
	ListEditorActions:                          "Actions",

	BulkActionConfirmationTextTemplate: "Are you sure you want to <b>{Action}</b> then {count} records?",

	TimeFormats: TimeFormatMessages{
		Time:     "15:04:05 Z07:00",
		Date:     "2006-01-02",
		DateTime: "2006-01-02 15:04:05 Z07:00",
	},

	MenuRecordSelect:   "Select",
	MenuRecordChange:   "Change the %s",
	MenuRecordSearch:   "Search",
	MenuRecordNone:     "Nothing found.",
	MenuRecordRequired: "Select one.",
	MenuRecordList:     "List %s",
	MenuRecordClear:    "Clear the selection",

	Error:               "ERROR",
	ErrEmptyParamID:     "Empty param ID",
	ErrPermissionDenied: "Permission denied",
	ErrRecordChanged: "This record was changed by someone else at %s, after you opened this form. " +
		"Reload it and make your changes again, so that nothing that has been saved in the meantime is lost.",
	ErrRecordChangedBy: "This record was changed by %s (%s) at %s, after you opened this form. " +
		"Reload it and make your changes again, so that nothing that has been saved in the meantime is lost.",
	ErrRecordChangedUnknownWhen: "This record was changed by someone else after you opened this form. " +
		"Reload it and make your changes again, so that nothing saved in the meantime is lost.",
	ErrRecordStampMissing: "This form is out of date and cannot be saved. Reload it and make your changes again.",
	ErrFieldRequired:      i18n.ErrorString(ErrFieldRequired.Error()),
	ErrIconName:           "Not the name of an icon (mdi-…)",
	CopiedToClipboard:     "Copied to clipboard",
	PermSetReaders:        "Reading",
	PermSetReadersDesc:    "to see: the listing and the records",
	PermSetAuthors:        "Authoring",
	PermSetAuthorsDesc:    "to see, create and edit; not to delete",
	PermSetRemovers:       "Removal",
	PermSetRemoversDesc:   "to delete, see the trash and bring back",
	PermSetEditors:        "Editing",
	PermSetEditorsDesc:    "authoring and removal",
	PermSetManagers:       "Management",
	PermSetManagersDesc:   "everything of the resource",
	ServiceAssetsTitle:    "Assets of the admin",
	ServiceAssetsDesc:     "The scripts, the styles and the icons of the admin’s pages, and the assets the packages add: static, of the program (a version in their address).",
	RouteAssetsMainJS:     "the script of the pages",
	RouteAssetsVueJS:      "Vue",
	RouteAssetsMainCSS:    "the style of the pages",
	RouteAssetsVuetify:    "Vuetify’s style and the Material Design Icons font",
	RouteAssetsExtra:      "an asset of a package: ?v=<hash of its content>",
	ServiceLoginTitle:     "Login dialog",
	ServiceLoginDesc:      "The login asked again over the page whose session ended, in a dialog: the page is kept.",
	RouteLoginDialog:      "the dialog: the login page in a frame",
	RouteLoginDone:        "where the login in the frame lands: tells the page around it",
	ServiceGadcodeTitle:   "Gad code",
	ServiceGadcodeDesc:    "The operations of the editor of Gad code (format, outline, documentation), for the fields of code.",
	RouteGadcodeFormat:    "the code formatted",
	RouteGadcodeOutline:   "the outline of the code (its symbols)",
	RouteGadcodeDoc:       "the documentation of a symbol",
	ServiceUserDocsTitle:  "User documentation",
	ServiceUserDocsDesc:   "The pictures of the documents of the user documentation.",
	RouteUserDocsAsset:    "a picture of a document: of the package, in the language asked (or the default’s)",
	ServiceAuthPublic:     "public",
	ServiceAuthSession:    "session",
	ServiceAuthSignedLink: "signed link",
	ServiceAuthAccessKey:  "access key",
	ServiceAuthToken:      "token",
	ServiceAuthBasic:      "HTTP Basic",
	TabsVertical:          "Tabs at the side",
	TabsHorizontal:        "Tabs on top",
}

var DefaultMessages = Messages_en_US

var Messages_pt_BR = &Messages{
	ModuleDescription:                  "As palavras de todas as páginas do admin: listagem, edição, filtros, ações e diálogos.",
	YouAreHere:                         "Você está aqui",
	BreadcrumbOpenOver:                 "Ctrl+clique: abrir por cima",
	CopiedToClipboard:                  "Copiado para a área de transferência!",
	PermSetReaders:                     "Leitura",
	PermSetReadersDesc:                 "ver: a listagem e os registros",
	PermSetAuthors:                     "Autoria",
	PermSetAuthorsDesc:                 "ver, criar e editar; não excluir",
	PermSetRemovers:                    "Exclusão",
	PermSetRemoversDesc:                "excluir, ver a lixeira e trazer de volta",
	PermSetEditors:                     "Edição",
	PermSetEditorsDesc:                 "autoria e exclusão",
	PermSetManagers:                    "Gestão",
	PermSetManagersDesc:                "tudo do recurso",
	TheFemaleTitle:                     "A %s",
	TheMaleTitle:                       "O %s",
	SuccessfullyUpdated:                "Atualizado com Sucesso",
	SuccessfullyCreated:                "Cadastrado com Sucesso",
	SaveAndContinueEditing:             "Salvar e continuar editando",
	SuccessfullyDeleted:                "Excluído com Sucesso",
	SuccessfullyExecutedAction:         "Ação executada com Sucesso",
	Search:                             "Pesquisa",
	New:                                "Novo",
	NewFemale:                          "Nova",
	Update:                             "Atualizar",
	Execute:                            "Executar",
	Delete:                             "Excluir",
	DeleteRelated:                      "Excluir items relacionados",
	DeleteRelatedHint:                  "Exclui automaticamente todas entidades relacionados",
	RelatedItemsForDeletionActionTitle: "Itens a serem removidos durante a exclusão",
	ShowRelatedItemsTitle:              "Ver itens relacionados",
	Edit:                               "Editar",
	FormTitle:                          "Formulário",
	OK:                                 "OK",
	Cancel:                             "Cancelar",
	DiscardChangesTitle:                "Descartar as alterações?",
	DiscardChangesText:                 "O formulário tem alterações não salvas. Fechando-o, elas se perdem.",
	DiscardChanges:                     "Descartar",
	KeepEditing:                        "Continuar editando",
	Clear:                              "Limpar",

	Create:                                     "Cadastrar",
	DeleteConfirmationTextTemplate:             "Tem certeza de que deseja excluir {the_model}: {title}?",
	CreatingFemaleObjectTitleTemplate:          "Nova ‹{modelName}›",
	CreatingObjectTitleTemplate:                "Novo ‹{modelName}›",
	EditingTitleTemplate:                       "Editando ‹{modelName}›",
	EditingObjectTitleTemplate:                 "Editando ‹{modelName}› {id}",
	ListingObjectTitleTemplate:                 "Listando ‹{modelName}›",
	DetailingObjectTitleTemplate:               "‹{modelName}› {id}",
	FiltersDateInTheLast:                       "está no último",
	FiltersDateEquals:                          "é igual a",
	FiltersDateBetween:                         "é entre",
	FiltersDateIsAfter:                         "é depois",
	FiltersDateIsAfterOrOn:                     "está depois ou em",
	FiltersDateIsBefore:                        "é antes",
	FiltersDateIsBeforeOrOn:                    "está antes ou em",
	FiltersDateDays:                            "dias",
	FiltersDateMonths:                          "meses",
	FiltersDateAnd:                             "e",
	PaginationRowsPerPage:                      "Registros por página: ",
	PaginationPageInfo:                         "{currPageStart}-{currPageEnd} de {total}",
	PaginationPage:                             "Página:",
	PaginationOfPage:                           "de {total}",
	ListingNoRecordToShow:                      "Nenhum registro a ser mostrado",
	ListingSelectedCountNotice:                 "{count} registros selecionados. ",
	ListingClearSelection:                      "limpar seleção",
	ListingSelectionDone:                       "Concluir",
	DetailingOpenLink:                          "Abrir",
	ListingSelectionSelected:                   "Selecionados ({count})",
	ListingSelectionChoose:                     "Selecionar",
	ListingSelectAll:                           "Selecionar todos",
	ListingSelectionReplacing:                  "Trocando: {title}",
	ListingViewTable:                           "Tabela",
	ListingViewList:                            "Lista",
	BulkActionNoAvailableRecords:               "Nenhum dos registros selecionados podem ser executados com esta ação.",
	BulkActionSelectedIdsProcessNoticeTemplate: "Registros parcialmente selecionados não podem ser executados com esta ação Pesquisar isso no Goo: {ids}.",
	BulkActionConfirmationTextTemplate:         "Tem certeza que deseja executar a ação <b>{Action}</b> nos {count} registros?",
	ConfirmDialogPromptText:                    "Tem certeza?",
	ConfirmDialogPromptTitle:                   "Confirmação",
	Language:                                   "Idioma",
	Theme:                                      "Tema",
	MenuToggle:                                 "Abrir ou fechar o menu",
	MoreActions:                                "Mais ações",
	NotificationsTitle:                         "Notificações",
	CollapseMenu:                               "Recolher menu",
	Reload:                                     "Recarregar",
	SearchAdmin:                                "Pesquisar no admin",
	SearchHint:                                 "Digite ao menos 2 letras: as páginas do menu e os registros.",
	SearchNoResults:                            "Nada encontrado.",
	SearchMenu:                                 "Menu",
	SwitchedNoAccess:                           "Esta conta não tem acesso à página em que você estava: aqui está o painel dela.",
	Filter:                                     "Filtros",
	ExpandMenu:                                 "Expandir menu",
	Colon:                                      ":",
	NotFoundPageNotice:                         "Desculpe, a página solicitada não pode ser encontrada. Verifique o URL.",
	PleaseSelectRecord:                         "Selecione pelo menos um registro.",
	AddRow:                                     "Adicionar",
	ListEditorDeletedItem:                      "Item removido",
	ListEditorRevertDeletion:                   "Desfazer",
	ListEditorRemoveItem:                       "Remover",
	ListEditorActions:                          "Ações",
	MenuRecordSelect:                           "Selecionar",
	MenuRecordChange:                           "Trocar de %s",
	MenuRecordSearch:                           "Pesquisar",
	MenuRecordNone:                             "Nada encontrado.",
	MenuRecordRequired:                         "Selecione um item.",
	MenuRecordList:                             "Listar %s",
	MenuRecordClear:                            "Limpar a seleção",
	Error:                                      "Erro",
	ErrEmptyParamID:                            "Parâmetro ID não informado",
	ErrPermissionDenied:                        "Permissão negada",
	ErrRecordChanged: "Este registro foi alterado por outra pessoa em %s, depois que você abriu este formulário. " +
		"Recarregue-o e refaça suas alterações, para que nada do que foi salvo nesse meio tempo se perca.",
	ErrRecordChangedBy: "Este registro foi alterado por %s (%s) em %s, depois que você abriu este formulário. " +
		"Recarregue-o e refaça suas alterações, para que nada do que foi salvo nesse meio tempo se perca.",
	ErrRecordChangedUnknownWhen: "Este registro foi alterado por outra pessoa depois que você abriu este formulário. " +
		"Recarregue-o e refaça suas alterações, para que nada do que foi salvo nesse meio tempo se perca.",
	ErrRecordStampMissing: "Este formulário está desatualizado e não pode ser salvo. Recarregue-o e refaça suas alterações.",
	ErrFieldRequired:      "Este campo não pode ser vazio",
	ErrIconName:           "Não é o nome de um ícone (mdi-…)",

	PrinterOptions: PrinterOptionsMessages{
		Title:          "Opções de Impressão",
		WithHeaders:    "Com Cabeçalhos",
		WithoutHeaders: "Sem Cabeçalhos",
		Preview:        "Previsualização de Impressão",
		Print:          "Imprimir",
	},

	TimeFormats: TimeFormatMessages{
		Time:     "15:04:05Z07:00",
		Date:     "02/01/2006",
		DateTime: "02/01/2006 15:04:05 Z07:00",
	},

	Common: map[string]string{
		"CreatedAt":           "Cadastro",
		"UpdatedAt":           "Atualização",
		"DeletedAt":           "Exclusão",
		"RecordTimes":         "Horas do Registro",
		"Title":               "Título",
		"Status":              "Situação",
		"Body":                "Corpo",
		"Cover":               "Destaque",
		"Type":                "Tipo",
		"Live":                "Site",
		"Name":                "Nome",
		"Summary":             "Sumário",
		"Page":                "Página",
		"Multiple Statuses":   "Múltiplas Situações",
		"Path":                "Caminho",
		"Enabled":             "Habilitado",
		"Translate":           "Traduzir",
		"Publication":         "Publicação",
		"Description":         "Descrição",
		"Action":              "Ação",
		"Actions":             "Ações",
		"YouAreHere":          "Voçê está aqui",
		"Size":                "Tamanho",
		"Position":            "Posição",
		"Link":                "URL",
		"LinkQuery":           "Parâmetros da URL",
		"ID":                  "ID",
		"Layout":              "Layout",
		"Galleries":           "Galerias de Imagens",
		"LayoutConfig":        "Configuração do Layout",
		"Config":              "Configuração",
		"TitleWithSlug":       "Endereço",
		"PageOptions":         "Opções da Página",
		"Value":               "Valor",
		"File":                "Arquivo",
		"LocaleCode":          "Idioma",
		"L10nTitle":           "Título em Outros Idiomas",
		"L10nDescription":     "Descrição em Outros Idiomas",
		"L10nLink":            "Endereço em Outros Idiomas",
		"Roles":               "Papéis",
		"PostListing":         "Listagem",
		"PostListingEnabled":  "Listado",
		"PostListingDisabled": "Não Listado",
		"Ext":                 "Extensão",
		"FileName":            "Nome do arquivo",
		"Profile":             "Perfil",
		"OldPassword":         "Senha Atual",
		"NewPassword":         "Nova Senha",
		"ConfirmPassword":     "Repita a Nova Senha",
	},
	ServiceAssetsTitle:    "Recursos do admin",
	ServiceAssetsDesc:     "Os scripts, os estilos e os ícones das páginas do admin, e os recursos que os pacotes acrescentam: estáticos, do programa (uma versão no endereço).",
	RouteAssetsMainJS:     "o script das páginas",
	RouteAssetsVueJS:      "o Vue",
	RouteAssetsMainCSS:    "o estilo das páginas",
	RouteAssetsVuetify:    "o estilo do Vuetify e a fonte Material Design Icons",
	RouteAssetsExtra:      "um recurso de um pacote: ?v=<hash do conteúdo>",
	ServiceLoginTitle:     "Diálogo de login",
	ServiceLoginDesc:      "O login pedido de novo sobre a página cuja sessão terminou, num diálogo: a página é mantida.",
	RouteLoginDialog:      "o diálogo: a página de login num quadro",
	RouteLoginDone:        "onde o login do quadro chega: avisa a página em volta",
	ServiceGadcodeTitle:   "Código Gad",
	ServiceGadcodeDesc:    "As operações do editor de código Gad (formatar, estrutura, documentação), para os campos de código.",
	RouteGadcodeFormat:    "o código formatado",
	RouteGadcodeOutline:   "a estrutura do código (seus símbolos)",
	RouteGadcodeDoc:       "a documentação de um símbolo",
	ServiceUserDocsTitle:  "Documentação do usuário",
	ServiceUserDocsDesc:   "As imagens dos documentos da documentação do usuário.",
	RouteUserDocsAsset:    "uma imagem de um documento: do pacote, no idioma pedido (ou no padrão)",
	ServiceAuthPublic:     "público",
	ServiceAuthSession:    "sessão",
	ServiceAuthSignedLink: "link assinado",
	ServiceAuthAccessKey:  "chave de acesso",
	ServiceAuthToken:      "token",
	ServiceAuthBasic:      "HTTP Basic",
	TabsVertical:          "Abas na lateral",
	TabsHorizontal:        "Abas em cima",
}
