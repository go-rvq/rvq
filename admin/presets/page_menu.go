package presets

import (
	"regexp"
	"strings"

	"github.com/go-rvq/rvq/web"
)

func (m *HttpPageBuilder) isMenuItemActive(ctx *web.EventContext) bool {
	href := m.pageHandler.path

	path := strings.TrimSuffix(ctx.R.URL.Path, "/")

	if path == "" && href == "/" {
		return true
	}

	if path == href {
		return true
	}

	if href != "/" && strings.HasPrefix(path, href) {
		return true
	}

	return false
}

// pathParam is a parameter of a pattern of http.ServeMux ("{user}",
// "{rest...}").
var pathParam = regexp.MustCompile(`\{([^{}.]+)(\.\.\.)?\}`)

// trail appends to bc where the page is: the groups of the menu it is in
// (their titles), and the pages it is under (Sub) — their titles, linked,
// the parameters of their paths the request's. A page of no group and under
// no page (an editor of a record, out of the menu) is where the menu shows
// the request: the way to its active item (menuTrail).
func (m *HttpPageBuilder) trail(ctx *web.EventContext, bc *BreadcrumbsBuilder) {
	if m.GetMenuGroupBuilder() == nil && m.parent == nil && m.b != nil {
		m.b.menuTrail(ctx, bc, m.fullPath)
		return
	}
	appendRootGroups(ctx, bc, m.GetMenuGroupBuilder())
	var parents []*HttpPageBuilder
	for p := m.parent; p != nil; p = p.parent {
		parents = append([]*HttpPageBuilder{p}, parents...)
	}
	for _, p := range parents {
		href := pathParam.ReplaceAllStringFunc(p.fullPath, func(s string) string {
			return ctx.R.PathValue(pathParam.FindStringSubmatch(s)[1])
		})
		label := p.TTitle(ctx.Context())
		bc.Append(&Breadcrumb{Label: label, URI: href, Click: trailPageClick(p, href, label)})
	}
}

// menuTrail appends to bc the way of the menu to its item active at the
// request — the groups and the items it is under, and it —, each its title
// and its page (a group's, its page as in the trail of a model); self (the page shown, its title
// the trail's end) left out.
func (b *Builder) menuTrail(ctx *web.EventContext, bc *BreadcrumbsBuilder, self string) {
	nodes, _, activated := b.menuNodes(ctx)
	if len(activated) == 0 {
		return
	}
	for _, n := range menuNodePath(nodes, activated[0]) {
		if n.Value == self {
			continue
		}
		href, _ := n.Props["href"].(string)
		// a group: its page, as in the trail of a model (appendRootGroups)
		if name, ok := strings.CutPrefix(n.Key, MenuKeyGroup); ok && href == "" {
			if g := b.GetMenuGroup(name); g != nil {
				href = g.rootHref()
			}
		}
		bc.Append(&Breadcrumb{Label: n.Title, URI: href, Click: b.menuNodeClick(ctx, n, href)})
	}
}

// menuNodePath are the nodes from the root of nodes to the one of value v,
// it last; nil when there is none.
func menuNodePath(nodes []*MenuNode, v string) []*MenuNode {
	for _, n := range nodes {
		if n.Value == v {
			return []*MenuNode{n}
		}
		if p := menuNodePath(n.Children, v); p != nil {
			return append([]*MenuNode{n}, p...)
		}
	}
	return nil
}

// menuNodeClick is the click of a step of the way of the menu (menuTrail) to
// the node n at href: of a model, its listing's; of a page, of a group,
// theirs (trailPageClick); of another (a node of a record, of
// AddMenuRootFunc), an iframe.
func (b *Builder) menuNodeClick(ctx *web.EventContext, n *MenuNode, href string) string {
	if href == "" {
		return ""
	}
	switch {
	case strings.HasPrefix(n.Key, MenuKeyModel):
		if it := b.menuItems[menuKey(MenuItemModel, strings.TrimPrefix(n.Key, MenuKeyModel))]; it != nil {
			if mb, _ := it.Value.(*ModelBuilder); mb != nil && !mb.singleton {
				return mb.listingClick(ctx)
			}
		}
	case strings.HasPrefix(n.Key, MenuKeyPage):
		if it := b.menuItems[menuKey(MenuItemPage, strings.TrimPrefix(n.Key, MenuKeyPage))]; it != nil {
			page, _ := it.Value.(*HttpPageBuilder)
			return trailPageClick(page, href, n.Title)
		}
	case strings.HasPrefix(n.Key, MenuKeyGroup):
		return trailPageClick(b.GetMenuGroup(strings.TrimPrefix(n.Key, MenuKeyGroup)).rootPage(), href, n.Title)
	}
	return FrameDialogClick(href, n.Title)
}
