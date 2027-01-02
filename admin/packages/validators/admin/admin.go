// Package admin mounts the validators package into an rvq presets admin: a
// Validator CRUD where records are seeded by the application and only the Value
// (GAD algorithm), Doc (markdown) and Messages (per-language error texts)
// overrides are user-editable. Clearing an override and saving resets it to the
// registered default. The detail view renders the documentation (markdown) that
// explains the algorithm.
package admin

import (
	"context"
	"errors"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/gadcode"
	"github.com/go-rvq/rvq/admin/packages/helper/comps"
	vmessages "github.com/go-rvq/rvq/admin/packages/validators/messages"
	vmodels "github.com/go-rvq/rvq/admin/packages/validators/models"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/thirdpart/gorm/datatypes"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/vue"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"gorm.io/gorm"
)

func configureValidator(b *presets.Builder, db *gorm.DB) *presets.ModelBuilder {
	mb := Model(b, &vmodels.Validator{}, presets.ModelWithID(ValidatorModelID)).
		MenuIcon("mdi-check-decagram")

	// records are seeded by the application, not created/removed by users (one
	// of the system, by nobody: the model's BeforeDelete).
	mb.SetCreatingDisabled(true)
	mb.SetDeletingDisabled(true)

	mb.Listing("Name", "Description", "DefaultLang", "System").
		SearchColumns("name", "description").
		OrderBy("name")

	ed := mb.Editing("Value", "Doc", "Messages")

	// Value: the GAD module, in the admin's editor of gad — the registered one,
	// when there is no override. Empty, or as it is registered, uses it.
	gadcode.Setup(b)
	ed.Field("Value").
		ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			m := vmessages.Get(ctx.Context())
			code := field.StringValue()
			if strings.TrimSpace(code) == "" {
				code = field.Obj.(*vmodels.Validator).InitialValue
			}
			var errs h.HTMLComponents
			for _, e := range field.Errors {
				errs = append(errs, v.VAlert(h.Text(e)).Type("error").Density("compact").Variant(v.VariantTonal).Class("mt-2").
					Style("white-space:pre-wrap"))
			}
			return h.Div(
				h.Div(h.Text(field.Label)).Class("text-caption text-medium-emphasis mb-1"),
				vue.FormField(vx.VXGadCode().Language(gadcode.Gad).API(gadcode.API(strings.TrimSuffix(b.GetURIPrefix(), "/"))).MinHeight("20rem")).
					Value(field.FormKey, code).Bind(),
				h.Div(h.Text(m.ValueHint)).Class("text-caption text-medium-emphasis mt-1"),
				errs,
			).Class("mb-4").Attr("data-validator-code", true)
		}).
		Validator(presets.FieldValidatorFunc(func(field *presets.FieldContext) (verr web.ValidationErrors) {
			code := field.StringValue()
			if strings.TrimSpace(code) == "" {
				return
			}
			if _, err := vmodels.EncodeScript(code); errors.Is(err, vmodels.ErrNoValidation) {
				verr.FieldError(field.Name, vmessages.Get(field.EventContext.Context()).ErrNoValidation)
			} else if err != nil {
				verr.FieldError(field.Name, err.Error())
			}
			return
		}))

	// Doc: markdown documentation (big textarea).
	ed.Field("Doc").
		ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			m := vmessages.Get(ctx.Context())
			return presets.LongTextFieldComponentFunc(field, ctx).
				Rows(10).AutoGrow(true).Attr("hint", m.DocHint).Attr("persistent-hint", true)
		})

	// Messages: {LANG: {KEY: VALUE}} edited with the JSONMap editor (the language
	// is the row key; the value cell holds the inner {key: text} as JSON). A field
	// validator enforces the shape.
	comps.JSONMapField(mb, ed.Field("Messages"), languageKeyComp).
		NameLabelFunc(func(ctx context.Context) string { return vmessages.Get(ctx).MessagesLang }).
		ValueLabelFunc(func(ctx context.Context) string { return vmessages.Get(ctx).MessagesValue }).
		Build()

	ed.Field("Messages").Validator(presets.FieldValidatorFunc(func(field *presets.FieldContext) (verr web.ValidationErrors) {
		val, _ := field.Value().(datatypes.NullJSONMap)
		if err := vmodels.ValidateMessagesFormat(val); err != nil {
			verr.FieldError(field.Name, vmessages.Get(field.EventContext.Context()).ErrMessagesFormat)
		}
		return
	}))

	mb.Listing().Field("System").ComponentFunc(systemChip)
	configureDetailing(mb)
	mb.Detailing().Field("System").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		if !field.Obj.(*vmodels.Validator).System {
			return nil
		}
		return h.Div(systemChip(field, ctx)).Class("mb-4")
	})
	return mb
}

// systemChip marks a validator of the system: changed, not deleted.
func systemChip(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	// an element, empty: the listing makes its cell of it
	if !field.Obj.(*vmodels.Validator).System {
		return h.Div()
	}
	m := vmessages.Get(ctx.Context())
	return h.Div(v.VChip(h.Text(m.OfSystem)).Size(v.SizeSmall).Variant(v.VariantTonal).
		Attr("title", m.SystemHint)).Attr("data-validator-system", true)
}

// languageKeyComp renders the row-key cell (the language code) as a text field.
func languageKeyComp(_ *presets.FieldContext, nameKey string) h.HTMLComponent {
	return v.VTextField().Density("compact").HideDetails(true).Attr("v-model", "item."+nameKey)
}

// configureDetailing renders the detail view: the metadata, the effective
// algorithm and the documentation (markdown) explaining it.
func configureDetailing(mb *presets.ModelBuilder) {
	dt := mb.Detailing("Name", "Description", "DefaultLang", "System", "Algorithm", "Doc")

	dt.Field("Algorithm").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		val := field.Obj.(*vmodels.Validator)
		m := vmessages.Get(ctx.Context())
		return h.Div(
			v.VLabel(h.Text(m.ValidatorAlgorithm)),
			vx.VXCode(val.EffectiveValue()).Language(gadcode.Gad).LineNumbers(true),
		).Class("mb-4")
	})

	dt.Field("Doc").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		val := field.Obj.(*vmodels.Validator)
		m := vmessages.Get(ctx.Context())
		doc := val.EffectiveDoc()
		if doc == "" {
			return nil
		}
		return h.Div(
			v.VLabel(h.Text(m.ValidatorDoc)),
			h.Div(h.RawHTML(mdToHTML(doc))).Class("markdown-body"),
		).Class("mb-4")
	})
}
