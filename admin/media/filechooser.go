package media

import (
	"errors"
	"fmt"
	"mime/multipart"
	"sort"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/media/base"
	"github.com/go-rvq/rvq/admin/media/media_library"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/vue"
	"github.com/go-rvq/rvq/x/i18n"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func fileChooser(p *presets.Builder, mb *Builder) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		msgr := i18n.MustGetModuleMessages(ctx.Context(), I18nMediaLibraryKey, Messages_en_US).(*Messages)
		field := ctx.R.FormValue("field")
		cfg := mb.cfgOf(ctx.R.FormValue("cfg"))

		portalName := mainPortalName(field)

		// the search and the filters of the dialog: posted by its own event
		// (the page is not navigated), all of them each time
		search := web.Plaid().
			EventFunc(imageSearchEvent).
			Query("field", field).
			FieldValue("cfg", h.JSONString(cfg)).
			FieldValue(searchKeywordName(field), web.Var("fc.keyword || ''")).
			FieldValue("type", web.Var("fc.type")).
			FieldValue("order_by", web.Var("fc.order")).
			FieldValue("hidden", web.Var("fc.hidden")).
			Go()
		filterSelect := func(label, model string, items []map[string]string) h.HTMLComponent {
			return VCol(
				VSelect().Items(items).ItemTitle("text").ItemValue("value").
					Label(label).
					Attr("v-model", model).
					Attr("@update:model-value", search).
					Density(DensityCompact).Variant(FieldVariantOutlined).HideDetails(true),
			).Cols(12).Sm(6)
		}
		// the type: only for a field of any file (one of a type has it fixed)
		var typeFilter h.HTMLComponent
		if cfg.AllowType == "" && len(cfg.Sizes) == 0 {
			typeFilter = filterSelect(msgr.FileType, "fc.type", []map[string]string{
				{"text": msgr.All, "value": "all"},
				{"text": msgr.Images, "value": "image"},
				{"text": msgr.Videos, "value": "video"},
				{"text": msgr.Files, "value": "file"},
			})
		}

		body := VCard(
			web.Scope(
				VRow(
					VCol(
						VTextField().
							PrependInnerIcon("mdi-magnify").
							Label(msgr.Search).
							Clearable(true).
							HideDetails(true).
							Density(DensityCompact).
							Variant(FieldVariantOutlined).
							Attr("v-model", "fc.keyword").
							Attr("@keyup.enter", search).
							Attr("@click:clear", "fc.keyword = ''; "+search),
					).Cols(12),
					typeFilter,
					filterSelect(msgr.OrderBy, "fc.order", []map[string]string{
						{"text": msgr.UploadedAtDESC, "value": "created_at_desc"},
						{"text": msgr.UploadedAt, "value": "created_at"},
					}),
					filterSelect(msgr.MediaLibraryHidden, "fc.hidden", []map[string]string{
						{"text": msgr.NotHidden, "value": ""},
						{"text": msgr.OnlyHidden, "value": "only"},
						{"text": msgr.IncludeHidden, "value": "all"},
					}),
				).Dense(true).Class("px-4 pt-4"),
			).LocalsInit(`{keyword: "", type: "all", order: "created_at_desc", hidden: ""}`).Slot("{ locals: fc }"),
			web.Portal().Name(deleteConfirmPortalName(field)),
			web.Portal(
				fileChooserDialogContent(mb, field, ctx, cfg),
			).Name(dialogContentPortalName(field)),
		)

		d := p.DialogPortal(portalName).
			SetScrollable(true)

		cb := &presets.ContentComponentBuilder{
			Title: msgr.ChooseAFile,
			Overlay: &presets.ContentComponentBuilderOverlay{
				Mode: actions.Dialog,
			},
			Body: body,
		}

		d.Respond(ctx, &r, cb.BuildOverlay())
		return
	}
}

func fileChooserDialogContent(mb *Builder, field string, ctx *web.EventContext,
	cfg *media_library.MediaBoxConfig,
) h.HTMLComponent {
	db := mb.db
	msgr := GetMessages(ctx.Context())

	keyword := ctx.R.FormValue(searchKeywordName(field))

	type selectItem struct {
		Text  string
		Value string
	}
	const (
		orderByKey           = "order_by"
		orderByCreatedAt     = "created_at"
		orderByCreatedAtDESC = "created_at_desc"
		hiddenKey            = "hidden"
		hiddenOnly           = "only"
		hiddenAll            = "all"

		typeKey   = "type"
		typeAll   = "all"
		typeImage = "image"
		typeVideo = "video"
		typeFile  = "file"
	)
	// the filters: the dialog's events post them, the library's page has them
	// in its address
	orderByVal := ctx.R.FormValue(orderByKey)
	typeVal := ctx.R.FormValue(typeKey)
	hiddenVal := ctx.R.FormValue(hiddenKey)

	var files []*media_library.MediaLibrary
	wh := db.Model(&media_library.MediaLibrary{})

	switch orderByVal {
	case orderByCreatedAt:
		wh = wh.Order("created_at")
	default:
		orderByVal = orderByCreatedAtDESC
		wh = wh.Order("created_at DESC")
	}

	switch typeVal {
	case typeImage:
		wh = wh.Where("selected_type = ?", media_library.ALLOW_TYPE_IMAGE)
	case typeVideo:
		wh = wh.Where("selected_type = ?", media_library.ALLOW_TYPE_VIDEO)
	case typeFile:
		wh = wh.Where("selected_type = ?", media_library.ALLOW_TYPE_FILE)
	default:
		typeVal = typeAll
	}

	switch hiddenVal {
	case hiddenOnly:
		wh = wh.Where("hidden")
	case hiddenAll:
	default:
		wh = wh.Where("not hidden")
	}

	currentPageInt, _ := strconv.Atoi(ctx.R.FormValue(currentPageName(field)))
	if currentPageInt == 0 {
		currentPageInt = 1
	}

	if len(cfg.Sizes) > 0 {
		cfg.AllowType = media_library.ALLOW_TYPE_IMAGE
	}

	if len(cfg.AllowType) > 0 {
		wh = wh.Where("selected_type = ?", cfg.AllowType)
	}

	if len(keyword) > 0 {
		wh = wh.Where("file ILIKE ?", fmt.Sprintf("%%%s%%", keyword))
	}

	var count int64
	err := wh.Count(&count).Error
	if err != nil {
		panic(err)
	}
	perPage := mb.mediaLibraryPerPage
	pagesCount := int(count/int64(perPage) + 1)
	if count%int64(perPage) == 0 {
		pagesCount--
	}

	wh = wh.Limit(perPage).Offset((currentPageInt - 1) * perPage)
	err = wh.Find(&files).Error
	if err != nil {
		panic(err)
	}

	fileAccept := "*/*"
	if cfg.AllowType == media_library.ALLOW_TYPE_IMAGE {
		fileAccept = "image/*"
	}

	// the cards in a grid by the room there is (a dialog is narrower than the
	// window the breakpoints measure): no text cut
	row := VRow(
		h.If(mb.uploadIsAllowed(ctx.R) == nil,
			VCol(
				h.Label("").Children(
					VCard(
						VIcon("mdi-cloud-upload").Size(SizeLarge),
						VCardTitle(h.Text(msgr.UploadFiles)).Class("text-wrap text-center"),
						h.Input("").
							Attr("accept", fileAccept).
							Type("file").
							Attr("multiple", true).
							Style("display:none").
							// the images through the editor first (EditOnUpload,
							// or the switch "Edit before uploading")
							// each checked first by the page's guard (guardScript)
							Attr("@change",
								"let files = [...$event.target.files]; $event.target.value = ''; "+
									guardScript("files", uploadThroughEditor(cfg, "files", uploadSend(field, cfg), false, "locals.fileChooserEdit"))),
						// the editor on the images chosen, before they are sent
						h.If(!cfg.EditOnUpload && (cfg.AllowType == "" || cfg.AllowType == media_library.ALLOW_TYPE_IMAGE),
							h.Div(
								VSwitch().
									Attr("v-model", "locals.fileChooserEdit").
									Label(msgr.EditBeforeUpload).
									Density(DensityCompact).
									HideDetails(true).
									Color(ColorPrimary).
									Attr("data-media-edit-before-upload", true),
							).Attr("@click.stop", "void 0").Class("mt-1"),
						),
					).
						Height(200).
						Class("d-flex flex-column align-center justify-center pa-4").
						Attr("role", "button").
						Attr("v-ripple", true),
				),
			).
				Class("pa-0"),

			// a photo of the camera (vx-webcam), uploaded as the files are:
			// for a field of images, or of any file
			h.If(cfg.AllowType == "" || cfg.AllowType == media_library.ALLOW_TYPE_IMAGE,
				VCol(
					VCard(
						VIcon("mdi-camera").Size(SizeLarge),
						VCardTitle(h.Text(msgr.TakePhoto)).Class("text-wrap text-center"),
					).
						Height(200).
						Class("d-flex flex-column align-center justify-center pa-4").
						Attr("role", "button").
						Attr("v-ripple", true).
						Attr("data-media-camera", true).
						Attr("@click", "locals.fileChooserCamera = true"),
					VDialog(
						VCard(
							// only while open: closed, it is unmounted and its
							// camera stopped
							h.Tag("vx-webcam").
								Attr("v-if", "locals.fileChooserCamera").
								Attr("closable", true).
								Attr("@close", "locals.fileChooserCamera = false").
								// the photo in the editor before it is sent ("Take
								// another": the camera again)
								Attr("@photo-taken",
									"locals.fileChooserCamera = false; "+
										uploadThroughEditor(cfg,
											"[new window.File([$event.data], 'photo-' + Date.now() + '.jpg', {type: $event.data.type || 'image/jpeg'})]",
											uploadSend(field, cfg), true, "")),
						).Attr(":style", "$vuetify.display.smAndDown ? {height: '100%'} : {height: 'min(80vh, 720px)'}"),
					).
						Attr("v-model", "locals.fileChooserCamera").
						MaxWidth("960px").
						// over every dialog it is opened from (the chooser, the
						// dialog of a record); a phone's: the whole screen
						ZIndex(CameraZIndex).
						Attr(":fullscreen", "$vuetify.display.smAndDown").
						Attr("data-media-camera-dialog", true),
				).
					Class("pa-0"),
			),

			VCol(
				VCard(
					VProgressCircular().
						Color("primary").
						Indeterminate(true),
				).
					Class("d-flex align-center justify-center").
					Height(200),
			).
				Attr("v-for", "f in locals.fileChooserUploadingFiles").
				Class("pa-0"),
		),
	)

	initCroppingVars := []string{fileCroppingVarName(uuid.Nil) + ": false"}

	row.Style("display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 12px; margin: 0")
	for i, f := range files {
		_, needCrop := mergeNewSizes(f, cfg)
		croppingVar := fileCroppingVarName(f.ID)
		initCroppingVars = append(initCroppingVars, fmt.Sprintf("%s: false", croppingVar))
		imgClickVars := fmt.Sprintf("vars.mediaShow = '%s'; vars.mediaName = '%s'; vars.isImage = %s", f.File.URL(), f.File.FileName, strconv.FormatBool(isPicture(f.File.FileName)))

		var (
			links h.HTMLComponent
		)

		if f.SelectedType == media_library.ALLOW_TYPE_IMAGE {
			var (
				items     []map[string]string
				sizeNames []string
			)

			if sizes := f.GetMediaOption().Sizes; len(sizes) > 0 {
				for name := range sizes {
					sizeNames = append(sizeNames, name)
				}
				sort.Slice(sizeNames, func(i, j int) bool {
					return sizes[sizeNames[i]].Width < sizes[sizeNames[j]].Width &&
						sizes[sizeNames[i]].Height < sizes[sizeNames[j]].Height
				})

				for _, name := range sizeNames {
					s := sizes[name]
					var url string
					if name == "default" {
						url = f.File.URL()
					} else {
						url = f.File.URL(name)
					}
					items = append(items, map[string]string{
						"label": fmt.Sprintf(`%s (%dx%d) %s`, name, s.Width, s.Height, base.ByteCountSI(f.File.FileSizes[name])),
						"uri":   url,
					})
				}
			}

			items = append(items,
				map[string]string{
					"label": fmt.Sprintf("original (%dx%d) %s", f.File.Width, f.File.Height, base.ByteCountSI(f.File.FileSizes["original"])),
					"uri":   f.File.URL("original"),
				},
			)

			links = vue.UserComponent(
				VMenu(
					web.Slot(
						VBtn("").
							Icon("mdi-link").
							Attr("v-bind", "props").
							AppendIcon("mdi-chevron-down"),
					).Name("activator").Scope("{ props }"),
					VList(
						VListItem(
							VListItemTitle(h.RawHTML(`{{ item.label }}`)),
						).
							PrependIcon("mdi-content-copy").
							Attr("v-for", "item in items").
							Attr("@click", `copyToClipboard(item.uri)`).
							Attr("@click.middle", `(e) => e.view.window.open(item.uri, "_blank")`),
					).Density("compact"),
				),
			).Scope("items", items)
		} else {
			links = VBtn("").
				Title(msgr.CopyLink).
				Icon("mdi-link").
				Attr("@click", fmt.Sprintf(`(e) => copy(e, %q)`, f.File.URL())).
				Attr("@click.middle", fmt.Sprintf(`(e) => e.view.window.open(%q, "_blank")`, f.File.URL()))
		}

		row.AppendChild(
			VCol(
				VCard(
					h.Div(
						h.If(
							isPicture(f.File.FileName),
							VImg(
								h.If(needCrop,
									h.Div(
										VProgressCircular().Indeterminate(true),
										h.Span(msgr.Cropping).Class("text-h6 pl-2"),
									).Class("d-flex align-center justify-center v-card--reveal white--text").
										Style("height: 100%; background: rgba(0, 0, 0, 0.5)").
										Attr("v-if", fmt.Sprintf("locals.%s", croppingVar)),
								),
							).Src(f.File.URL(media_library.QorPreviewSizeName)).Height(200),
							// .Contain(true),
						).Else(
							fileThumb(f.File.FileName),
						),
					).AttrIf("role", "button", field != mediaLibraryListField).
						AttrIf("@click", web.Plaid().
							BeforeScript(fmt.Sprintf("locals.%s = true", croppingVar)).
							EventFunc(chooseFileEvent).
							Query("field", field).
							Query("id", fmt.Sprint(f.ID)).
							FieldValue("cfg", h.JSONString(cfg)).
							Go(), field != mediaLibraryListField).
						AttrIf("@click", imgClickVars, field == mediaLibraryListField),
					VCardText(
						h.A().Text(f.File.FileName).
							Title(f.File.FileName).
							Class("d-block text-break").
							Attr("@click", imgClickVars),
						h.Input("").
							Style("width: 100%;").
							Placeholder(msgr.DescriptionForAccessibility).
							Value(f.File.Description).
							Attr("@change", web.Plaid().
								EventFunc(updateDescriptionEvent).
								Query("field", field).
								Query("id", fmt.Sprint(f.ID)).
								FieldValue("cfg", h.JSONString(cfg)).
								FieldValue("CurrentDescription", web.Var("$event.target.value")).
								Go(),
							).Readonly(mb.updateDescIsAllowed(ctx.R, files[i]) != nil),
						h.If(base.IsImageFormat(f.File.FileName),
							fileChips(f),
						),
					),
					VCardActions(
						links,
						VSpacer(),
						h.If(mb.deleteIsAllowed(ctx.R, files[i]) == nil,
							VBtn(msgr.Delete).
								Variant(VariantText).
								Attr("@click",
									web.Plaid().
										EventFunc(deleteConfirmationEvent).
										Query("field", field).
										Query("id", fmt.Sprint(f.ID)).
										FieldValue("cfg", h.JSONString(cfg)).
										Go(),
								),
						),
					),
				),
			).Class("pa-0"),
		)
	}

	return vue.UserComponent(
		h.Div(
			VSnackbar(h.Text(msgr.DescriptionUpdated)).
				Attr("v-model", "vars.snackbarShow").
				Location("top").
				Color("primary").
				Timeout(5000),
			web.Scope(
				VContainer(
					h.If(field == mediaLibraryListField,
						VRow(
							VCol(
								VSelect().Items([]selectItem{
									{Text: msgr.All, Value: typeAll},
									{Text: msgr.Images, Value: typeImage},
									{Text: msgr.Videos, Value: typeVideo},
									{Text: msgr.Files, Value: typeFile},
								}).ItemTitle("Text").ItemValue("Value").
									Attr(web.VField(typeKey, typeVal)...).
									Attr("@update:modelValue",
										web.GET().PushState(true).
											Query(typeKey, web.Var("$event")).
											MergeQuery(true).Go(),
									).
									Density(DensityCompact).Variant(FieldVariantSolo).Class("mb-n8"),
							).Cols(3),
							VCol(
								VSelect().Items([]selectItem{
									{Text: msgr.UploadedAtDESC, Value: orderByCreatedAtDESC},
									{Text: msgr.UploadedAt, Value: orderByCreatedAt},
								}).ItemTitle("Text").ItemValue("Value").
									Attr(web.VField(orderByKey, orderByVal)...).
									Attr("@update:modelValue",
										web.GET().PushState(true).
											Query(orderByKey, web.Var("$event")).
											MergeQuery(true).Go(),
									).
									Density(DensityCompact).Variant(FieldVariantSolo).Class("mb-n8"),
							).Cols(3),
							VCol(
								VSelect().Items([]selectItem{
									{Text: msgr.NotHidden, Value: ""},
									{Text: msgr.OnlyHidden, Value: hiddenOnly},
									{Text: msgr.IncludeHidden, Value: hiddenAll},
								}).ItemTitle("Text").ItemValue("Value").
									Attr(web.VField(hiddenKey, hiddenVal)...).
									Attr("@update:modelValue",
										web.GET().PushState(true).
											Query(hiddenKey, web.Var("$event")).
											MergeQuery(true).Go(),
									).
									Density(DensityCompact).Variant(FieldVariantSolo).Class("mb-n8"),
							).Cols(3),
						).Justify("end"),
					),
					row,
					VRow(
						VCol().Cols(1),
						VCol(
							VPagination().
								Length(pagesCount).
								ModelValue(int(currentPageInt)).
								Attr("@update:modelValue", web.Plaid().
									FieldValue(currentPageName(field), web.Var("$event")).
									// the filters: kept from page to page
									FieldValue(searchKeywordName(field), keyword).
									FieldValue(typeKey, typeVal).
									FieldValue(orderByKey, orderByVal).
									FieldValue(hiddenKey, hiddenVal).
									EventFunc(imageJumpPageEvent).
									Query("field", field).
									FieldValue("cfg", h.JSONString(cfg)).
									Go()),
						).Cols(10),
					),
					VCol().Cols(1),
				).Fluid(true),
			).LocalsInit(fmt.Sprintf(`{fileChooserUploadingFiles: [], fileChooserEdit: false, %s}`, strings.Join(initCroppingVars, ", "))).Slot("{ locals }"),
			VOverlay(
				h.Img("").Attr(":src", "vars.isImage? vars.mediaShow: ''").
					Style("max-height: 80vh; max-width: 80vw; background: rgba(0, 0, 0, 0.5)"),
				h.Div(
					h.A(
						VIcon("info").Size(SizeSmall).Class("mb-1"),
						h.Text("{{vars.mediaName}}"),
					).Attr(":href", "vars.mediaShow? vars.mediaShow: ''").Target("_blank").
						Class("white--text").Style("text-decoration: none;"),
				).Class("d-flex align-center justify-center pt-2"),
			).Attr("v-if", "vars.mediaName").Attr("@click", "vars.mediaName = null").ZIndex(10),
		).Attr(web.VAssign("vars", `{snackbarShow: false, mediaShow: null, mediaName: null, isImage: false}`)...),
	)
}

func fileChips(f *media_library.MediaLibrary) h.HTMLComponent {
	g := VChipGroup().Column(true)
	text := "original"
	if f.File.Width != 0 && f.File.Height != 0 {
		text = fmt.Sprintf("%s (%dx%d)", "original", f.File.Width, f.File.Height)
	}
	if f.File.FileSizes["original"] != 0 {
		text = fmt.Sprintf("%s %s", text, base.ByteCountSI(f.File.FileSizes["original"]))
	}
	g.AppendChild(
		// its text wraps: never cut in a narrow card
		VChip(h.Text(text)).Size(SizeSmall).Class("h-auto text-wrap py-1"),
	)
	// if len(f.File.Sizes) == 0 {
	//	return g
	// }

	// for k, size := range f.File.GetSizes() {
	//	g.AppendChildren(
	//		VChip(thumbName(k, size)).XSize(SizeSmall),
	//	)
	// }
	return g
}

type uploadFiles struct {
	NewFiles []*multipart.FileHeader
}

// uploadSend is the script that posts list (the editor's: [{file, original,
// edit, cropOption}]) to the upload of the file chooser of field.
func uploadSend(field string, cfg *media_library.MediaBoxConfig) string {
	return uploadFormScript(cfg, "form") + "\n" + web.Plaid().
		BeforeScript("locals.fileChooserUploadingFiles = form.NewFiles").
		EventFunc(uploadFileEvent).
		Query("field", field).
		FieldValue("cfg", h.JSONString(cfg)).
		Go()
}

func uploadFile(b *Builder) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		field := ctx.R.FormValue("field")
		cfg := b.cfgOf(ctx.R.FormValue("cfg"))

		if err = b.uploadIsAllowed(ctx.R); err != nil {
			return
		}

		var uf uploadFiles
		ctx.MustUnmarshalForm(&uf)
		for i, fh := range uf.NewFiles {
			m := media_library.MediaLibrary{}

			// checked first (guard.go): an image, an SVG — refused, said;
			// an SVG kept rewritten, an image
			file, svg, gerr := guardHeader(fh)
			if gerr != nil {
				presets.ShowMessage(&r, gerr.Error(), "error")
				return r, nil
			}
			if svg || base.IsImageFormat(fh.Filename) {
				m.SelectedType = media_library.ALLOW_TYPE_IMAGE
			} else if base.IsVideoFormat(fh.Filename) {
				m.SelectedType = media_library.ALLOW_TYPE_VIDEO
			} else {
				m.SelectedType = media_library.ALLOW_TYPE_FILE
			}
			err = m.File.Scan(file)
			if err != nil {
				panic(err)
			}
			prepareThumb(&m, cfg.ThumbLimit(), postedThumb(ctx.R, fmt.Sprintf("NewThumb%d", i)))

			err = base.SaveUploadAndCropImage(b.uploadConfig(cfg), b.db, &m)
			if err == nil {
				err = b.afterUpload(ctx, i, &m, cfg)
			}
			if err != nil {
				presets.ShowMessage(&r, err.Error(), "error")
				return r, nil
			}
		}

		renderFileChooserDialogContent(ctx, &r, field, b, cfg)
		return
	}
}

// uploadMediaBoxes uploads the files posted (NewFiles) to the media library,
// as the field's configuration (cfg) says — its sizes —, and answers their
// media boxes (r.Data), in the order posted.
func uploadMediaBoxes(b *Builder) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		cfg := b.cfgOf(ctx.R.FormValue("cfg"))
		if err = b.uploadIsAllowed(ctx.R); err != nil {
			return
		}
		var uf uploadFiles
		ctx.MustUnmarshalForm(&uf)
		boxes := make([]media_library.MediaBox, 0, len(uf.NewFiles))
		for i, fh := range uf.NewFiles {
			m := media_library.MediaLibrary{}
			// checked first (guard.go): refused, said; an SVG kept rewritten
			file, svg, gerr := guardHeader(fh)
			if gerr != nil {
				presets.ShowMessage(&r, gerr.Error(), "error")
				return r, nil
			}
			switch {
			case svg || base.IsImageFormat(fh.Filename):
				m.SelectedType = media_library.ALLOW_TYPE_IMAGE
			case base.IsVideoFormat(fh.Filename):
				m.SelectedType = media_library.ALLOW_TYPE_VIDEO
			default:
				m.SelectedType = media_library.ALLOW_TYPE_FILE
			}
			if cfg != nil && cfg.AllowType != "" && cfg.AllowType != m.SelectedType {
				continue // not of the field's type (an image field, a pdf dropped)
			}
			if err = m.File.Scan(file); err != nil {
				return
			}
			if cfg != nil && len(cfg.Sizes) > 0 && m.SelectedType == media_library.ALLOW_TYPE_IMAGE && !svg {
				m.File.Sizes = cfg.Sizes
			}
			prepareThumb(&m, cfg.ThumbLimit(), postedThumb(ctx.R, fmt.Sprintf("NewThumb%d", i)))
			if err = base.SaveUploadAndCropImage(b.uploadConfig(cfg), b.db, &m); err == nil {
				err = b.afterUpload(ctx, i, &m, cfg)
			}
			if err != nil {
				presets.ShowMessage(&r, err.Error(), "error")
				return r, nil
			}
			boxes = append(boxes, media_library.MediaBox{
				ID:        media_library.MediaID(m.ID.String()),
				Url:       m.File.Url,
				FileName:  m.File.FileName,
				FileSizes: m.File.FileSizes,
				Width:     m.File.Width,
				Height:    m.File.Height,
			})
		}
		r.Data = boxes
		return
	}
}

// mergeNewSizes are the sizes the file m is cropped in for the field (cfg):
// the field's — a size the file has in other measures (the field's sizes
// changed) made again —, and whether there is any to make.
func mergeNewSizes(m *media_library.MediaLibrary, cfg *media_library.MediaBoxConfig) (sizes map[string]*base.Size, r bool) {
	sizes = make(map[string]*base.Size)
	for k, size := range cfg.Sizes {
		if old := m.File.Sizes[k]; old != nil && old.Width == size.Width && old.Height == size.Height {
			sizes[k] = old
			continue
		}
		sizes[k] = size
		r = true
	}
	return
}

func chooseFile(b *Builder) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		msgr := i18n.MustGetModuleMessages(ctx.Context(), I18nMediaLibraryKey, Messages_en_US).(*Messages)
		db := b.db
		field := ctx.R.FormValue("field")
		// The id of the chosen file comes from the event's own query, as it does
		// in every other handler here. ctx.Param would read the route's {id}
		// first, and this dialog opens from inside a model's edit page: the path
		// there already carries an id — of the record being edited, not of the
		// file being picked.
		id := ctx.R.FormValue("id")
		cfg := b.cfgOf(ctx.R.FormValue("cfg"))
		// a format chosen in the box: its sizes (withUsage) the crops'
		if f, ok := ctx.R.Form[chooseFormatParam]; ok {
			c := stringToCfg(ctx.R.FormValue("cfg"))
			c.Format = ""
			if len(f) > 0 {
				c.Format = f[0]
			}
			cfg = b.withUsage(c)
		}

		var m media_library.MediaLibrary
		// First, not Find: Find leaves the record zeroed and reports no error
		// when nothing matches, and a zeroed record has no ID — the Save below
		// would insert an empty one instead of updating the file that was
		// chosen, and cropping it would then read the storage directory itself.
		if err = db.First(&m, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				presets.ShowMessage(&r, msgr.ChosenFileIsGone, "error")
				return r, nil
			}
			return
		}
		sizes, needCrop := mergeNewSizes(&m, cfg)
		// a file of no thumbnail, chosen for a box that has one: made
		if limit := cfg.ThumbLimit(); limit != nil && m.SelectedType == media_library.ALLOW_TYPE_IMAGE && m.File.ThumbMax == nil {
			m.File.ThumbMax = limit
			needCrop = true
		}

		if needCrop {
			err = m.ScanMediaOptions(media_library.MediaOption{
				Sizes: sizes,
				Crop:  true,
			})
			if err != nil {
				return
			}
			err = db.Save(&m).Error
			if err != nil {
				return
			}

			err = base.SaveUploadAndCropImage(&b.Config, b.db, &m)
			if err != nil {
				presets.ShowMessage(&r, err.Error(), "error")
				return r, nil
			}
		}

		mediaBox := media_library.MediaBox{
			ID:          media_library.MediaID(m.ID.String()),
			Url:         m.File.Url,
			VideoLink:   "",
			FileName:    m.File.FileName,
			Description: m.File.Description,
			FileSizes:   m.File.FileSizes,
			Width:       m.File.Width,
			Height:      m.File.Height,
			Format:      cfg.Format,
		}

		r.UpdatePortal(
			mediaBoxThumbnailsPortalName(field),
			mediaBoxThumbnails(ctx, &mediaBox, field, cfg, false, false),
		)
		// chosen in the chooser: it closes; dropped on the box, no chooser
		// is open — the closer at hand is the form's, left open
		if ctx.R.FormValue(chooseDroppedParam) == "" {
			r.RunScript = `closer.show = false`
		}
		return
	}
}

// chooseFormatParam is the format chosen in the box (MediaBox.Format): the
// box's file cropped in it; "" the field's own sizes.
const chooseFormatParam = "format"

// chooseDroppedParam says the file was dropped on the media box (uploaded and
// chosen at once): no chooser to close.
const chooseDroppedParam = "dropped"

func searchFile(mb *Builder) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		field := ctx.R.FormValue("field")
		cfg := mb.cfgOf(ctx.R.FormValue("cfg"))

		ctx.R.Form[currentPageName(field)] = []string{"1"}

		renderFileChooserDialogContent(ctx, &r, field, mb, cfg)
		return
	}
}

func jumpPage(mb *Builder) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		field := ctx.R.FormValue("field")
		cfg := mb.cfgOf(ctx.R.FormValue("cfg"))
		renderFileChooserDialogContent(ctx, &r, field, mb, cfg)
		return
	}
}

func renderFileChooserDialogContent(ctx *web.EventContext, r *web.EventResponse, field string, mb *Builder, cfg *media_library.MediaBoxConfig) {
	r.UpdatePortal(
		dialogContentPortalName(field),
		fileChooserDialogContent(mb, field, ctx, cfg),
	)
}

// isPicture says the file name is shown as a picture: an image, an SVG (a
// vector: shown, never cropped nor sized).
func isPicture(name string) bool { return base.IsImageFormat(name) || base.IsSVGFormat(name) }
