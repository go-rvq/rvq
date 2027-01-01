package vuetifyx

import (
	"context"

	"github.com/go-rvq/rvq/x/i18n"
	"golang.org/x/text/language"
)

// MessagesKey is the module of the words of the vuetifyx components — their
// buttons, titles, the filter, the pickers, the editors —: the namespace
// MessagesNamespace of the page's vue-i18n, merged once a page in the user's
// language (presets' layout), over the components' defaults.
const MessagesKey i18n.ModuleKey = "rvq-admin/vuetifyx"

// MessagesNamespace is their namespace in the vue-i18n: `{ vx: { … } }`.
const MessagesNamespace = "vx"

// GetMessages are the words in ctx's language.
func GetMessages(ctx context.Context) *Messages {
	return i18n.MustGetModuleMessages(ctx, MessagesKey, Messages_en_US).(*Messages)
}

// ConfigureMessages registers the words.
func ConfigureMessages(b *i18n.Builder) {
	b.RegisterForModule(language.English, MessagesKey, Messages_en_US).
		RegisterForModule(language.BrazilianPortuguese, MessagesKey, Messages_pt_BR)
}

// Messages are the words of the vuetifyx components; their JSON is the
// namespace MessagesNamespace of the vue-i18n (the same keys as the
// components' VxMessages).
type Messages struct {
	ModuleDescription       string `json:"-" i18n:"hint='Says what the module is, for whoever translates its texts.'"`
	Back                    string `json:"back" i18n:"hint='Button that goes back.'"`
	Save                    string `json:"save" i18n:"hint='Button that saves.'"`
	Apply                   string `json:"apply" i18n:"hint='Button that applies.'"`
	Cancel                  string `json:"cancel" i18n:"hint='Button that cancels.'"`
	Ok                      string `json:"ok" i18n:"hint='Button that confirms.'"`
	Close                   string `json:"close" i18n:"hint='Button that closes.'"`
	Clear                   string `json:"clear" i18n:"hint='Button that clears a value or a filter.'"`
	Undo                    string `json:"undo" i18n:"hint='Button that undoes the last edit.'"`
	Redo                    string `json:"redo" i18n:"hint='Button that redoes the edit undone.'"`
	Move                    string `json:"move" i18n:"hint='Button that moves.'"`
	ChangeOrder             string `json:"changeOrder" i18n:"hint='Button that changes the order of items.'"`
	Select                  string `json:"select" i18n:"hint='Button that selects.'"`
	Home                    string `json:"home" i18n:"hint='The first page.'"`
	Preview                 string `json:"preview" i18n:"hint='Button that previews.'"`
	Help                    string `json:"help" i18n:"hint='Button and title of a help.'"`
	Expand                  string `json:"expand" i18n:"hint='Button that expands.'"`
	Collapse                string `json:"collapse" i18n:"hint='Button that collapses.'"`
	Settings                string `json:"settings" i18n:"hint='Title of the settings of a table.'"`
	Columns                 string `json:"columns" i18n:"hint='Title of the columns of a table.'"`
	ThemeLight              string `json:"themeLight" i18n:"hint='Title of the button that turns the theme light.'"`
	IconChoose              string `json:"iconChoose" i18n:"hint='Title of the dialog that chooses an icon, and the placeholder of its field.'"`
	IconSearch              string `json:"iconSearch" i18n:"hint='Placeholder of the search of the dialog of the icons: the names are English.'"`
	IconUse                 string `json:"iconUse" i18n:"hint='Button that uses the name typed as the icon ({name}: the name).'"`
	IconCount               string `json:"iconCount" i18n:"hint='The icons found ({total}).'"`
	IconNone                string `json:"iconNone" i18n:"hint='Said when no icon has the words searched.'"`
	ThemeDark               string `json:"themeDark" i18n:"hint='Title of the button that turns the theme dark.'"`
	Year                    string `json:"year" i18n:"hint='Label of a year (a month picker).'"`
	Month                   string `json:"month" i18n:"hint='Label of a month (a month picker).'"`
	PreviousMonth           string `json:"previousMonth" i18n:"hint='Button of a month walked.'"`
	NextMonth               string `json:"nextMonth" i18n:"hint='Button of a month walked.'"`
	PreviousYear            string `json:"previousYear" i18n:"hint='Button of a month walked.'"`
	NextYear                string `json:"nextYear" i18n:"hint='Button of a month walked.'"`
	FilterClearAll          string `json:"filterClearAll" i18n:"hint='Button that removes every filter.'"`
	FilterAdd               string `json:"filterAdd" i18n:"hint='Button that adds a filter.'"`
	FilterBy                string `json:"filterBy" i18n:"hint='Title of a filter ({filter}: its name).'"`
	FilterTo                string `json:"filterTo" i18n:"hint='Between the two values of a range of a filter.'"`
	FilterNumberEquals      string `json:"filterNumberEquals" i18n:"hint='Modifier of a number filter.'"`
	FilterNumberBetween     string `json:"filterNumberBetween" i18n:"hint='Modifier of a number filter.'"`
	FilterNumberGreaterThan string `json:"filterNumberGreaterThan" i18n:"hint='Modifier of a number filter.'"`
	FilterNumberLessThan    string `json:"filterNumberLessThan" i18n:"hint='Modifier of a number filter.'"`
	FilterNumberAnd         string `json:"filterNumberAnd" i18n:"hint='Between the two numbers of a number filter.'"`
	FilterStringEquals      string `json:"filterStringEquals" i18n:"hint='Modifier of a text filter.'"`
	FilterStringContains    string `json:"filterStringContains" i18n:"hint='Modifier of a text filter.'"`
	FilterIn                string `json:"filterIn" i18n:"hint='Modifier of a choice filter: one of them.'"`
	FilterNotIn             string `json:"filterNotIn" i18n:"hint='Modifier of a choice filter: none of them.'"`
	FilterSearch            string `json:"filterSearch" i18n:"hint='Filter, a tree of options: placeholder of the search of its options (by their labels or their paths).'"`
	Copy                    string `json:"copy" i18n:"hint='Button that copies.'"`
	Copied                  string `json:"copied" i18n:"hint='Said once copied.'"`
	CopyError               string `json:"copyError" i18n:"hint='Said when the copy failed.'"`
	Paste                   string `json:"paste" i18n:"hint='Button that pastes.'"`
	CopyOrPasteContent      string `json:"copyOrPasteContent" i18n:"hint='Menu of the copy and paste of a content.'"`
	CopyContent             string `json:"copyContent" i18n:"hint='Item that copies the content.'"`
	PasteContent            string `json:"pasteContent" i18n:"hint='Item that pastes the content.'"`
	CopiedToClipboard       string `json:"copiedToClipboard" i18n:"hint='Said once copied.'"`
	PastedFromClipboard     string `json:"pastedFromClipboard" i18n:"hint='Said once pasted.'"`
	InvalidContent          string `json:"invalidContent" i18n:"hint='Said when what was pasted is not valid.'"`
	PastedIsEmpty           string `json:"pastedIsEmpty" i18n:"hint='Said when the clipboard is empty.'"`
	Tools                   string `json:"tools" i18n:"hint='Menu of tools.'"`
	PleaseEnterTheCode      string `json:"pleaseEnterTheCode" i18n:"hint='Asks for a code.'"`
	Script                  string `json:"script" i18n:"hint='A script.'"`
	ScriptResult            string `json:"scriptResult" i18n:"hint='The result of a script.'"`
	ShowDetail              string `json:"showDetail" i18n:"hint='Button that shows the detail.'"`
	InsertTextBlockBefore   string `json:"insertTextBlockBefore" i18n:"hint='Button of the editor.'"`
	InsertTextBlockAfter    string `json:"insertTextBlockAfter" i18n:"hint='Button of the editor.'"`
	PreFormattedText        string `json:"preFormattedText" i18n:"hint='A pre formatted text.'"`
	SourceCodeHtml          string `json:"sourceCodeHtml" i18n:"hint='Title of the dialog of the HTML of a content.'"`
	SelectImage             string `json:"selectImage" i18n:"hint='Label of the choice of an image.'"`
	ImageAlt                string `json:"imageAlt" i18n:"hint='Label of the alternative text of an image.'"`
	ImageEdit               string `json:"imageEdit" i18n:"hint='Button that edits the image (the image editor).'"`
	ImageDrop               string `json:"imageDrop" i18n:"hint='Placeholder of the place to drop, paste or choose an image.'"`
	// MediaStoreSearch, MediaStoreEmpty, MediaStoreMore: the tab of the images
	// of a store of media (admin/mediastore): its search, none, more
	MediaStoreSearch           string `json:"mediaStoreSearch" i18n:"hint='Label of the search of the images of a store of media (a tab of the image of the rich text).'"`
	MediaStoreEmpty            string `json:"mediaStoreEmpty" i18n:"hint='A store of media of no image found.'"`
	MediaStoreMore             string `json:"mediaStoreMore" i18n:"hint='Button that loads more images of a store of media.'"`
	LockAspectRatio            string `json:"lockAspectRatio" i18n:"hint='Option of an image.'"`
	HeaderPlaceholder          string `json:"headerPlaceholder" i18n:"hint='Placeholder of a header of the block editor.'"`
	TakePicture                string `json:"takePicture" i18n:"hint='Button of the camera.'"`
	FlipCamera                 string `json:"flipCamera" i18n:"hint='Button of the camera.'"`
	LoadCameras                string `json:"loadCameras" i18n:"hint='Button of the camera.'"`
	CameraDenied               string `json:"cameraDenied" i18n:"hint='Said when the browser denied the camera.'"`
	CameraNotFound             string `json:"cameraNotFound" i18n:"hint='Said when there is no camera.'"`
	CameraError                string `json:"cameraError" i18n:"hint='Said when the camera failed ({error}: why).'"`
	CameraControls             string `json:"cameraControls" i18n:"hint='Panel of the controls of the camera itself.'"`
	CameraReset                string `json:"cameraReset" i18n:"hint='Button that puts the controls of the camera back as they were.'"`
	CameraNoControls           string `json:"cameraNoControls" i18n:"hint='Said when the camera offers no control.'"`
	CameraAuto                 string `json:"cameraAuto" i18n:"hint='Switch of a control of the camera: automatic.'"`
	CameraExposure             string `json:"cameraExposure" i18n:"hint='Group of the controls of the camera: exposure.'"`
	CameraExposureCompensation string `json:"cameraExposureCompensation" i18n:"hint='Control of the camera.'"`
	CameraExposureTime         string `json:"cameraExposureTime" i18n:"hint='Control of the camera.'"`
	CameraIso                  string `json:"cameraIso" i18n:"hint='Control of the camera.'"`
	CameraWhiteBalance         string `json:"cameraWhiteBalance" i18n:"hint='Group of the controls of the camera: white balance.'"`
	CameraColorTemperature     string `json:"cameraColorTemperature" i18n:"hint='Control of the camera.'"`
	CameraFocus                string `json:"cameraFocus" i18n:"hint='Group of the controls of the camera: focus.'"`
	CameraFocusDistance        string `json:"cameraFocusDistance" i18n:"hint='Control of the camera.'"`
	CameraImage                string `json:"cameraImage" i18n:"hint='Group of the controls of the camera: the image.'"`
	CameraBrightness           string `json:"cameraBrightness" i18n:"hint='Control of the camera.'"`
	CameraContrast             string `json:"cameraContrast" i18n:"hint='Control of the camera.'"`
	CameraSaturation           string `json:"cameraSaturation" i18n:"hint='Control of the camera.'"`
	CameraSharpness            string `json:"cameraSharpness" i18n:"hint='Control of the camera.'"`
	CameraPosition             string `json:"cameraPosition" i18n:"hint='Group of the controls of the camera: zoom, pan, tilt.'"`
	CameraZoom                 string `json:"cameraZoom" i18n:"hint='Control of the camera.'"`
	CameraPan                  string `json:"cameraPan" i18n:"hint='Control of the camera.'"`
	CameraTilt                 string `json:"cameraTilt" i18n:"hint='Control of the camera.'"`
	CameraLight                string `json:"cameraLight" i18n:"hint='Group of the controls of the camera: the light.'"`
	CameraTorch                string `json:"cameraTorch" i18n:"hint='Control of the camera: its light.'"`
	LightboxOpen               string `json:"lightboxOpen" i18n:"hint='Button of the lightbox: the image in a tab of its own.'"`
	LightboxClose              string `json:"lightboxClose" i18n:"hint='Button that closes the lightbox.'"`
	LightboxPrev               string `json:"lightboxPrev" i18n:"hint='Button of the lightbox: the image before.'"`
	LightboxNext               string `json:"lightboxNext" i18n:"hint='Button of the lightbox: the image after.'"`
	LightboxDownload           string `json:"lightboxDownload" i18n:"hint='Button of the chip of the lightbox: downloads the image.'"`
	LightboxShowDescription    string `json:"lightboxShowDescription" i18n:"hint='Button of the lightbox: shows the description below the image.'"`
	LightboxHideDescription    string `json:"lightboxHideDescription" i18n:"hint='Button of the lightbox: hides the description below the image.'"`
	MapLoadError               string `json:"mapLoadError" i18n:"hint='Said when the map could not be loaded.'"`
	MapsLoadError              string `json:"mapsLoadError" i18n:"hint='Said when Google Maps could not be loaded.'"`
	MapsNoKey                  string `json:"mapsNoKey" i18n:"hint='Said when there is no key of Google Maps.'"`
	SeoName                    string `json:"seoName" i18n:"hint='Column of the name of a SEO variable.'"`
	SeoValue                   string `json:"seoValue" i18n:"hint='Column of the value of a SEO variable.'"`
	SeoAdd                     string `json:"seoAdd" i18n:"hint='Button that adds a SEO variable.'"`
	SeoText                    string `json:"seoText" i18n:"hint='A SEO variable of text.'"`
	SeoOneLine                 string `json:"seoOneLine" i18n:"hint='Title of the button that makes a value one line.'"`
	SeoMultiline               string `json:"seoMultiline" i18n:"hint='Title of the button that makes a value several lines.'"`
	SeoMap                     string `json:"seoMap" i18n:"hint='Button that opens the map.'"`
	SeoPickPlaces              string `json:"seoPickPlaces" i18n:"hint='Placeholder of the places of a ZIP variable.'"`
	SeoZipcodesTitle           string `json:"seoZipcodesTitle" i18n:"hint='Title of the map of the ZIP codes.'"`
	SeoDescription             string `json:"seoDescription" i18n:"hint='Column of the description of a SEO variable.'"`
	SeoNone                    string `json:"seoNone" i18n:"hint='Said of a SEO setting with no variables.'"`
	SeoSearchPlace             string `json:"seoSearchPlace" i18n:"hint='Placeholder of the search of the map of the ZIP codes.'"`
	SeoPlaces                  string `json:"seoPlaces" i18n:"hint='Above the places chosen on the map of the ZIP codes.'"`
	SeoNoPlaces                string `json:"seoNoPlaces" i18n:"hint='Said when no place is chosen on the map of the ZIP codes.'"`
	MapsTest                   string `json:"mapsTest" i18n:"hint='Button that tests the key of Google Maps.'"`
	MapsTestTitle              string `json:"mapsTestTitle" i18n:"hint='Title of the test of the key.'"`
	MapsTestNoKey              string `json:"mapsTestNoKey" i18n:"hint='Said with no key.'"`
	MapsTestMaps               string `json:"mapsTestMaps" i18n:"hint='An API of Google.'"`
	MapsTestPlaces             string `json:"mapsTestPlaces" i18n:"hint='An API of Google.'"`
	MapsTestGeocoding          string `json:"mapsTestGeocoding" i18n:"hint='An API of Google.'"`
	MapsTestWaiting            string `json:"mapsTestWaiting" i18n:"hint='Said while testing.'"`
	MapsTestOk                 string `json:"mapsTestOk" i18n:"hint='Said of an API that works.'"`
	MapsTestFailed             string `json:"mapsTestFailed" i18n:"hint='Said of an API that failed.'"`
	MapsTestTryIt              string `json:"mapsTestTryIt" i18n:"hint='Hint of the test.'"`
	MapsTestReload             string `json:"mapsTestReload" i18n:"hint='Said when another key is loaded.'"`
	MapsTestRejected           string `json:"mapsTestRejected" i18n:"hint='Said when Google refused the key ({code}: its error).'"`
	MapsErrRefererNotAllowed   string `json:"mapsErrRefererNotAllowed" i18n:"hint='An error of Google Maps.'"`
	MapsErrApiNotActivated     string `json:"mapsErrApiNotActivated" i18n:"hint='An error of Google Maps.'"`
	MapsErrInvalidKey          string `json:"mapsErrInvalidKey" i18n:"hint='An error of Google Maps.'"`
	MapsErrBillingNotEnabled   string `json:"mapsErrBillingNotEnabled" i18n:"hint='An error of Google Maps.'"`
	MapsErrExpiredKey          string `json:"mapsErrExpiredKey" i18n:"hint='An error of Google Maps.'"`
	MapsErrZeroResults         string `json:"mapsErrZeroResults" i18n:"hint='An error of Google Maps.'"`
	MapsErrRequestDenied       string `json:"mapsErrRequestDenied" i18n:"hint='An error of Google Maps.'"`
	MapsErrOverQueryLimit      string `json:"mapsErrOverQueryLimit" i18n:"hint='An error of Google Maps.'"`
	Format                     string `json:"format" i18n:"hint='Button that formats the code (gad fmt).'"`
	Structure                  string `json:"structure" i18n:"hint='Title of the panel of the declarations of the code.'"`
	Doc                        string `json:"doc" i18n:"hint='Title of the panel of the documentation of the code.'"`
	Refresh                    string `json:"refresh" i18n:"hint='Button that reads again.'"`
	NoStructure                string `json:"noStructure" i18n:"hint='Said when the code declares nothing.'"`
	NoDoc                      string `json:"noDoc" i18n:"hint='Said when the code has no documentation.'"`
	NotFormatted               string `json:"notFormatted" i18n:"hint='Said when the code does not parse.'"`
	Compare                    string `json:"compare" i18n:"hint='Button that compares the code with its initial value.'"`
	Edit                       string `json:"edit" i18n:"hint='Button that leaves the compare.'"`
	PrevChange                 string `json:"prevChange" i18n:"hint='Button of the compare.'"`
	NextChange                 string `json:"nextChange" i18n:"hint='Button of the compare.'"`
	Revert                     string `json:"revert" i18n:"hint='Button of a change of the compare: takes the old part back.'"`
	DiffFiles                  string `json:"diffFiles" i18n:"hint='Title of the tree of the files of a diff.'"`
	DiffOld                    string `json:"diffOld" i18n:"hint='Title of the old side of a diff.'"`
	DiffCurrent                string `json:"diffCurrent" i18n:"hint='Title of the current side of a diff.'"`
	DiffBinary                 string `json:"diffBinary" i18n:"hint='Said of a binary file.'"`
	DiffNoChanges              string `json:"diffNoChanges" i18n:"hint='Said with no changes.'"`
	DiffRenamedTo              string `json:"diffRenamedTo" i18n:"hint='Before the new path of a renamed file.'"`
	DiffUnchanged              string `json:"diffUnchanged" i18n:"hint='Said of a renamed file of the same content.'"`
	Loading                    string `json:"loading" i18n:"hint='Said while loading.'"`
	DiffLoadError              string `json:"diffLoadError" i18n:"hint='Said when a diff could not be loaded.'"`
	Saving                     string `json:"saving" i18n:"hint='Said while saving.'"`
	Saved                      string `json:"saved" i18n:"hint='Said once saved.'"`
	Unsaved                    string `json:"unsaved" i18n:"hint='Said of a change not saved.'"`
	DiffRevert                 string `json:"diffRevert" i18n:"hint='Title of the button of a change of a diff.'"`
	DiffPrev                   string `json:"diffPrev" i18n:"hint='Title of the button of a diff.'"`
	DiffNext                   string `json:"diffNext" i18n:"hint='Title of the button of a diff.'"`
	DiffToOld                  string `json:"diffToOld" i18n:"hint='Title of the button that takes a change of a diff into the old side.'"`
	DiffEmptySide              string `json:"diffEmptySide" i18n:"hint='Said in the middle of a side of a diff with nothing.'"`
	DiffRestore                string `json:"diffRestore" i18n:"hint='Button that gives an edited side of a diff its first text again.'"`
	DiffTakeOld                string `json:"diffTakeOld" i18n:"hint='Button that gives the right side of a diff all of the left one.'"`
	DiffPart                   string `json:"diffPart" i18n:"hint='Checkbox of a change of a diff.'"`
	DiffFile                   string `json:"diffFile" i18n:"hint='Checkbox of a file of a diff.'"`
	DiffAll                    string `json:"diffAll" i18n:"hint='Checkbox of all the files of a diff.'"`
	DiffKept                   string `json:"diffKept" i18n:"hint='Said of a file of a diff that is not checked.'"`
	DiffOpenFile               string `json:"diffOpenFile" i18n:"hint='Button that opens a file of a folder of a diff in its own tab.'"`
	DiffToggleFolder           string `json:"diffToggleFolder" i18n:"hint='Button that opens or closes a folder of the tree of a diff.'"`
	DiffTree                   string `json:"diffTree" i18n:"hint='Box that shows the files of a diff as a tree.'"`
	DiffConfig                 string `json:"diffConfig" i18n:"hint='Title of the button, and of the dialog, that compares the settings of a card of a text (a table, a chart, a diagram, tabs).'"`
	DiffConfigProps            string `json:"diffConfigProps" i18n:"hint='Title of the list of the settings of a card that changed.'"`
	DiffCells                  string `json:"diffCells" i18n:"hint='Folder of the cells of a table that changed.'"`
	DiffRow                    string `json:"diffRow" i18n:"hint='A row of a table put in or taken out: its number follows.'"`
	DiffReference              string `json:"diffReference" i18n:"hint='What a card of data, a button, points at.'"`
	DiffLayout                 string `json:"diffLayout" i18n:"hint='How a table is placed in its text.'"`
	DiffWidths                 string `json:"diffWidths" i18n:"hint='The widths of the columns of a table.'"`
	DiffMerged                 string `json:"diffMerged" i18n:"hint='The merged cells of a table.'"`
	DiffAddress                string `json:"diffAddress" i18n:"hint='The address of a picture, a video.'"`
	DiffWidth                  string `json:"diffWidth" i18n:"hint='The width of a picture, a video.'"`
	DiffHeight                 string `json:"diffHeight" i18n:"hint='The height of a picture, a video.'"`
	DiffVideo                  string `json:"diffVideo" i18n:"hint='What the card of a video is called.'"`
	DiffEmbed                  string `json:"diffEmbed" i18n:"hint='What the card of a page inside a text (a map, an iframe) is called.'"`

	// the words of the editors of a text (mdkit: js/mdkit), by editor
	MdkitRichBold               string `json:"mdkitRichBold" i18n:"hint='Editors of a text (mdkit), rich: bold.'"`
	MdkitRichItalic             string `json:"mdkitRichItalic" i18n:"hint='Editors of a text (mdkit), rich: italic.'"`
	MdkitRichStrike             string `json:"mdkitRichStrike" i18n:"hint='Editors of a text (mdkit), rich: strike.'"`
	MdkitRichHeading            string `json:"mdkitRichHeading" i18n:"hint='Editors of a text (mdkit), rich: heading.'"`
	MdkitRichSubheading         string `json:"mdkitRichSubheading" i18n:"hint='Editors of a text (mdkit), rich: subheading.'"`
	MdkitRichBullets            string `json:"mdkitRichBullets" i18n:"hint='Editors of a text (mdkit), rich: bullets.'"`
	MdkitRichNumbers            string `json:"mdkitRichNumbers" i18n:"hint='Editors of a text (mdkit), rich: numbers.'"`
	MdkitRichQuote              string `json:"mdkitRichQuote" i18n:"hint='Editors of a text (mdkit), rich: quote.'"`
	MdkitRichCode               string `json:"mdkitRichCode" i18n:"hint='Editors of a text (mdkit), rich: code.'"`
	MdkitRichLink               string `json:"mdkitRichLink" i18n:"hint='Editors of a text (mdkit), rich: link.'"`
	MdkitRichLinkPrompt         string `json:"mdkitRichLinkPrompt" i18n:"hint='Editors of a text (mdkit), rich: linkPrompt.'"`
	MdkitRichLinkSet            string `json:"mdkitRichLinkSet" i18n:"hint='Editors of a text (mdkit), rich: linkSet.'"`
	MdkitRichCancel             string `json:"mdkitRichCancel" i18n:"hint='Editors of a text (mdkit), rich: cancel.'"`
	MdkitRichImage              string `json:"mdkitRichImage" i18n:"hint='Editors of a text (mdkit), rich: image.'"`
	MdkitRichUndo               string `json:"mdkitRichUndo" i18n:"hint='Editors of a text (mdkit), rich: undo.'"`
	MdkitRichRedo               string `json:"mdkitRichRedo" i18n:"hint='Editors of a text (mdkit), rich: redo.'"`
	MdkitRichNotImage           string `json:"mdkitRichNotImage" i18n:"hint='Editors of a text (mdkit), rich: notImage.'"`
	MdkitRichUploadError        string `json:"mdkitRichUploadError" i18n:"hint='Editors of a text (mdkit), rich: uploadError.'"`
	MdkitRichPlaceholder        string `json:"mdkitRichPlaceholder" i18n:"hint='Editors of a text (mdkit), rich: placeholder.'"`
	MdkitRichPlaceholderText    string `json:"mdkitRichPlaceholderText" i18n:"hint='Editors of a text (mdkit), rich: placeholderText.'"`
	MdkitRichFootnote           string `json:"mdkitRichFootnote" i18n:"hint='Editors of a text (mdkit), rich: footnote.'"`
	MdkitRichSizeSmall          string `json:"mdkitRichSizeSmall" i18n:"hint='Editors of a text (mdkit), rich: size_small.'"`
	MdkitRichSizeMedium         string `json:"mdkitRichSizeMedium" i18n:"hint='Editors of a text (mdkit), rich: size_medium.'"`
	MdkitRichSizeLarge          string `json:"mdkitRichSizeLarge" i18n:"hint='Editors of a text (mdkit), rich: size_large.'"`
	MdkitRichSizeOriginal       string `json:"mdkitRichSizeOriginal" i18n:"hint='Editors of a text (mdkit), rich: size_original.'"`
	MdkitTableTitle             string `json:"mdkitTableTitle" i18n:"hint='Editors of a text (mdkit), table: title.'"`
	MdkitTableRowAbove          string `json:"mdkitTableRowAbove" i18n:"hint='Editors of a text (mdkit), table: rowAbove.'"`
	MdkitTableRowBelow          string `json:"mdkitTableRowBelow" i18n:"hint='Editors of a text (mdkit), table: rowBelow.'"`
	MdkitTableRowRemove         string `json:"mdkitTableRowRemove" i18n:"hint='Editors of a text (mdkit), table: rowRemove.'"`
	MdkitTableColLeft           string `json:"mdkitTableColLeft" i18n:"hint='Editors of a text (mdkit), table: colLeft.'"`
	MdkitTableColRight          string `json:"mdkitTableColRight" i18n:"hint='Editors of a text (mdkit), table: colRight.'"`
	MdkitTableColRemove         string `json:"mdkitTableColRemove" i18n:"hint='Editors of a text (mdkit), table: colRemove.'"`
	MdkitTableMerge             string `json:"mdkitTableMerge" i18n:"hint='Editors of a text (mdkit), table: merge.'"`
	MdkitTableUnmerge           string `json:"mdkitTableUnmerge" i18n:"hint='Editors of a text (mdkit), table: unmerge.'"`
	MdkitTableAlignLeft         string `json:"mdkitTableAlignLeft" i18n:"hint='Editors of a text (mdkit), table: alignLeft.'"`
	MdkitTableAlignCenter       string `json:"mdkitTableAlignCenter" i18n:"hint='Editors of a text (mdkit), table: alignCenter.'"`
	MdkitTableAlignRight        string `json:"mdkitTableAlignRight" i18n:"hint='Editors of a text (mdkit), table: alignRight.'"`
	MdkitTableHeader            string `json:"mdkitTableHeader" i18n:"hint='Editors of a text (mdkit), table: header.'"`
	MdkitTableFootnote          string `json:"mdkitTableFootnote" i18n:"hint='Editors of a text (mdkit), table: footnote.'"`
	MdkitTablePreview           string `json:"mdkitTablePreview" i18n:"hint='Editors of a text (mdkit), table: preview.'"`
	MdkitTableResize            string `json:"mdkitTableResize" i18n:"hint='Editors of a text (mdkit), table: resize.'"`
	MdkitTableWidthFixed        string `json:"mdkitTableWidthFixed" i18n:"hint='Editors of a text (mdkit), table: widthFixed.'"`
	MdkitTableWidthPercent      string `json:"mdkitTableWidthPercent" i18n:"hint='Editors of a text (mdkit), table: widthPercent.'"`
	MdkitTableWidthAuto         string `json:"mdkitTableWidthAuto" i18n:"hint='Editors of a text (mdkit), table: widthAuto.'"`
	MdkitTableFluid             string `json:"mdkitTableFluid" i18n:"hint='Editors of a text (mdkit), table: fluid.'"`
	MdkitTablePositionLeft      string `json:"mdkitTablePositionLeft" i18n:"hint='Editors of a text (mdkit), table: positionLeft.'"`
	MdkitTablePositionCenter    string `json:"mdkitTablePositionCenter" i18n:"hint='Editors of a text (mdkit), table: positionCenter.'"`
	MdkitTablePositionRight     string `json:"mdkitTablePositionRight" i18n:"hint='Editors of a text (mdkit), table: positionRight.'"`
	MdkitTableValignTop         string `json:"mdkitTableValignTop" i18n:"hint='Editors of a text (mdkit), table: valignTop.'"`
	MdkitTableValignMiddle      string `json:"mdkitTableValignMiddle" i18n:"hint='Editors of a text (mdkit), table: valignMiddle.'"`
	MdkitTableValignBottom      string `json:"mdkitTableValignBottom" i18n:"hint='Editors of a text (mdkit), table: valignBottom.'"`
	MdkitTableCellPlace         string `json:"mdkitTableCellPlace" i18n:"hint='Editors of a text (mdkit), table: cellPlace.'"`
	MdkitTableExpand            string `json:"mdkitTableExpand" i18n:"hint='Editors of a text (mdkit), table: expand.'"`
	MdkitTableShrink            string `json:"mdkitTableShrink" i18n:"hint='Editors of a text (mdkit), table: shrink.'"`
	MdkitTablePaste             string `json:"mdkitTablePaste" i18n:"hint='Editors of a text (mdkit), table: paste.'"`
	MdkitTablePasteTitle        string `json:"mdkitTablePasteTitle" i18n:"hint='Editors of a text (mdkit), table: pasteTitle.'"`
	MdkitTablePasteHint         string `json:"mdkitTablePasteHint" i18n:"hint='Editors of a text (mdkit), table: pasteHint.'"`
	MdkitTablePastePlaceholder  string `json:"mdkitTablePastePlaceholder" i18n:"hint='Editors of a text (mdkit), table: pastePlaceholder.'"`
	MdkitTablePasteFile         string `json:"mdkitTablePasteFile" i18n:"hint='Editors of a text (mdkit), table: pasteFile.'"`
	MdkitTableSeparator         string `json:"mdkitTableSeparator" i18n:"hint='Editors of a text (mdkit), table: separator.'"`
	MdkitTableSepAuto           string `json:"mdkitTableSepAuto" i18n:"hint='Editors of a text (mdkit), table: sepAuto.'"`
	MdkitTableSepTab            string `json:"mdkitTableSepTab" i18n:"hint='Editors of a text (mdkit), table: sepTab.'"`
	MdkitTableSepComma          string `json:"mdkitTableSepComma" i18n:"hint='Editors of a text (mdkit), table: sepComma.'"`
	MdkitTableSepSemicolon      string `json:"mdkitTableSepSemicolon" i18n:"hint='Editors of a text (mdkit), table: sepSemicolon.'"`
	MdkitTableSepPipe           string `json:"mdkitTableSepPipe" i18n:"hint='Editors of a text (mdkit), table: sepPipe.'"`
	MdkitTableSepOther          string `json:"mdkitTableSepOther" i18n:"hint='Editors of a text (mdkit), table: sepOther.'"`
	MdkitTableSepOtherChar      string `json:"mdkitTableSepOtherChar" i18n:"hint='Editors of a text (mdkit), table: sepOtherChar.'"`
	MdkitTablePasteHTML         string `json:"mdkitTablePasteHTML" i18n:"hint='Editors of a text (mdkit), table: pasteHTML.'"`
	MdkitTablePasteReplace      string `json:"mdkitTablePasteReplace" i18n:"hint='Editors of a text (mdkit), table: pasteReplace.'"`
	MdkitTablePasteAt           string `json:"mdkitTablePasteAt" i18n:"hint='Editors of a text (mdkit), table: pasteAt.'"`
	MdkitTablePasteFound        string `json:"mdkitTablePasteFound" i18n:"hint='Editors of a text (mdkit), table: pasteFound.'"`
	MdkitTablePasteDo           string `json:"mdkitTablePasteDo" i18n:"hint='Editors of a text (mdkit), table: pasteDo.'"`
	MdkitTableModeSheet         string `json:"mdkitTableModeSheet" i18n:"hint='Editors of a text (mdkit), table: modeSheet.'"`
	MdkitTableModeSplit         string `json:"mdkitTableModeSplit" i18n:"hint='Editors of a text (mdkit), table: modeSplit.'"`
	MdkitTableModePreview       string `json:"mdkitTableModePreview" i18n:"hint='Editors of a text (mdkit), table: modePreview.'"`
	MdkitTableHtmlNote          string `json:"mdkitTableHtmlNote" i18n:"hint='Editors of a text (mdkit), table: htmlNote.'"`
	MdkitTableInsert            string `json:"mdkitTableInsert" i18n:"hint='Editors of a text (mdkit), table: insert.'"`
	MdkitTableUpdate            string `json:"mdkitTableUpdate" i18n:"hint='Editors of a text (mdkit), table: update.'"`
	MdkitTableCancel            string `json:"mdkitTableCancel" i18n:"hint='Editors of a text (mdkit), table: cancel.'"`
	MdkitFootnoteTitle          string `json:"mdkitFootnoteTitle" i18n:"hint='Editors of a text (mdkit), footnote: title.'"`
	MdkitFootnoteAdd            string `json:"mdkitFootnoteAdd" i18n:"hint='Editors of a text (mdkit), footnote: add.'"`
	MdkitFootnoteEmpty          string `json:"mdkitFootnoteEmpty" i18n:"hint='Editors of a text (mdkit), footnote: empty.'"`
	MdkitFootnoteNoNote         string `json:"mdkitFootnoteNoNote" i18n:"hint='Editors of a text (mdkit), footnote: noNote.'"`
	MdkitFootnoteNoRef          string `json:"mdkitFootnoteNoRef" i18n:"hint='Editors of a text (mdkit), footnote: noRef.'"`
	MdkitFootnoteRefs           string `json:"mdkitFootnoteRefs" i18n:"hint='Editors of a text (mdkit), footnote: refs.'"`
	MdkitFootnoteLabel          string `json:"mdkitFootnoteLabel" i18n:"hint='Editors of a text (mdkit), footnote: label.'"`
	MdkitFootnoteText           string `json:"mdkitFootnoteText" i18n:"hint='Editors of a text (mdkit), footnote: text.'"`
	MdkitFootnoteRename         string `json:"mdkitFootnoteRename" i18n:"hint='Editors of a text (mdkit), footnote: rename.'"`
	MdkitFootnoteRemove         string `json:"mdkitFootnoteRemove" i18n:"hint='Editors of a text (mdkit), footnote: remove.'"`
	MdkitFootnoteRemoveAsk      string `json:"mdkitFootnoteRemoveAsk" i18n:"hint='Editors of a text (mdkit), footnote: removeAsk.'"`
	MdkitFootnoteRemoveYes      string `json:"mdkitFootnoteRemoveYes" i18n:"hint='Editors of a text (mdkit), footnote: removeYes.'"`
	MdkitFootnoteInsert         string `json:"mdkitFootnoteInsert" i18n:"hint='Editors of a text (mdkit), footnote: insert.'"`
	MdkitFootnoteUseHere        string `json:"mdkitFootnoteUseHere" i18n:"hint='Editors of a text (mdkit), footnote: useHere.'"`
	MdkitFootnoteHere           string `json:"mdkitFootnoteHere" i18n:"hint='Editors of a text (mdkit), footnote: here.'"`
	MdkitFootnoteSave           string `json:"mdkitFootnoteSave" i18n:"hint='Editors of a text (mdkit), footnote: save.'"`
	MdkitFootnoteChoose         string `json:"mdkitFootnoteChoose" i18n:"hint='Editors of a text (mdkit), footnote: choose.'"`
	MdkitFootnoteTaken          string `json:"mdkitFootnoteTaken" i18n:"hint='Editors of a text (mdkit), footnote: taken.'"`
	MdkitFootnoteModeWrite      string `json:"mdkitFootnoteModeWrite" i18n:"hint='Editors of a text (mdkit), footnote: modeWrite.'"`
	MdkitFootnoteModeSplit      string `json:"mdkitFootnoteModeSplit" i18n:"hint='Editors of a text (mdkit), footnote: modeSplit.'"`
	MdkitFootnoteModePreview    string `json:"mdkitFootnoteModePreview" i18n:"hint='Editors of a text (mdkit), footnote: modePreview.'"`
	MdkitFootnoteDone           string `json:"mdkitFootnoteDone" i18n:"hint='Editors of a text (mdkit), footnote: done.'"`
	MdkitFootnoteCancel         string `json:"mdkitFootnoteCancel" i18n:"hint='Editors of a text (mdkit), footnote: cancel.'"`
	MdkitMarkdownWrite          string `json:"mdkitMarkdownWrite" i18n:"hint='Editors of a text (mdkit), markdown: write.'"`
	MdkitMarkdownPreview        string `json:"mdkitMarkdownPreview" i18n:"hint='Editors of a text (mdkit), markdown: preview.'"`
	MdkitMarkdownHint           string `json:"mdkitMarkdownHint" i18n:"hint='Editors of a text (mdkit), markdown: hint.'"`
	MdkitMarkdownHeading        string `json:"mdkitMarkdownHeading" i18n:"hint='Editors of a text (mdkit), markdown: heading.'"`
	MdkitMarkdownHeadingLevel   string `json:"mdkitMarkdownHeadingLevel" i18n:"hint='Editors of a text (mdkit), markdown: headingLevel.'"`
	MdkitMarkdownParagraph      string `json:"mdkitMarkdownParagraph" i18n:"hint='Editors of a text (mdkit), markdown: paragraph.'"`
	MdkitMarkdownHelp           string `json:"mdkitMarkdownHelp" i18n:"hint='Editors of a text (mdkit), markdown: help.'"`
	MdkitMarkdownFootnote       string `json:"mdkitMarkdownFootnote" i18n:"hint='Editors of a text (mdkit), markdown: footnote.'"`
	MdkitMarkdownInclude        string `json:"mdkitMarkdownInclude" i18n:"hint='Editors of a text (mdkit), markdown: include.'"`
	MdkitMarkdownShortcuts      string `json:"mdkitMarkdownShortcuts" i18n:"hint='Editors of a text (mdkit), markdown: shortcuts.'"`
	MdkitMarkdownGuide          string `json:"mdkitMarkdownGuide" i18n:"hint='Editors of a text (mdkit), markdown: guide.'"`
	MdkitMarkdownClose          string `json:"mdkitMarkdownClose" i18n:"hint='Editors of a text (mdkit), markdown: close.'"`
	MdkitMarkdownHeadingSmaller string `json:"mdkitMarkdownHeadingSmaller" i18n:"hint='Editors of a text (mdkit), markdown: headingSmaller.'"`
	MdkitMarkdownHeadingBigger  string `json:"mdkitMarkdownHeadingBigger" i18n:"hint='Editors of a text (mdkit), markdown: headingBigger.'"`
	MdkitMarkdownHeadingLevels  string `json:"mdkitMarkdownHeadingLevels" i18n:"hint='Editors of a text (mdkit), markdown: headingLevels.'"`
	MdkitMarkdownCleanBlock     string `json:"mdkitMarkdownCleanBlock" i18n:"hint='Editors of a text (mdkit), markdown: cleanBlock.'"`
	MdkitMarkdownTaskList       string `json:"mdkitMarkdownTaskList" i18n:"hint='Editors of a text (mdkit), markdown: taskList.'"`
	MdkitMarkdownExitFullscreen string `json:"mdkitMarkdownExitFullscreen" i18n:"hint='Editors of a text (mdkit), markdown: exitFullscreen.'"`
	MdkitMarkdownTipPictures    string `json:"mdkitMarkdownTipPictures" i18n:"hint='Editors of a text (mdkit), markdown: tipPictures.'"`
	MdkitMarkdownTipFootnote    string `json:"mdkitMarkdownTipFootnote" i18n:"hint='Editors of a text (mdkit), markdown: tipFootnote.'"`
	MdkitMarkdownTipLists       string `json:"mdkitMarkdownTipLists" i18n:"hint='Editors of a text (mdkit), markdown: tipLists.'"`
	MdkitMarkdownTipTables      string `json:"mdkitMarkdownTipTables" i18n:"hint='Editors of a text (mdkit), markdown: tipTables.'"`
	MdkitMarkdownTipFormulas    string `json:"mdkitMarkdownTipFormulas" i18n:"hint='Editors of a text (mdkit), markdown: tipFormulas.'"`
	MdkitMarkdownSideBySide     string `json:"mdkitMarkdownSideBySide" i18n:"hint='Editors of a text (mdkit), markdown: sideBySide.'"`
	MdkitMarkdownPreviewOnly    string `json:"mdkitMarkdownPreviewOnly" i18n:"hint='Editors of a text (mdkit), markdown: previewOnly.'"`
	MdkitMarkdownTable          string `json:"mdkitMarkdownTable" i18n:"hint='Editors of a text (mdkit), markdown: table.'"`
	MdkitMarkdownRule           string `json:"mdkitMarkdownRule" i18n:"hint='Editors of a text (mdkit), markdown: rule.'"`
	MdkitMarkdownFullscreen     string `json:"mdkitMarkdownFullscreen" i18n:"hint='Editors of a text (mdkit), markdown: fullscreen.'"`
	MdkitMarkdownHelpUrl        string `json:"mdkitMarkdownHelpUrl" i18n:"hint='Editors of a text (mdkit), markdown: helpUrl.'"`
	MdkitDataButton             string `json:"mdkitDataButton" i18n:"hint='Editors of a text (mdkit), data: button.'"`
	MdkitDataTitle              string `json:"mdkitDataTitle" i18n:"hint='Editors of a text (mdkit), data: title.'"`
	MdkitDataSearch             string `json:"mdkitDataSearch" i18n:"hint='Editors of a text (mdkit), data: search.'"`
	MdkitDataAll                string `json:"mdkitDataAll" i18n:"hint='Editors of a text (mdkit), data: all.'"`
	MdkitDataSheets             string `json:"mdkitDataSheets" i18n:"hint='Editors of a text (mdkit), data: sheets.'"`
	MdkitDataCharts             string `json:"mdkitDataCharts" i18n:"hint='Editors of a text (mdkit), data: charts.'"`
	MdkitDataSheet              string `json:"mdkitDataSheet" i18n:"hint='Editors of a text (mdkit), data: sheet.'"`
	MdkitDataChart              string `json:"mdkitDataChart" i18n:"hint='Editors of a text (mdkit), data: chart.'"`
	MdkitDataNewSheet           string `json:"mdkitDataNewSheet" i18n:"hint='Editors of a text (mdkit), data: newSheet.'"`
	MdkitDataNewChart           string `json:"mdkitDataNewChart" i18n:"hint='Editors of a text (mdkit), data: newChart.'"`
	MdkitDataOpen               string `json:"mdkitDataOpen" i18n:"hint='Editors of a text (mdkit), data: open.'"`
	MdkitDataNone               string `json:"mdkitDataNone" i18n:"hint='Editors of a text (mdkit), data: none.'"`
	MdkitDataOff                string `json:"mdkitDataOff" i18n:"hint='Editors of a text (mdkit), data: off.'"`
	MdkitDataHint               string `json:"mdkitDataHint" i18n:"hint='Editors of a text (mdkit), data: hint.'"`
	MdkitDataMissing            string `json:"mdkitDataMissing" i18n:"hint='Editors of a text (mdkit), data: missing.'"`
	MdkitDataCancel             string `json:"mdkitDataCancel" i18n:"hint='Editors of a text (mdkit), data: cancel.'"`
	MdkitDataRemove             string `json:"mdkitDataRemove" i18n:"hint='Editors of a text (mdkit), data: remove.'"`
	MdkitDataMake               string `json:"mdkitDataMake" i18n:"hint='Editors of a text (mdkit), data: make.'"`
	MdkitDataScope              string `json:"mdkitDataScope" i18n:"hint='Editors of a text (mdkit), data: scope.'"`
	MdkitDataName               string `json:"mdkitDataName" i18n:"hint='Editors of a text (mdkit), data: name.'"`
	MdkitDataCaption            string `json:"mdkitDataCaption" i18n:"hint='Editors of a text (mdkit), data: caption.'"`
	MdkitDataMakeGo             string `json:"mdkitDataMakeGo" i18n:"hint='Editors of a text (mdkit), data: makeGo.'"`
	MdkitDataMakeHint           string `json:"mdkitDataMakeHint" i18n:"hint='Editors of a text (mdkit), data: makeHint.'"`
	MdkitDataOptions            string `json:"mdkitDataOptions" i18n:"hint='Editors of a text (mdkit), data: options.'"`
	MdkitDataColumns            string `json:"mdkitDataColumns" i18n:"hint='Editors of a text (mdkit), data: columns.'"`
	MdkitDataMaxRows            string `json:"mdkitDataMaxRows" i18n:"hint='Editors of a text (mdkit), data: maxRows.'"`
	MdkitDataSize               string `json:"mdkitDataSize" i18n:"hint='Editors of a text (mdkit), data: size.'"`
	MdkitDataApply              string `json:"mdkitDataApply" i18n:"hint='Editors of a text (mdkit), data: apply.'"`
	MdkitCardButton             string `json:"mdkitCardButton" i18n:"hint='Editors of a text (mdkit), card: button.'"`
	MdkitCardTitle              string `json:"mdkitCardTitle" i18n:"hint='Editors of a text (mdkit), card: title.'"`
	MdkitCardSearch             string `json:"mdkitCardSearch" i18n:"hint='Editors of a text (mdkit), card: search.'"`
	MdkitCardUseAddress         string `json:"mdkitCardUseAddress" i18n:"hint='Editors of a text (mdkit), card: useAddress.'"`
	MdkitCardUnread             string `json:"mdkitCardUnread" i18n:"hint='Editors of a text (mdkit), card: the discreet notice of a page of another site that could not be read (its address follows).'"`
	MdkitCardNone               string `json:"mdkitCardNone" i18n:"hint='Editors of a text (mdkit), card: none.'"`
	MdkitCardHint               string `json:"mdkitCardHint" i18n:"hint='Editors of a text (mdkit), card: hint.'"`
	MdkitCardCancel             string `json:"mdkitCardCancel" i18n:"hint='Editors of a text (mdkit), card: cancel.'"`
	MdkitCardRemove             string `json:"mdkitCardRemove" i18n:"hint='Editors of a text (mdkit), card: remove.'"`
	MdkitCardPages              string `json:"mdkitCardPages" i18n:"hint='Editors of a text (mdkit), card: pages.'"`
	MdkitCardPosts              string `json:"mdkitCardPosts" i18n:"hint='Editors of a text (mdkit), card: posts.'"`
	MdkitLinkTitle              string `json:"mdkitLinkTitle" i18n:"hint='Editors of a text (mdkit), link: title.'"`
	MdkitLinkAddress            string `json:"mdkitLinkAddress" i18n:"hint='Editors of a text (mdkit), link: address.'"`
	MdkitLinkSearch             string `json:"mdkitLinkSearch" i18n:"hint='Editors of a text (mdkit), link: search.'"`
	MdkitFacetChoose            string `json:"mdkitFacetChoose" i18n:"hint='Editors of a text (mdkit), the filters of the search of a link or a card: the button that opens the dialog of a filter.'"`
	MdkitFacetSearch            string `json:"mdkitFacetSearch" i18n:"hint='Editors of a text (mdkit), the dialog of a filter of the search: its search field.'"`
	MdkitFacetClear             string `json:"mdkitFacetClear" i18n:"hint='Editors of a text (mdkit), the dialog of a filter of the search: unchecks all.'"`
	MdkitLinkIcon               string `json:"mdkitLinkIcon" i18n:"hint='Editors of a text (mdkit), link: the icon before its text (mdi-…).'"`
	MdkitSearchResults          string `json:"mdkitSearchResults" i18n:"hint='Editors of a text (mdkit), the search of a link or a card: the title of the card of its results.'"`
	MdkitRecent                 string `json:"mdkitRecent" i18n:"hint='Editors of a text (mdkit), the search of a link or a card: the title of the card of its results when nothing was typed (the latest pages, posts and files).'"`
	MdkitLinkText               string `json:"mdkitLinkText" i18n:"hint='Editors of a text (mdkit), link: the text of the link.'"`
	MdkitLinkTextHint           string `json:"mdkitLinkTextHint" i18n:"hint='Editors of a text (mdkit), link: what the text is when left empty.'"`
	MdkitLinkNewTab             string `json:"mdkitLinkNewTab" i18n:"hint='Editors of a text (mdkit), link: newTab.'"`
	MdkitLinkApply              string `json:"mdkitLinkApply" i18n:"hint='Editors of a text (mdkit), link: apply.'"`
	MdkitLinkRemove             string `json:"mdkitLinkRemove" i18n:"hint='Editors of a text (mdkit), link: remove.'"`
	MdkitLinkCancel             string `json:"mdkitLinkCancel" i18n:"hint='Editors of a text (mdkit), link: cancel.'"`
	MdkitLinkNone               string `json:"mdkitLinkNone" i18n:"hint='Editors of a text (mdkit), link: none.'"`
	MdkitLinkPages              string `json:"mdkitLinkPages" i18n:"hint='Editors of a text (mdkit), link: pages.'"`
	MdkitLinkPosts              string `json:"mdkitLinkPosts" i18n:"hint='Editors of a text (mdkit), link: posts.'"`
	MdkitBlocksFormula          string `json:"mdkitBlocksFormula" i18n:"hint='Editors of a text (mdkit), blocks: formula.'"`
	MdkitBlocksFormulaTitle     string `json:"mdkitBlocksFormulaTitle" i18n:"hint='Editors of a text (mdkit), blocks: formulaTitle.'"`
	MdkitBlocksCitation         string `json:"mdkitBlocksCitation" i18n:"hint='Editors of a text (mdkit), blocks: citation.'"`
	MdkitBlocksCitationTitle    string `json:"mdkitBlocksCitationTitle" i18n:"hint='Editors of a text (mdkit), blocks: citationTitle.'"`
	MdkitBlocksCitationKey      string `json:"mdkitBlocksCitationKey" i18n:"hint='Editors of a text (mdkit), blocks: citationKey.'"`
	MdkitBlocksCitationLocator  string `json:"mdkitBlocksCitationLocator" i18n:"hint='Editors of a text (mdkit), blocks: citationLocator.'"`
	MdkitBlocksCitationPrefix   string `json:"mdkitBlocksCitationPrefix" i18n:"hint='Editors of a text (mdkit), blocks: citationPrefix.'"`
	MdkitBlocksCitationSuffix   string `json:"mdkitBlocksCitationSuffix" i18n:"hint='Editors of a text (mdkit), blocks: citationSuffix.'"`
	MdkitBlocksCitationNone     string `json:"mdkitBlocksCitationNone" i18n:"hint='Editors of a text (mdkit), blocks: citationNone.'"`
	AnnotTitle                  string `json:"annotTitle" i18n:"hint='Editors of a text, annotations: the title of the panel.'"`
	AnnotNote                   string `json:"annotNote" i18n:"hint='Editors of a text, annotations: a note at a point.'"`
	AnnotHighlight              string `json:"annotHighlight" i18n:"hint='Editors of a text, annotations: a highlight of a passage.'"`
	AnnotWrite                  string `json:"annotWrite" i18n:"hint='Editors of a text, annotations: the field of the note.'"`
	AnnotSave                   string `json:"annotSave" i18n:"hint='Editors of a text, annotations: the button that makes it.'"`
	AnnotCancel                 string `json:"annotCancel" i18n:"hint='Editors of a text, annotations: the button that gives up.'"`
	AnnotReply                  string `json:"annotReply" i18n:"hint='Editors of a text, annotations: the conversation of one.'"`
	AnnotResolve                string `json:"annotResolve" i18n:"hint='Editors of a text, annotations: marks one resolved.'"`
	AnnotReopen                 string `json:"annotReopen" i18n:"hint='Editors of a text, annotations: opens one again.'"`
	AnnotDelete                 string `json:"annotDelete" i18n:"hint='Editors of a text, annotations: deletes their own.'"`
	AnnotOpen                   string `json:"annotOpen" i18n:"hint='Editors of a text, annotations: the filter: the open ones.'"`
	AnnotResolved               string `json:"annotResolved" i18n:"hint='Editors of a text, annotations: the filter: the resolved ones.'"`
	AnnotStatusResolved         string `json:"annotStatusResolved" i18n:"hint='Editors of a text, annotations: the state of one resolved.'"`
	AnnotUnderline              string `json:"annotUnderline" i18n:"hint='Editors of a text, annotations: the kind underline.'"`
	AnnotStrike                 string `json:"annotStrike" i18n:"hint='Editors of a text, annotations: the kind strike.'"`
	AnnotInsert                 string `json:"annotInsert" i18n:"hint='Editors of a text, annotations: the kind insert.'"`
	AnnotReplace                string `json:"annotReplace" i18n:"hint='Editors of a text, annotations: the kind replace.'"`
	AnnotSuggestion             string `json:"annotSuggestion" i18n:"hint='Editors of a text, annotations: the text a suggestion suggests.'"`
	AnnotAccept                 string `json:"annotAccept" i18n:"hint='Editors of a text, annotations: applies a suggestion.'"`
	AnnotReject                 string `json:"annotReject" i18n:"hint='Editors of a text, annotations: rejects a suggestion.'"`
	AnnotStatusRejected         string `json:"annotStatusRejected" i18n:"hint='Editors of a text, annotations: the state of one rejected.'"`
	CiteTabReference            string `json:"citeTabReference" i18n:"hint='Editors of a text, citations: the tab of the references.'"`
	CiteSearch                  string `json:"citeSearch" i18n:"hint='Editors of a text, citations: the search of a source.'"`
	CiteOpen                    string `json:"citeOpen" i18n:"hint='Editors of a text, citations: opens the next level of an item.'"`
	CiteInText                  string `json:"citeInText" i18n:"hint='Editors of a text, citations: a citation in the text.'"`
	CiteNothing                 string `json:"citeNothing" i18n:"hint='Editors of a text, citations: no item.'"`
	AnnotFilterState            string `json:"annotFilterState" i18n:"hint='Editors of a text, annotations: the filter of the state.'"`
	AnnotFilterAuthor           string `json:"annotFilterAuthor" i18n:"hint='Editors of a text, annotations: the filter of the author.'"`
	AnnotFilterKind             string `json:"annotFilterKind" i18n:"hint='Editors of a text, annotations: the filter of the kind.'"`
	AnnotFilterPeriod           string `json:"annotFilterPeriod" i18n:"hint='Editors of a text, annotations: the filter of when made.'"`
	AnnotFilterText             string `json:"annotFilterText" i18n:"hint='Editors of a text, annotations: the filter of the text (the note, the passage).'"`
	AnnotFilterReplies          string `json:"annotFilterReplies" i18n:"hint='Editors of a text, annotations: the filter of the replies.'"`
	AnnotFilterPlace            string `json:"annotFilterPlace" i18n:"hint='Editors of a text, annotations: the filter of the place (in the text, loose).'"`
	AnnotFilterMine             string `json:"annotFilterMine" i18n:"hint='Editors of a text, annotations: the filter of the reader own.'"`
	AnnotStatusOpen             string `json:"annotStatusOpen" i18n:"hint='Editors of a text, annotations: the state of one open.'"`
	AnnotWithReplies            string `json:"annotWithReplies" i18n:"hint='Editors of a text, annotations: with replies.'"`
	AnnotWithoutReplies         string `json:"annotWithoutReplies" i18n:"hint='Editors of a text, annotations: without replies.'"`
	AnnotPlaced                 string `json:"annotPlaced" i18n:"hint='Editors of a text, annotations: found in the text.'"`
	AnnotLooseShort             string `json:"annotLooseShort" i18n:"hint='Editors of a text, annotations: not found in the text.'"`
	AnnotMineOnly               string `json:"annotMineOnly" i18n:"hint='Editors of a text, annotations: only the reader own.'"`
	AnnotAll                    string `json:"annotAll" i18n:"hint='Editors of a text, annotations: the filter: all.'"`
	AnnotAllAuthors             string `json:"annotAllAuthors" i18n:"hint='Editors of a text, annotations: the filter: every author.'"`
	AnnotLoose                  string `json:"annotLoose" i18n:"hint='Editors of a text, annotations: the ones not found in the text.'"`
	AnnotNone                   string `json:"annotNone" i18n:"hint='Editors of a text, annotations: none.'"`
	AnnotHint                   string `json:"annotHint" i18n:"hint='Editors of a text, annotations: how to annotate.'"`
	AnnotReplies                string `json:"annotReplies" i18n:"hint='Editors of a text, annotations: how many answers.'"`
	MdkitBlocksLatex            string `json:"mdkitBlocksLatex" i18n:"hint='Editors of a text (mdkit), blocks: latex.'"`
	MdkitBlocksInline           string `json:"mdkitBlocksInline" i18n:"hint='Editors of a text (mdkit), blocks: inline.'"`
	MdkitBlocksBlock            string `json:"mdkitBlocksBlock" i18n:"hint='Editors of a text (mdkit), blocks: block.'"`
	MdkitBlocksPreview          string `json:"mdkitBlocksPreview" i18n:"hint='Editors of a text (mdkit), blocks: preview.'"`
	MdkitBlocksDiagram          string `json:"mdkitBlocksDiagram" i18n:"hint='Editors of a text (mdkit), blocks: diagram.'"`
	MdkitBlocksDiagramTitle     string `json:"mdkitBlocksDiagramTitle" i18n:"hint='Editors of a text (mdkit), blocks: diagramTitle.'"`
	MdkitBlocksSource           string `json:"mdkitBlocksSource" i18n:"hint='Editors of a text (mdkit), blocks: source.'"`
	MdkitBlocksDetails          string `json:"mdkitBlocksDetails" i18n:"hint='Editors of a text (mdkit), blocks: details.'"`
	MdkitBlocksInsert           string `json:"mdkitBlocksInsert" i18n:"hint='Editors of a text (mdkit), blocks: insert.'"`
	MdkitBlocksUpdate           string `json:"mdkitBlocksUpdate" i18n:"hint='Editors of a text (mdkit), blocks: update.'"`
	MdkitBlocksRemove           string `json:"mdkitBlocksRemove" i18n:"hint='Editors of a text (mdkit), blocks: remove.'"`
	MdkitBlocksCancel           string `json:"mdkitBlocksCancel" i18n:"hint='Editors of a text (mdkit), blocks: cancel.'"`
	MdkitBlocksInvalid          string `json:"mdkitBlocksInvalid" i18n:"hint='Editors of a text (mdkit), blocks: invalid.'"`
	MdkitBlocksGuide            string `json:"mdkitBlocksGuide" i18n:"hint='Editors of a text (mdkit), blocks: guide.'"`
	MdkitBlocksEditorGuide      string `json:"mdkitBlocksEditorGuide" i18n:"hint='Editors of a text (mdkit), blocks: editorGuide.'"`
	MdkitHelpTitle              string `json:"mdkitHelpTitle" i18n:"hint='Editors of a text (mdkit), help dialog: title.'"`
	MdkitHelpOpen               string `json:"mdkitHelpOpen" i18n:"hint='Editors of a text (mdkit), help dialog: open.'"`
	MdkitHelpClose              string `json:"mdkitHelpClose" i18n:"hint='Editors of a text (mdkit), help dialog: close.'"`
	MdkitHelpFailed             string `json:"mdkitHelpFailed" i18n:"hint='Editors of a text (mdkit), help dialog: failed.'"`
	MdkitHelpBack               string `json:"mdkitHelpBack" i18n:"hint='Editors of a text (mdkit), help dialog: back.'"`
	MdkitWidgetsButtons         string `json:"mdkitWidgetsButtons" i18n:"hint='Editors of a text (mdkit), buttons and tabs: buttons.'"`
	MdkitWidgetsTabs            string `json:"mdkitWidgetsTabs" i18n:"hint='Editors of a text (mdkit), buttons and tabs: tabs.'"`
	MdkitWidgetsAlign           string `json:"mdkitWidgetsAlign" i18n:"hint='Editors of a text (mdkit), buttons and tabs: align.'"`
	MdkitWidgetsStart           string `json:"mdkitWidgetsStart" i18n:"hint='Editors of a text (mdkit), buttons and tabs: start.'"`
	MdkitWidgetsCenter          string `json:"mdkitWidgetsCenter" i18n:"hint='Editors of a text (mdkit), buttons and tabs: center.'"`
	MdkitWidgetsEnd             string `json:"mdkitWidgetsEnd" i18n:"hint='Editors of a text (mdkit), buttons and tabs: end.'"`
	MdkitWidgetsStretch         string `json:"mdkitWidgetsStretch" i18n:"hint='Editors of a text (mdkit), buttons and tabs: stretch.'"`
	MdkitWidgetsAdd             string `json:"mdkitWidgetsAdd" i18n:"hint='Editors of a text (mdkit), buttons and tabs: add.'"`
	MdkitWidgetsAddTab          string `json:"mdkitWidgetsAddTab" i18n:"hint='Editors of a text (mdkit), buttons and tabs: addTab.'"`
	MdkitWidgetsLink            string `json:"mdkitWidgetsLink" i18n:"hint='Editors of a text (mdkit), buttons and tabs: link.'"`
	MdkitWidgetsChoose          string `json:"mdkitWidgetsChoose" i18n:"hint='Editors of a text (mdkit), buttons and tabs: choose.'"`
	MdkitWidgetsTitle           string `json:"mdkitWidgetsTitle" i18n:"hint='Editors of a text (mdkit), buttons and tabs: title.'"`
	MdkitWidgetsTitleHint       string `json:"mdkitWidgetsTitleHint" i18n:"hint='Editors of a text (mdkit), buttons and tabs: titleHint.'"`
	MdkitWidgetsDescription     string `json:"mdkitWidgetsDescription" i18n:"hint='Editors of a text (mdkit), buttons and tabs: description.'"`
	MdkitWidgetsColor           string `json:"mdkitWidgetsColor" i18n:"hint='Editors of a text (mdkit), buttons and tabs: color.'"`
	MdkitWidgetsIconLeft        string `json:"mdkitWidgetsIconLeft" i18n:"hint='Editors of a text (mdkit), buttons and tabs: iconLeft.'"`
	MdkitWidgetsIconRight       string `json:"mdkitWidgetsIconRight" i18n:"hint='Editors of a text (mdkit), buttons and tabs: iconRight.'"`
	MdkitWidgetsIcons           string `json:"mdkitWidgetsIcons" i18n:"hint='Editors of a text (mdkit), buttons and tabs: icons.'"`
	MdkitWidgetsUp              string `json:"mdkitWidgetsUp" i18n:"hint='Editors of a text (mdkit), buttons and tabs: up.'"`
	MdkitWidgetsDown            string `json:"mdkitWidgetsDown" i18n:"hint='Editors of a text (mdkit), buttons and tabs: down.'"`
	MdkitWidgetsLeft            string `json:"mdkitWidgetsLeft" i18n:"hint='Editors of a text (mdkit), buttons and tabs: left.'"`
	MdkitWidgetsRight           string `json:"mdkitWidgetsRight" i18n:"hint='Editors of a text (mdkit), buttons and tabs: right.'"`
	MdkitWidgetsRemove          string `json:"mdkitWidgetsRemove" i18n:"hint='Editors of a text (mdkit), buttons and tabs: remove.'"`
	MdkitWidgetsRemoveAll       string `json:"mdkitWidgetsRemoveAll" i18n:"hint='Editors of a text (mdkit), buttons and tabs: removeAll.'"`
	MdkitWidgetsCancel          string `json:"mdkitWidgetsCancel" i18n:"hint='Editors of a text (mdkit), buttons and tabs: cancel.'"`
	MdkitWidgetsInsert          string `json:"mdkitWidgetsInsert" i18n:"hint='Editors of a text (mdkit), buttons and tabs: insert.'"`
	MdkitWidgetsUpdate          string `json:"mdkitWidgetsUpdate" i18n:"hint='Editors of a text (mdkit), buttons and tabs: update.'"`
	MdkitWidgetsPreview         string `json:"mdkitWidgetsPreview" i18n:"hint='Editors of a text (mdkit), buttons and tabs: preview.'"`
	MdkitWidgetsOpen            string `json:"mdkitWidgetsOpen" i18n:"hint='Editors of a text (mdkit), buttons: opens the address of a button of the preview in a new tab.'"`
	MdkitWidgetsGroup           string `json:"mdkitWidgetsGroup" i18n:"hint='Editors of a text (mdkit), buttons: shown as one group of buttons, joined, not apart.'"`
	MdkitWidgetsNewTab          string `json:"mdkitWidgetsNewTab" i18n:"hint='Editors of a text (mdkit), buttons and tabs: newTab.'"`
	MdkitWidgetsTab             string `json:"mdkitWidgetsTab" i18n:"hint='Editors of a text (mdkit), buttons and tabs: tab.'"`
	MdkitWidgetsContent         string `json:"mdkitWidgetsContent" i18n:"hint='Editors of a text (mdkit), buttons and tabs: content.'"`
	MdkitWidgetsNoLink          string `json:"mdkitWidgetsNoLink" i18n:"hint='Editors of a text (mdkit), buttons and tabs: noLink.'"`
	MdkitWidgetsDefault         string `json:"mdkitWidgetsDefault" i18n:"hint='Editors of a text (mdkit), buttons and tabs: default.'"`
	MdkitWidgetsPrimary         string `json:"mdkitWidgetsPrimary" i18n:"hint='Editors of a text (mdkit), buttons and tabs: primary.'"`
	MdkitWidgetsSecondary       string `json:"mdkitWidgetsSecondary" i18n:"hint='Editors of a text (mdkit), buttons and tabs: secondary.'"`
	MdkitWidgetsSuccess         string `json:"mdkitWidgetsSuccess" i18n:"hint='Editors of a text (mdkit), buttons and tabs: success.'"`
	MdkitWidgetsInfo            string `json:"mdkitWidgetsInfo" i18n:"hint='Editors of a text (mdkit), buttons and tabs: info.'"`
	MdkitWidgetsWarning         string `json:"mdkitWidgetsWarning" i18n:"hint='Editors of a text (mdkit), buttons and tabs: warning.'"`
	MdkitWidgetsError           string `json:"mdkitWidgetsError" i18n:"hint='Editors of a text (mdkit), buttons and tabs: error.'"`
}

var Messages_en_US = &Messages{
	ModuleDescription:           "The words of the components of the admin (vuetifyx): buttons, the filter of the lists, the pickers, the code editors, the diff.",
	Back:                        "Back",
	Save:                        "Save",
	Apply:                       "Apply",
	Cancel:                      "Cancel",
	Ok:                          "OK",
	Close:                       "Close",
	Clear:                       "Clear",
	Undo:                        "Undo",
	Redo:                        "Redo",
	Move:                        "Move",
	ChangeOrder:                 "Change order",
	Select:                      "Select",
	Home:                        "Home",
	Preview:                     "Preview",
	Help:                        "Help",
	Expand:                      "Expand",
	Collapse:                    "Collapse",
	Settings:                    "Settings",
	Columns:                     "Columns",
	ThemeLight:                  "Light",
	IconChoose:                  "Choose an icon",
	IconSearch:                  "Search by name (e.g. home, arrow left)",
	IconUse:                     "Use {name}",
	IconCount:                   "{total} icons",
	IconNone:                    "No icon found",
	ThemeDark:                   "Dark",
	Year:                        "Year",
	Month:                       "Month",
	PreviousMonth:               "Previous month",
	NextMonth:                   "Next month",
	PreviousYear:                "Previous year",
	NextYear:                    "Next year",
	FilterClearAll:              "Clear Filters",
	FilterAdd:                   "Add Filters",
	FilterBy:                    "Filter by {filter}",
	FilterTo:                    "to",
	FilterNumberEquals:          "is equal to",
	FilterNumberBetween:         "between",
	FilterNumberGreaterThan:     "is greater than",
	FilterNumberLessThan:        "is less than",
	FilterNumberAnd:             "and",
	FilterStringEquals:          "is equal to",
	FilterStringContains:        "contains",
	FilterIn:                    "in",
	FilterNotIn:                 "not in",
	FilterSearch:                "Search",
	Copy:                        "Copy",
	Copied:                      "Copied!",
	CopyError:                   "Press Ctrl+C to copy",
	Paste:                       "Paste",
	CopyOrPasteContent:          "Copy or paste content",
	CopyContent:                 "Copy the content to the clipboard",
	PasteContent:                "Paste the content of the clipboard",
	CopiedToClipboard:           "Copied to the clipboard",
	PastedFromClipboard:         "Pasted from the clipboard",
	InvalidContent:              "This is not a valid content",
	PastedIsEmpty:               "Nothing to paste",
	Tools:                       "Tools",
	PleaseEnterTheCode:          "Please enter the code",
	Script:                      "Script",
	ScriptResult:                "Script Result",
	ShowDetail:                  "Show detail",
	InsertTextBlockBefore:       "Insert text block before",
	InsertTextBlockAfter:        "Insert text block after",
	PreFormattedText:            "Pre formatted text",
	SourceCodeHtml:              "Code (HTML)",
	SelectImage:                 "Select Image",
	ImageAlt:                    "Alternative text",
	ImageEdit:                   "Edit image",
	ImageDrop:                   "Drop, paste or click to choose an image",
	MediaStoreSearch:            "Search",
	MediaStoreEmpty:             "No image",
	MediaStoreMore:              "More",
	LockAspectRatio:             "Lock original aspect ratio",
	HeaderPlaceholder:           "Enter a header",
	TakePicture:                 "Take picture",
	FlipCamera:                  "Flip camera",
	LoadCameras:                 "Load cameras",
	CameraDenied:                "Permission to use the camera was denied: allow it in the browser.",
	CameraNotFound:              "No camera found.",
	CameraError:                 "The camera could not be opened: {error}",
	CameraControls:              "Camera controls",
	CameraReset:                 "Reset",
	CameraNoControls:            "This camera offers no controls.",
	CameraAuto:                  "Automatic",
	CameraExposure:              "Exposure",
	CameraExposureCompensation:  "Exposure compensation",
	CameraExposureTime:          "Exposure time",
	CameraIso:                   "ISO",
	CameraWhiteBalance:          "White balance",
	CameraColorTemperature:      "Color temperature",
	CameraFocus:                 "Focus",
	CameraFocusDistance:         "Focus distance",
	CameraImage:                 "Image",
	CameraBrightness:            "Brightness",
	CameraContrast:              "Contrast",
	CameraSaturation:            "Saturation",
	CameraSharpness:             "Sharpness",
	CameraPosition:              "Zoom and position",
	CameraZoom:                  "Zoom",
	CameraPan:                   "Pan",
	CameraTilt:                  "Tilt",
	CameraLight:                 "Light",
	CameraTorch:                 "Torch",
	LightboxOpen:                "Open in a new tab",
	LightboxClose:               "Close",
	LightboxPrev:                "Previous",
	LightboxNext:                "Next",
	LightboxDownload:            "Download",
	LightboxShowDescription:     "Show the description",
	LightboxHideDescription:     "Hide the description",
	MapLoadError:                "The map could not be loaded.",
	MapsLoadError:               "Could not load Google Maps.",
	MapsNoKey:                   "Set the Google Maps API Key in SEOConfig.",
	SeoName:                     "Name",
	SeoValue:                    "Value",
	SeoAdd:                      "Add",
	SeoText:                     "Text",
	SeoOneLine:                  "One line",
	SeoMultiline:                "Multiple lines",
	SeoMap:                      "Map",
	SeoPickPlaces:               "Select places on the map",
	SeoZipcodesTitle:            "Select ZIP codes on the map",
	SeoDescription:              "Description",
	SeoNone:                     "No variables.",
	SeoSearchPlace:              "Search a place…",
	SeoPlaces:                   "Selected places (click a marker to remove it):",
	SeoNoPlaces:                 "No places.",
	MapsTest:                    "Test",
	MapsTestTitle:               "Test of the Google Maps key",
	MapsTestNoKey:               "Type the key first.",
	MapsTestMaps:                "Maps JavaScript API",
	MapsTestPlaces:              "Places API (New) (search of places)",
	MapsTestGeocoding:           "Geocoding API (addresses)",
	MapsTestWaiting:             "Testing…",
	MapsTestOk:                  "Working",
	MapsTestFailed:              "Failed",
	MapsTestTryIt:               "Search an address: it shows on the map.",
	MapsTestReload:              "The page already loaded Google Maps with another key: save the settings and reload the page to test this one.",
	MapsTestRejected:            "Google refused the key: {code}.",
	MapsErrRefererNotAllowed:    "The key does not allow this site: add its address to the website restrictions of the key.",
	MapsErrApiNotActivated:      "The Maps JavaScript API is not enabled in the project of the key.",
	MapsErrInvalidKey:           "The key is not valid.",
	MapsErrBillingNotEnabled:    "The project of the key has no billing account: enable billing in the Google Cloud console.",
	MapsErrExpiredKey:           "The key expired.",
	MapsErrZeroResults:          "Google found nothing for the search.",
	MapsErrRequestDenied:        "The API is not enabled in the project of the key, or the key does not allow it.",
	MapsErrOverQueryLimit:       "The quota of the key is over.",
	Format:                      "Format",
	Structure:                   "Structure",
	Doc:                         "Documentation",
	Refresh:                     "Refresh",
	NoStructure:                 "No declarations.",
	NoDoc:                       "No documentation.",
	NotFormatted:                "The code could not be formatted: fix what is wrong in it.",
	Compare:                     "Compare with the initial value",
	Edit:                        "Back to the editor",
	PrevChange:                  "Previous change",
	NextChange:                  "Next change",
	Revert:                      "Revert",
	DiffFiles:                   "Files",
	DiffOld:                     "Old",
	DiffCurrent:                 "Current",
	DiffBinary:                  "A binary file: it is not compared.",
	DiffNoChanges:               "No changes.",
	DiffRenamedTo:               "Renamed to",
	DiffUnchanged:               "Its content did not change.",
	Loading:                     "Loading…",
	DiffLoadError:               "The diff could not be loaded.",
	Saving:                      "Saving…",
	Saved:                       "Saved",
	Unsaved:                     "Not saved",
	DiffRevert:                  "Revert: the old part into the current",
	DiffPrev:                    "Previous change (Shift+F7)",
	DiffNext:                    "Next change (F7)",
	DiffToOld:                   "Into the left side",
	DiffEmptySide:               "Empty in this version",
	DiffRestore:                 "Restore",
	DiffTakeOld:                 "All of the left side into the right one",
	DiffPart:                    "Include this change",
	DiffFile:                    "Include",
	DiffAll:                     "All",
	DiffKept:                    "Not included",
	DiffOpenFile:                "Open in its own tab",
	DiffToggleFolder:            "Open or close the folder",
	DiffTree:                    "Tree",
	DiffConfig:                  "Compare the settings",
	DiffConfigProps:             "Properties",
	DiffCells:                   "Cells",
	DiffRow:                     "Row",
	DiffReference:               "Reference",
	DiffLayout:                  "Position",
	DiffWidths:                  "Column widths",
	DiffMerged:                  "Merged cells",
	DiffAddress:                 "Address",
	DiffWidth:                   "Width",
	DiffHeight:                  "Height",
	DiffVideo:                   "Video",
	DiffEmbed:                   "Embedded page",
	MdkitRichBold:               "Bold",
	MdkitRichItalic:             "Italic",
	MdkitRichStrike:             "Strikethrough",
	MdkitRichHeading:            "Heading",
	MdkitRichSubheading:         "Subheading",
	MdkitRichBullets:            "List",
	MdkitRichNumbers:            "Numbered list",
	MdkitRichQuote:              "Quote",
	MdkitRichCode:               "Code",
	MdkitRichLink:               "Link",
	MdkitRichLinkPrompt:         "Address of the link (empty: none)",
	MdkitRichLinkSet:            "OK",
	MdkitRichCancel:             "Cancel",
	MdkitRichImage:              "Picture",
	MdkitRichUndo:               "Undo",
	MdkitRichRedo:               "Redo",
	MdkitRichNotImage:           "Only pictures (PNG, JPEG, GIF, WebP).",
	MdkitRichUploadError:        "The picture could not be sent.",
	MdkitRichPlaceholder:        "Describe it. Paste or drop pictures here.",
	MdkitRichPlaceholderText:    "Describe it.",
	MdkitRichFootnote:           "Footnote",
	MdkitRichSizeSmall:          "Small",
	MdkitRichSizeMedium:         "Medium",
	MdkitRichSizeLarge:          "Large",
	MdkitRichSizeOriginal:       "Original",
	MdkitTableTitle:             "Table",
	MdkitTableRowAbove:          "Row above",
	MdkitTableRowBelow:          "Row below",
	MdkitTableRowRemove:         "Remove rows",
	MdkitTableColLeft:           "Column to the left",
	MdkitTableColRight:          "Column to the right",
	MdkitTableColRemove:         "Remove columns",
	MdkitTableMerge:             "Merge cells",
	MdkitTableUnmerge:           "Unmerge cells",
	MdkitTableAlignLeft:         "Align left",
	MdkitTableAlignCenter:       "Center",
	MdkitTableAlignRight:        "Align right",
	MdkitTableHeader:            "Header row",
	MdkitTableFootnote:          "Footnote",
	MdkitTablePreview:           "Preview",
	MdkitTableResize:            "Drag to size the column; a double click: automatic",
	MdkitTableWidthFixed:        "Widths in pixels",
	MdkitTableWidthPercent:      "Widths in parts of the table",
	MdkitTableWidthAuto:         "Automatic widths",
	MdkitTableFluid:             "Fluid table (as wide as the text)",
	MdkitTablePositionLeft:      "Table on the left",
	MdkitTablePositionCenter:    "Table in the center",
	MdkitTablePositionRight:     "Table on the right",
	MdkitTableValignTop:         "Content at the top",
	MdkitTableValignMiddle:      "Content in the middle",
	MdkitTableValignBottom:      "Content at the bottom",
	MdkitTableCellPlace:         "Place the content of the cells",
	MdkitTableExpand:            "Expand to the whole screen",
	MdkitTableShrink:            "Back to the dialog",
	MdkitTablePaste:             "Paste CSV, Excel or HTML",
	MdkitTablePasteTitle:        "Paste a table",
	MdkitTablePasteHint:         "Paste here (Ctrl+V) the cells copied from a spreadsheet (Excel, LibreOffice) or a page, or a CSV text; or open a CSV file.",
	MdkitTablePastePlaceholder:  "Ctrl+V",
	MdkitTablePasteFile:         "Open a CSV file",
	MdkitTableSeparator:         "Column separator",
	MdkitTableSepAuto:           "Automatic",
	MdkitTableSepTab:            "Tab",
	MdkitTableSepComma:          "Comma ,",
	MdkitTableSepSemicolon:      "Semicolon ;",
	MdkitTableSepPipe:           "Vertical bar |",
	MdkitTableSepOther:          "Other",
	MdkitTableSepOtherChar:      "Separator",
	MdkitTablePasteHTML:         "A table of HTML: its cells as they are (no separator).",
	MdkitTablePasteReplace:      "Replace the table",
	MdkitTablePasteAt:           "From the chosen cell",
	MdkitTablePasteFound:        "{rows} × {cols} cells",
	MdkitTablePasteDo:           "Paste",
	MdkitTableModeSheet:         "Sheet",
	MdkitTableModeSplit:         "Side by side",
	MdkitTableModePreview:       "Preview only",
	MdkitTableHtmlNote:          "With merged cells, or no header row, the table is written as HTML.",
	MdkitTableInsert:            "Insert",
	MdkitTableUpdate:            "Update",
	MdkitTableCancel:            "Cancel",
	MdkitFootnoteTitle:          "Footnotes",
	MdkitFootnoteAdd:            "New note",
	MdkitFootnoteEmpty:          "No footnotes yet.",
	MdkitFootnoteNoNote:         "No note",
	MdkitFootnoteNoRef:          "No reference",
	MdkitFootnoteRefs:           "References",
	MdkitFootnoteLabel:          "Label",
	MdkitFootnoteText:           "The note",
	MdkitFootnoteRename:         "Rename",
	MdkitFootnoteRemove:         "Delete",
	MdkitFootnoteRemoveAsk:      "Delete this note and its references?",
	MdkitFootnoteRemoveYes:      "Delete",
	MdkitFootnoteInsert:         "Insert the reference",
	MdkitFootnoteUseHere:        "Use it in this reference",
	MdkitFootnoteHere:           "This reference",
	MdkitFootnoteSave:           "Keep the note",
	MdkitFootnoteChoose:         "Choose a note, or make a new one.",
	MdkitFootnoteTaken:          "This label is taken.",
	MdkitFootnoteModeWrite:      "Write",
	MdkitFootnoteModeSplit:      "Side by side",
	MdkitFootnoteModePreview:    "Preview only",
	MdkitFootnoteDone:           "Done",
	MdkitFootnoteCancel:         "Cancel",
	MdkitMarkdownWrite:          "Write",
	MdkitMarkdownPreview:        "Preview",
	MdkitMarkdownHint:           "Markdown: **bold**, _italic_, lists, links, `code`.",
	MdkitMarkdownHeading:        "Heading",
	MdkitMarkdownHeadingLevel:   "Heading {n}",
	MdkitMarkdownParagraph:      "Normal text",
	MdkitMarkdownHelp:           "Markdown help",
	MdkitMarkdownFootnote:       "Footnote",
	MdkitMarkdownInclude:        "Include Markdown files",
	MdkitMarkdownShortcuts:      "Keyboard shortcuts",
	MdkitMarkdownGuide:          "Markdown guide",
	MdkitMarkdownClose:          "Close",
	MdkitMarkdownHeadingSmaller: "Smaller heading",
	MdkitMarkdownHeadingBigger:  "Bigger heading",
	MdkitMarkdownHeadingLevels:  "Heading 1 … 6",
	MdkitMarkdownCleanBlock:     "Clear the block",
	MdkitMarkdownTaskList:       "Task list",
	MdkitMarkdownExitFullscreen: "Leave full screen",
	MdkitMarkdownTipPictures:    "Paste or drop pictures to put them in the text.",
	MdkitMarkdownTipFootnote:    "Ctrl+click (⌘+click on a Mac) on a reference [^…] opens its note.",
	MdkitMarkdownTipLists:       "In a list, Enter goes on with it; Tab and Shift+Tab indent it.",
	MdkitMarkdownTipTables:      "A table under the cursor (or selected) opens in the table builder.",
	MdkitMarkdownTipFormulas:    "Ctrl+click (⌘+click on a Mac) on a formula or a diagram, or its button with the cursor in it, opens its panel.",
	MdkitMarkdownSideBySide:     "Side by side",
	MdkitMarkdownPreviewOnly:    "Preview only",
	MdkitMarkdownTable:          "Table",
	MdkitMarkdownRule:           "Horizontal line",
	MdkitMarkdownFullscreen:     "Full screen",
	MdkitMarkdownHelpUrl:        "https://docs.github.com/en/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github/basic-writing-and-formatting-syntax",
	MdkitDataButton:             "Data",
	MdkitDataTitle:              "Data: Sheets and charts",
	MdkitDataSearch:             "Search the Sheets and the charts",
	MdkitDataAll:                "All",
	MdkitDataSheets:             "Sheets",
	MdkitDataCharts:             "Charts",
	MdkitDataSheet:              "Sheet",
	MdkitDataChart:              "Chart",
	MdkitDataNewSheet:           "New Sheet",
	MdkitDataNewChart:           "New chart",
	MdkitDataOpen:               "Open",
	MdkitDataNone:               "Nothing found.",
	MdkitDataOff:                "This page has no data.",
	MdkitDataHint:               "In the editor, a card; where the text is read, the Sheet or the chart drawn.",
	MdkitDataMissing:            "Not found",
	MdkitDataCancel:             "Cancel",
	MdkitDataRemove:             "Remove the reference",
	MdkitDataMake:               "Make the table a Sheet",
	MdkitDataScope:              "Where",
	MdkitDataName:               "Name",
	MdkitDataCaption:            "Title",
	MdkitDataMakeGo:             "Make",
	MdkitDataMakeHint:           "The table leaves the text: its reference in its place, its Sheet reused anywhere.",
	MdkitDataOptions:            "Options",
	MdkitDataColumns:            "Columns",
	MdkitDataMaxRows:            "Rows",
	MdkitDataSize:               "Size",
	MdkitDataApply:              "Apply",
	MdkitCardButton:             "Link card",
	MdkitCardTitle:              "Link card",
	MdkitCardSearch:             "Search, or type an address (/…, https://…)",
	MdkitCardUseAddress:         "Use the address",
	MdkitCardUnread:             "The page could not be read: the card shows its address.",
	MdkitCardNone:               "Nothing found.",
	MdkitCardHint:               "The card shows the title, the cover and the summary, in the language of the page.",
	MdkitCardCancel:             "Cancel",
	MdkitCardRemove:             "Remove the card",
	MdkitCardPages:              "Pages of the site",
	MdkitCardPosts:              "Posts of the site",
	MdkitLinkTitle:              "Link",
	MdkitLinkAddress:            "Address",
	MdkitLinkSearch:             "Search a page or a record",
	MdkitFacetChoose:            "Choose",
	MdkitFacetSearch:            "Search",
	MdkitFacetClear:             "Clear",
	MdkitLinkIcon:               "Icon",
	MdkitSearchResults:          "Search results",
	MdkitRecent:                 "Recent",
	MdkitLinkText:               "Link text",
	MdkitLinkTextHint:           "Empty: the title of the page or post",
	MdkitLinkNewTab:             "Open in a new tab",
	MdkitLinkApply:              "Apply",
	MdkitLinkRemove:             "Remove the link",
	MdkitLinkCancel:             "Cancel",
	MdkitLinkNone:               "Nothing found.",
	MdkitLinkPages:              "Pages of the site",
	MdkitLinkPosts:              "Posts of the site",
	MdkitBlocksFormula:          "Formula",
	MdkitBlocksFormulaTitle:     "Formula (LaTeX)",
	MdkitBlocksCitation:         "Citation",
	MdkitBlocksCitationTitle:    "Cite a reference",
	MdkitBlocksCitationKey:      "Reference",
	MdkitBlocksCitationLocator:  "Locator (p. 23, cap. 2)",
	MdkitBlocksCitationPrefix:   "Before (see)",
	MdkitBlocksCitationSuffix:   "After (emphasis added)",
	MdkitBlocksCitationNone:     "No reference to cite: register them first.",
	AnnotTitle:                  "Annotations",
	AnnotNote:                   "Note",
	AnnotHighlight:              "Highlight",
	AnnotWrite:                  "Write the annotation",
	AnnotSave:                   "Annotate",
	AnnotCancel:                 "Cancel",
	AnnotReply:                  "Reply",
	AnnotResolve:                "Resolve",
	AnnotReopen:                 "Reopen",
	AnnotDelete:                 "Delete",
	AnnotOpen:                   "Open",
	AnnotResolved:               "Resolved",
	AnnotStatusResolved:         "Resolved",
	AnnotUnderline:              "Underline",
	AnnotStrike:                 "Strike (delete)",
	AnnotInsert:                 "Insertion",
	AnnotReplace:                "Replacement",
	AnnotSuggestion:             "Suggested text",
	AnnotAccept:                 "Accept",
	AnnotReject:                 "Reject",
	AnnotStatusRejected:         "Rejected",
	CiteTabReference:            "Reference",
	CiteSearch:                  "Search",
	CiteOpen:                    "Open",
	CiteInText:                  "In the text (no brackets, no page)",
	CiteNothing:                 "Nothing found.",
	AnnotFilterState:            "State",
	AnnotFilterAuthor:           "Author",
	AnnotFilterKind:             "Kind",
	AnnotFilterPeriod:           "Period",
	AnnotFilterText:             "Text",
	AnnotFilterReplies:          "Replies",
	AnnotFilterPlace:            "Place",
	AnnotFilterMine:             "Mine",
	AnnotStatusOpen:             "Open",
	AnnotWithReplies:            "With replies",
	AnnotWithoutReplies:         "Without replies",
	AnnotPlaced:                 "In the text",
	AnnotLooseShort:             "Loose",
	AnnotMineOnly:               "Only mine",
	AnnotAll:                    "All",
	AnnotAllAuthors:             "All authors",
	AnnotLoose:                  "Loose (the text changed)",
	AnnotNone:                   "No annotation.",
	AnnotHint:                   "Select a passage to highlight it, or click a point for a note.",
	AnnotReplies:                "replies",
	MdkitBlocksLatex:            "LaTeX",
	MdkitBlocksInline:           "In the line",
	MdkitBlocksBlock:            "On a line of its own",
	MdkitBlocksPreview:          "Preview",
	MdkitBlocksDiagram:          "Diagram",
	MdkitBlocksDiagramTitle:     "Diagram (Mermaid)",
	MdkitBlocksSource:           "Source (Mermaid)",
	MdkitBlocksDetails:          "Section that folds",
	MdkitBlocksInsert:           "Insert",
	MdkitBlocksUpdate:           "Update",
	MdkitBlocksRemove:           "Remove",
	MdkitBlocksCancel:           "Cancel",
	MdkitBlocksInvalid:          "It does not draw: check the source.",
	MdkitBlocksGuide:            "Guide",
	MdkitBlocksEditorGuide:      "Guide of the editor",
	MdkitHelpTitle:              "Guide",
	MdkitHelpOpen:               "Open in a new tab",
	MdkitHelpClose:              "Close",
	MdkitHelpFailed:             "The guide could not be loaded.",
	MdkitHelpBack:               "Back",
	MdkitWidgetsButtons:         "Buttons",
	MdkitWidgetsTabs:            "Tabs",
	MdkitWidgetsAlign:           "Alignment",
	MdkitWidgetsStart:           "Left",
	MdkitWidgetsCenter:          "Center",
	MdkitWidgetsEnd:             "Right",
	MdkitWidgetsStretch:         "Fill the line",
	MdkitWidgetsAdd:             "Add",
	MdkitWidgetsAddTab:          "Add a tab",
	MdkitWidgetsLink:            "Link",
	MdkitWidgetsChoose:          "Choose…",
	MdkitWidgetsTitle:           "Title",
	MdkitWidgetsTitleHint:       "Empty: the title of the page",
	MdkitWidgetsDescription:     "Description (tooltip)",
	MdkitWidgetsColor:           "Color",
	MdkitWidgetsIconLeft:        "Icon on the left",
	MdkitWidgetsIconRight:       "Icon on the right",
	MdkitWidgetsIcons:           "The icons",
	MdkitWidgetsUp:              "Up",
	MdkitWidgetsDown:            "Down",
	MdkitWidgetsLeft:            "To the left",
	MdkitWidgetsRight:           "To the right",
	MdkitWidgetsRemove:          "Remove",
	MdkitWidgetsRemoveAll:       "Remove",
	MdkitWidgetsCancel:          "Cancel",
	MdkitWidgetsInsert:          "Insert",
	MdkitWidgetsUpdate:          "Update",
	MdkitWidgetsPreview:         "Preview",
	MdkitWidgetsOpen:            "Open in a new tab",
	MdkitWidgetsGroup:           "Button group",
	MdkitWidgetsNewTab:          "In a new tab",
	MdkitWidgetsTab:             "Tab",
	MdkitWidgetsContent:         "Content",
	MdkitWidgetsNoLink:          "No link chosen",
	MdkitWidgetsDefault:         "Default",
	MdkitWidgetsPrimary:         "Primary",
	MdkitWidgetsSecondary:       "Secondary",
	MdkitWidgetsSuccess:         "Success",
	MdkitWidgetsInfo:            "Information",
	MdkitWidgetsWarning:         "Warning",
	MdkitWidgetsError:           "Error",
}

var Messages_pt_BR = &Messages{
	ModuleDescription:           "As palavras dos componentes do admin (vuetifyx): botões, o filtro das listas, os seletores, os editores de código, o diff.",
	Back:                        "Voltar",
	Save:                        "Salvar",
	Apply:                       "Aplicar",
	Cancel:                      "Cancelar",
	Ok:                          "OK",
	Close:                       "Fechar",
	Clear:                       "Limpar",
	Undo:                        "Desfazer",
	Redo:                        "Refazer",
	Move:                        "Mover",
	ChangeOrder:                 "Alterar ordem",
	Select:                      "Selecionar",
	Home:                        "Início",
	Preview:                     "Pré-visualizar",
	Help:                        "Ajuda",
	Expand:                      "Expandir",
	Collapse:                    "Recolher",
	Settings:                    "Configurações",
	Columns:                     "Colunas",
	ThemeLight:                  "Claro",
	IconChoose:                  "Escolher um ícone",
	IconSearch:                  "Buscar pelo nome (ex.: home, arrow left)",
	IconUse:                     "Usar {name}",
	IconCount:                   "{total} ícones",
	IconNone:                    "Nenhum ícone encontrado",
	ThemeDark:                   "Escuro",
	Year:                        "Ano",
	Month:                       "Mês",
	PreviousMonth:               "Mês anterior",
	NextMonth:                   "Próximo mês",
	PreviousYear:                "Ano anterior",
	NextYear:                    "Próximo ano",
	FilterClearAll:              "Limpar Filtros",
	FilterAdd:                   "Adicionar Filtro",
	FilterBy:                    "Filtrar por {filter}",
	FilterTo:                    "até",
	FilterNumberEquals:          "é igual a",
	FilterNumberBetween:         "entre",
	FilterNumberGreaterThan:     "é maior que",
	FilterNumberLessThan:        "é menor que",
	FilterNumberAnd:             "e",
	FilterStringEquals:          "é igual a",
	FilterStringContains:        "contém",
	FilterIn:                    "em",
	FilterNotIn:                 "fora de",
	FilterSearch:                "Buscar",
	Copy:                        "Copiar",
	Copied:                      "Copiado!",
	CopyError:                   "Tecle Ctrl+C para copiar",
	Paste:                       "Colar",
	CopyOrPasteContent:          "Copiar ou colar conteúdo",
	CopyContent:                 "Copia o conteúdo para a Área de Transferência",
	PasteContent:                "Cola o conteúdo da Área de Transferência",
	CopiedToClipboard:           "Copiado para a Área de Transferência",
	PastedFromClipboard:         "Colado da Área de Transferência",
	InvalidContent:              "Este não é um conteúdo válido",
	PastedIsEmpty:               "Nada a ser colado",
	Tools:                       "Ferramentas",
	PleaseEnterTheCode:          "Por favor insira o código",
	Script:                      "Script",
	ScriptResult:                "Resultado de Script",
	ShowDetail:                  "Ver detalhes",
	InsertTextBlockBefore:       "Inserir bloco de texto antes",
	InsertTextBlockAfter:        "Inserir bloco de texto depois",
	PreFormattedText:            "Texto pré-formatado",
	SourceCodeHtml:              "Código (HTML)",
	SelectImage:                 "Selecionar imagem",
	ImageAlt:                    "Texto alternativo",
	ImageEdit:                   "Editar imagem",
	ImageDrop:                   "Solte, cole ou clique para escolher uma imagem",
	MediaStoreSearch:            "Buscar",
	MediaStoreEmpty:             "Nenhuma imagem",
	MediaStoreMore:              "Mais",
	LockAspectRatio:             "Manter a proporção original",
	HeaderPlaceholder:           "Digite um título",
	TakePicture:                 "Tirar foto",
	FlipCamera:                  "Virar a câmera",
	LoadCameras:                 "Carregar câmeras",
	CameraDenied:                "A permissão para usar a câmera foi negada: libere-a no navegador.",
	CameraNotFound:              "Nenhuma câmera encontrada.",
	CameraError:                 "A câmera não pôde ser aberta: {error}",
	CameraControls:              "Controles da câmera",
	CameraReset:                 "Restaurar",
	CameraNoControls:            "Esta câmera não oferece controles.",
	CameraAuto:                  "Automático",
	CameraExposure:              "Exposição",
	CameraExposureCompensation:  "Compensação de exposição",
	CameraExposureTime:          "Tempo de exposição",
	CameraIso:                   "ISO",
	CameraWhiteBalance:          "Balanço de branco",
	CameraColorTemperature:      "Temperatura de cor",
	CameraFocus:                 "Foco",
	CameraFocusDistance:         "Distância do foco",
	CameraImage:                 "Imagem",
	CameraBrightness:            "Brilho",
	CameraContrast:              "Contraste",
	CameraSaturation:            "Saturação",
	CameraSharpness:             "Nitidez",
	CameraPosition:              "Zoom e posição",
	CameraZoom:                  "Zoom",
	CameraPan:                   "Giro horizontal",
	CameraTilt:                  "Inclinação",
	CameraLight:                 "Luz",
	CameraTorch:                 "Lanterna",
	LightboxOpen:                "Abrir em nova aba",
	LightboxClose:               "Fechar",
	LightboxPrev:                "Anterior",
	LightboxNext:                "Próxima",
	LightboxDownload:            "Baixar",
	LightboxShowDescription:     "Mostrar a descrição",
	LightboxHideDescription:     "Ocultar a descrição",
	MapLoadError:                "O mapa não pôde ser carregado.",
	MapsLoadError:               "Não foi possível carregar o Google Maps.",
	MapsNoKey:                   "Configure a Google Maps API Key em SEOConfig.",
	SeoName:                     "Nome",
	SeoValue:                    "Valor",
	SeoAdd:                      "Adicionar",
	SeoText:                     "Texto",
	SeoOneLine:                  "Uma linha",
	SeoMultiline:                "Múltiplas linhas",
	SeoMap:                      "Mapa",
	SeoPickPlaces:               "Selecione lugares no mapa",
	SeoZipcodesTitle:            "Selecionar CEPs no mapa",
	SeoDescription:              "Descrição",
	SeoNone:                     "Nenhuma variável.",
	SeoSearchPlace:              "Buscar lugar…",
	SeoPlaces:                   "Lugares selecionados (clique no marcador para remover):",
	SeoNoPlaces:                 "Nenhum lugar.",
	MapsTest:                    "Testar",
	MapsTestTitle:               "Teste da chave do Google Maps",
	MapsTestNoKey:               "Digite a chave primeiro.",
	MapsTestMaps:                "Maps JavaScript API",
	MapsTestPlaces:              "Places API (New) (busca de lugares)",
	MapsTestGeocoding:           "Geocoding API (endereços)",
	MapsTestWaiting:             "Testando…",
	MapsTestOk:                  "Funcionando",
	MapsTestFailed:              "Falhou",
	MapsTestTryIt:               "Busque um endereço: ele aparece no mapa.",
	MapsTestReload:              "A página já carregou o Google Maps com outra chave: salve as configurações e recarregue a página para testar esta.",
	MapsTestRejected:            "O Google recusou a chave: {code}.",
	MapsErrRefererNotAllowed:    "A chave não permite este site: inclua o endereço dele nas restrições de sites da chave.",
	MapsErrApiNotActivated:      "A Maps JavaScript API não está ativada no projeto da chave.",
	MapsErrInvalidKey:           "A chave não é válida.",
	MapsErrBillingNotEnabled:    "O projeto da chave não tem conta de faturamento: ative o faturamento no console do Google Cloud.",
	MapsErrExpiredKey:           "A chave expirou.",
	MapsErrZeroResults:          "O Google não encontrou nada para a busca.",
	MapsErrRequestDenied:        "A API não está ativada no projeto da chave, ou a chave não a permite.",
	MapsErrOverQueryLimit:       "A cota da chave acabou.",
	Format:                      "Formatar",
	Structure:                   "Estrutura",
	Doc:                         "Documentação",
	Refresh:                     "Atualizar",
	NoStructure:                 "Nenhuma declaração.",
	NoDoc:                       "Nenhuma documentação.",
	NotFormatted:                "O código não pôde ser formatado: corrija o que está errado nele.",
	Compare:                     "Comparar com o valor inicial",
	Edit:                        "Voltar ao editor",
	PrevChange:                  "Mudança anterior",
	NextChange:                  "Próxima mudança",
	Revert:                      "Reverter",
	DiffFiles:                   "Arquivos",
	DiffOld:                     "Antigo",
	DiffCurrent:                 "Atual",
	DiffBinary:                  "Um arquivo binário: não é comparado.",
	DiffNoChanges:               "Nenhuma alteração.",
	DiffRenamedTo:               "Renomeado para",
	DiffUnchanged:               "O conteúdo não mudou.",
	Loading:                     "Carregando…",
	DiffLoadError:               "O diff não pôde ser carregado.",
	Saving:                      "Salvando…",
	Saved:                       "Salvo",
	Unsaved:                     "Não salvo",
	DiffRevert:                  "Reverter: a parte antiga na atual",
	DiffPrev:                    "Alteração anterior (Shift+F7)",
	DiffNext:                    "Próxima alteração (F7)",
	DiffToOld:                   "Para o lado esquerdo",
	DiffEmptySide:               "Vazio nesta versão",
	DiffRestore:                 "Restaurar",
	DiffTakeOld:                 "Todo o lado esquerdo para o direito",
	DiffPart:                    "Incluir esta alteração",
	DiffFile:                    "Incluir",
	DiffAll:                     "Todos",
	DiffKept:                    "Não incluído",
	DiffOpenFile:                "Abrir em uma aba própria",
	DiffToggleFolder:            "Abrir ou fechar a pasta",
	DiffTree:                    "Árvore",
	DiffConfig:                  "Comparar a configuração",
	DiffConfigProps:             "Propriedades",
	DiffCells:                   "Células",
	DiffRow:                     "Linha",
	DiffReference:               "Referência",
	DiffLayout:                  "Posição",
	DiffWidths:                  "Larguras das colunas",
	DiffMerged:                  "Células mescladas",
	DiffAddress:                 "Endereço",
	DiffWidth:                   "Largura",
	DiffHeight:                  "Altura",
	DiffVideo:                   "Vídeo",
	DiffEmbed:                   "Página incorporada",
	MdkitRichBold:               "Negrito",
	MdkitRichItalic:             "Itálico",
	MdkitRichStrike:             "Tachado",
	MdkitRichHeading:            "Título",
	MdkitRichSubheading:         "Subtítulo",
	MdkitRichBullets:            "Lista",
	MdkitRichNumbers:            "Lista numerada",
	MdkitRichQuote:              "Citação",
	MdkitRichCode:               "Código",
	MdkitRichLink:               "Link",
	MdkitRichLinkPrompt:         "Endereço do link (vazio: nenhum)",
	MdkitRichLinkSet:            "OK",
	MdkitRichCancel:             "Cancelar",
	MdkitRichImage:              "Imagem",
	MdkitRichUndo:               "Desfazer",
	MdkitRichRedo:               "Refazer",
	MdkitRichNotImage:           "Só imagens (PNG, JPEG, GIF, WebP).",
	MdkitRichUploadError:        "A imagem não pôde ser enviada.",
	MdkitRichPlaceholder:        "Descreva. Cole ou solte imagens aqui.",
	MdkitRichPlaceholderText:    "Descreva.",
	MdkitRichFootnote:           "Nota de rodapé",
	MdkitRichSizeSmall:          "Pequena",
	MdkitRichSizeMedium:         "Média",
	MdkitRichSizeLarge:          "Grande",
	MdkitRichSizeOriginal:       "Original",
	MdkitTableTitle:             "Tabela",
	MdkitTableRowAbove:          "Linha acima",
	MdkitTableRowBelow:          "Linha abaixo",
	MdkitTableRowRemove:         "Remover linhas",
	MdkitTableColLeft:           "Coluna à esquerda",
	MdkitTableColRight:          "Coluna à direita",
	MdkitTableColRemove:         "Remover colunas",
	MdkitTableMerge:             "Mesclar células",
	MdkitTableUnmerge:           "Desfazer a mesclagem",
	MdkitTableAlignLeft:         "Alinhar à esquerda",
	MdkitTableAlignCenter:       "Centralizar",
	MdkitTableAlignRight:        "Alinhar à direita",
	MdkitTableHeader:            "Linha de cabeçalho",
	MdkitTableFootnote:          "Nota de rodapé",
	MdkitTablePreview:           "Prévia",
	MdkitTableResize:            "Arraste para dimensionar a coluna; duplo clique: automática",
	MdkitTableWidthFixed:        "Larguras em pixels",
	MdkitTableWidthPercent:      "Larguras em partes da tabela",
	MdkitTableWidthAuto:         "Larguras automáticas",
	MdkitTableFluid:             "Tabela fluida (da largura do texto)",
	MdkitTablePositionLeft:      "Tabela à esquerda",
	MdkitTablePositionCenter:    "Tabela ao centro",
	MdkitTablePositionRight:     "Tabela à direita",
	MdkitTableValignTop:         "Conteúdo no alto",
	MdkitTableValignMiddle:      "Conteúdo no meio",
	MdkitTableValignBottom:      "Conteúdo embaixo",
	MdkitTableCellPlace:         "Posição do conteúdo das células",
	MdkitTableExpand:            "Expandir para a tela inteira",
	MdkitTableShrink:            "Voltar ao diálogo",
	MdkitTablePaste:             "Colar CSV, Excel ou HTML",
	MdkitTablePasteTitle:        "Colar uma tabela",
	MdkitTablePasteHint:         "Cole aqui (Ctrl+V) as células copiadas de uma planilha (Excel, LibreOffice) ou de uma página, ou um texto CSV; ou abra um arquivo CSV.",
	MdkitTablePastePlaceholder:  "Ctrl+V",
	MdkitTablePasteFile:         "Abrir um arquivo CSV",
	MdkitTableSeparator:         "Separador de colunas",
	MdkitTableSepAuto:           "Automático",
	MdkitTableSepTab:            "Tabulação",
	MdkitTableSepComma:          "Vírgula ,",
	MdkitTableSepSemicolon:      "Ponto e vírgula ;",
	MdkitTableSepPipe:           "Barra vertical |",
	MdkitTableSepOther:          "Outro",
	MdkitTableSepOtherChar:      "Separador",
	MdkitTablePasteHTML:         "Uma tabela HTML: as células como estão (sem separador).",
	MdkitTablePasteReplace:      "Substituir a tabela",
	MdkitTablePasteAt:           "A partir da célula escolhida",
	MdkitTablePasteFound:        "{rows} × {cols} células",
	MdkitTablePasteDo:           "Colar",
	MdkitTableModeSheet:         "Planilha",
	MdkitTableModeSplit:         "Lado a lado",
	MdkitTableModePreview:       "Só a prévia",
	MdkitTableHtmlNote:          "Com células mescladas, larguras ou sem linha de cabeçalho, a tabela é escrita em HTML.",
	MdkitTableInsert:            "Inserir",
	MdkitTableUpdate:            "Atualizar",
	MdkitTableCancel:            "Cancelar",
	MdkitFootnoteTitle:          "Notas de rodapé",
	MdkitFootnoteAdd:            "Nova nota",
	MdkitFootnoteEmpty:          "Nenhuma nota ainda.",
	MdkitFootnoteNoNote:         "Sem nota",
	MdkitFootnoteNoRef:          "Sem referência",
	MdkitFootnoteRefs:           "Referências",
	MdkitFootnoteLabel:          "Rótulo",
	MdkitFootnoteText:           "A nota",
	MdkitFootnoteRename:         "Renomear",
	MdkitFootnoteRemove:         "Apagar",
	MdkitFootnoteRemoveAsk:      "Apagar esta nota e suas referências?",
	MdkitFootnoteRemoveYes:      "Apagar",
	MdkitFootnoteInsert:         "Inserir a referência",
	MdkitFootnoteUseHere:        "Usar nesta referência",
	MdkitFootnoteHere:           "Esta referência",
	MdkitFootnoteSave:           "Guardar a nota",
	MdkitFootnoteChoose:         "Escolha uma nota, ou crie uma.",
	MdkitFootnoteTaken:          "Este rótulo já é usado.",
	MdkitFootnoteModeWrite:      "Escrever",
	MdkitFootnoteModeSplit:      "Lado a lado",
	MdkitFootnoteModePreview:    "Só a prévia",
	MdkitFootnoteDone:           "Concluir",
	MdkitFootnoteCancel:         "Cancelar",
	MdkitMarkdownWrite:          "Escrever",
	MdkitMarkdownPreview:        "Prévia",
	MdkitMarkdownHint:           "Markdown: **negrito**, _itálico_, listas, links, `código`.",
	MdkitMarkdownHeading:        "Título",
	MdkitMarkdownHeadingLevel:   "Título {n}",
	MdkitMarkdownParagraph:      "Texto normal",
	MdkitMarkdownHelp:           "Ajuda do Markdown",
	MdkitMarkdownFootnote:       "Nota de rodapé",
	MdkitMarkdownInclude:        "Incluir arquivos Markdown",
	MdkitMarkdownShortcuts:      "Atalhos de teclado",
	MdkitMarkdownGuide:          "Guia do Markdown",
	MdkitMarkdownClose:          "Fechar",
	MdkitMarkdownHeadingSmaller: "Título menor",
	MdkitMarkdownHeadingBigger:  "Título maior",
	MdkitMarkdownHeadingLevels:  "Título 1 … 6",
	MdkitMarkdownCleanBlock:     "Limpar o bloco",
	MdkitMarkdownTaskList:       "Lista de tarefas",
	MdkitMarkdownExitFullscreen: "Sair da tela cheia",
	MdkitMarkdownTipPictures:    "Cole ou solte imagens para pô-las no texto.",
	MdkitMarkdownTipFootnote:    "Ctrl+clique (⌘+clique no Mac) numa referência [^…] abre a sua nota.",
	MdkitMarkdownTipLists:       "Numa lista, Enter continua; Tab e Shift+Tab a recuam.",
	MdkitMarkdownTipTables:      "Uma tabela sob o cursor (ou selecionada) abre no construtor de tabelas.",
	MdkitMarkdownTipFormulas:    "Ctrl+clique (⌘+clique no Mac) numa fórmula ou num diagrama, ou o botão com o cursor nele, abre o painel.",
	MdkitMarkdownSideBySide:     "Lado a lado",
	MdkitMarkdownPreviewOnly:    "Só a prévia",
	MdkitMarkdownTable:          "Tabela",
	MdkitMarkdownRule:           "Linha horizontal",
	MdkitMarkdownFullscreen:     "Tela cheia",
	MdkitMarkdownHelpUrl:        "https://docs.github.com/pt/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github/basic-writing-and-formatting-syntax",
	MdkitDataButton:             "Dados",
	MdkitDataTitle:              "Dados: Sheets e gráficos",
	MdkitDataSearch:             "Buscar Sheets e gráficos",
	MdkitDataAll:                "Todos",
	MdkitDataSheets:             "Sheets",
	MdkitDataCharts:             "Gráficos",
	MdkitDataSheet:              "Sheet",
	MdkitDataChart:              "Gráfico",
	MdkitDataNewSheet:           "Nova Sheet",
	MdkitDataNewChart:           "Novo gráfico",
	MdkitDataOpen:               "Abrir",
	MdkitDataNone:               "Nada encontrado.",
	MdkitDataOff:                "Esta página não tem dados.",
	MdkitDataHint:               "No editor, um cartão; onde o texto é lido, a Sheet ou o gráfico desenhado.",
	MdkitDataMissing:            "Não encontrado",
	MdkitDataCancel:             "Cancelar",
	MdkitDataRemove:             "Tirar a referência",
	MdkitDataMake:               "Transformar a tabela em Sheet",
	MdkitDataScope:              "Onde",
	MdkitDataName:               "Nome",
	MdkitDataCaption:            "Título",
	MdkitDataMakeGo:             "Transformar",
	MdkitDataMakeHint:           "A tabela sai do texto: a referência fica no lugar, e a Sheet pode ser reusada em outros textos.",
	MdkitDataOptions:            "Opções",
	MdkitDataColumns:            "Colunas",
	MdkitDataMaxRows:            "Linhas",
	MdkitDataSize:               "Tamanho",
	MdkitDataApply:              "Aplicar",
	MdkitCardButton:             "Cartão de link",
	MdkitCardTitle:              "Cartão de link",
	MdkitCardSearch:             "Busque, ou digite um endereço (/…, https://…)",
	MdkitCardUseAddress:         "Usar o endereço",
	MdkitCardUnread:             "Não foi possível ler a página: o card mostra o endereço.",
	MdkitCardNone:               "Nada encontrado.",
	MdkitCardHint:               "O cartão mostra o título, a capa e o resumo, no idioma da página.",
	MdkitCardCancel:             "Cancelar",
	MdkitCardRemove:             "Tirar o cartão",
	MdkitCardPages:              "Páginas do site",
	MdkitCardPosts:              "Posts do site",
	MdkitLinkTitle:              "Link",
	MdkitLinkAddress:            "Endereço",
	MdkitLinkSearch:             "Buscar uma página ou um registro",
	MdkitFacetChoose:            "Escolher",
	MdkitFacetSearch:            "Pesquisar",
	MdkitFacetClear:             "Limpar",
	MdkitLinkIcon:               "Ícone",
	MdkitSearchResults:          "Resultados da busca",
	MdkitRecent:                 "Recentes",
	MdkitLinkText:               "Texto do link",
	MdkitLinkTextHint:           "Vazio: o título da página ou postagem",
	MdkitLinkNewTab:             "Abrir em nova aba",
	MdkitLinkApply:              "Aplicar",
	MdkitLinkRemove:             "Tirar o link",
	MdkitLinkCancel:             "Cancelar",
	MdkitLinkNone:               "Nada encontrado.",
	MdkitLinkPages:              "Páginas do site",
	MdkitLinkPosts:              "Posts do site",
	MdkitBlocksFormula:          "Fórmula",
	MdkitBlocksFormulaTitle:     "Fórmula (LaTeX)",
	MdkitBlocksCitation:         "Citação",
	MdkitBlocksCitationTitle:    "Citar uma referência",
	MdkitBlocksCitationKey:      "Referência",
	MdkitBlocksCitationLocator:  "Localizador (p. 23, cap. 2)",
	MdkitBlocksCitationPrefix:   "Antes (ver)",
	MdkitBlocksCitationSuffix:   "Depois (grifo nosso)",
	MdkitBlocksCitationNone:     "Nenhuma referência para citar: cadastre-as antes.",
	AnnotTitle:                  "Anotações",
	AnnotNote:                   "Nota",
	AnnotHighlight:              "Destaque",
	AnnotWrite:                  "Escreva a anotação",
	AnnotSave:                   "Anotar",
	AnnotCancel:                 "Cancelar",
	AnnotReply:                  "Responder",
	AnnotResolve:                "Resolver",
	AnnotReopen:                 "Reabrir",
	AnnotDelete:                 "Excluir",
	AnnotOpen:                   "Abertas",
	AnnotResolved:               "Resolvidas",
	AnnotStatusResolved:         "Resolvida",
	AnnotUnderline:              "Sublinhado",
	AnnotStrike:                 "Riscado (excluir)",
	AnnotInsert:                 "Inserção",
	AnnotReplace:                "Substituição",
	AnnotSuggestion:             "Texto sugerido",
	AnnotAccept:                 "Aceitar",
	AnnotReject:                 "Rejeitar",
	AnnotStatusRejected:         "Rejeitada",
	CiteTabReference:            "Referência",
	CiteSearch:                  "Buscar",
	CiteOpen:                    "Abrir",
	CiteInText:                  "No texto (sem colchetes, sem página)",
	CiteNothing:                 "Nada encontrado.",
	AnnotFilterState:            "Estado",
	AnnotFilterAuthor:           "Autor",
	AnnotFilterKind:             "Tipo",
	AnnotFilterPeriod:           "Período",
	AnnotFilterText:             "Texto",
	AnnotFilterReplies:          "Respostas",
	AnnotFilterPlace:            "Local",
	AnnotFilterMine:             "Minhas",
	AnnotStatusOpen:             "Aberta",
	AnnotWithReplies:            "Com respostas",
	AnnotWithoutReplies:         "Sem respostas",
	AnnotPlaced:                 "No texto",
	AnnotLooseShort:             "Soltas",
	AnnotMineOnly:               "Só as minhas",
	AnnotAll:                    "Todas",
	AnnotAllAuthors:             "Todos os autores",
	AnnotLoose:                  "Soltas (o texto mudou)",
	AnnotNone:                   "Nenhuma anotação.",
	AnnotHint:                   "Selecione um trecho para destacá-lo, ou clique num ponto para uma nota.",
	AnnotReplies:                "respostas",
	MdkitBlocksLatex:            "LaTeX",
	MdkitBlocksInline:           "Na linha",
	MdkitBlocksBlock:            "Em linha própria",
	MdkitBlocksPreview:          "Prévia",
	MdkitBlocksDiagram:          "Diagrama",
	MdkitBlocksDiagramTitle:     "Diagrama (Mermaid)",
	MdkitBlocksSource:           "Fonte (Mermaid)",
	MdkitBlocksDetails:          "Seção recolhível",
	MdkitBlocksInsert:           "Inserir",
	MdkitBlocksUpdate:           "Atualizar",
	MdkitBlocksRemove:           "Remover",
	MdkitBlocksCancel:           "Cancelar",
	MdkitBlocksInvalid:          "Não desenha: confira a fonte.",
	MdkitBlocksGuide:            "Guia",
	MdkitBlocksEditorGuide:      "Guia do editor",
	MdkitHelpTitle:              "Guia",
	MdkitHelpOpen:               "Abrir em nova aba",
	MdkitHelpClose:              "Fechar",
	MdkitHelpFailed:             "Não foi possível carregar o guia.",
	MdkitHelpBack:               "Voltar",
	MdkitWidgetsButtons:         "Botões",
	MdkitWidgetsTabs:            "Abas",
	MdkitWidgetsAlign:           "Alinhamento",
	MdkitWidgetsStart:           "À esquerda",
	MdkitWidgetsCenter:          "Ao centro",
	MdkitWidgetsEnd:             "À direita",
	MdkitWidgetsStretch:         "Ocupar a linha",
	MdkitWidgetsAdd:             "Adicionar",
	MdkitWidgetsAddTab:          "Adicionar aba",
	MdkitWidgetsLink:            "Link",
	MdkitWidgetsChoose:          "Escolher…",
	MdkitWidgetsTitle:           "Título",
	MdkitWidgetsTitleHint:       "Vazio: o título da página",
	MdkitWidgetsDescription:     "Descrição (dica)",
	MdkitWidgetsColor:           "Cor",
	MdkitWidgetsIconLeft:        "Ícone à esquerda",
	MdkitWidgetsIconRight:       "Ícone à direita",
	MdkitWidgetsIcons:           "Os ícones",
	MdkitWidgetsUp:              "Para cima",
	MdkitWidgetsDown:            "Para baixo",
	MdkitWidgetsLeft:            "Para a esquerda",
	MdkitWidgetsRight:           "Para a direita",
	MdkitWidgetsRemove:          "Remover",
	MdkitWidgetsRemoveAll:       "Remover",
	MdkitWidgetsCancel:          "Cancelar",
	MdkitWidgetsInsert:          "Inserir",
	MdkitWidgetsUpdate:          "Atualizar",
	MdkitWidgetsPreview:         "Prévia",
	MdkitWidgetsOpen:            "Abrir em nova aba",
	MdkitWidgetsGroup:           "Grupo de botões",
	MdkitWidgetsNewTab:          "Em nova aba",
	MdkitWidgetsTab:             "Aba",
	MdkitWidgetsContent:         "Conteúdo",
	MdkitWidgetsNoLink:          "Nenhum link escolhido",
	MdkitWidgetsDefault:         "Padrão",
	MdkitWidgetsPrimary:         "Primária",
	MdkitWidgetsSecondary:       "Secundária",
	MdkitWidgetsSuccess:         "Sucesso",
	MdkitWidgetsInfo:            "Informação",
	MdkitWidgetsWarning:         "Aviso",
	MdkitWidgetsError:           "Erro",
}

// VueMessages are the words of the vue-i18n's namespace vx in ctx's
// language: the module's, and the names of the months — the i18n's default
// module's (i18n:default: one place for them, translatable) —, January first.
func VueMessages(ctx context.Context) any {
	d := i18n.GetMessages(ctx)
	var months, abbr [12]string
	copy(months[:], d.MonthNames[1:])
	copy(abbr[:], d.AbbrMonthNames[1:])
	return &struct {
		*Messages
		MonthNames     [12]string `json:"monthNames"`
		AbbrMonthNames [12]string `json:"abbrMonthNames"`
	}{GetMessages(ctx), months, abbr}
}
