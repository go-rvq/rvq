// VxMessages are the words of the vuetifyx components: the namespace `vx` of
// the page's vue-i18n (the admin merges them, in the user's language, once a
// page: rvq x/ui/vuetifyx Messages), over the defaults (en.ts, pt.ts).
export interface VxMessages {
  /** Button that goes back. */
  back: string
  /** Button that saves. */
  save: string
  /** Button that applies. */
  apply: string
  /** Button that cancels. */
  cancel: string
  /** Button that confirms. */
  ok: string
  /** Button that closes. */
  close: string
  /** Button that clears a value or a filter. */
  clear: string
  /** Button that undoes the last edit. */
  undo: string
  /** Button that redoes the edit undone. */
  redo: string
  /** Button that moves. */
  move: string
  /** Button that changes the order of items. */
  changeOrder: string
  /** Button that selects. */
  select: string
  /** The first page. */
  home: string
  /** Button that previews. */
  preview: string
  /** Button and title of a help. */
  help: string
  /** Button that expands. */
  expand: string
  /** Button that collapses. */
  collapse: string
  /** Button that fixes a floating panel in its place. */
  dockPanel: string
  /** Button that makes a panel float over the editor again. */
  floatPanel: string
  /** Title of the settings of a table. */
  settings: string
  /** Title of the columns of a table. */
  columns: string
  /** Title of the button that turns the theme light. */
  themeLight: string
  /** Title of the button that turns the theme dark. */
  themeDark: string
  /** The theme that follows the system's (light or dark). */
  themeAuto: string
  /** Takes a tag off (the trash of a chip). */
  tagRemove: string
  /** No tag to choose from. */
  tagsNone: string
  /** The icon chosen (vx-icon-input): Title of the dialog that chooses an icon, and the placeholder of its field. */
  iconChoose: string
  /** The icon chosen (vx-icon-input): Placeholder of the search of the dialog of the icons: the names are English. */
  iconSearch: string
  /** The icon chosen (vx-icon-input): Button that uses the name typed as the icon ({name}: the name). */
  iconUse: string
  /** The icon chosen (vx-icon-input): The icons found ({total}). */
  iconCount: string
  /** The icon chosen (vx-icon-input): Said when no icon has the words searched. */
  iconNone: string
  /** Label of a year (a month picker). */
  year: string
  /** Label of a month (a month picker). */
  month: string
  previousMonth: string
  nextMonth: string
  previousYear: string
  nextYear: string
  /** The names of the months, January first (the admin's i18n default
   * module's; out of it, Intl's in the vue-i18n's locale) */
  monthNames: string[]
  /** their short names */
  abbrMonthNames: string[]
  /** Button that removes every filter. */
  filterClearAll: string
  /** Button that adds a filter. */
  filterAdd: string
  /** Title of a filter ({filter}: its name). */
  filterBy: string
  /** Between the two values of a range of a filter. */
  filterTo: string
  /** Modifier of a number filter. */
  filterNumberEquals: string
  /** Modifier of a number filter. */
  filterNumberBetween: string
  /** Modifier of a number filter. */
  filterNumberGreaterThan: string
  /** Modifier of a number filter. */
  filterNumberLessThan: string
  /** Between the two numbers of a number filter. */
  filterNumberAnd: string
  /** Modifier of a text filter. */
  filterStringEquals: string
  /** Modifier of a text filter. */
  filterStringContains: string
  /** Modifier of a choice filter: one of them. */
  filterIn: string
  /** Filter, a tree of options: placeholder of the search of its options (by their labels or their paths). */
  filterSearch: string
  /** Modifier of a choice filter: none of them. */
  filterNotIn: string
  /** Button that copies. */
  copy: string
  /** Said once copied. */
  copied: string
  /** Said when the copy failed. */
  copyError: string
  /** Button that pastes. */
  paste: string
  /** Menu of the copy and paste of a content. */
  copyOrPasteContent: string
  /** Item that copies the content. */
  copyContent: string
  /** Item that pastes the content. */
  pasteContent: string
  /** Said once copied. */
  copiedToClipboard: string
  /** Said once pasted. */
  pastedFromClipboard: string
  /** Said when what was pasted is not valid. */
  invalidContent: string
  /** Said when the clipboard is empty. */
  pastedIsEmpty: string
  /** Menu of tools. */
  tools: string
  /** Asks for a code. */
  pleaseEnterTheCode: string
  /** A script. */
  script: string
  /** The result of a script. */
  scriptResult: string
  /** Button that shows the detail. */
  showDetail: string
  /** Button of the editor. */
  insertTextBlockBefore: string
  /** Button of the editor. */
  insertTextBlockAfter: string
  /** A pre formatted text. */
  preFormattedText: string
  /** Title of the dialog of the HTML of a content. */
  sourceCodeHtml: string
  /** Label of the choice of an image. */
  selectImage: string
  /** Label of the alternative text of an image. */
  imageAlt: string
  /** Button that edits the image (the image editor). */
  imageEdit: string
  /** Placeholder of the place to drop, paste or choose an image. */
  imageDrop: string
  mediaStoreSearch: string
  mediaStoreEmpty: string
  mediaStoreMore: string
  /** Option of an image. */
  lockAspectRatio: string
  /** Placeholder of a header of the block editor. */
  headerPlaceholder: string
  /** Button of the camera. */
  takePicture: string
  /** Button of the camera. */
  flipCamera: string
  /** Button of the camera. */
  loadCameras: string
  /** Said when the browser denied the camera. */
  cameraDenied: string
  /** Said when there is no camera. */
  cameraNotFound: string
  /** Said when the camera failed ({error}: why). */
  cameraError: string
  /** Panel of the controls of the camera itself. */
  cameraControls: string
  /** Button that puts the controls of the camera back as they were. */
  cameraReset: string
  cameraFlip: string
  cameraFlipHorizontal: string
  cameraFlipVertical: string
  uploadDrop: string
  uploadHashing: string
  uploadChecking: string
  uploadExists: string
  uploadReused: string
  /** Said when the camera offers no control. */
  cameraNoControls: string
  /** Switch of a control of the camera: automatic. */
  cameraAuto: string
  /** Group of the controls of the camera: exposure. */
  cameraExposure: string
  /** Control of the camera. */
  cameraExposureCompensation: string
  /** Control of the camera. */
  cameraExposureTime: string
  /** Control of the camera. */
  cameraIso: string
  /** Group of the controls of the camera: white balance. */
  cameraWhiteBalance: string
  /** Control of the camera. */
  cameraColorTemperature: string
  /** Group of the controls of the camera: focus. */
  cameraFocus: string
  /** Control of the camera. */
  cameraFocusDistance: string
  /** Group of the controls of the camera: the image. */
  cameraImage: string
  /** Control of the camera. */
  cameraBrightness: string
  /** Control of the camera. */
  cameraContrast: string
  /** Control of the camera. */
  cameraSaturation: string
  /** Control of the camera. */
  cameraSharpness: string
  /** Group of the controls of the camera: zoom, pan, tilt. */
  cameraPosition: string
  /** Control of the camera. */
  cameraZoom: string
  /** Control of the camera. */
  cameraPan: string
  /** Control of the camera. */
  cameraTilt: string
  /** Group of the controls of the camera: the light. */
  cameraLight: string
  /** Control of the camera: its light. */
  cameraTorch: string
  /** Button of the lightbox: the image in a tab of its own. */
  lightboxOpen: string
  /** Button that closes the lightbox. */
  lightboxClose: string
  /** Button of the lightbox: the image before. */
  lightboxPrev: string
  /** Button of the lightbox: the image after. */
  lightboxNext: string
  /** Button of the chip of the lightbox: downloads the image. */
  lightboxDownload: string
  /** Button of the lightbox: shows the description below the image. */
  lightboxShowDescription: string
  /** Button of the lightbox: hides the description below the image. */
  lightboxHideDescription: string
  /** Said when the map could not be loaded. */
  mapLoadError: string
  /** Said when Google Maps could not be loaded. */
  mapsLoadError: string
  /** Said when there is no key of Google Maps. */
  mapsNoKey: string
  /** Column of the name of a SEO variable. */
  seoName: string
  /** Column of the value of a SEO variable. */
  seoValue: string
  /** Button that adds a SEO variable. */
  seoAdd: string
  /** A SEO variable of text. */
  seoText: string
  /** Title of the button that makes a value one line. */
  seoOneLine: string
  /** Title of the button that makes a value several lines. */
  seoMultiline: string
  /** Button that opens the map. */
  seoMap: string
  /** Placeholder of the places of a ZIP variable. */
  seoPickPlaces: string
  /** Title of the map of the ZIP codes. */
  seoZipcodesTitle: string
  /** Column of the description of a SEO variable. */
  seoDescription: string
  /** Said of a SEO setting with no variables. */
  seoNone: string
  /** Placeholder of the search of the map of the ZIP codes. */
  seoSearchPlace: string
  /** Above the places chosen on the map of the ZIP codes. */
  seoPlaces: string
  /** Said when no place is chosen on the map of the ZIP codes. */
  seoNoPlaces: string
  /** Button that tests the key of Google Maps. */
  mapsTest: string
  /** Title of the test of the key. */
  mapsTestTitle: string
  /** Said with no key. */
  mapsTestNoKey: string
  /** An API of Google. */
  mapsTestMaps: string
  /** An API of Google. */
  mapsTestPlaces: string
  /** An API of Google. */
  mapsTestGeocoding: string
  /** Said while testing. */
  mapsTestWaiting: string
  /** Said of an API that works. */
  mapsTestOk: string
  /** Said of an API that failed. */
  mapsTestFailed: string
  /** Hint of the test. */
  mapsTestTryIt: string
  /** Said when another key is loaded. */
  mapsTestReload: string
  /** Said when Google refused the key ({code}: its error). */
  mapsTestRejected: string
  /** An error of Google Maps. */
  mapsErrRefererNotAllowed: string
  /** An error of Google Maps. */
  mapsErrApiNotActivated: string
  /** An error of Google Maps. */
  mapsErrInvalidKey: string
  /** An error of Google Maps. */
  mapsErrBillingNotEnabled: string
  /** An error of Google Maps. */
  mapsErrExpiredKey: string
  /** An error of Google Maps. */
  mapsErrZeroResults: string
  /** An error of Google Maps. */
  mapsErrRequestDenied: string
  /** An error of Google Maps. */
  mapsErrOverQueryLimit: string
  /** Button that formats the code (gad fmt). */
  format: string
  /** Title of the panel of the declarations of the code. */
  structure: string
  /** Title of the panel of the documentation of the code. */
  doc: string
  /** Button that reads again. */
  refresh: string
  /** Said when the code declares nothing. */
  noStructure: string
  /** Said when the code has no documentation. */
  noDoc: string
  /** Said when the code does not parse. */
  notFormatted: string
  /** Button that compares the code with its initial value. */
  compare: string
  /** Button that leaves the compare. */
  edit: string
  /** Button of the compare. */
  prevChange: string
  /** Button of the compare. */
  nextChange: string
  /** Button of a change of the compare: takes the old part back. */
  revert: string
  /** Title of the tree of the files of a diff. */
  diffFiles: string
  /** Title of the old side of a diff. */
  diffOld: string
  /** Title of the current side of a diff. */
  diffCurrent: string
  /** Said of a binary file. */
  diffBinary: string
  /** Said with no changes. */
  diffNoChanges: string
  /** Before the new path of a renamed file. */
  diffRenamedTo: string
  /** Said of a renamed file of the same content. */
  diffUnchanged: string
  /** Said while loading. */
  loading: string
  /** Said when a diff could not be loaded. */
  diffLoadError: string
  /** Said while saving. */
  saving: string
  /** Said once saved. */
  saved: string
  /** Said of a change not saved. */
  unsaved: string
  /** Title of the button of a change of a diff. */
  diffRevert: string
  /** Title of the button of a diff. */
  diffPrev: string
  /** Title of the button of a diff. */
  diffNext: string
  /** Title of the button that takes a change of a diff into the old side. */
  diffToOld: string
  /** Button that gives an edited side of a diff its first text again. */
  diffRestore: string
  /** Button that gives the right side of a diff all of the left one. */
  diffTakeOld: string
  /** Checkbox of a change of a diff. */
  diffPart: string
  /** Checkbox of a file of a diff. */
  diffFile: string
  /** Checkbox of all the files of a diff. */
  diffAll: string
  /** Said of a file of a diff that is not checked. */
  diffKept: string
  diffOpenFile: string
  diffToggleFolder: string
  diffEmptySide: string
  /** Box that shows the files of a diff as a tree. */
  diffTree: string
  diffConfig: string
  diffConfigProps: string
  diffCells: string
  diffRow: string
  diffReference: string
  diffLayout: string
  diffWidths: string
  diffMerged: string
  diffAddress: string
  diffWidth: string
  diffHeight: string
  diffVideo: string
  diffEmbed: string
  /** Editors of a text (mdkit), rich: bold. */
  mdkitRichBold: string
  /** Editors of a text (mdkit), rich: italic. */
  mdkitRichItalic: string
  /** Editors of a text (mdkit), rich: strike. */
  mdkitRichStrike: string
  /** Editors of a text (mdkit), rich: heading. */
  mdkitRichHeading: string
  /** Editors of a text (mdkit), rich: subheading. */
  mdkitRichSubheading: string
  /** Editors of a text (mdkit), rich: bullets. */
  mdkitRichBullets: string
  /** Editors of a text (mdkit), rich: numbers. */
  mdkitRichNumbers: string
  /** Editors of a text (mdkit), rich: quote. */
  mdkitRichQuote: string
  /** Editors of a text (mdkit), rich: code. */
  mdkitRichCode: string
  /** Editors of a text (mdkit), rich: link. */
  mdkitRichLink: string
  /** Editors of a text (mdkit), rich: linkPrompt. */
  mdkitRichLinkPrompt: string
  /** Editors of a text (mdkit), rich: linkSet. */
  mdkitRichLinkSet: string
  /** Editors of a text (mdkit), rich: cancel. */
  mdkitRichCancel: string
  /** Editors of a text (mdkit), rich: image. */
  mdkitRichImage: string
  /** Editors of a text (mdkit), rich: undo. */
  mdkitRichUndo: string
  /** Editors of a text (mdkit), rich: redo. */
  mdkitRichRedo: string
  /** Editors of a text (mdkit), rich: notImage. */
  mdkitRichNotImage: string
  /** Editors of a text (mdkit), rich: uploadError. */
  mdkitRichUploadError: string
  /** Editors of a text (mdkit), rich: placeholder. */
  mdkitRichPlaceholder: string
  /** Editors of a text (mdkit), rich: placeholderText. */
  mdkitRichPlaceholderText: string
  /** Editors of a text (mdkit), rich: footnote. */
  mdkitRichFootnote: string
  /** Editors of a text (mdkit), rich: size_small. */
  mdkitRichSizeSmall: string
  /** Editors of a text (mdkit), rich: size_medium. */
  mdkitRichSizeMedium: string
  /** Editors of a text (mdkit), rich: size_large. */
  mdkitRichSizeLarge: string
  /** Editors of a text (mdkit), rich: size_original. */
  mdkitRichSizeOriginal: string
  /** Editors of a text (mdkit), table: title. */
  mdkitTableTitle: string
  /** The table builder: the menu of the Sheet: a table of formulas. */
  mdkitTableSheet: string
  /** The table builder: the style of the formulas of a Sheet. */
  mdkitTableSheetStyle: string
  /** The table builder: the style of formulas of a spreadsheet (Excel). */
  mdkitTableSheetStyleSheet: string
  /** The table builder: the style of formulas of gad. */
  mdkitTableSheetStyleGad: string
  /** The table builder: the name of a Sheet in its formulas (T[col]). */
  mdkitTableSheetName: string
  /** The table builder: the names of the columns in the formulas. */
  mdkitTableSheetCols: string
  /** The table builder: fix the values of a Sheet (never calculated again). */
  mdkitTableSheetPin: string
  /** The table builder: calculate a fixed Sheet once more. */
  mdkitTableSheetRefresh: string
  /** The table builder: calculate a Sheet again as it changes. */
  mdkitTableSheetUnpin: string
  /** The table builder: the placeholder of the bar of the formula. */
  mdkitTableSheetFx: string
  /** The table builder: the calculation of a Sheet not loaded. */
  mdkitTableSheetFailed: string
  /** where in a formula its error is: before why ({line}, {column}) */
  mdkitTableSheetAt: string
  /** The table builder: the help of the formulas of a Sheet (its guide). */
  mdkitTableSheetHelp: string
  /** The table builder: the table drawn as a card in the editor. */
  mdkitTableCollapsed: string
  /** The table builder: what collapsing a table does. */
  mdkitTableCollapsedHint: string
  /** The table builder: the hint to collapse a large table. */
  mdkitTableLargeHint: string
  /** Editors of a text (mdkit), table: rowAbove. */
  mdkitTableRowAbove: string
  /** Editors of a text (mdkit), table: rowBelow. */
  mdkitTableRowBelow: string
  /** Editors of a text (mdkit), table: rowRemove. */
  mdkitTableRowRemove: string
  /** Editors of a text (mdkit), table: colLeft. */
  mdkitTableColLeft: string
  /** Editors of a text (mdkit), table: colRight. */
  mdkitTableColRight: string
  /** Editors of a text (mdkit), table: colRemove. */
  mdkitTableColRemove: string
  /** Editors of a text (mdkit), table: merge. */
  mdkitTableMerge: string
  /** Editors of a text (mdkit), table: unmerge. */
  mdkitTableUnmerge: string
  /** Editors of a text (mdkit), table: alignLeft. */
  mdkitTableAlignLeft: string
  /** Editors of a text (mdkit), table: alignCenter. */
  mdkitTableAlignCenter: string
  /** Editors of a text (mdkit), table: alignRight. */
  mdkitTableAlignRight: string
  /** Editors of a text (mdkit), table: header. */
  mdkitTableHeader: string
  /** Editors of a text (mdkit), table: footnote. */
  mdkitTableFootnote: string
  /** Editors of a text (mdkit), table: preview. */
  mdkitTablePreview: string
  /** Editors of a text (mdkit), table: resize. */
  mdkitTableResize: string
  /** Editors of a text (mdkit), table: widthFixed. */
  mdkitTableWidthFixed: string
  /** Editors of a text (mdkit), table: widthPercent. */
  mdkitTableWidthPercent: string
  /** Editors of a text (mdkit), table: widthAuto. */
  mdkitTableWidthAuto: string
  /** Editors of a text (mdkit), table: fluid. */
  mdkitTableFluid: string
  /** Editors of a text (mdkit), table: positionLeft. */
  mdkitTablePositionLeft: string
  /** Editors of a text (mdkit), table: positionCenter. */
  mdkitTablePositionCenter: string
  /** Editors of a text (mdkit), table: positionRight. */
  mdkitTablePositionRight: string
  /** Editors of a text (mdkit), table: valignTop. */
  mdkitTableValignTop: string
  /** Editors of a text (mdkit), table: valignMiddle. */
  mdkitTableValignMiddle: string
  /** Editors of a text (mdkit), table: valignBottom. */
  mdkitTableValignBottom: string
  /** Editors of a text (mdkit), table: cellPlace. */
  mdkitTableCellPlace: string
  /** Editors of a text (mdkit), table: expand. */
  mdkitTableExpand: string
  /** Editors of a text (mdkit), table: shrink. */
  mdkitTableShrink: string
  /** Editors of a text (mdkit), table: paste. */
  mdkitTablePaste: string
  /** Editors of a text (mdkit), table: pasteTitle. */
  mdkitTablePasteTitle: string
  /** Editors of a text (mdkit), table: pasteHint. */
  mdkitTablePasteHint: string
  /** Editors of a text (mdkit), table: pastePlaceholder. */
  mdkitTablePastePlaceholder: string
  /** Editors of a text (mdkit), table: pasteFile. */
  mdkitTablePasteFile: string
  /** Editors of a text (mdkit), table: separator. */
  mdkitTableSeparator: string
  /** Editors of a text (mdkit), table: sepAuto. */
  mdkitTableSepAuto: string
  /** Editors of a text (mdkit), table: sepTab. */
  mdkitTableSepTab: string
  /** Editors of a text (mdkit), table: sepComma. */
  mdkitTableSepComma: string
  /** Editors of a text (mdkit), table: sepSemicolon. */
  mdkitTableSepSemicolon: string
  /** Editors of a text (mdkit), table: sepPipe. */
  mdkitTableSepPipe: string
  /** Editors of a text (mdkit), table: sepOther. */
  mdkitTableSepOther: string
  /** Editors of a text (mdkit), table: sepOtherChar. */
  mdkitTableSepOtherChar: string
  /** Editors of a text (mdkit), table: pasteHTML. */
  mdkitTablePasteHTML: string
  /** Editors of a text (mdkit), table: pasteReplace. */
  mdkitTablePasteReplace: string
  /** Editors of a text (mdkit), table: pasteAt. */
  mdkitTablePasteAt: string
  /** Editors of a text (mdkit), table: pasteFound. */
  mdkitTablePasteFound: string
  /** Editors of a text (mdkit), table: pasteDo. */
  mdkitTablePasteDo: string
  /** Editors of a text (mdkit), table: modeSheet. */
  mdkitTableModeSheet: string
  /** Editors of a text (mdkit), table: modeSplit. */
  mdkitTableModeSplit: string
  /** Editors of a text (mdkit), table: modePreview. */
  mdkitTableModePreview: string
  /** Editors of a text (mdkit), table: htmlNote. */
  mdkitTableHtmlNote: string
  /** Editors of a text (mdkit), table: insert. */
  mdkitTableInsert: string
  /** Editors of a text (mdkit), table: update. */
  mdkitTableUpdate: string
  /** Editors of a text (mdkit), table: cancel. */
  mdkitTableCancel: string
  /** Editors of a text (mdkit), footnote: title. */
  mdkitFootnoteTitle: string
  /** Editors of a text (mdkit), footnote: add. */
  mdkitFootnoteAdd: string
  /** Editors of a text (mdkit), footnote: empty. */
  mdkitFootnoteEmpty: string
  /** Editors of a text (mdkit), footnote: noNote. */
  mdkitFootnoteNoNote: string
  /** Editors of a text (mdkit), footnote: noRef. */
  mdkitFootnoteNoRef: string
  /** Editors of a text (mdkit), footnote: refs. */
  mdkitFootnoteRefs: string
  /** Editors of a text (mdkit), footnote: label. */
  mdkitFootnoteLabel: string
  /** Editors of a text (mdkit), footnote: text. */
  mdkitFootnoteText: string
  /** Editors of a text (mdkit), footnote: rename. */
  mdkitFootnoteRename: string
  /** Editors of a text (mdkit), footnote: remove. */
  mdkitFootnoteRemove: string
  /** Editors of a text (mdkit), footnote: removeAsk. */
  mdkitFootnoteRemoveAsk: string
  /** Editors of a text (mdkit), footnote: removeYes. */
  mdkitFootnoteRemoveYes: string
  /** Editors of a text (mdkit), footnote: insert. */
  mdkitFootnoteInsert: string
  /** Editors of a text (mdkit), footnote: useHere. */
  mdkitFootnoteUseHere: string
  /** Editors of a text (mdkit), footnote: here. */
  mdkitFootnoteHere: string
  /** Editors of a text (mdkit), footnote: save. */
  mdkitFootnoteSave: string
  /** Editors of a text (mdkit), footnote: choose. */
  mdkitFootnoteChoose: string
  /** Editors of a text (mdkit), footnote: taken. */
  mdkitFootnoteTaken: string
  /** Editors of a text (mdkit), footnote: modeWrite. */
  mdkitFootnoteModeWrite: string
  /** Editors of a text (mdkit), footnote: modeSplit. */
  mdkitFootnoteModeSplit: string
  /** Editors of a text (mdkit), footnote: modePreview. */
  mdkitFootnoteModePreview: string
  /** Editors of a text (mdkit), footnote: done. */
  mdkitFootnoteDone: string
  /** Editors of a text (mdkit), footnote: cancel. */
  mdkitFootnoteCancel: string
  /** Editors of a text (mdkit), markdown: write. */
  mdkitMarkdownWrite: string
  /** Editors of a text (mdkit), markdown: preview. */
  mdkitMarkdownPreview: string
  /** Editors of a text (mdkit), markdown: hint. */
  mdkitMarkdownHint: string
  /** Editors of a text (mdkit), markdown: heading. */
  mdkitMarkdownHeading: string
  /** Editors of a text (mdkit), markdown: headingLevel. */
  mdkitMarkdownHeadingLevel: string
  /** Editors of a text (mdkit), markdown: paragraph. */
  mdkitMarkdownParagraph: string
  /** Editors of a text (mdkit), markdown: help. */
  mdkitMarkdownHelp: string
  /** Editors of a text (mdkit), markdown: footnote. */
  mdkitMarkdownFootnote: string
  /** Editors of a text (mdkit), markdown: include. */
  mdkitMarkdownInclude: string
  /** Editors of a text (mdkit), markdown: shortcuts. */
  mdkitMarkdownShortcuts: string
  /** Editors of a text (mdkit), markdown: guide. */
  mdkitMarkdownGuide: string
  /** Editors of a text (mdkit), markdown: close. */
  mdkitMarkdownClose: string
  /** Editors of a text (mdkit), markdown: headingSmaller. */
  mdkitMarkdownHeadingSmaller: string
  /** Editors of a text (mdkit), markdown: headingBigger. */
  mdkitMarkdownHeadingBigger: string
  /** Editors of a text (mdkit), markdown: headingLevels. */
  mdkitMarkdownHeadingLevels: string
  /** Editors of a text (mdkit), markdown: cleanBlock. */
  mdkitMarkdownCleanBlock: string
  /** Editors of a text (mdkit), markdown: taskList. */
  mdkitMarkdownTaskList: string
  /** Editors of a text (mdkit), markdown: exitFullscreen. */
  mdkitMarkdownExitFullscreen: string
  /** Editors of a text (mdkit), markdown: tipPictures. */
  mdkitMarkdownTipPictures: string
  /** Editors of a text (mdkit), markdown: tipFootnote. */
  mdkitMarkdownTipFootnote: string
  /** Editors of a text (mdkit), markdown: tipLists. */
  mdkitMarkdownTipLists: string
  /** Editors of a text (mdkit), markdown: tipTables. */
  mdkitMarkdownTipTables: string
  /** Editors of a text (mdkit), markdown: tipFormulas. */
  mdkitMarkdownTipFormulas: string
  /** Editors of a text (mdkit), markdown: sideBySide. */
  mdkitMarkdownSideBySide: string
  /** Editors of a text (mdkit), markdown: previewOnly. */
  mdkitMarkdownPreviewOnly: string
  /** Editors of a text (mdkit), markdown: table. */
  mdkitMarkdownTable: string
  /** Editors of a text (mdkit), markdown: rule. */
  mdkitMarkdownRule: string
  /** Editors of a text (mdkit), markdown: fullscreen. */
  mdkitMarkdownFullscreen: string
  /** Editors of a text (mdkit), markdown: helpUrl. */
  mdkitMarkdownHelpUrl: string
  /** Editors of a text (mdkit), data: button. */
  mdkitDataButton: string
  /** Editors of a text (mdkit), data: title. */
  mdkitDataTitle: string
  /** Editors of a text (mdkit), data: search. */
  mdkitDataSearch: string
  /** Editors of a text (mdkit), data: all. */
  mdkitDataAll: string
  /** Editors of a text (mdkit), data: sheets. */
  mdkitDataSheets: string
  /** Editors of a text (mdkit), data: charts. */
  mdkitDataCharts: string
  /** Editors of a text (mdkit), data: sheet. */
  mdkitDataSheet: string
  /** Editors of a text (mdkit), data: chart. */
  mdkitDataChart: string
  /** Editors of a text (mdkit), data: newSheet. */
  mdkitDataNewSheet: string
  /** Editors of a text (mdkit), data: newChart. */
  mdkitDataNewChart: string
  /** Editors of a text (mdkit), data: open. */
  mdkitDataOpen: string
  /** Editors of a text (mdkit), data: none. */
  mdkitDataNone: string
  /** Editors of a text (mdkit), data: off. */
  mdkitDataOff: string
  /** Editors of a text (mdkit), data: hint. */
  mdkitDataHint: string
  /** Editors of a text (mdkit), data: missing. */
  mdkitDataMissing: string
  /** Editors of a text (mdkit), data: cancel. */
  mdkitDataCancel: string
  /** Editors of a text (mdkit), data: remove. */
  mdkitDataRemove: string
  /** Editors of a text (mdkit), data: make. */
  mdkitDataMake: string
  /** Editors of a text (mdkit), data: scope. */
  mdkitDataScope: string
  /** Editors of a text (mdkit), data: name. */
  mdkitDataName: string
  /** Editors of a text (mdkit), data: caption. */
  mdkitDataCaption: string
  /** Editors of a text (mdkit), data: makeGo. */
  mdkitDataMakeGo: string
  /** Editors of a text (mdkit), data: makeHint. */
  mdkitDataMakeHint: string
  /** Editors of a text (mdkit), data: options. */
  mdkitDataOptions: string
  /** Editors of a text (mdkit), data: columns. */
  mdkitDataColumns: string
  /** Editors of a text (mdkit), data: maxRows. */
  mdkitDataMaxRows: string
  /** Editors of a text (mdkit), data: size. */
  mdkitDataSize: string
  /** Editors of a text (mdkit), data: apply. */
  mdkitDataApply: string
  /** Editors of a text (mdkit), card: button. */
  mdkitCardButton: string
  /** Editors of a text (mdkit), card: title. */
  mdkitCardTitle: string
  /** Editors of a text (mdkit), card: search. */
  mdkitCardSearch: string
  /** Editors of a text (mdkit), card: useAddress. */
  mdkitCardUseAddress: string
  /** Editors of a text (mdkit), card: unread. */
  mdkitCardUnread: string
  /** Editors of a text (mdkit), card: none. */
  mdkitCardNone: string
  /** Editors of a text (mdkit), card: hint. */
  mdkitCardHint: string
  /** Editors of a text (mdkit), card: cancel. */
  mdkitCardCancel: string
  /** Editors of a text (mdkit), card: remove. */
  mdkitCardRemove: string
  /** Editors of a text (mdkit), card: pages. */
  mdkitCardPages: string
  /** Editors of a text (mdkit), card: posts. */
  mdkitCardPosts: string
  /** Editors of a text (mdkit), link: title. */
  mdkitLinkTitle: string
  /** Editors of a text (mdkit), link: address. */
  mdkitLinkAddress: string
  /** Editors of a text (mdkit), link: search. */
  mdkitLinkSearch: string
  mdkitFacetChoose: string
  mdkitFacetSearch: string
  mdkitFacetClear: string
  mdkitLinkIcon: string
  mdkitSearchResults: string
  mdkitRecent: string
  mdkitLinkText: string
  mdkitLinkTextHint: string
  /** Editors of a text (mdkit), link: newTab. */
  mdkitLinkNewTab: string
  /** Editors of a text (mdkit), link: apply. */
  mdkitLinkApply: string
  /** Editors of a text (mdkit), link: remove. */
  mdkitLinkRemove: string
  /** Editors of a text (mdkit), link: cancel. */
  mdkitLinkCancel: string
  /** Editors of a text (mdkit), link: none. */
  mdkitLinkNone: string
  /** Editors of a text (mdkit), link: pages. */
  mdkitLinkPages: string
  /** Editors of a text (mdkit), link: posts. */
  mdkitLinkPosts: string
  /** Editors of a text (mdkit), blocks: formula. */
  mdkitBlocksFormula: string
  /** Editors of a text (mdkit), blocks: formulaTitle. */
  mdkitBlocksFormulaTitle: string
  /** The formula panel: the search of the palette of the formula. */
  mdkitBlocksPaletteSearch: string
  /** The formula panel: the help of a tab of the palette. */
  mdkitBlocksPaletteHelp: string
  /** The formula panel: the recent buttons of the palette. */
  mdkitBlocksPaletteRecent: string
  /** The formula panel: an example of the help put in the formula. */
  mdkitBlocksPaletteUse: string
  /** The formula panel: the link to the guide of the formulas. */
  mdkitBlocksPaletteGuide: string
  /** The formula panel: the gaps left in a formula ({n}). */
  mdkitBlocksPaletteGaps: string
  mdkitBlocksErrorShow: string
  mdkitBlocksErrorUse: string
  mdkitBlocksExpand: string
  mdkitBlocksShrink: string
  /** Editors of a text (mdkit), blocks: citation. */
  mdkitBlocksCitation: string
  /** Editors of a text (mdkit), blocks: citationTitle. */
  mdkitBlocksCitationTitle: string
  /** Editors of a text (mdkit), blocks: citationKey. */
  mdkitBlocksCitationKey: string
  /** Editors of a text (mdkit), blocks: citationLocator. */
  mdkitBlocksCitationLocator: string
  /** Editors of a text (mdkit), blocks: citationPrefix. */
  mdkitBlocksCitationPrefix: string
  /** Editors of a text (mdkit), blocks: citationSuffix. */
  mdkitBlocksCitationSuffix: string
  /** Editors of a text (mdkit), blocks: citationNone. */
  mdkitBlocksCitationNone: string
  /** Editors of a text: the panel of the editor (the studio). */
  editor: string
  /** Editors of a text: the studio (the editor and its panels in a dock). */
  studio: string
  /** Editors of a text: the button that opens the studio. */
  studioOpen: string
  /** Editors of a text, the studio: a panel floated. */
  studioFloat: string
  /** Editors of a text: in its place, while it is in the studio. */
  studioHere: string
  /** Editors of a text: the panel of the headings of the text (its structure). */
  editorStructure: string
  /** Editors of a text: the structure, no headings. */
  editorStructureNone: string
  /** Editors of a text: a table collapsed in the editor: its card's title. */
  editorCollapsedTable: string
  /** Editors of a text: a Sheet collapsed in the editor: its card's title. */
  editorCollapsedSheet: string
  /** Editors of a text: the size of a table collapsed ({rows}, {cols}). */
  editorCollapsedSize: string
  /** Editors of a text: the formulas of a table collapsed ({n}). */
  editorCollapsedFormulas: string
  /** Editors of a text: a table collapsed whose data are fixed. */
  editorCollapsedPinned: string
  /** Editors of a text: a table collapsed: open it in the table builder. */
  editorCollapsedOpen: string
  /** Editors of a text: a table collapsed: show it whole, for this edit. */
  editorCollapsedShow: string
  /** Editors of a text: a table collapsed: no longer collapsed. */
  editorCollapsedUncollapse: string
  editorFieldInsert: string
  editorFieldSearch: string
  editorFieldPreview: string
  editorFieldNone: string
  /** Editors of a text: the note of a table collapsed in the preview of the editor. */
  editorCollapsedNote: string
  /** Editors of a text: the panel of the footnotes of the text. */
  editorNotes: string
  /** Editors of a text: the panel of the notes, none. */
  editorNotesNone: string
  /** Editors of a text: the panel of the notes, a new note. */
  editorNoteNew: string
  /** Editors of a text: a note, edited. */
  editorNoteEdit: string
  /** Editors of a text: a reference to a note that has no text. */
  editorNoteNoText: string
  /** Editors of a text: a note no reference in the text points at. */
  editorNoteNoRef: string
  /** Editors of a text: the panel of the citations of the text. */
  editorCitations: string
  /** Editors of a text: the panel of the citations, none. */
  editorCitationsNone: string
  /** Editors of a text: the panel of the citations, a new citation. */
  editorCitationNew: string
  /** Editors of a text: a citation, edited. */
  editorCitationEdit: string
  /** The words of the text, in the footer of the editor. */
  editorWords: string
  /** The characters of the text, in the footer of the editor. */
  editorCharacters: string
  /** The tab of the source of a text of Markdown, beside the editor's others. */
  editorSource: string
  /** Editors of a text, annotations: the title of the panel. */
  annotTitle: string
  /** Editors of a text, annotations: a note at a point. */
  annotNote: string
  /** Editors of a text, annotations: a highlight of a passage. */
  annotHighlight: string
  /** Editors of a text, annotations: the field of the note. */
  annotWrite: string
  /** Editors of a text, annotations: the button that makes it. */
  annotSave: string
  /** Editors of a text, annotations: the button that gives up. */
  annotCancel: string
  /** Editors of a text, annotations: the conversation of one. */
  annotReply: string
  /** Editors of a text, annotations: marks one resolved. */
  annotResolve: string
  /** Editors of a text, annotations: opens one again. */
  annotReopen: string
  /** Editors of a text, annotations: deletes one's own. */
  annotDelete: string
  /** Editors of a text, annotations: the filter: the open ones. */
  annotOpen: string
  /** Editors of a text, annotations: the filter: the resolved ones. */
  annotResolved: string
  /** Editors of a text, annotations: the state of one resolved. */
  annotStatusResolved: string
  /** Editors of a text, annotations: the kind underline. */
  annotUnderline: string
  /** Editors of a text, annotations: the kind strike. */
  annotStrike: string
  /** Editors of a text, annotations: the kind insert. */
  annotInsert: string
  /** Editors of a text, annotations: the kind replace. */
  annotReplace: string
  /** Editors of a text, annotations: the text a suggestion suggests. */
  annotSuggestion: string
  /** Editors of a text, annotations: applies a suggestion. */
  annotAccept: string
  /** Editors of a text, annotations: rejects a suggestion. */
  annotReject: string
  /** Editors of a text, annotations: the state of one rejected. */
  annotStatusRejected: string
  /** Annotations, the tabs of their states: the open ones. */
  annotStateOpen: string
  /** Annotations, the tabs of their states: the resolved ones. */
  annotStateResolved: string
  /** Annotations, the tabs of their states: the rejected ones. */
  annotStateRejected: string
  /** Annotations, the tabs of their states: all. */
  annotStateAll: string
  /** Annotations: the button of the bar of their filters. */
  annotFilters: string
  /** Editors of a text, citations: the tab of the references. */
  citeTabReference: string
  /** Editors of a text, citations: the search of a source. */
  citeSearch: string
  /** Editors of a text, citations: opens the next level of an item. */
  citeOpen: string
  /** Editors of a text, citations: a citation in the text. */
  citeInText: string
  /** Editors of a text, citations: no item. */
  citeNothing: string
  /** Editors of a text, annotations: the filter of the state. */
  annotFilterState: string
  /** Editors of a text, annotations: the filter of the author. */
  annotFilterAuthor: string
  /** Editors of a text, annotations: the filter of the kind. */
  annotFilterKind: string
  /** Editors of a text, annotations: the filter of when made. */
  annotFilterPeriod: string
  /** Editors of a text, annotations: the filter of the text (the note, the passage). */
  annotFilterText: string
  /** Editors of a text, annotations: the filter of the replies. */
  annotFilterReplies: string
  /** Editors of a text, annotations: the filter of the place (in the text, loose). */
  annotFilterPlace: string
  /** Editors of a text, annotations: the filter of the reader own. */
  annotFilterMine: string
  /** Editors of a text, annotations: the state of one open. */
  annotStatusOpen: string
  /** Editors of a text, annotations: with replies. */
  annotWithReplies: string
  /** Editors of a text, annotations: without replies. */
  annotWithoutReplies: string
  /** Editors of a text, annotations: found in the text. */
  annotPlaced: string
  /** Editors of a text, annotations: not found in the text. */
  annotLooseShort: string
  /** Editors of a text, annotations: only the reader own. */
  annotMineOnly: string
  /** Editors of a text, annotations: the filter: all. */
  annotAll: string
  /** Editors of a text, annotations: the filter: every author. */
  annotAllAuthors: string
  /** Editors of a text, annotations: the ones not found in the text. */
  annotLoose: string
  /** Editors of a text, annotations: none. */
  annotNone: string
  /** Editors of a text, annotations: how to annotate. */
  annotHint: string
  /** Editors of a text, annotations: how many answers. */
  annotReplies: string
  /** Editors of a text (mdkit), blocks: latex. */
  mdkitBlocksLatex: string
  /** Editors of a text (mdkit), blocks: inline. */
  mdkitBlocksInline: string
  /** Editors of a text (mdkit), blocks: block. */
  mdkitBlocksBlock: string
  /** Editors of a text (mdkit), blocks: preview. */
  mdkitBlocksPreview: string
  /** Editors of a text (mdkit), blocks: diagram. */
  mdkitBlocksDiagram: string
  /** Editors of a text (mdkit), blocks: diagramTitle. */
  mdkitBlocksDiagramTitle: string
  /** Editors of a text (mdkit), blocks: source. */
  mdkitBlocksSource: string
  /** Editors of a text (mdkit), blocks: details. */
  mdkitBlocksDetails: string
  /** Editors of a text (mdkit), blocks: insert. */
  mdkitBlocksInsert: string
  /** Editors of a text (mdkit), blocks: update. */
  mdkitBlocksUpdate: string
  /** Editors of a text (mdkit), blocks: remove. */
  mdkitBlocksRemove: string
  /** Editors of a text (mdkit), blocks: cancel. */
  mdkitBlocksCancel: string
  /** Editors of a text (mdkit), blocks: invalid. */
  mdkitBlocksInvalid: string
  /** Editors of a text (mdkit), blocks: guide. */
  mdkitBlocksGuide: string
  /** Editors of a text (mdkit), blocks: editorGuide. */
  mdkitBlocksEditorGuide: string
  /** Editors of a text (mdkit), help dialog: title. */
  mdkitHelpTitle: string
  /** Editors of a text (mdkit), help dialog: open. */
  mdkitHelpOpen: string
  /** Editors of a text (mdkit), help dialog: close. */
  mdkitHelpClose: string
  /** Editors of a text (mdkit), help dialog: failed. */
  mdkitHelpFailed: string
  /** Editors of a text (mdkit), help dialog: back. */
  mdkitHelpBack: string
  /** Editors of a text (mdkit), buttons and tabs: buttons. */
  mdkitWidgetsButtons: string
  /** Editors of a text (mdkit), buttons and tabs: tabs. */
  mdkitWidgetsTabs: string
  /** Editors of a text (mdkit), buttons and tabs: align. */
  mdkitWidgetsAlign: string
  /** Editors of a text (mdkit), buttons and tabs: start. */
  mdkitWidgetsStart: string
  /** Editors of a text (mdkit), buttons and tabs: center. */
  mdkitWidgetsCenter: string
  /** Editors of a text (mdkit), buttons and tabs: end. */
  mdkitWidgetsEnd: string
  /** Editors of a text (mdkit), buttons and tabs: stretch. */
  mdkitWidgetsStretch: string
  /** Editors of a text (mdkit), buttons and tabs: add. */
  mdkitWidgetsAdd: string
  /** Editors of a text (mdkit), buttons and tabs: addTab. */
  mdkitWidgetsAddTab: string
  /** Editors of a text (mdkit), buttons and tabs: link. */
  mdkitWidgetsLink: string
  /** Editors of a text (mdkit), buttons and tabs: choose. */
  mdkitWidgetsChoose: string
  /** Editors of a text (mdkit), buttons and tabs: title. */
  mdkitWidgetsTitle: string
  /** Editors of a text (mdkit), buttons and tabs: titleHint. */
  mdkitWidgetsTitleHint: string
  /** Editors of a text (mdkit), buttons and tabs: description. */
  mdkitWidgetsDescription: string
  /** Editors of a text (mdkit), buttons and tabs: color. */
  mdkitWidgetsColor: string
  /** Editors of a text (mdkit), buttons and tabs: iconLeft. */
  mdkitWidgetsIconLeft: string
  /** Editors of a text (mdkit), buttons and tabs: iconRight. */
  mdkitWidgetsIconRight: string
  /** Editors of a text (mdkit), buttons and tabs: icons. */
  mdkitWidgetsIcons: string
  /** Editors of a text (mdkit), buttons and tabs: up. */
  mdkitWidgetsUp: string
  /** Editors of a text (mdkit), buttons and tabs: down. */
  mdkitWidgetsDown: string
  /** Editors of a text (mdkit), buttons and tabs: left. */
  mdkitWidgetsLeft: string
  /** Editors of a text (mdkit), buttons and tabs: right. */
  mdkitWidgetsRight: string
  /** Editors of a text (mdkit), buttons and tabs: remove. */
  mdkitWidgetsRemove: string
  /** Editors of a text (mdkit), buttons and tabs: removeAll. */
  mdkitWidgetsRemoveAll: string
  /** Editors of a text (mdkit), buttons and tabs: cancel. */
  mdkitWidgetsCancel: string
  /** Editors of a text (mdkit), buttons and tabs: insert. */
  mdkitWidgetsInsert: string
  /** Editors of a text (mdkit), buttons and tabs: update. */
  mdkitWidgetsUpdate: string
  /** Editors of a text (mdkit), buttons and tabs: preview. */
  mdkitWidgetsPreview: string
  mdkitWidgetsOpen: string
  mdkitWidgetsGroup: string
  /** Editors of a text (mdkit), buttons and tabs: newTab. */
  mdkitWidgetsNewTab: string
  /** Editors of a text (mdkit), buttons and tabs: tab. */
  mdkitWidgetsTab: string
  /** Editors of a text (mdkit), buttons and tabs: content. */
  mdkitWidgetsContent: string
  /** Editors of a text (mdkit), buttons and tabs: noLink. */
  mdkitWidgetsNoLink: string
  /** Editors of a text (mdkit), buttons and tabs: default. */
  mdkitWidgetsDefault: string
  /** Editors of a text (mdkit), buttons and tabs: primary. */
  mdkitWidgetsPrimary: string
  /** Editors of a text (mdkit), buttons and tabs: secondary. */
  mdkitWidgetsSecondary: string
  /** Editors of a text (mdkit), buttons and tabs: success. */
  mdkitWidgetsSuccess: string
  /** Editors of a text (mdkit), buttons and tabs: info. */
  mdkitWidgetsInfo: string
  /** Editors of a text (mdkit), buttons and tabs: warning. */
  mdkitWidgetsWarning: string
  /** Editors of a text (mdkit), buttons and tabs: error. */
  mdkitWidgetsError: string
}
