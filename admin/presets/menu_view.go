package presets

import (
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

// A view of the admin (a workspace's, admin/packages/workspace): the items
// of the main menu it shows, how the menu opens, where it begins. It only
// narrows the menu: what the permissions deny stays out, and a page out of
// it is still reached by its address.

// MenuState is how the main menu opens.
type MenuState string

const (
	// MenuVisible: open (on a narrow screen, as ever: closed, over the page).
	MenuVisible MenuState = "visible"
	// MenuHidden: closed, its button opens it.
	MenuHidden MenuState = "hidden"
	// MenuRail: its icons alone (the rail, menu_rail.go).
	MenuRail MenuState = "rail"
)

// The keys of the items of the main menu: stable (the model's id, the page's
// path, the group's name), what a view keeps.
const (
	MenuKeyModel = "model:"
	MenuKeyPage  = "page:"
	MenuKeyGroup = "group:"
)

// MenuModelKey, MenuPageKey and MenuGroupKey are the keys of a model, a page
// and a group of the main menu (a model by its MenuID, as ModelItem).
func MenuModelKey(id string) string   { return MenuKeyModel + id }
func MenuPageKey(path string) string  { return MenuKeyPage + path }
func MenuGroupKey(name string) string { return MenuKeyGroup + name }

// MenuView is a view of the main menu.
type MenuView struct {
	// ID is the view's (a workspace's id): its Menu applied once as it is
	// entered, not again at each page of it.
	ID string
	// Items are the keys of the items shown: a model, a page — with what is
	// under it —, a group whole (what is created in it later too). A group
	// not in it shows the items of it that are; with none, it is not shown.
	// No items: the whole menu.
	Items []string
	// Menu is how the menu opens ("": as the browser keeps it).
	Menu MenuState
	// Home is where the view begins (the workspace's package goes there).
	Home string
}

// MenuViewFunc is the view of the main menu of a request: nil, the whole
// menu (its permissions').
type MenuViewFunc func(ctx *web.EventContext) *MenuView

// MenuView sets the view of the main menu of each request (a workspace's).
func (b *Builder) MenuView(f MenuViewFunc) *Builder {
	b.menuView = f
	return b
}

// MenuViewOf is the view of the main menu of ctx (nil: the whole menu).
func (b *Builder) MenuViewOf(ctx *web.EventContext) *MenuView {
	if b.menuView == nil || ctx == nil {
		return nil
	}
	return b.menuView(ctx)
}

// MenuChoices is the main menu whole of ctx — its permissions', no view —,
// each item with its key (MenuNode.Key): what a view chooses from.
func (b *Builder) MenuChoices(ctx *web.EventContext) []*MenuNode {
	nodes, _, _ := b.menuNodesOf(ctx, nil)
	return nodes
}

// filter is nodes as the view shows them: a node of a key of it whole; a
// node with children, the ones it shows (none: out); a node of no key (of
// AddMenuRootFunc), as it is; another, out.
func (v *MenuView) filter(nodes []*MenuNode) (out []*MenuNode) {
	keep := make(map[string]bool, len(v.Items))
	for _, k := range v.Items {
		keep[k] = true
	}
	var walk func(nodes []*MenuNode) []*MenuNode
	walk = func(nodes []*MenuNode) (out []*MenuNode) {
		for _, n := range nodes {
			switch {
			case n.Key == "":
				out = append(out, n)
			case keep[n.Key]:
				out = append(out, n)
			case len(n.Children) > 0 && strings.HasPrefix(n.Key, MenuKeyGroup):
				if children := walk(n.Children); len(children) > 0 {
					c := *n
					c.Children = children
					out = append(out, &c)
				}
			}
		}
		return
	}
	return walk(nodes)
}

// menuVarsOf are the expressions of vars.navDrawer and vars.navRail of the
// layout (presets_layout.go): the browser's (def…) without a view's Menu;
// with it, its state once as the view is entered (vars.__menuView), then
// the user's.
func menuVarsOf(view *MenuView, defDrawer, defRail string) (drawer, rail, applied string) {
	if view == nil || view.Menu == "" {
		return defDrawer, defRail, `""`
	}
	vDrawer, vRail := defDrawer, "false"
	switch view.Menu {
	case MenuHidden:
		vDrawer = "false"
	case MenuRail:
		vRail = "true"
	}
	key := h.JSONString(view.ID + "|" + string(view.Menu))
	drawer = "(vars.__menuView === " + key + " ? vars.navDrawer : (" + vDrawer + "))"
	rail = "(vars.__menuView === " + key + " ? vars.navRail : (" + vRail + "))"
	return drawer, rail, key
}
