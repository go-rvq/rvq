package helper

import (
	"context"
	"net/http"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
)

type chipOrg struct{ ID uint }
type chipItem struct {
	ID    uint
	OrgID uint
}

// chipAdmin: items of an organization (/admin/orgs/{org}/items), and the
// same items at the root (/admin/items), both with a detail; the
// organizations without.
func chipAdmin(t *testing.T, p *perm.Builder) (orgs, items, rootItems *presets.ModelBuilder) {
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(newSelDB(t, &chipOrg{}, &chipItem{})))
	b.Permission(p)
	orgs = b.Model(&chipOrg{}).URIName("orgs")
	items = presets.NewModelBuilder(b, &chipItem{}, presets.ModelWithID("org_items")).URIName("items")
	orgs.AddChild(items)
	rootItems = b.Model(&chipItem{}).URIName("items")
	items.Detailing("ID")
	rootItems.Detailing("ID")
	return
}

func chipString(c h.HTMLComponent) string {
	return strings.ReplaceAll(h.MustString(c, context.Background()), "&#34;", `"`)
}

// chipCtx is a request under the parents given (the ones of its URL).
func chipCtx(parents ...model.ID) *web.EventContext {
	r, _ := http.NewRequest(http.MethodPost, "/", nil)
	if parents != nil {
		r = r.WithContext(context.WithValue(r.Context(), presets.ParentsModelIDKey, presets.IDSlice(parents)))
	}
	return &web.EventContext{R: r}
}

func chipID(v string) model.ID { return model.ID{Values: []any{v}} }

// The chip of a record: its link the address of its detail (not of its
// listing), its click the Detailing event of its listing in a dialog; of a
// nested model, under the request's parents cut to the model's depth, or
// the ones given.
func TestRecordChip(t *testing.T) {
	_, items, rootItems := chipAdmin(t, perm.New().AllowAll())

	got := chipString(RecordChip(chipCtx(), rootItems, chipID("7"), "Seven"))
	for _, want := range []string{"Seven", `href='/admin/items/7'`, `"/admin/items"`, actions.Detailing,
		`"7"`, string(actions.Dialog), actions.Dialog.PortalName(), "@click.prevent", "tonal"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}

	// the request's parents: an org and a record under it — cut to the depth
	// of items (the org)
	got = chipString(RecordChip(chipCtx(chipID("4"), chipID("9")), items, chipID("7"), "Seven"))
	if !strings.Contains(got, `href='/admin/orgs/4/items/7'`) || !strings.Contains(got, `"/admin/orgs/4/items"`) {
		t.Errorf("not under the request's org: %s", got)
	}
	// the parents given, over the request's
	got = chipString(RecordChip(chipCtx(chipID("4")), items, chipID("7"), "Seven", chipID("5")))
	if !strings.Contains(got, `href='/admin/orgs/5/items/7'`) || strings.Contains(got, "/orgs/4") {
		t.Errorf("not under the org given: %s", got)
	}
}

// A detail of another address (SetDetailingHrefFunc): the link that address,
// the click the Detailing event of its listing.
func TestRecordChip_DetailingHrefFunc(t *testing.T) {
	_, items, rootItems := chipAdmin(t, perm.New().AllowAll())
	items.SetDetailingHrefFunc(func(id any, parentID ...presets.ID) string {
		return rootItems.Info().DetailingHref(id)
	})
	got := chipString(RecordChip(chipCtx(chipID("4")), items, chipID("7"), "Seven"))
	if !strings.Contains(got, `href='/admin/items/7'`) || !strings.Contains(got, `"/admin/items"`) || strings.Contains(got, "orgs") {
		t.Errorf("not the address of the func: %s", got)
	}
	items.SetDetailingHrefFunc(func(id any, parentID ...presets.ID) string { return "" })
	if got = chipString(RecordChip(chipCtx(chipID("4")), items, chipID("7"), "Seven")); strings.Contains(got, "@click") {
		t.Errorf("no address, a click: %s", got)
	}
}

// No detail: the form (its address, the EditForm event); neither, or no
// read permission, or no record: the title alone.
func TestRecordChip_NoDetailNoPermission(t *testing.T) {
	orgs, _, _ := chipAdmin(t, perm.New().AllowAll())
	got := chipString(RecordChip(chipCtx(), orgs, chipID("7"), "Seven"))
	if !strings.Contains(got, actions.EditForm) || !strings.Contains(got, `href='/admin/orgs/7/edit'`) ||
		!strings.Contains(got, `"/admin/orgs"`) {
		t.Errorf("not its form: %s", got)
	}
	orgs.SetEditingDisabled(true)
	if got = chipString(RecordChip(chipCtx(), orgs, chipID("7"), "Seven")); strings.Contains(got, "@click") || strings.Contains(got, "href") {
		t.Errorf("nothing to open, a click: %s", got)
	}

	_, _, denied := chipAdmin(t, perm.New().Policies(perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(perm.Anything).On(perm.Anything)))
	if got = chipString(RecordChip(chipCtx(), denied, chipID("7"), "Seven")); strings.Contains(got, "@click") || !strings.Contains(got, "Seven") {
		t.Errorf("no permission, a click: %s", got)
	}
	_, _, rootItems := chipAdmin(t, perm.New().AllowAll())
	if got = chipString(RecordChip(chipCtx(), rootItems, model.ID{}, "None")); strings.Contains(got, "@click") {
		t.Errorf("no record, a click: %s", got)
	}
}

// The read only of a selector draws each record chosen as RecordChip: its
// link the detail's, not the listing's (the id taken for a parent before).
func TestModelSelector_ReadonlyComponentOfRecordIsTheChip(t *testing.T) {
	_, _, rootItems := chipAdmin(t, perm.New().AllowAll())
	sel := &ModelSelectorBuilder{foreignModel: rootItems}
	got := chipString(sel.ReadonlyComponentOfRecord(&chipItem{ID: 7}, []string{"Seven"}, chipCtx(), true))
	if !strings.Contains(got, `href='/admin/items/7'`) || !strings.Contains(got, actions.Detailing) {
		t.Errorf("not the chip of the record: %s", got)
	}
}

// A title is text, not a Vue template: v-pre on it, in the chip and as the
// text of a listing's cell.
func TestRecordChip_TitleNotATemplate(t *testing.T) {
	_, _, rootItems := chipAdmin(t, perm.New().AllowAll())
	title := "{{ constructor }}"
	if got := chipString(RecordChip(chipCtx(), rootItems, chipID("7"), title)); !strings.Contains(got, "<span v-pre>"+title) {
		t.Errorf("the chip's title compiled: %s", got)
	}
	sel := &ModelSelectorBuilder{foreignModel: rootItems}
	if got := chipString(sel.ReadonlyComponentOfRecord(&chipItem{ID: 7}, []string{title}, chipCtx(), false)); !strings.Contains(got, "v-pre") {
		t.Errorf("the cell's title compiled: %s", got)
	}
}
