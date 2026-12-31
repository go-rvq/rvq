package integration_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// What an action says is shown once: in the flash portal, by the wrapper of
// the events — in the page a push state loads, when there is one —, never in
// the snackbar of the layout too (#53). An error of a bulk action is in its
// dialog, and there only.
func TestActionMessageOnce(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:actionmsg_%d?mode=memory&cache=shared", atomic.AddInt64(&paSeq, 1))), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(&PAPost{}); err != nil {
		t.Fatal(err)
	}
	db.Create(&PAPost{ID: 1, Title: "old"})

	p := presets.New(i18n.New()).URIPrefix("/admin")
	p.DataOperator(gorm2op.DataOperator(db))
	mb := p.Model(&PAPost{}, presets.ModelWithID("posts"))
	l := mb.Listing("ID", "Title")
	d := mb.Detailing("Title")

	const said = "said by the action"
	say := func(_ string, ctx *web.EventContext) error { ctx.Flash = said; return nil }
	fail := func(_ string, ctx *web.EventContext) error {
		ctx.Flash = &presets.FlashMessage{Text: said, Color: "error"}
		return nil
	}
	quiet := func(string, *web.EventContext) error { return nil }
	d.Action("Say").UpdateFunc(say)
	d.Action("Fail").UpdateFunc(fail)
	d.Action("Quiet").UpdateFunc(quiet)
	l.Action("Say").UpdateFunc(say)
	l.ItemAction("Say").UpdateFunc(say)
	l.BulkAction("Say").UpdateFunc(func(_ []string, ctx *web.EventContext, _ *web.EventResponse) error {
		ctx.ShowMessage(said)
		return nil
	})
	l.BulkAction("Say failed").UpdateFunc(func(_ []string, ctx *web.EventContext, _ *web.EventResponse) error {
		ctx.ShowError(errors.New(said))
		return nil
	})
	d.Action("Form").UpdateFunc(func(_ string, ctx *web.EventContext) error {
		ctx.ShowError(errors.New(said))
		return nil
	}).ComponentFunc(func(string, *web.EventContext) (h.HTMLComponent, error) { return h.Div(h.Text("the form")), nil })
	p.GetWebBuilder().RegisterEventFunc("ofTheBuilder", func(ctx *web.EventContext) (r web.EventResponse, err error) {
		switch ctx.R.FormValue(presets.ParamAction) {
		case "Denied":
			return r, perm.PermissionDenied
		case "Fail":
			return r, errors.New(said)
		}
		ctx.ShowMessage(said)
		r.Reload = true
		return
	})
	mb.RegisterEventFunc("reloads", func(ctx *web.EventContext) (r web.EventResponse, err error) {
		ctx.ShowMessage(said)
		r.Reload = true
		return
	})
	l.BulkAction("Quiet").UpdateFunc(func([]string, *web.EventContext, *web.EventResponse) error { return nil })
	l.BulkAction("Fail").UpdateFunc(func([]string, *web.EventContext, *web.EventResponse) error { return errors.New(said) })
	page := p.PagesRegistrator().New(presets.HttpPage("/files")).Layout(func(*web.EventContext) (r web.PageResponse, err error) { return })
	page.Action("Say").UpdateFunc(say)
	page.Build()
	mux := http.NewServeMux()
	p.Build(mux)

	const done, updated = "Successfully executed action", "Successfully Updated"
	const record, listing = "/admin/posts/1", "/admin/posts"
	for _, c := range []struct {
		name, url, event, action, want string
		query                          [][2]string
		// the message goes in the cookie, for a page loaded again; in the
		// dialog
		cookie, dialog bool
	}{
		{name: "record", url: record, event: actions.DoAction, action: "Say", want: said},
		{name: "record, nothing said", url: record, event: actions.DoAction, action: "Quiet", want: done},
		{name: "record, in a dialog", url: record, event: actions.DoAction, action: "Say", want: said,
			query: [][2]string{{presets.ParamOverlay, string(actions.Dialog)}}},
		{name: "record, its toolbar", url: record, event: actions.DoAction, action: "Say", want: said, cookie: true,
			query: [][2]string{{presets.ParamToolbarAction, "page"}}},
		{name: "page of the action", url: record, event: actions.DoAction, action: "Say", want: said,
			query: [][2]string{{presets.ParamActionPage, "1"}}},
		{name: "page of the action, failed", url: record, event: actions.DoAction, action: "Fail", want: said,
			query: [][2]string{{presets.ParamActionPage, "1"}}},
		{name: "listing", url: listing, event: actions.DoListingAction, action: "Say", want: said},
		{name: "row", url: listing, event: actions.DoListingItemAction, action: "Say", want: said},
		{name: "page", url: "/admin/files", event: actions.DoAction, action: "Say", want: said},
		{name: "bulk", url: listing, event: actions.DoBulkAction, action: "Say", want: said},
		{name: "bulk, nothing said", url: listing, event: actions.DoBulkAction, action: "Quiet", want: updated},
		{name: "bulk, failed", url: listing, event: actions.DoBulkAction, action: "Fail", want: said, dialog: true},
		{name: "bulk, said to fail", url: listing, event: actions.DoBulkAction, action: "Say failed", want: said, dialog: true},
		{name: "form of an action, failed", url: record, event: actions.DoAction, action: "Form", want: said, dialog: true},
		{name: "event that reloads", url: record, event: "reloads", want: said},
		{name: "event of the builder", url: listing, event: "ofTheBuilder", want: said},
		{name: "event of the builder, failed", url: listing, event: "ofTheBuilder", action: "Fail", want: said},
		{name: "event of the builder, denied", url: listing, event: "ofTheBuilder", action: "Denied", want: "Permission denied"},
		{name: "deleted", url: listing, event: actions.DoDelete, want: "Successfully Deleted"},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := multipartestutils.NewMultipartBuilder().PageURL(c.url).EventFunc(c.event).
				Query(presets.ParamAction, c.action).Query(presets.ParamID, "1").
				Query(presets.ParamBulkActionName, c.action).Query(presets.ParamSelectedIds, "1")
			for _, q := range c.query {
				b = b.Query(q[0], q[1])
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, b.BuildEventFuncRequest())
			var res struct {
				RunScript     string          `json:"runScript"`
				PushState     json.RawMessage `json:"pushState"`
				UpdatePortals []struct {
					Name string `json:"name"`
					Body string `json:"body"`
				} `json:"updatePortals"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
				t.Fatalf("%v: %.300s", err, w.Body.String())
			}
			if strings.Contains(res.RunScript, "presetsMessage") {
				t.Errorf("the snackbar of the layout too: %s", res.RunScript)
			}
			flashes, dialogs := 0, 0
			for _, pu := range res.UpdatePortals {
				n := strings.Count(pu.Body, c.want)
				if pu.Name != presets.FlashPortalName {
					dialogs += n
					continue
				}
				flashes += n
			}
			want := [2]int{1, 0}
			switch {
			case c.cookie:
				want = [2]int{}
			case c.dialog:
				want = [2]int{0, 1}
			}
			if got := [2]int{flashes, dialogs}; got != want {
				t.Errorf("shown in the flash and in the dialog %v times, want %v: %.900s", got, want, w.Body.String())
			}
			inCookie := false
			for _, ck := range w.Result().Cookies() {
				inCookie = inCookie || ck.Name == web.FlashCookieName && ck.Value != ""
			}
			if inCookie != c.cookie {
				t.Errorf("in the cookie: %v, want %v", inCookie, c.cookie)
			}
		})
	}
}
