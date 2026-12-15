package presets

import (
	"encoding/json"
	h "github.com/go-rvq/htmlgo"
	"log"
	"mime/multipart"
	"net/url"

	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
)

// The form New filled in (go-rvq/rvq#40): ParamNewValues, the form's JSON
// (FormValuesOf) by the address of the New — what who opens it already knows
// of the record —, set over the new record by the setters of the form of
// creating before it is drawn; validated at its save, as ever.

// ParamNewValues is the parameter of the address of the New with the values
// its form opens with: a JSON object of the record's fields (FormValuesOf).
const ParamNewValues = "new_values"

// applyNewValues sets, over obj — the new record of the form of b —, the
// values of ParamNewValues of ctx: the request its form is drawn by (its
// list editors' items), or ctx's when it has none. A JSON that is not
// right, or names no field of the form (FormValuesOf), is logged and left
// out: the form opens all the same.
func (b *EditingBuilder) applyNewValues(ctx *web.EventContext, obj any) *web.EventContext {
	s := ctx.R.FormValue(ParamNewValues)
	if s == "" {
		return ctx
	}
	// the address without it: the form's own calls (a list editor's new row)
	// are not of a New filled in
	query := ctx.R.URL.Query()
	query.Del(ParamNewValues)
	r := ctx.R.Clone(ctx.R.Context())
	r.URL.RawQuery = query.Encode()
	form := url.Values{}
	for k, vs := range query {
		form[k] = vs
	}
	r.Form, r.PostForm = form, url.Values{}
	c := *ctx
	c.R = r

	v, err := DecodeFormJSON([]byte(s))
	if err == nil {
		var conv *FormJSON
		if conv, err = FormValuesOf(&b.FieldsBuilder, v); err == nil {
			for k, vs := range conv.Values {
				form[k] = vs
			}
			r.PostForm = conv.Values
			r.MultipartForm = &multipart.Form{Value: conv.Values}
			// its errors are not shown: it is validated at its save
			_ = b.Unmarshal(&FieldsSetterOptions{}, obj, b.mb.modelInfo, false, &c)
		}
	}
	if err != nil {
		log.Printf("presets: %s of %s: %v", ParamNewValues, b.mb.Info().URIName(), err)
	}
	return &c
}

// NewFormOpener opens the form New of a model, filled in (NewForm).
type NewFormOpener struct {
	mb      *ModelBuilder
	parents []ID
	values  map[string]any
	portal  string
	onSave  string
}

// NewForm is the opening of the form New of mb in a dialog: its values
// (Values), the portal it is drawn in (Portal), what runs after it is saved
// (OnSave).
func NewForm(mb *ModelBuilder) *NewFormOpener {
	return &NewFormOpener{mb: mb}
}

// Parents are the records mb's are under (its listing's address).
func (b *NewFormOpener) Parents(ids ...ID) *NewFormOpener {
	b.parents = ids
	return b
}

// Values are the fields of the record the form opens with, by name
// (ParamNewValues).
func (b *NewFormOpener) Values(v map[string]any) *NewFormOpener {
	b.values = v
	return b
}

// Portal is the portal of the page the dialog is drawn in (a web.Portal of
// the caller's — PortalComponent —: not the one of the dialog it is opened
// from, which it would take the place of); none, the dialog's
// (actions.Dialog).
func (b *NewFormOpener) Portal(name string) *NewFormOpener {
	b.portal = name
	return b
}

// OnSave is the script run after the record is saved: "$ID$" in it, its id.
func (b *NewFormOpener) OnSave(js string) *NewFormOpener {
	b.onSave = js
	return b
}

// Plaid is the call that opens it.
func (b *NewFormOpener) Plaid() *web.VueEventTagBuilder {
	e := web.Plaid().URL(b.mb.Info().ListingHref(b.parents...)).
		EventFunc(actions.New).
		Query(ParamOverlay, actions.Dialog.String())
	if b.portal != "" {
		e.Query(ParamTargetPortal, b.portal)
	}
	if len(b.values) > 0 {
		data, _ := json.Marshal(b.values)
		e.Query(ParamNewValues, string(data))
	}
	if b.onSave != "" {
		e.Query(ParamPostChangeCallback, web.CallbackScript(b.onSave).Encode())
	}
	return e
}

// PortalComponent is the portal of Portal in a form of its own, for the
// caller to place: the New drawn in it saves its fields alone — not with the
// form of the dialog or the page it is opened from (a portal inside them
// shares their form).
func (b *NewFormOpener) PortalComponent() h.HTMLComponent {
	return web.Scope(web.Portal().Name(b.portal)).FormInit()
}

// Go is the script that opens it.
func (b *NewFormOpener) Go() string {
	return b.Plaid().Go()
}
