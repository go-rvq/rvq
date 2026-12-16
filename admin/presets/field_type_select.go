package presets

import (
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"net/url"
	"strings"

	"github.com/go-playground/form"
	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/vue"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

type (
	SelectConfigor interface {
		Many(ctx *FieldContext) bool
		AvailableKeys(ctx *FieldContext) []string
		KeyLabels(ctx *FieldContext, key []string) []string
		KeyLabelsAndHints(ctx *FieldContext, key []string) [][2]string
		SelectedKey(ctx *FieldContext) string
		SelectedKeys(ctx *FieldContext) []string
		SetSelectedKey(ctx *FieldContext, key string) (err error)
		SetSelectedKeys(ctx *FieldContext, key []string) (err error)
		ToStringWrap(ctx *FieldContext, key, label string) (newLabel string)
	}

	GetSelectConfigor interface {
		SelectConfigor() SelectConfigor
	}
)

type SelectConfig struct {
	ManyFunc func(ctx *FieldContext) bool
	// AvailableKeys list of pairs of key and label [[key, label], ...]
	AvailableKeysFunc     func(ctx *FieldContext) []string
	KeyLabelsFunc         func(ctx *FieldContext, key []string) []string
	KeyLabelsAndHintsFunc func(ctx *FieldContext, key []string) [][2]string
	SelectedKeyFunc       func(ctx *FieldContext) string
	SelectedKeysFunc      func(ctx *FieldContext) []string
	SetSelectedKeyFunc    func(ctx *FieldContext, key string) (err error)
	SetSelectedKeysFunc   func(ctx *FieldContext, key []string) (err error)
	ToStringWrapFunc      func(ctx *FieldContext, key, label string) (newLabel string)
}

func (s *SelectConfig) Many(ctx *FieldContext) bool {
	if s.ManyFunc == nil {
		return false
	}
	return s.ManyFunc(ctx)
}

func (s *SelectConfig) AvailableKeys(ctx *FieldContext) []string {
	return s.AvailableKeysFunc(ctx)
}

// KeyLabels are the labels of the keys: KeyLabelsFunc's, else the labels of
// KeyLabelsAndHintsFunc, else the keys themselves.
func (s *SelectConfig) KeyLabels(ctx *FieldContext, key []string) (r []string) {
	if s.KeyLabelsFunc == nil && s.KeyLabelsAndHintsFunc != nil {
		labelsAndHints := s.KeyLabelsAndHintsFunc(ctx, key)
		r = make([]string, len(labelsAndHints))
		for i, label := range labelsAndHints {
			r[i] = label[0]
		}
		return
	}
	if s.KeyLabelsFunc == nil {
		return key
	}
	return s.KeyLabelsFunc(ctx, key)
}

func (s *SelectConfig) KeyLabelsAndHints(ctx *FieldContext, key []string) (r [][2]string) {
	if s.KeyLabelsAndHintsFunc == nil {
		var labels []string
		if s.KeyLabelsFunc == nil {
			labels = key
		} else {
			labels = s.KeyLabelsFunc(ctx, key)
		}
		r = make([][2]string, len(labels))
		for i, label := range labels {
			r[i] = [2]string{label, ""}
		}
		return
	}
	return s.KeyLabelsAndHintsFunc(ctx, key)
}

func (s *SelectConfig) SelectedKey(ctx *FieldContext) string {
	if s.SelectedKeyFunc != nil {
		return s.SelectedKeyFunc(ctx)
	}
	return ctx.StringValue()
}

func (s *SelectConfig) SelectedKeys(ctx *FieldContext) []string {
	if s.SelectedKeysFunc != nil {
		return s.SelectedKeysFunc(ctx)
	}
	return strings.Split(ctx.StringValue(), ",")
}

func (s *SelectConfig) SetSelectedKey(ctx *FieldContext, key string) (err error) {
	if s.SetSelectedKeyFunc != nil {
		return s.SetSelectedKeyFunc(ctx, key)
	}
	d := form.NewDecoder()
	return d.Decode(ctx.Obj, url.Values{
		ctx.Name: []string{key},
	})
}

func (s *SelectConfig) SetSelectedKeys(ctx *FieldContext, key []string) (err error) {
	if s.SetSelectedKeyFunc != nil {
		return s.SetSelectedKeysFunc(ctx, key)
	}
	d := form.NewDecoder()
	return d.Decode(ctx.Obj, url.Values{
		ctx.Name: key,
	})
}

func (s *SelectConfig) ToStringWrap(ctx *FieldContext, key, label string) (newLabel string) {
	if s.ToStringWrapFunc != nil {
		return s.ToStringWrapFunc(ctx, key, label)
	}
	return label
}

type FieldSelectConfigor func() *SelectConfig

func SelectorConfigorFromFieldContext(field *FieldContext) SelectConfigor {
	switch t := field.RawValue().(type) {
	case GetSelectConfigor:
		return t.SelectConfigor()
	case SelectConfigor:
		return t
	default:
		if cfg, _ := field.Field.GetData(selectFieldDataConfigor).(SelectConfigor); cfg != nil {
			return cfg
		}
		panic("not a SelectConfigor")
	}
}

func SelectWriteComponentFunc(field *FieldContext, _ *web.EventContext) (comp h.HTMLComponent) {
	var (
		cfg     = SelectorConfigorFromFieldContext(field)
		keys    = cfg.AvailableKeys(field)
		options = make([]any, len(keys))
		val     any
	)

	for i, labelAndHint := range cfg.KeyLabelsAndHints(field, keys) {
		options[i] = map[string]any{
			"value": keys[i],
			"title": labelAndHint[0],
			"hint":  labelAndHint[1],
		}
	}

	sel := v.VSelect().
		Label(field.InputLabel()).
		Items(options).
		Density(v.DensityComfortable).
		ItemValue(`value`).
		ItemTitle(`title`).
		ErrorMessages(field.Errors...).
		Attr("v-model", "fieldValue.value")

	if field.Field.hint {
		sel.Hint(field.HintLoader()).PersistentHint(true)
	}

	if cfg.Many(field) {
		val = cfg.SelectedKeys(field)
	} else {
		val = cfg.SelectedKey(field)
	}

	return vue.FormField(sel).Value(field.FormKey, val)
}

// SelectChipGroupComponentFunc is the field of a choice (its SelectConfigor,
// as SelectWriteComponentFunc's) as a group of chips (vx-advanced-select's
// ChipGroup): each option a chip, the chosen marked — several of a choice of
// many; required and chosen, one marked always (none at first: its
// validation says it). In a detail or a listing, as the select's.
// AsChipGroup.
func SelectChipGroupComponentFunc(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
	if field.Mode.Dot().HasAny(DETAIL, LIST) {
		return SelectReadComponentFunc(field, ctx)
	}
	var (
		cfg     = SelectorConfigorFromFieldContext(field)
		keys    = cfg.AvailableKeys(field)
		many    = cfg.Many(field)
		options = make([]map[string]string, len(keys))
		val     any
		chosen  bool
	)
	for i, lh := range cfg.KeyLabelsAndHints(field, keys) {
		options[i] = map[string]string{"value": keys[i], "title": lh[0]}
	}
	if many {
		ks := cfg.SelectedKeys(field)
		val, chosen = ks, len(ks) > 0
	} else {
		k := cfg.SelectedKey(field)
		val, chosen = k, k != ""
	}
	sel := vx.VXAdvancedSelect().Label(field.InputLabel()).Items(options).ItemValue("value").ItemText("title").
		ChipGroup(true).Many(many).Mandatory(field.Field.required && chosen && !many).
		ErrorMessages(field.Errors...).
		Attr("v-model", "fieldValue.value")
	if field.Field.hint {
		sel.Hint(field.HintLoader())
	}
	if field.Required {
		// " *" after its label (assets/fix-layout.css)
		sel.Attr("aria-required", "true")
	}
	return vue.FormField(sel).Value(field.FormKey, val)
}

// AsChipGroup draws the field — of a type of a choice (RegisterSelectType,
// ConfigureSelectField) — as a group of chips (SelectChipGroupComponentFunc)
// instead of a select.
func (f *FieldBuilder) AsChipGroup() *FieldBuilder {
	return f.ComponentFunc(SelectChipGroupComponentFunc)
}

func SelectReadComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	var (
		comp h.HTMLComponents
		cfg  = SelectorConfigorFromFieldContext(field)
	)

	if cfg == nil {
		cfg = field.Value().(SelectConfigor)
	}

	if cfg.Many(field) {
		selectedKeys := cfg.SelectedKeys(field)
		if len(selectedKeys) == 0 {
			return nil
		}

		if !field.MustInput && field.Label != "" {
			comp = append(comp, v.VLabel(h.Text(field.Label)))
		}

		labelsComp := v.VChipGroup().Attr(":model-value", cfg.KeyLabels(field, selectedKeys))
		comp = append(comp, labelsComp)
	} else {
		selectedKey := cfg.SelectedKey(field)
		if len(selectedKey) == 0 {
			return nil
		}

		if !field.MustInput && field.Label != "" {
			comp = append(comp, v.VLabel(h.Text(field.Label)))
		}

		comp = append(comp, h.Div(h.Text(cfg.KeyLabels(field, []string{selectedKey})[0])).Class("pt-1 mb-3"))
	}
	return comp
}

func SelectToStringComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	var (
		cfg = SelectorConfigorFromFieldContext(field)
		key = cfg.SelectedKey(field)
	)

	if len(key) == 0 {
		return h.Text("")
	}

	labels := cfg.KeyLabels(field, []string{key})

	labels[0] = cfg.ToStringWrap(field, key, labels[0])

	return h.Text(labels[0])
}

type selectFieldDataType uint8

const selectFieldDataConfigor selectFieldDataType = iota

func RegisterSelectType(p *Builder, typ any, cfg *SelectConfig) {
	p.FieldDefaults(LIST).
		FieldType(typ).
		SetData(selectFieldDataConfigor, cfg).
		ComponentFunc(func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
			comp := SelectToStringComponentFunc(field, ctx)
			if comp != nil {
				comp = h.Td(comp)
			}
			return comp
		})

	p.FieldDefaults(WRITE).
		FieldType(typ).
		SetData(selectFieldDataConfigor, cfg).
		ComponentFunc(SelectWriteComponentFunc)

	p.FieldDefaults(DETAIL).
		FieldType(typ).
		SetData(selectFieldDataConfigor, cfg).
		ComponentFunc(SelectReadComponentFunc)
}

func ConfigureSelectField(mb *ModelBuilder, name string, mode FieldMode, cfg SelectConfigor) {
	if mode == 0 {
		mode = ALL
	}
	if mode.Has(LIST) {
		mb.Listing().Field(name).
			SetData(selectFieldDataConfigor, cfg).
			ComponentFunc(func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
				comp := SelectToStringComponentFunc(field, ctx)
				if comp != nil {
					comp = h.Td(comp)
				}
				return comp
			})
	}

	if mode.Has(DETAIL) && mb.hasDetailing {
		mb.detailing.Field(name).
			SetData(selectFieldDataConfigor, cfg).
			ComponentFunc(SelectReadComponentFunc)
	}

	setter := func(obj interface{}, field *FieldContext, ctx *web.EventContext) (err error) {
		if cfg.Many(field) {
			var keys []string
			if v := field.EventContext.R.Form.Get(field.FormKey); len(v) > 0 {
				keys = strings.Split(v, ",")
			}
			return cfg.SetSelectedKeys(field, keys)
		}
		return cfg.SetSelectedKey(field, field.EventContext.R.Form.Get(field.FormKey))
	}

	if mb.Editing().HasCreatingBuilder() {
		if mode.Has(NEW) {
			mb.Editing().CreatingBuilder().Field(name).
				SetData(selectFieldDataConfigor, cfg).
				ComponentFunc(func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
					if mode.Has(field.Mode.Dot()) {
						return SelectWriteComponentFunc(field, ctx)
					}
					return nil
				}).
				SetterFunc(setter)
		}

		if mode.Has(EDIT) {
			mb.Editing().Field(name).
				SetData(selectFieldDataConfigor, cfg).
				ComponentFunc(func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
					if mode.Has(field.Mode.Dot()) {
						return SelectWriteComponentFunc(field, ctx)
					}
					return nil
				}).
				SetterFunc(setter)
		}
	} else if mode.Has(EDIT) || mode.Has(NEW) {
		mb.Editing().Field(name).
			SetData(selectFieldDataConfigor, cfg).
			ComponentFunc(func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
				if mode.Has(field.Mode.Dot()) {
					return SelectWriteComponentFunc(field, ctx)
				}
				return nil
			}).
			SetterFunc(setter)
	}
}
