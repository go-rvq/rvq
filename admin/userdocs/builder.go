package userdocs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/fields/schemaform"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/vue"
	"github.com/go-rvq/rvq/x/i18n"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"gorm.io/gorm"
)

// Schema is the schema of the form of a package's documents: the path of
// each, shown, and its content.
const Schema = `class Doc {
	[readonly] path str
	content text
}

export type default []Doc`

// formSuffix is the key of the form of the documents beside the Value
// column's: the column is a string, the form a list.
const formSuffix = "__userdocs"

// Builder is the documentation of an admin: its sources, and the models that
// keep and show it.
type Builder struct {
	p          *presets.Builder
	db         *gorm.DB
	sources    []*Source
	assetsPath string
	// mb is the UserDoc's, pkg the UserDocPackage's.
	mb, pkg *presets.ModelBuilder
	// locale is the language a request's documentation is in — the
	// request's, chosen in the menu —; locales the languages there are.
	locale  func(ctx *web.EventContext) string
	locales func() []string
	// customs are the documents of no part of the admin (Custom)
	customs []Custom
	// models are the ones out of the menu documented too (Models)
	models []*presets.ModelBuilder
	// funcs are the application's functions of the templates (Func)
	funcs map[string]Func
	// parsed are the files of the packages' values last read (content)
	parsed parsedFiles
	// public are the nodes whose documents are open to anyone (Public);
	// pageHead, what the page of one has in its head (PageHead)
	public   []string
	pageHead string
}

// Func is a function of the templates of the documents, admin.<name>(args…),
// of the application: the markdown it puts there, in the language of ctx.
type Func func(ctx *web.EventContext, args ...string) (string, error)

// Func registers f as admin.<name> in the templates of the documents — what
// the application documents from what it is (its roles, its settings), never
// a copy of it that would go stale.
func (b *Builder) Func(name string, f Func) *Builder {
	if b.funcs == nil {
		b.funcs = map[string]Func{}
	}
	b.funcs[name] = f
	return b
}

// New is the documentation of p, kept in db. The words of its page are
// registered on p's i18n.
func New(p *presets.Builder, db *gorm.DB) *Builder {
	ConfigureMessages(p.I18n())
	b := &Builder{p: p, db: db, assetsPath: p.ServicePath(ServiceName) + "/assets"}
	b.registerService()
	// admin.services(): the stable paths (guides/stable-paths)
	b.Func("services", b.servicesFunc)
	b.locales = func() []string {
		var out []string
		for _, t := range p.I18n().GetSupportLanguages() {
			out = append(out, t.String())
		}
		return out
	}
	b.locale = func(ctx *web.EventContext) string {
		langs := b.locales()
		if d := i18n.DynaFromContext(ctx.Context()); d != nil && slices.Contains(langs, d.GetLanguage()) {
			return d.GetLanguage()
		}
		if len(langs) > 0 {
			return langs[0]
		}
		return "en"
	}
	// its own documents: the forms of every model
	b.Register(coreSource())
	return b
}

// Register adds the documentation of packages; the words of each are
// registered on the i18n — a module of their own, in the languages they say.
func (b *Builder) Register(sources ...*Source) *Builder {
	for _, src := range sources {
		b.sources = append(b.sources, src)
		for tag, msgs := range src.Messages {
			b.p.I18n().RegisterForModule(tag, src.MessagesKey, msgs)
		}
	}
	return b
}

// Sources are the documentation of the packages registered.
func (b *Builder) Sources() []*Source { return b.sources }

// Locales sets the languages there are (default: the i18n's).
func (b *Builder) Locales(f func() []string) *Builder {
	b.locales = f
	return b
}

// source is the source of the package pkg, or nil.
func (b *Builder) source(pkg string) *Source {
	for _, s := range b.sources {
		if s.Package == pkg {
			return s
		}
	}
	return nil
}

// ServiceName is the service of the documentation (presets.Service):
// /!user-docs, the pictures of its documents.
const ServiceName = "user-docs"

// registerService serves the pictures of the documents under the admin's
// login: /!user-docs/assets/<package>/<path>.
func (b *Builder) registerService() {
	m := presets.ServiceMessage
	b.p.Service(ServiceName).
		Title(m(func(m *presets.Messages) string { return m.ServiceUserDocsTitle })).
		Description(m(func(m *presets.Messages) string { return m.ServiceUserDocsDesc })).
		Route("GET", "/assets/{package}/{path...}?locale=…", presets.ServiceAuthSession, m(func(m *presets.Messages) string { return m.RouteUserDocsAsset })).
		Handle("GET /assets/", b.AssetsHandler())
}

// AssetsPath is where the pictures of the documents are served
// (AssetsHandler).
func (b *Builder) AssetsPath() string { return b.assetsPath }

// AssetsHandler serves the pictures of the documents:
// AssetsPath/<package, escaped>/<path under the language's directory>.
func (b *Builder) AssetsHandler() http.Handler {
	return http.StripPrefix(b.assetsPath+"/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.EscapedPath()
		esc, rest, _ := strings.Cut(p, "/")
		pkg, err := url.PathUnescape(esc)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		src := b.source(pkg)
		if src == nil || path.Ext(rest) == ".md" {
			http.NotFound(w, r)
			return
		}
		rest, _ = url.PathUnescape(rest)
		rest = path.Clean(rest)
		// the picture of the language asked for, else the source's
		lang, err := src.Asset(r.URL.Query().Get("locale"), rest)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		sub, err := fs.Sub(src.FS, lang)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		http.ServeFileFS(w, r, sub, rest)
	}))
}

// DocHref is the URL of the document of a node: its address under the
// documentation (presets.TreePage), "/admin/docs/guides/policies".
func (b *Builder) DocHref(_ *web.EventContext, node string) string {
	return DocPath(b.mb.Info().ListingHref(), node)
}

// DocPath is the address of the document of node under the documentation at
// base ("/admin/docs"): its path under it, "/admin/docs/guides/policies".
func DocPath(base, node string) string { return presets.TreePageHref(base, node) }

// packagesLocale is the language of the documents of the packages listed:
// the one asked for (?locale=, the link of a document to its package's), else
// the request's.
func (b *Builder) packagesLocale(ctx *web.EventContext) string {
	if l := ctx.R.FormValue("locale"); slices.Contains(b.locales(), l) {
		return l
	}
	return b.locale(ctx)
}

// Configure makes mb — of UserDoc, a singleton — the documentation page: the
// document of the node chosen, the tree of the nodes under its item of the
// menu (presets' MenuChildren); and pkg — of UserDocPackage — the documents of
// each package, edited.
func (b *Builder) Configure(mb, pkg *presets.ModelBuilder) {
	b.mb, b.pkg = mb, pkg
	// the address of a document, for the help of the fields (presets
	// DocHref: the guide of an editor)
	b.p.DocHrefFunc(func(node string) string { return DocPath(mb.Info().ListingHref(), node) })
	// and as data, for their dialog (DocHandler): the open ones (Public)
	b.p.DocDataFunc(func(node string) string {
		if !slices.Contains(b.public, node) {
			return ""
		}
		return b.DocDataHref(node)
	})

	fetch := func(obj interface{}, _ presets.ID, ctx *web.EventContext) error {
		d := obj.(*UserDoc)
		d.LocaleCode = b.locale(ctx)
		return nil
	}
	// the page shows; the documents are edited in the packages (pkg)
	mb.SetReadonly(true).SetDeletingDisabled(true)
	mb.Detailing().FetchFunc(fetch)
	mb.Editing().FetchFunc(fetch)
	mb.Detailing("Documentation").Field("Documentation").
		SetI18nLabel(func(context.Context) string { return "" })
	mb.Detailing().Field("Documentation").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		return b.page(ctx)
	})
	// a tree of documents, each at its address: the menu, the breadcrumbs,
	// the title of the page following the one shown — by level: the menu
	// opens a level a time (presets.TreePageOf; go-rvq/rvq#25)
	mb.TreePageOf(docsTree{b})

	// the help of an address, for the help bar (HelpBar)
	mb.RegisterEventFunc(HelpEvent, b.helpEvent)
	// the tree of the permissions of the admin (admin.permissionsTree)
	mb.RegisterEventFunc(PermissionsTreeEvent, PermissionsTreeEventFunc(b.p, nil))

	b.configurePackages(pkg)
}

// page is the document of the node chosen — the first when none is.
func (b *Builder) page(ctx *web.EventContext) h.HTMLComponent {
	tree := b.requestTree(ctx)
	return h.Div(
		// with the component — a page reached without a reload has no head
		// of its own —; a <style> Vue would drop, a <component is="style">
		// it keeps
		h.Tag("component").Attr(":is", "'style'").Children(h.RawHTML(docStyle)),
		b.document(ctx, tree, b.shown(ctx, tree)),
	).Class("user-docs").Attr("@click", b.openScript())
}

// treeKey keeps the tree of a request (requestTree).
type treeKey struct{}

// requestTree is the tree of the request (Tree), made once for it: its
// page, its menu, its breadcrumbs, its title read the same.
func (b *Builder) requestTree(ctx *web.EventContext) []*Node {
	if t, ok := ctx.R.Context().Value(treeKey{}).([]*Node); ok {
		return t
	}
	t := b.Tree(ctx)
	ctx.WithContextValue(treeKey{}, t)
	return t
}

// docsTree is the documentation as a tree by level (presets.TreePageSource):
// of the tree of the request, each level alone — the menu asks one a time.
type docsTree struct{ b *Builder }

func (t docsTree) Roots(ctx *web.EventContext) []*presets.TreePageNode {
	return treeLevel(t.b.requestTree(ctx))
}

func (t docsTree) Children(ctx *web.EventContext, id string) []*presets.TreePageNode {
	if n := findNode(t.b.requestTree(ctx), id); n != nil {
		return treeLevel(n.Children)
	}
	return nil
}

func (t docsTree) Path(ctx *web.EventContext, id string) (out []*presets.TreePageNode) {
	for _, n := range nodePath(t.b.requestTree(ctx), id) {
		out = append(out, treePageNode(n))
	}
	return
}

// treeLevel are the nodes of a level as the tree page's: their children
// said, not given.
func treeLevel(nodes []*Node) (out []*presets.TreePageNode) {
	for _, n := range nodes {
		out = append(out, treePageNode(n))
	}
	return
}

func treePageNode(n *Node) *presets.TreePageNode {
	return &presets.TreePageNode{ID: n.ID, Title: n.Title, Icon: n.Icon, Image: n.Image, HasChildren: len(n.Children) > 0}
}

// shown is the node the request shows: of its address, else the first.
func (b *Builder) shown(ctx *web.EventContext, tree []*Node) string {
	if id := presets.TreePageNodeOf(ctx.R); id != "" {
		return id
	}
	if len(tree) > 0 {
		return tree[0].ID
	}
	return ""
}

// openScript is the click of the document: a link to another document opens
// it as the menu opens its items — its page without a reload, the menu
// following —; another link goes as links go. A link keeps its href, so it
// still opens in a new tab.
func (b *Builder) openScript() string {
	base := strconv.Quote(b.mb.Info().ListingHref())
	// a template of Vue sees none of the globals but a few (no window, URL):
	// the window is the element's
	return `(e) => {
	const a = e.target && e.target.closest && e.target.closest("a[href]");
	if (!a || e.ctrlKey || e.metaKey || e.shiftKey || e.button) return;
	const w = a.ownerDocument.defaultView;
	const u = new w.URL(a.getAttribute("href"), w.location.href);
	const base = ` + base + `;
	if (!u.pathname.startsWith(base + "/")) return;
	e.preventDefault();
	plaid().vars(vars).pushStateURL(u.pathname + u.search).go();
}`
}

// docStyle is the look of a document: the standard content's
// (web.StdContentCSS) — a body of a page or a post looks the same, read or
// edited. A block of code is the admin's code viewer (<vx-code>), with its
// look.
// Its keys (<kbd>) look like keys; its headings bold where the page's
// styles reset them (a site's: Tailwind's).
var docStyle = web.StdContentCSS(".user-doc") +
	`.user-doc kbd{display:inline-block;padding:0 .4em;border:1px solid rgba(127,127,127,.45);border-bottom-width:2px;` +
	`border-radius:4px;background:rgba(127,127,127,.08);font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;` +
	`font-size:.8em;line-height:1.6;white-space:nowrap}` +
	`.user-doc :is(h1,h2,h3,h4,h5,h6){font-weight:600}.user-doc summary{cursor:pointer;font-weight:600}`

// Document is the document of node in the language of ctx, as the
// documentation page shows it, without the page around it (its tree, the
// admin's menu): its file rendered, or the node's parts where nothing was
// written. tree is the request's (Tree).
func (b *Builder) Document(ctx *web.EventContext, tree []*Node, node string) h.HTMLComponent {
	return b.document(ctx, tree, node)
}

// document is the document of node in the request's language: its file, as
// the package keeps it in that language; a page made of the node's parts
// where nothing was written.
func (b *Builder) document(ctx *web.EventContext, tree []*Node, node string) h.HTMLComponent {
	msgs := GetMessages(ctx.Context())
	// a document of a part the request does not see (its tree has not it):
	// as one there is not — its address is no way around the menu
	if node != "" && findNode(tree, node) == nil {
		return v.VAlert(h.Text(msgs.NoDocument)).Type("info").Variant(v.VariantTonal)
	}
	locale := b.locale(ctx)
	r := &renderer{b: b, ctx: ctx, tree: tree, node: node}
	file, src, content, err := b.find(locale, node)
	if err != nil {
		return v.VAlert(h.Text(fmt.Sprintf(msgs.RenderError, err))).Type("error")
	}
	if src != nil {
		out, err := r.Render(src, file, content)
		if err != nil {
			return v.VAlert(h.Text(fmt.Sprintf(msgs.RenderError, err))).Type("error")
		}
		var edit h.HTMLComponent
		if b.pkg != nil && !b.pkg.Permissioner().ReqLister(ctx.R).Denied() {
			edit = h.A(h.Text(msgs.EditDocuments)).
				Href(b.pkg.Info().ListingHref() + "?" + url.Values{"locale": {locale}}.Encode()).
				Class("text-caption")
		}
		return h.Div(
			h.Div(h.RawHTML(VueSafe(out))).Class("user-doc").Attr("lang", locale),
			edit,
		)
	}
	// nothing written: the node's title, and its parts
	var title string
	var parts []h.HTMLComponent
	if n := findNode(tree, node); n != nil {
		title = n.Title
		for _, c := range n.Children {
			parts = append(parts, h.Li(h.A(h.Text(c.Title)).Href(b.DocHref(ctx, c.ID))))
		}
	}
	// in the frame of a document: its look (docStyle) the same
	out := h.Div(
		h.H1(title),
		h.P(h.Text(msgs.NothingWritten)).Class("text-medium-emphasis"),
	).Class("user-doc")
	if len(parts) > 0 {
		out.AppendChildren(h.H2(msgs.SeeAlso), h.Ul(parts...))
	}
	return out
}

// find is the document of node in locale: its file, the source that has it,
// and its content as kept in locale — nil when none has it. An action that
// its model's documents do not explain is the one of whatever package
// explains it in general: actions/NAME.md (restore, the trash's, is the
// trash's); a nested model, children/WORD/README.md, WORD the last word of
// its key (revisions).
func (b *Builder) find(locale, node string) (file string, src *Source, content string, err error) {
	files := DocFiles(node)
	for _, f := range files {
		for _, s := range b.sources {
			c, ok, err := b.content(locale, s, f)
			if err != nil {
				return "", nil, "", err
			}
			if ok {
				return f, s, c, nil
			}
		}
	}
	return "", nil, "", nil
}

// HasDoc says some source has the document of node (DocFiles), in its own
// files — the language it is written in —: what a part of the admin
// registered (a widget of the dashboard, say) must have.
func (b *Builder) HasDoc(node string) bool {
	files := DocFiles(node)
	for _, s := range b.sources {
		own, err := s.Files()
		if err != nil {
			continue
		}
		byPath := filesByPath(own)
		for _, f := range files {
			if _, ok := byPath[f]; ok {
				return true
			}
		}
	}
	return false
}

// DocFiles are the files the document of node is looked for in, in order:
// its own (DocFile); for an action, actions/NAME.md — the one of whatever
// package explains it in general —; for a form, forms/NAME.md (the
// documentation's own, userdocs/user_docs); for a nested model,
// children/WORD/README.md, WORD the last word of its key (posts_revisions is
// children/revisions).
func DocFiles(node string) []string {
	files := []string{DocFile(node)}
	if i := strings.LastIndex(node, "/actions/"); i >= 0 && !strings.Contains(node[i+len("/actions/"):], "/") {
		files = append(files, "actions/"+node[i+len("/actions/"):]+".md")
	} else if i := strings.LastIndex(node, "/forms/"); i >= 0 && !strings.Contains(node[i+len("/forms/"):], "/") {
		files = append(files, "forms/"+node[i+len("/forms/"):]+".md")
	} else if strings.HasSuffix(node, "/permissions") {
		kind, _ := permissionsKind(node)
		files = append(files, "permissions/"+kind+".md")
	} else if i := strings.LastIndex(node, "/children/"); i >= 0 {
		key := node[i+len("/children/"):]
		if j := strings.LastIndex(key, "_"); j >= 0 {
			key = key[j+1:]
		}
		files = append(files, "children/"+key+"/README.md")
	}
	return files
}

// content is the file of src as kept in locale, and whether there is one.
func (b *Builder) content(locale string, src *Source, file string) (string, bool, error) {
	// its time first: the value (megabytes) read and parsed only when it
	// changed since the last one kept (parsed)
	var row UserDocPackage
	err := b.db.Session(&gorm.Session{}).Select("updated_at").
		Take(&row, "locale_code = ? AND id = ?", locale, src.Package).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// not synced yet: the source's own — the language's, where written
		if l := src.LangOf(locale); l != "" {
			written, err := src.FilesOf(l)
			if err != nil {
				return "", false, err
			}
			if c, ok := filesByPath(written)[file]; ok {
				return c, true, nil
			}
		}
		files, err := src.Files()
		if err != nil {
			return "", false, err
		}
		c, ok := filesByPath(files)[file]
		return c, ok, nil
	}
	if err != nil {
		return "", false, err
	}
	files, ok := b.parsed.get(locale, src.Package, row.UpdatedAt)
	if !ok {
		if err = b.db.Session(&gorm.Session{}).Select("value", "updated_at").
			Take(&row, "locale_code = ? AND id = ?", locale, src.Package).Error; err != nil {
			return "", false, err
		}
		if files, err = b.parsed.parse(locale, src.Package, row.UpdatedAt, row.Value); err != nil {
			return "", false, err
		}
	}
	c, ok := files[file]
	return c, ok, nil
}

// configurePackages makes pkg the documents of the packages in a language:
// the listing of those of the request's language, and the form of each one's
// documents — their content edited, their path shown —, with a reset.
func (b *Builder) configurePackages(pkg *presets.ModelBuilder) {
	pkg.SetCreatingDisabled(true).SetDeletingDisabled(true)
	pkg.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).
			WrapPrepare(func(old gorm2op.Preparer) gorm2op.Preparer {
				return func(db *gorm.DB, mode gorm2op.Mode, obj interface{}, id model.ID, params *presets.SearchParams, ctx *web.EventContext) *gorm.DB {
					if mode.Is(gorm2op.Search) {
						params.Where("locale_code = ?", b.packagesLocale(ctx))
					}
					return old(db, mode, obj, id, params, ctx)
				}
			})
	})
	pkg.Listing("ID", "SourceLocale", "Unused").OrderBy("id")
	pkg.Detailing("ID", "SourceLocale", "Unused", "Value")
	ed := pkg.Editing("Value")

	schema, err := schemaform.Parse(Schema)
	if err != nil {
		panic(err)
	}
	formBuilder := func(ctx *web.EventContext, row *UserDocPackage) *schemaform.Builder {
		fb := schemaform.New()
		if src := b.source(row.ID); src != nil {
			words := packageMessages(ctx.Context(), src)
			fb.FieldInfo(func(_ *web.EventContext, p string) schemaform.FieldInfo {
				switch p {
				case "path":
					return schemaform.FieldInfo{Label: words.Path, Hint: words.PathHint}
				case "content":
					return schemaform.FieldInfo{Label: words.Content, Hint: words.ContentHint}
				}
				return schemaform.FieldInfo{}
			})
		}
		return fb
	}
	value := func(fb *schemaform.Builder, stored string) any {
		if data, err := fb.DecodeValue(stored); err == nil && data != nil {
			if _, isList := data.([]any); isList {
				return schema.Filled(data)
			}
		}
		return schema.Filled(nil)
	}

	ed.Field("Value").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		row := field.Obj.(*UserDocPackage)
		fb := formBuilder(ctx, row)
		fc := *field
		fc.FormKey = field.FormKey + formSuffix
		reset := "form[" + strconv.Quote(fc.FormKey) + "] = " + string(h.JSONString(value(fb, row.InitialValue)))
		return h.Div(
			v.VBtn(GetMessages(ctx.Context()).ResetDocuments).PrependIcon("mdi-restore").Size(v.SizeSmall).
				Variant(v.VariantTonal).Class("mb-2").Attr("@click", reset),
			vue.UserComponent(fb.ComponentFunc(schema)(&fc, ctx)).
				Assign("form", fc.FormKey, value(fb, row.Value)),
		)
	})
	ed.Field("Value").SetterFunc(func(obj interface{}, field *presets.FieldContext, ctx *web.EventContext) error {
		row := obj.(*UserDocPackage)
		key := field.FormKey + formSuffix
		if !hasKey(ctx.R.Form, key) {
			return nil
		}
		fb := formBuilder(ctx, row)
		posted, err := fb.DecodeForm(ctx, schema, ctx.R.Form, key)
		if err != nil {
			return err
		}
		var stored []any
		if old, err := ParseFiles(storedValue(b.db, row)); err == nil {
			for _, f := range old {
				stored = append(stored, map[string]any{"path": f.Path, "content": f.Content})
			}
		}
		out, err := fb.EncodeValue(schema.KeepReadOnly(posted, stored))
		if err != nil {
			return err
		}
		row.Value = out
		forgetTitles()
		return nil
	})
	d := pkg.Detailing()
	d.Field("Value").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		files, _ := ParseFiles(field.Obj.(*UserDocPackage).Value)
		items := make([]h.HTMLComponent, len(files))
		for i, f := range files {
			items[i] = h.Li(h.Code(f.Path))
		}
		return h.Div(h.Div(h.Text(field.Label)).Class("text-caption text-medium-emphasis"), h.Ul(items...))
	})
}

// storedValue is the value row has in the database: what a post may not
// change of it (the paths).
func storedValue(db *gorm.DB, row *UserDocPackage) string {
	var stored UserDocPackage
	if err := db.Session(&gorm.Session{}).Select("value").
		Take(&stored, "locale_code = ? AND id = ?", row.LocaleCode, row.ID).Error; err != nil {
		return ""
	}
	return stored.Value
}

func hasKey(values url.Values, key string) bool {
	for k := range values {
		if k == key || strings.HasPrefix(k, key+"[") || strings.HasPrefix(k, key+".") {
			return true
		}
	}
	return false
}
