package presets

import (
	"encoding/json"

	"github.com/go-rvq/rvq/web"
)

// MenuNode is one node of the data-driven side menu (a VTreeview item): a group
// (has Children) or a leaf (Value is the target path). Props carries the item's
// component props (the prepend icon, and href on leaves).
type MenuNode struct {
	Title string `json:"title"`
	Value string `json:"value"`
	// Key is its stable key (a model's, a page's, a group's: MenuModelKey…),
	// what a view of the menu keeps (MenuView); "" for a node of
	// AddMenuRootFunc, or a record's
	Key      string         `json:"key,omitempty"`
	Props    map[string]any `json:"props,omitempty"`
	Children []*MenuNode    `json:"children,omitempty"`
	// lazy: its children come when it is opened — an empty array, which is
	// what tells VTreeview to load them
	lazy bool
}

// MenuChip is a chip at the right of an item of the side menu: its text, its
// icon, its color, its hint, and the event its click runs at URL, with Query
// (a query string); an action of a model, say: the listing's URL,
// action=…&overlay=dialog, OpenActionDialog.
type MenuChip struct {
	Title string `json:"title"`
	Icon  string `json:"icon,omitempty"`
	Color string `json:"color,omitempty"`
	Hint  string `json:"hint,omitempty"`
	Event string `json:"event"`
	URL   string `json:"url"`
	Query string `json:"query,omitempty"`
	// Inline: the chip is the title of the item — drawn in its place, at its
	// left —, not at its right.
	Inline bool `json:"inline,omitempty"`
	// Clear is an icon at the right of the item — out of the chip — that
	// clears what the chip says (its event); nil, none.
	Clear *MenuChipAction `json:"clear,omitempty"`
}

// MenuChipAction is an action of a chip of the side menu: its icon, its
// hint, and the event its click runs at URL, with Query.
type MenuChipAction struct {
	Icon  string `json:"icon"`
	Hint  string `json:"hint,omitempty"`
	Event string `json:"event"`
	URL   string `json:"url"`
	Query string `json:"query,omitempty"`
}

// LazyChildren makes the children of the node come when it is opened: the
// event at url, with query (the node of the level: TreePage's "node").
func (n *MenuNode) LazyChildren(url, event string, query map[string]string) *MenuNode {
	n.lazy = true
	n.Children = nil
	if n.Props == nil {
		n.Props = map[string]any{}
	}
	n.Props["loadChildren"] = map[string]any{"url": url, "event": event, "query": query}
	return n
}

// SetChip gives the node the chip c (in its Props: the menu draws it).
func (n *MenuNode) SetChip(c *MenuChip) *MenuNode {
	if n.Props == nil {
		n.Props = map[string]any{}
	}
	n.Props["chip"] = c
	return n
}

func (n *MenuNode) MarshalJSON() ([]byte, error) {
	type node MenuNode
	if n.lazy && len(n.Children) == 0 {
		return json.Marshal(struct {
			*node
			Children []*MenuNode `json:"children"`
		}{(*node)(n), []*MenuNode{}})
	}
	return json.Marshal((*node)(n))
}

// has says the node or one under it has the value v.
func (n *MenuNode) has(v string) bool {
	return n.Value == v || menuPath(n.Children, v) != nil
}

// menuPath are the values of the nodes above the one of value v, from the
// top — nil when no node has it.
func menuPath(nodes []*MenuNode, v string) []string {
	for _, n := range nodes {
		if n.Value == v {
			return []string{}
		}
		if p := menuPath(n.Children, v); p != nil {
			return append([]string{n.Value}, p...)
		}
	}
	return nil
}

// MenuChildrenEvent is the event of a model that answers the children of its
// node of the menu (ModelBuilder.MenuChildren), in the response's data.
const MenuChildrenEvent = "presets_MenuChildren"

// MenuChildrenFunc are the children of a model's node of the menu, and the
// value of the one the request shows ("" for none).
type MenuChildrenFunc func(ctx *web.EventContext) (children []*MenuNode, active string)

// MenuChildren gives the node of the model in the menu children: those of f,
// loaded when the node is opened (MenuChildrenEvent), or with the page when
// the page is the model's — the one it shows active, the way to it open. A
// child whose value is a path (href in its props) opens that page, as an item
// of the menu does.
func (mb *ModelBuilder) MenuChildren(f MenuChildrenFunc) *ModelBuilder {
	mb.menuChildren = f
	mb.RegisterEventFunc(MenuChildrenEvent, func(ctx *web.EventContext) (r web.EventResponse, err error) {
		children, _ := f(ctx)
		if children == nil {
			children = []*MenuNode{}
		}
		r.Data = children
		return
	})
	return mb
}

// menuLoadChildrenScript loads the children of a node of the menu, from the
// event its props name (loadChildren).
const menuLoadChildrenScript = `(item) => {
	const n = item && item.raw ? item.raw : item;
	const l = n && n.props && n.props.loadChildren;
	if (!l) return Promise.resolve();
	let p = plaid().vars(vars).eventFunc(l.event).url(l.url);
	if (l.query) for (const k in l.query) p = p.query(k, l.query[k]);
	return p.go().then((r) => {
		n.children.splice(0, n.children.length, ...((r && r.data) || []));
	});
}`
