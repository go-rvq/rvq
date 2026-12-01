package presets

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
)

// A message with a body shows it in itself, below its text; a persistent one
// stays until it is closed (no timeout), the others go after their
// duration.
func TestRenderFlashBodyPersistent(t *testing.T) {
	out := h.MustString(RenderFlash(&FlashMessage{Text: "Made.", Persistent: true,
		Body: h.Code("the-code").Attr("data-code", true)}), context.Background())
	for _, want := range []string{"Made.", "data-flash-body", `data-code`, "the-code", `:timeout='-1'`} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s in:\n%s", want, out)
		}
	}
	if strings.Index(out, "Made.") > strings.Index(out, "the-code") {
		t.Error("the body before the text")
	}
	plain := h.MustString(RenderFlash(&FlashMessage{Text: "Saved."}), context.Background())
	if strings.Contains(plain, "data-flash-body") || !strings.Contains(plain, `:timeout='5000'`) {
		t.Errorf("a plain message:\n%s", plain)
	}
}

// A message of an event that pushes a state goes in the page the state
// loads (the portal update marked so): the one here is replaced, and its
// body — a code shown once — never goes in a cookie.
func TestFlashAfterPushState(t *testing.T) {
	for _, push := range []bool{true, false} {
		p := web.New().Page(func(ctx *web.EventContext) (pr web.PageResponse, err error) { return })
		p.RegisterEventHandler("make", WrapEventHandler(web.EventFunc(func(ctx *web.EventContext) (r web.EventResponse, err error) {
			ctx.Flash = &FlashMessage{Text: "Made.", Persistent: true, Body: h.Code("the-code")}
			if push {
				r.PushState = web.Location(nil)
			}
			return
		})))
		w := httptest.NewRecorder()
		p.ServeHTTP(w, multipartestutils.NewMultipartBuilder().EventFunc("make").BuildEventFuncRequest())
		var r struct {
			UpdatePortals []struct {
				Name           string `json:"name"`
				Body           string `json:"body"`
				AfterPushState bool   `json:"afterPushState"`
			} `json:"updatePortals"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
			t.Fatalf("%v: %s", err, w.Body.String())
		}
		if len(r.UpdatePortals) != 1 || r.UpdatePortals[0].Name != FlashPortalName ||
			!strings.Contains(r.UpdatePortals[0].Body, "the-code") || r.UpdatePortals[0].AfterPushState != push {
			t.Errorf("push %v: %s", push, w.Body.String())
		}
		for _, c := range w.Result().Cookies() {
			t.Errorf("push %v: a cookie %s", push, c.Name)
		}
	}
}
