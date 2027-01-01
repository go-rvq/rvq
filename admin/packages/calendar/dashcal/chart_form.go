package dashcal

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/packages/calendar"
	"github.com/go-rvq/rvq/admin/packages/helper"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// sliceOf are the records of a search: pointers to them.
func sliceOf(recs any) (out []any) {
	s := reflect.ValueOf(recs)
	for s.Kind() == reflect.Pointer {
		s = s.Elem()
	}
	if s.Kind() != reflect.Slice {
		return
	}
	for i := range s.Len() {
		e := s.Index(i)
		if e.Kind() == reflect.Struct {
			e = e.Addr()
		}
		out = append(out, e.Interface())
	}
	return
}

func (k *kit) chartForm() {
	mb := k.t.Model()
	mb.SetLabel("Chart").SetPluralLabel("Charts").SetModuleKey(MessagesKey)
	ed := mb.Editing("Title", "By", "Before", "After", "Shape", "Total", "Only", "Connections")
	choice := func(name string, items func(ctx *web.EventContext) []item, get func(o *Chart) *string) {
		ed.Field(name).ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			value := *get(field.Obj.(*Chart).withDefaults())
			return h.Div(selectOf(field.Label, items(ctx), field.FormKey, value).Attr("data-dashcal-"+strings.ToLower(name), true)).Class("mb-4")
		}).SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
			s, ok := given(ctx, field.FormKey)
			if ok && slices.ContainsFunc(items(ctx), func(i item) bool { return i.Value == s }) {
				*get(obj.(*Chart)) = s
			}
			return nil
		})
	}
	choice("By", func(ctx *web.EventContext) (out []item) {
		for _, l := range steps {
			out = append(out, item{calendar.GetMessages(ctx.Context()).LevelName(l), string(l)})
		}
		return
	}, func(o *Chart) *string { return &o.By })
	choice("Shape", func(ctx *web.EventContext) []item {
		m := GetMessages(ctx.Context())
		return []item{{m.ShapeStacked, Stacked}, {m.ShapeBars, Bars}, {m.ShapeLine, Line}}
	}, func(o *Chart) *string { return &o.Shape })
	number := func(name string, get func(o *Chart) *int) {
		ed.Field(name).ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			return h.Div(v.VTextField().Type("number").Label(field.Label).Variant(v.VariantOutlined).Density(v.DensityCompact).
				Attr("min", 0, "max", maxSteps-1).ErrorMessages(field.Errors...).
				Attr(web.VField(field.FormKey, fmt.Sprint(*get(field.Obj.(*Chart).withDefaults())))...)).Class("mb-2")
		}).SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
			if s, ok := given(ctx, field.FormKey); ok {
				n, err := strconv.Atoi(strings.TrimSpace(s))
				if err != nil {
					n = -1
				}
				*get(obj.(*Chart)) = n
			}
			return nil
		})
	}
	number("Before", func(o *Chart) *int { return &o.Before })
	number("After", func(o *Chart) *int { return &o.After })
	ed.Field("Total").ComponentFunc(k.totalField).SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
		if s, ok := given(ctx, field.FormKey); ok {
			obj.(*Chart).Total = s == "true"
		}
		return nil
	})
	ed.Field("Only").ComponentFunc(k.onlyField).SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
		// (none chosen: nothing of it is sent, but that it was asked)
		if _, asked := given(ctx, onlyAsked); !asked {
			return nil
		}
		ids := slices.Clone(ctx.R.Form[field.FormKey])
		// a list is sent an item in each name: Only[0], Only[1]…
		for i := 0; ; i++ {
			id, ok := given(ctx, fmt.Sprintf("%s[%d]", field.FormKey, i))
			if !ok {
				break
			}
			ids = append(ids, id)
		}
		obj.(*Chart).Only = strings.Join(slices.DeleteFunc(ids, func(s string) bool { return s == "" }), ",")
		return nil
	})
	ed.Field("Connections").ComponentFunc(k.connectionsField).SetterFunc(connectionsSetter)
	ed.Validators.AppendFunc(k.validateChart)
	k.t.FormEvent(eventForm, k.change, paramOp, paramConn, paramAt)
}

// onlyAsked says the form asked the records of the chart.
const onlyAsked = "OnlyAsked"

func (k *kit) totalField(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	o, value := field.Obj.(*Chart), "false"
	if o.Total {
		value = "true"
	}
	box := v.VCheckbox().Label(field.Label).Density(v.DensityCompact).TrueValue("true").FalseValue("false").
		Attr(web.VField(field.FormKey, value)...).Attr("data-dashcal-total", true)
	seen := map[string]bool{}
	again := false
	for _, c := range o.Connections {
		again, seen[c.Listing] = again || (c.Listing != "" && seen[c.Listing]), true
	}
	if again {
		return box.Hint(GetMessages(ctx.Context()).TotalHint).PersistentHint(true)
	}
	return box.HideDetails(true)
}

// onlyField is the choice of the records of the connections of all of them:
// those of the first model above the listing that is not the panel's.
func (k *kit) onlyField(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	o := field.Obj.(*Chart)
	scope, ok := k.t.FormScope(ctx)
	if !ok {
		return nil
	}
	panel, ids := k.t.ScopeRecords(scope)
	for _, c := range o.Connections {
		mb := k.listing(c.Listing)
		if !c.All || mb == nil {
			continue
		}
		above, n := mb.Parents(), 0
		for n < len(above) && n < len(panel) && panel[n] == above[n] {
			n++
		}
		if n == len(above) {
			continue
		}
		sel := helper.RecordSelect(above[n]).Label(field.Label + " " + above[n].TTitlePlural(ctx.Context())).Parents(ids[:n]...).
			Many(true).Values(o.only()...).Attr(web.VField(field.FormKey, o.only())...).Component(ctx)
		if sel == nil {
			continue
		}
		return h.Div(
			h.Input("").Type("hidden").Attr(web.VField(onlyAsked, "1")...), sel,
			h.Div(h.Text(GetMessages(ctx.Context()).OnlyHint)).Class("text-caption text-medium-emphasis"),
		).Class("mb-4").Attr("data-dashcal-only", above[n].ID())
	}
	return nil
}

func (k *kit) validateChart(obj any, _ presets.FieldModeStack, ctx *web.EventContext) (err web.ValidationErrors) {
	o, ok := obj.(*Chart)
	if !ok {
		return
	}
	bad := strings.ReplaceAll(GetMessages(ctx.Context()).BadSteps, "{max}", fmt.Sprint(maxSteps))
	if o.Before < 0 || o.Before+o.After+1 > maxSteps {
		err.FieldError("Before", bad)
	}
	if o.After < 0 {
		err.FieldError("After", bad)
	}
	k.validateConnections(o.Connections, ctx, &err)
	return
}
