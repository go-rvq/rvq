package presets

import (
	"context"
	"net/http"
	"path"
	"slices"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
)

type HttpPageBuilder struct {
	path     string
	fullPath string
	methods  []string
	handler  http.Handler
	// b is the builder the page was registered with, and the owner of the menu
	// tree the page's entry lives in. It is nil until registration.
	b *Builder
	// menuGroupName is a group named before the page was registered, when there
	// is no builder yet to resolve it against. Registration resolves it.
	menuGroupName string
	verififer     *perm.PermVerifierBuilder
	baseVerifier  RequestPermVerifier
	titleFunc     func(ctx context.Context) string
	subTitleFunc  func(ctx context.Context) string
	// descriptionFunc is what the page is, in the language of the request
	descriptionFunc func(ctx context.Context) string
	menuItemFunc    func(ctx *web.EventContext, uri string) h.HTMLComponent
	autoPerm        bool
	// permActions are the actions of the page, each its permission
	// ("!publish"): asked by ActionVerifier, listed in the dump
	permActions []string
	// permSets: the sets of permissions of its own (PermSet)
	permSets map[string]*resourceSet
	// permActionInfo are the titles and descriptions of permActions
	permActionInfo map[string]permActionInfo
	// verified says the handler checks the verifier itself
	// (HandlerFromPageFunc); a plain Handler is wrapped in the check on Build
	verified  bool
	notInMenu bool
	// owner is the model whose pages it is of (its detail's: a record's), nil
	// a page of the builder
	owner *ModelBuilder
	// group is the group of the menu the page is (PageMenuGroup)
	group *MenuGroupBuilder
	// menuVisible, when set, says whether the page is in the menu of the
	// request (a sub-page's: a part the user reaches)
	menuVisible func(r *http.Request) bool
	menuIcon    string
	postBuild   []func(ph *PageHandler)
	pageHandler *PageHandler
	// parent is the page this one is under (Sub): its group, its title
	parent    *HttpPageBuilder
	preWraper web.PageFuncWrapper
	wraper    web.PageFuncWrapper
	// dialog: drawn in a dialog of its own (presets_PageDialog,
	// PageBuilder.Dialog); else, from a trail, in an iframe
	dialog bool
	// trailingSlash: its address may end in "/" (TrailingSlash)
	trailingSlash bool
}

// HasDialog says the page is drawn in a dialog of its own
// (presets_PageDialog); else a step of a trail opens it in an iframe.
func (b *HttpPageBuilder) HasDialog() bool { return b.dialog }

func HttpPage(pth string) *HttpPageBuilder {
	return &HttpPageBuilder{
		path:      path.Join("/", pth),
		preWraper: web.PageFuncDefaultWrap,
		wraper:    web.PageFuncDefaultWrap,
	}
}

func (b *HttpPageBuilder) Methods(methods ...string) *HttpPageBuilder {
	for i, method := range methods {
		methods[i] = strings.ToUpper(method)
	}
	b.methods = append(b.methods, methods...)
	return b
}

// TrailingSlash lets the address of the page end in "/": the page of a
// directory ("/preview/{id}/{rest...}"), its files relative to it. Of the
// other pages, such an address is redirected to the one without the "/".
func (b *HttpPageBuilder) TrailingSlash() *HttpPageBuilder {
	b.trailingSlash = true
	return b
}

func (b *HttpPageBuilder) GetMethods() []string {
	return b.methods
}

func (b *HttpPageBuilder) Handler(h http.Handler) *HttpPageBuilder {
	b.handler = h
	return b
}

func (b *HttpPageBuilder) GetHandler() http.Handler {
	return b.handler
}

// MenuGroup puts the page in the group of that name, creating the group when it
// does not exist yet. A page built before it is registered has no builder to
// resolve the name against, so the name waits until registration.
// Sub is a page under b, at b's path and sub ("/u/{user}", a pattern of
// http.ServeMux): in b's group of the menu wherever the menu puts b — its
// groups are in its URL —, out of the menu (InMenu(true): a child of b's
// item, in the order the pages were registered), with b's title when it has
// none of its own; no permission of its own: its handler asks b's (Parent).
func (b *HttpPageBuilder) Sub(sub string) *HttpPageBuilder {
	p := HttpPage(path.Join(b.path, sub))
	p.parent = b
	p.notInMenu = true
	return p
}

// Owner is the model whose record's detail the page is of
// (Detailing().PagesRegistrator()), nil a page of the builder.
func (b *HttpPageBuilder) Owner() *ModelBuilder { return b.owner }

// GroupOfPage is the group of the menu the page is (PageMenuGroup), nil
// none.
func (b *HttpPageBuilder) GroupOfPage() *MenuGroupBuilder { return b.group }

// Parent is the page this one is under (Sub); nil for a page of its own.
func (b *HttpPageBuilder) Parent() *HttpPageBuilder { return b.parent }

func (b *HttpPageBuilder) MenuGroup(menuGroup string) *HttpPageBuilder {
	if menuGroup == "" {
		return b
	}
	b.menuGroupName = menuGroup
	if b.b != nil {
		return b.SetMenuGroup(b.b.MenuGroup(menuGroup))
	}
	return b
}

// registerMenu gives the page its entry in the menu tree, resolving a group
// named before the page had a builder.
func (b *HttpPageBuilder) registerMenu(bd *Builder) {
	b.b = bd
	if b.parent != nil {
		return // its parent's place: no entry of its own
	}
	if _, err := bd.RegisterMenuItem(MenuItemPage, b.path, b); err != nil {
		panic(err)
	}
	if b.menuGroupName != "" {
		b.SetMenuGroup(bd.MenuGroup(b.menuGroupName))
	}
}

// SetMenuGroup puts the page in the group, moving its menu entry with it. A
// page with no entry in the tree — a model's page, which is a child of the
// listing or of the detailing — has nothing to move: it keeps the name, which
// is what shapes its URL.
func (b *HttpPageBuilder) SetMenuGroup(g *MenuGroupBuilder) *HttpPageBuilder {
	if g == nil || b.parent != nil { // a page under another follows it
		return b
	}
	b.menuGroupName = g.Path()
	if b.b == nil {
		return b
	}
	if err := g.b.MoveMenuItem(PageItem(b.path), g); err != nil {
		panic(err)
	}
	return b
}

// GetMenuGroupBuilder is where the page's entry sits in the menu tree, or nil
// at the root. Read from the tree, never copied onto the page: a copy would go
// stale the moment something moved the entry.
func (b *HttpPageBuilder) GetMenuGroupBuilder() *MenuGroupBuilder {
	if b.parent != nil {
		return b.parent.GetMenuGroupBuilder()
	}
	if b.b == nil {
		return nil
	}
	return b.b.menuGroupOf(PageItem(b.path))
}

// GetMenuGroup returns the page's menu-group path — "a/b/c" for a page in a
// group c nested in b nested in a. It is the page's URL prefix.
func (b *HttpPageBuilder) GetMenuGroup() string {
	return path.Join(b.menuGroupPathNames()...)
}

// menuGroupPathNames is where the page sits, group by group. A page of the
// builder reads it from the tree, which is the only place that knows about
// moves. A page of a model has no entry there — it is a child of the listing
// or of the detailing, not a side-menu item — so it keeps the name it was
// given, which still shapes its URL and its permission.
func (b *HttpPageBuilder) menuGroupPathNames() []string {
	if b.parent != nil {
		return b.parent.menuGroupPathNames()
	}
	if b.b != nil {
		// In the tree, and the tree is the only authority: a page moved back to
		// the root has no group, whatever name it was given before.
		return b.GetMenuGroupBuilder().PathNames()
	}
	if b.menuGroupName == "" {
		return nil
	}
	return strings.Split(strings.Trim(b.menuGroupName, "/"), "/")
}

// menuGroupURIPathNames are the URI segments of the groups the page sits in
// (MenuGroupBuilder.URIName): what its URL is made of, while its permission
// keeps the groups' names (menuGroupPathNames).
func (b *HttpPageBuilder) menuGroupURIPathNames() []string {
	if b.parent != nil {
		return b.parent.menuGroupURIPathNames()
	}
	if b.b != nil {
		return b.GetMenuGroupBuilder().URIPathNames()
	}
	return b.menuGroupPathNames()
}

func (b *HttpPageBuilder) Perm(v *perm.PermVerifierBuilder) *HttpPageBuilder {
	b.verififer = v
	return b
}

func (b *HttpPageBuilder) GetVerifier() *perm.PermVerifierBuilder {
	return b.verififer
}

func (b *HttpPageBuilder) BaseVerifier(verifier RequestPermVerifier) *HttpPageBuilder {
	b.baseVerifier = verifier
	return b
}

func (b *HttpPageBuilder) GetBaseVerifier() RequestPermVerifier {
	return b.baseVerifier
}

func (b *HttpPageBuilder) TitleFunc(f func(ctx context.Context) string) *HttpPageBuilder {
	b.titleFunc = f
	return b
}

func (b *HttpPageBuilder) StringTitle(t string) *HttpPageBuilder {
	b.titleFunc = func(context.Context) string {
		return t
	}
	return b
}

func (b *HttpPageBuilder) SubTitleFunc(f func(ctx context.Context) string) *HttpPageBuilder {
	b.subTitleFunc = f
	return b
}

func (b *HttpPageBuilder) MenuItem(f func(ctx *web.EventContext, uri string) h.HTMLComponent) *HttpPageBuilder {
	b.menuItemFunc = f
	return b
}

func (b *HttpPageBuilder) GetTitleFunc() func(ctx context.Context) string {
	if b.titleFunc == nil && b.parent != nil {
		return b.parent.GetTitleFunc()
	}
	return b.titleFunc
}

func (b *HttpPageBuilder) TTitle(ctx context.Context) string {
	if f := b.GetTitleFunc(); f != nil {
		return f(ctx)
	}
	return ""
}

func (b *HttpPageBuilder) DescriptionFunc(f func(ctx context.Context) string) *HttpPageBuilder {
	b.descriptionFunc = f
	return b
}

func (b *HttpPageBuilder) GetDescriptionFunc() func(ctx context.Context) string {
	return b.descriptionFunc
}

// TDescription is what the page is, in the language of ctx; "" when it has
// none.
func (b *HttpPageBuilder) TDescription(ctx context.Context) string {
	if b.descriptionFunc == nil {
		return ""
	}
	return b.descriptionFunc(ctx)
}

func (b *HttpPageBuilder) InMenu(v bool) (r *HttpPageBuilder) {
	b.notInMenu = !v
	return b
}

func (b *HttpPageBuilder) IsInMenu() bool {
	return !b.notInMenu
}

// MenuVisible says, per request, whether the page is in the menu (a
// sub-page of a part the user reaches): always when not set.
func (b *HttpPageBuilder) MenuVisible(f func(r *http.Request) bool) *HttpPageBuilder {
	b.menuVisible = f
	return b
}

func (b *HttpPageBuilder) MenuIcon(v string) (r *HttpPageBuilder) {
	b.menuIcon = v
	return b
}

func (b *HttpPageBuilder) GetMenuIcon() string {
	return b.menuIcon
}

func (b *HttpPageBuilder) VerifierWithBase(base *perm.Verifier, r *http.Request) *perm.Verifier {
	return b.verififer.BuildDo(base.Spawn().WithReq(r), PermFromRequest(r))
}

// ActionVerifier verifies doing the action of the page: its resource and the
// action ("…:/files:!publish", ActionPerm). nil when the page has no
// permission of its own.
func (b *HttpPageBuilder) ActionVerifier(r *http.Request, action string) *perm.Verifier {
	if b.verififer == nil {
		return nil
	}
	return b.verififer.Build(b.baseVerifier.Verifier(r).Spawn().WithReq(r)).Do(action)
}

// PermActions registers actions of the page by their permissions ("!publish"):
// what ActionVerifier asks, listed in the dump of the permissions.
func (b *HttpPageBuilder) PermActions(perms ...string) *HttpPageBuilder {
	for _, p := range perms {
		if !slices.Contains(b.permActions, p) {
			b.permActions = append(b.permActions, p)
		}
	}
	return b
}

// permActionInfo is how the permissions call an action of the page.
type permActionInfo struct {
	title, description func(ctx context.Context) string
}

// PermActionInfo gives the action perm of the page ("!publish", registered by
// PermActions) its title and its description in the permissions (the tree of
// the roles, the documentation); without, its name humanized.
func (b *HttpPageBuilder) PermActionInfo(perm string, title, description func(ctx context.Context) string) *HttpPageBuilder {
	b.PermActions(perm)
	if b.permActionInfo == nil {
		b.permActionInfo = map[string]permActionInfo{}
	}
	b.permActionInfo[perm] = permActionInfo{title, description}
	return b
}

// GetPermActions are the permissions of the actions of the page.
func (b *HttpPageBuilder) GetPermActions() []string { return b.permActions }

func (b *HttpPageBuilder) Verifier(r *http.Request) *perm.Verifier {
	return b.VerifierWithBase(b.baseVerifier.Verifier(r), r)
}

func (b *HttpPageBuilder) AutoPerm() *HttpPageBuilder {
	b.autoPerm = true
	if b.verififer == nil {
		b.verififer = perm.PermVerifier()
	}
	return b
}

func (b *HttpPageBuilder) IsAutoPerm() *HttpPageBuilder {
	b.autoPerm = true
	return b
}

func (b *HttpPageBuilder) PreWrap(f func(old web.PageFuncWrapper) web.PageFuncWrapper) *HttpPageBuilder {
	b.preWraper = f(b.preWraper)
	return b
}

func (b *HttpPageBuilder) Wrap(f func(old web.PageFuncWrapper) web.PageFuncWrapper) *HttpPageBuilder {
	b.wraper = f(b.wraper)
	return b
}

func (b *HttpPageBuilder) HandlerFromPageFunc(wrap func(f web.PageFunc) http.Handler, f web.PageFunc) *HttpPageBuilder {
	f = b.wraper(b.preWraper(f))
	b.verified = true
	b.handler = wrap(func(ctx *web.EventContext) (r web.PageResponse, err error) {
		if b.verififer != nil && b.Verifier(ctx.R).Denied() {
			err = perm.PermissionDenied
			return
		}
		return f(ctx)
	})
	return b
}

func (b *HttpPageBuilder) PageHandler() *PageHandler {
	return b.pageHandler
}

func (b *HttpPageBuilder) PostBuild(ph ...func(ph *PageHandler)) *HttpPageBuilder {
	b.postBuild = append(b.postBuild, ph...)
	return b
}

func (b *HttpPageBuilder) FullPath() string {
	return b.fullPath
}

func (b *HttpPageBuilder) Build(prefix string) *PageHandler {
	groups := b.menuGroupPathNames()

	if b.autoPerm {
		// The whole chain of groups, not only the innermost: the permission
		// follows the same path the URL does.
		var parts []string
		for _, g := range groups {
			parts = append(parts, GroupPermPart(g))
		}
		parts = append(parts, b.path)
		unique := b.UniquePermName()
		b.verififer.Func(func(v *perm.Verifier) *perm.Verifier {
			if v.PreferredResource() != "" {
				// a page of a model: under the model's unique name too
				return v.On(parts...)
			}
			// and its unique name, which decides before its groups
			base := v.ResourceParts()
			return v.On(parts...).Prefer(append(base, unique)...)
		})
	}

	if b.verififer != nil && b.titleFunc != nil {
		b.verififer.Title(b.titleFunc)
	}

	if b.verififer != nil && !b.verified && b.handler != nil {
		// a plain handler: the page's permission is checked before it
		h := b.handler
		b.verified = true
		b.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if b.Verifier(r).Denied() {
				http.Error(w, perm.PermissionDenied.Error(), http.StatusForbidden)
				return
			}
			h.ServeHTTP(w, r)
		})
	}

	b.fullPath = path.Join("/", prefix, path.Join(b.menuGroupURIPathNames()...), b.path)
	ph := NewPageHandler(b.fullPath, b.handler, b.methods...)
	ph.trailingSlash = b.trailingSlash
	for _, f := range b.postBuild {
		f(ph)
	}
	b.pageHandler = ph

	if b.verififer != nil {
		for _, method := range b.methods {
			b.verififer.Action(PermFromHttpMethod(method), func(context context.Context) string {
				// TODO: translate method action
				return method
			})
		}
	}

	return ph
}

// Path returns the page's path segment.
func (b *HttpPageBuilder) Path() string { return b.path }

// AutoPermEnabled reports whether the page uses the automatic path-based
// permission (its path is used as the permission segment).
func (b *HttpPageBuilder) AutoPermEnabled() bool { return b.autoPerm }

// HasCustomVerifier reports whether the page has its own (developer-defined)
// verifier — i.e. its own permission check mechanism, not the automatic
// path-based one.
func (b *HttpPageBuilder) HasCustomVerifier() bool { return b.verififer != nil && !b.autoPerm }
