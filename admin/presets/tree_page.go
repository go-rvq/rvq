package presets

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-rvq/rvq/web"
)

// A TreePage is the page of a model — its detail; a singleton's — made of a
// tree of nodes, each at its own address under the page: base/<id>, the id
// its path ("/admin/docs/guides/policies"). One page, the node of its address
// shown, and all of it following the node:
//
//   - the menu: the tree under the model's item — with the page, the node
//     shown active and the way to it open; when the item is opened,
//     otherwise —, each node opening its address without a reload;
//   - the address: base/<id> serves the page, and its events;
//   - the breadcrumbs: the model, then the nodes above the one shown, each
//     its link; the node shown, last, the title of the page.
//
// The documentation of the admin is one (userdocs); any menu of its own
// nodes — dynamic — is another.

// TreePageNode is a node of a TreePage: its ID — its path under the page,
// "guides/policies" —, its title, its icon, the nodes under it.
type TreePageNode struct {
	ID    string
	Title string
	Icon  string
	// Image is the address of a picture drawn as its icon, instead of Icon.
	Image    string
	Children []*TreePageNode
	// HasChildren: it has children not given (Children nil): loaded when it
	// is opened in the menu (TreePageSource.Children)
	HasChildren bool
}

// TreePageSource is a tree of nodes by level: its roots, the children of a
// node, the way to a node — each asked alone (a menu opened a level a time,
// the breadcrumbs of a node), so a large tree is never sent whole. Their
// nodes say HasChildren, their Children none.
type TreePageSource interface {
	Roots(ctx *web.EventContext) []*TreePageNode
	Children(ctx *web.EventContext, id string) []*TreePageNode
	// Path are the nodes from a root to the node id, it the last; none when
	// it is not there
	Path(ctx *web.EventContext, id string) []*TreePageNode
}

// TreePageNodeParam is the query of the event of the children of a node of
// the menu (MenuChildrenEvent): the node; "" the roots (a name of its own:
// a query of the page is none of it).
const TreePageNodeParam = "menu_node"

// wholeTree is a tree given whole (TreePage) as a source.
type wholeTree func(ctx *web.EventContext) []*TreePageNode

func (t wholeTree) Roots(ctx *web.EventContext) []*TreePageNode { return t(ctx) }

func (t wholeTree) Children(ctx *web.EventContext, id string) []*TreePageNode {
	if n := TreePageFind(t(ctx), id); n != nil {
		return n.Children
	}
	return nil
}

func (t wholeTree) Path(ctx *web.EventContext, id string) []*TreePageNode {
	return treePagePath(t(ctx), id)
}

// TreePageBuilder is the tree page of a model (ModelBuilder.TreePage).
type TreePageBuilder struct {
	mb  *ModelBuilder
	src TreePageSource
}

// treePageParam is the wildcard of the node in the address of a node.
const treePageParam = "node"

type treePageNodeKey struct{}

// TreePage makes the page of the model the tree of nodes of tree (TreePage),
// the request's: the nodes it may see, in its language — given whole.
func (mb *ModelBuilder) TreePage(tree func(ctx *web.EventContext) []*TreePageNode) *TreePageBuilder {
	return mb.TreePageOf(wholeTree(tree))
}

// TreePageOf makes the page of the model the tree of src, by level: the
// menu of the page the roots and the levels of the way to the node shown,
// each other level loaded when it is opened (MenuChildrenEvent, its node).
func (mb *ModelBuilder) TreePageOf(src TreePageSource) *TreePageBuilder {
	b := &TreePageBuilder{mb: mb, src: src}
	mb.MenuChildren(b.menuChildren)
	d := mb.Detailing()
	d.Breadcrumbs(func(_ any, ctx *web.EventContext, bc *BreadcrumbsBuilder) {
		path := b.src.Path(ctx, b.Shown(ctx))
		if len(path) == 0 {
			return
		}
		bc.Append(&Breadcrumb{Label: mb.TTitle(ctx.Context()), URI: b.Base()})
		for _, n := range path[:len(path)-1] {
			bc.Append(&Breadcrumb{Label: n.Title, URI: b.Href(n.ID)})
		}
	})
	d.PageTitleFunc(func(_ any, ctx *web.EventContext) string {
		if p := b.src.Path(ctx, b.Shown(ctx)); len(p) > 0 {
			return p[len(p)-1].Title
		}
		return ""
	})
	mb.p.MuxSetup(func(_ string, mux *http.ServeMux) {
		base := b.Base()
		mux.Handle(base+"/{"+treePageParam+"...}", treePageHandler(base, mux))
	})
	return b
}

// Base is the address of the page: base, of the first node.
func (b *TreePageBuilder) Base() string { return b.mb.Info().ListingHref() }

// Href is the address of the node id: base/<id>.
func (b *TreePageBuilder) Href(id string) string { return TreePageHref(b.Base(), id) }

// Shown is the node the request shows: of its address, else the first.
func (b *TreePageBuilder) Shown(ctx *web.EventContext) string {
	if id := TreePageNodeOf(ctx.R); id != "" {
		return id
	}
	if roots := b.src.Roots(ctx); len(roots) > 0 {
		return roots[0].ID
	}
	return ""
}

// Source is the source of the tree.
func (b *TreePageBuilder) Source() TreePageSource { return b.src }

// menuChildren are the nodes as the children of the model's item, each its
// address, the one shown active: of the event of a level (its node), that
// level; of the page, the roots and the levels of the way to the node shown
// open — a node of children not given, loaded when it is opened.
func (b *TreePageBuilder) menuChildren(ctx *web.EventContext) ([]*MenuNode, string) {
	active := b.Href(b.Shown(ctx))
	if _, asked := ctx.R.URL.Query()[TreePageNodeParam]; asked {
		node := ctx.R.URL.Query().Get(TreePageNodeParam)
		level := b.src.Roots(ctx)
		if node != "" {
			level = b.src.Children(ctx, node)
		}
		return b.menuNodes(ctx, level, nil), active
	}
	// the way to the node shown: each of its levels given
	open := map[string]bool{}
	path := b.src.Path(ctx, b.Shown(ctx))
	for _, n := range path[:max(0, len(path)-1)] {
		open[n.ID] = true
	}
	return b.menuNodes(ctx, b.src.Roots(ctx), open), active
}

// menuNodes are the nodes of a level as the menu's: the ones open (the way
// to the node shown) with their children, the others' loaded when opened.
func (b *TreePageBuilder) menuNodes(ctx *web.EventContext, level []*TreePageNode, open map[string]bool) (r []*MenuNode) {
	for _, n := range level {
		href := b.Href(n.ID)
		props := map[string]any{"href": href}
		if n.Icon != "" {
			props["prependIcon"] = n.Icon
		}
		if n.Image != "" {
			props["prependImage"] = n.Image
		}
		m := &MenuNode{Title: n.Title, Value: href, Props: props}
		switch {
		case n.Children != nil:
			m.Children = b.menuNodes(ctx, n.Children, open)
		case open[n.ID]:
			m.Children = b.menuNodes(ctx, b.src.Children(ctx, n.ID), open)
		case n.HasChildren:
			m.LazyChildren(b.Base(), MenuChildrenEvent, map[string]string{TreePageNodeParam: n.ID})
		}
		r = append(r, m)
	}
	return
}

// TreePageHref is the address of the node id of the tree page at base: its
// path under it, each part escaped.
func TreePageHref(base, id string) string {
	parts := strings.Split(strings.Trim(id, "/"), "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.TrimSuffix(base, "/") + "/" + strings.Join(parts, "/")
}

// TreePageNodeOf is the node of the address of r, of a tree page; "" at the
// page itself.
func TreePageNodeOf(r *http.Request) string {
	n, _ := r.Context().Value(treePageNodeKey{}).(string)
	return n
}

// treePageHandler serves base/<node> — the page and its events — as the page
// at base, the node of the address told (TreePageNodeOf).
func treePageHandler(base string, mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r2 := r.Clone(context.WithValue(r.Context(), treePageNodeKey{}, r.PathValue(treePageParam)))
		r2.URL.Path, r2.URL.RawPath = base, ""
		mux.ServeHTTP(w, r2)
	})
}

// TreePageFind is the node id of tree; nil when none.
func TreePageFind(tree []*TreePageNode, id string) *TreePageNode {
	if p := treePagePath(tree, id); len(p) > 0 {
		return p[len(p)-1]
	}
	return nil
}

// treePagePath are the nodes from the root of tree to the node id, it the
// last; none when it is not in tree.
func treePagePath(tree []*TreePageNode, id string) []*TreePageNode {
	for _, n := range tree {
		if n.ID == id {
			return []*TreePageNode{n}
		}
		if p := treePagePath(n.Children, id); p != nil {
			return append([]*TreePageNode{n}, p...)
		}
	}
	return nil
}
