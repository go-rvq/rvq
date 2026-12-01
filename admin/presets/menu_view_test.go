package presets

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/web"
)

func menuKeysOf(nodes []*MenuNode) (out []string) {
	for _, n := range nodes {
		out = append(out, n.Key)
		out = append(out, menuKeysOf(n.Children)...)
	}
	return
}

func titles(nodes []*MenuNode) (out []string) {
	for _, n := range nodes {
		s := n.Title
		if len(n.Children) > 0 {
			s += "(" + strings.Join(titles(n.Children), ",") + ")"
		}
		out = append(out, s)
	}
	return
}

// A view of the menu: a model or a page of it shown (with what is under it),
// a group of it whole, a group out of it with the items of it that are (none:
// out), a node of no key (of AddMenuRootFunc) as it is.
func TestMenuViewFilter(t *testing.T) {
	tree := []*MenuNode{
		{Title: "Root"}, // of AddMenuRootFunc: no key
		{Title: "Content", Key: MenuGroupKey("content"), Children: []*MenuNode{
			{Title: "Posts", Key: MenuModelKey("posts")},
			{Title: "Pages", Key: MenuModelKey("pages")},
		}},
		{Title: "Site", Key: MenuGroupKey("site"), Children: []*MenuNode{
			{Title: "Menus", Key: MenuModelKey("menus")},
			{Title: "Sub", Key: MenuGroupKey("sub"), Children: []*MenuNode{
				{Title: "Deep", Key: MenuModelKey("deep")},
			}},
		}},
		{Title: "Admin", Key: MenuGroupKey("admin"), Children: []*MenuNode{
			{Title: "Users", Key: MenuModelKey("users")},
		}},
		{Title: "Report", Key: MenuPageKey("/report"), Children: []*MenuNode{
			{Title: "Monthly", Key: MenuPageKey("/report/monthly")},
		}},
	}
	for name, c := range map[string]struct {
		items []string
		want  string
	}{
		"an item of a group":      {[]string{MenuModelKey("posts")}, "Root|Content(Posts)"},
		"a group whole":           {[]string{MenuGroupKey("site")}, "Root|Site(Menus,Sub(Deep))"},
		"deep in a group":         {[]string{MenuModelKey("deep")}, "Root|Site(Sub(Deep))"},
		"a page with its pages":   {[]string{MenuPageKey("/report")}, "Root|Report(Monthly)"},
		"none of a group: out":    {[]string{MenuModelKey("nothing")}, "Root"},
		"several, in their order": {[]string{MenuModelKey("users"), MenuModelKey("pages")}, "Root|Content(Pages)|Admin(Users)"},
	} {
		got := strings.Join(titles((&MenuView{Items: c.items}).filter(tree)), "|")
		if got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
	// the tree itself untouched (a group shown narrower is a copy)
	if got := strings.Join(titles(tree[1:2]), ""); got != "Content(Posts,Pages)" {
		t.Errorf("the tree changed: %s", got)
	}
}

// The menu of a request with a view: its items only — the choices of it
// (MenuChoices) the whole menu, each with its key.
func TestMenuViewOfBuilder(t *testing.T) {
	b := menuBuilder()
	alpha := b.Model(&menuAlpha{}).URIName("alphas").MenuID()
	beta := b.Model(&menuBeta{}).URIName("betas").MenuID()
	b.MenuOrder(b.MenuGroup("letters").Add(ModelItem(alpha)), ModelItem(beta))
	b.MenuView(func(ctx *web.EventContext) *MenuView {
		if ctx.R.URL.Query().Get("view") == "" {
			return nil
		}
		return &MenuView{ID: "v", Items: []string{MenuModelKey(beta)}}
	})
	b.Build()

	ctx := func(q string) *web.EventContext {
		return &web.EventContext{R: httptest.NewRequest("GET", "/admin"+q, nil)}
	}
	all := "group:letters model:" + alpha + " model:" + beta
	whole, _, _ := b.menuNodes(ctx(""))
	if got := strings.Join(menuKeysOf(whole), " "); got != all {
		t.Errorf("the whole menu: %s", got)
	}
	viewed, _, _ := b.menuNodes(ctx("?view=1"))
	if got := strings.Join(menuKeysOf(viewed), " "); got != "model:"+beta {
		t.Errorf("the view's menu: %s", got)
	}
	if got := strings.Join(menuKeysOf(b.MenuChoices(ctx("?view=1"))), " "); got != all {
		t.Errorf("the choices: %s", got)
	}
}

// How the menu opens: the browser's without a view's Menu; with it, its state
// once as the view is entered, then the user's (vars.__menuView).
func TestMenuVarsOf(t *testing.T) {
	d, r, k := menuVarsOf(nil, "DEF_DRAWER", "DEF_RAIL")
	if d != "DEF_DRAWER" || r != "DEF_RAIL" || k != `""` {
		t.Errorf("no view: %s %s %s", d, r, k)
	}
	d, r, k = menuVarsOf(&MenuView{ID: "w1", Menu: MenuHidden}, "DEF_DRAWER", "DEF_RAIL")
	if !strings.Contains(d, ": (false))") || !strings.Contains(r, ": (false))") || k != `"w1|hidden"` ||
		!strings.Contains(d, `vars.__menuView === "w1|hidden" ? vars.navDrawer`) {
		t.Errorf("hidden: %s | %s | %s", d, r, k)
	}
	d, r, _ = menuVarsOf(&MenuView{ID: "w1", Menu: MenuRail}, "DEF_DRAWER", "DEF_RAIL")
	if !strings.Contains(d, "(DEF_DRAWER)") || !strings.Contains(r, ": (true))") {
		t.Errorf("rail: %s | %s", d, r)
	}
}
