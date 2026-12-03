package userdocs

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/go-rvq/rvq/web"
)

// The documentation by level (docsTree): of the tree of the request — made
// once —, the roots, the children of a node, the way to a node; each node
// saying whether it has children, none given: for every node, the same
// as in the whole tree.
func TestDocsTreeLevels(t *testing.T) {
	tree := []*Node{
		{ID: "groups/content", Title: "Content", Children: []*Node{
			{ID: "posts", Title: "Posts", Children: []*Node{
				{ID: "posts/actions", Title: "Actions", Children: []*Node{{ID: "posts/actions/publish", Title: "Publish"}}},
				{ID: "posts/permissions", Title: "Permissions"},
			}},
		}},
		{ID: "dashboard", Title: "Dashboard"},
	}
	r := httptest.NewRequest("GET", "/admin/docs", nil)
	ctx := &web.EventContext{R: r.WithContext(context.WithValue(r.Context(), treeKey{}, tree))}
	src := docsTree{b: &Builder{}}

	var walk func(parent string, nodes []*Node)
	walk = func(parent string, nodes []*Node) {
		level := src.Roots(ctx)
		if parent != "" {
			level = src.Children(ctx, parent)
		}
		if len(level) != len(nodes) {
			t.Fatalf("%q: %d nodes, want %d", parent, len(level), len(nodes))
		}
		for i, n := range nodes {
			got := level[i]
			if got.ID != n.ID || got.Title != n.Title || got.HasChildren != (len(n.Children) > 0) || got.Children != nil {
				t.Errorf("%q: %+v, want %s (children %d)", parent, got, n.ID, len(n.Children))
			}
			walk(n.ID, n.Children)
		}
	}
	walk("", tree)

	path := src.Path(ctx, "posts/actions/publish")
	if len(path) != 4 || path[0].ID != "groups/content" || path[3].ID != "posts/actions/publish" {
		t.Errorf("the path: %+v", path)
	}
	if src.Path(ctx, "nowhere") != nil || src.Children(ctx, "nowhere") != nil {
		t.Error("a node not there")
	}
}
