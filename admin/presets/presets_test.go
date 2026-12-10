package presets

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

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
