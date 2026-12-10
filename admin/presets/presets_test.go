package presets

import (
	"context"
	"net/http/httptest"

	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"

	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

func TestIsMenuItemActive(t *testing.T) {
	cases := []struct {
		// path means current url path
		path string
		// link means menu item link
		link string

		excepted bool
	}{
		{"", "/", true},
		{"/", "/", true},
		{"/", "/order", false},
		{"/order", "/order", true},
		{"/order/1", "/order", true},
		{"/order#", "/order", true},
		{"/product", "/order", false},
		{"/product", "/", false},
	}

	type io struct {
		ctx      *web.EventContext
		m        *ModelBuilder
		excepted bool
	}

	var toIO []io
	b := New(i18n.New())
	for _, c := range cases {
		// the menu item follows the model's link when it has one
		m := NewModelBuilder(b, &struct{}{})
		m.link = c.link

		toIO = append(toIO, io{
			ctx: &web.EventContext{
				R: &http.Request{
					URL: &url.URL{
						Path: c.path,
					},
				},
			},
			m:        m,
			excepted: c.excepted,
		})
	}

	for i, io := range toIO {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			if got := io.m.isMenuItemActive(io.ctx); got != io.excepted {
				t.Errorf("isMenuItemActive() = %v, excepted %v", got, io.excepted)
			}
		})
	}
}

// MenuActiveFunc: the item of a model active at a page of its own out of
// its listing's path too (an editor of its records), not at another.
func TestMenuActiveFunc(t *testing.T) {
	b := New(i18n.New())
	m := NewModelBuilder(b, &struct{}{})
	m.link = "/order"
	m.MenuActiveFunc(func(r *http.Request) bool { return strings.HasPrefix(r.URL.Path, "/order-editor/") })
	for path, want := range map[string]bool{"/order": true, "/order-editor/7": true, "/product": false} {
		ctx := &web.EventContext{R: &http.Request{URL: &url.URL{Path: path}}}
		if got := m.isMenuItemActive(ctx); got != want {
			t.Errorf("%s: %v", path, got)
		}
	}
}

// ButtonObjCompFunc: the button of the action of a record made whole by it,
// of the record (its id, its object), in place of the default.
func TestActionButtonObjCompFunc(t *testing.T) {
	a := &ActionBuilder{}
	a.ButtonObjCompFunc(func(_ *web.EventContext, id string, obj any) h.HTMLComponent {
		return h.A(h.Text(obj.(string))).Href("/p/" + id)
	})
	def := func(*web.EventContext, *OnClick) h.HTMLComponent { return h.Text("default") }
	got := strings.TrimSpace(h.MustString(a.BuildButton(def, nil, "7", "Livro",
		&web.EventContext{R: httptest.NewRequest("GET", "/", nil)}), context.Background()))
	if got != "<a href='/p/7'>Livro</a>" {
		t.Errorf("the button: %q", got)
	}
}

// The card list of a list editor (its default): the items in a card of
// their own, a space between them; none with no item.
func TestListEditorListContainer(t *testing.T) {
	b := &ListEditorListBuilder{}
	if b.Container(nil, nil) != nil {
		t.Error("a container with no item")
	}
	got := h.MustString(b.Container(nil, h.HTMLComponents{h.Div(h.Text("a")), h.Div(h.Text("b"))}), context.Background())
	for _, want := range []string{"data-list-editor-items", "d-flex flex-column ga-3", "<v-card", "<div>a</div>"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}
}
