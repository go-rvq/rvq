package seo

import (
	"encoding/json"
	"maps"
	"slices"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/media"
	"github.com/go-rvq/rvq/admin/media/base"
	"github.com/go-rvq/rvq/admin/media/media_library"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/fields/schemaform"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

// The parts of a Setting in the history: each value of it — a title, a
// description, the image — compared and put back alone (presets.PathOpener), by
// the words of its form and an input of its own.

// Names of the fields of a Setting that are not a text.
const (
	settingImage     = "OpenGraphImageFromMediaLibrary"
	settingMetadata  = "OpenGraphMetadata"
	settingVars      = "Vars"
	settingCustomize = "EnabledCustomize"
)

// ConfigureDiffing makes the history of mb compare and put back each value of
// its Setting field alone, in a model whose form has not the field (its SEO has
// a page of its own); one that has it does so by itself.
func (b *Builder) ConfigureDiffing(mb *presets.ModelBuilder, field string) {
	mb.Diffing().Field(field).PathOpener(b.SettingPath).SetterFunc(EditSetterFunc)
}

// SettingPath is the presets.PathOpener of a field Setting.
func (b *Builder) SettingPath(field *presets.FieldContext, ctx *web.EventContext) *presets.PathNode {
	setting, ok := field.Value().(Setting)
	if !ok {
		return nil
	}
	n := settingForm().PathNode(ctx, settingSchema(), jsonRecord(setting))
	if n == nil {
		return nil
	}
	// all of it: as the detail draws it, written by the form of the field
	n.Read, n.Editor, n.Shown = nil, nil, nil
	n.Detail = func() h.HTMLComponent { return b.vseoReadonly(field.FormKey, nil, &setting, ctx.R) }
	open := n.Open
	n.Open = func(name string) *presets.PathNode {
		in := open(name)
		if in == nil {
			return nil
		}
		switch name {
		case settingImage:
			b.imageNode(in, field.FormKey+"."+name, setting.OpenGraphImageFromMediaLibrary)
		case settingMetadata:
			in.Same = sameAs[[]OpenGraphMetadata]
		case settingVars:
			in.Same = sameAs[[]SettingVar]
			in.Read = readAs[[]SettingVar]
			in.Editor = b.varsInput
		}
		return in
	}
	return n
}

// imageNode draws n, the image of a Setting, by the media library; written by the
// keys of the form at key, read by the setter of its field.
func (b *Builder) imageNode(n *presets.PathNode, key string, image media_library.MediaBox) {
	box := func(readonly bool) h.HTMLComponent {
		image := image
		if image.ID.IsZero() {
			image.ID = ""
		}
		return media.QMediaBox(b.db).FieldName(key).Value(&image).Config(openGraphImageConfig()).Readonly(readonly)
	}
	n.Detail = func() h.HTMLComponent {
		if image.Url == "" && image.VideoLink == "" {
			return nil
		}
		return box(true)
	}
	n.Editor, n.FormKeys = func(string) h.HTMLComponent { return box(false) }, true
	n.Read = readAs[media_library.MediaBox]
	n.Same = sameAs[media_library.MediaBox]
	n.Shown = func() any {
		if image.ID.IsZero() {
			return nil
		}
		return image
	}
	n.Diff = nil
}

// varsInput writes the variables of a Setting: the editor of its form, whose
// value is their JSON.
func (b *Builder) varsInput(bind string) h.HTMLComponent {
	return b.varsTag().
		Attr(":model-value", "JSON.stringify("+bind+" || [])").
		Attr("@update:model-value", "(v) => { "+bind+" = JSON.parse(v || '[]') }")
}

// openGraphImageConfig is what the image of a Setting takes, and the sizes made
// of it.
func openGraphImageConfig() *media_library.MediaBoxConfig {
	return &media_library.MediaBoxConfig{
		AllowType: "image",
		Sizes: map[string]*base.Size{
			"og":            {Width: 1200, Height: 630},
			"twitter-large": {Width: 1200, Height: 600},
			"twitter-small": {Width: 630, Height: 630},
		},
	}
}

// settingSchema is the form of a Setting, in the order of its page.
func settingSchema() *schemaform.Schema {
	text := func(name string) *schemaform.Field {
		return &schemaform.Field{Name: name, Type: schemaform.DefaultType}
	}
	list := func(name string, of ...string) *schemaform.Field {
		s := &schemaform.Schema{Slice: true, Layout: schemaform.LayoutTable}
		for _, x := range of {
			s.Fields = append(s.Fields, text(x))
		}
		return &schemaform.Field{Name: name, Type: schemaform.FormType, Schema: s}
	}
	return &schemaform.Schema{Fields: []*schemaform.Field{
		{Name: settingCustomize, Type: "bool"},
		text("Title"), text("Description"), {Name: "Keywords", Type: "text"},
		list(settingVars, "name", "description", "value"),
		text("OpenGraphTitle"), text("OpenGraphDescription"), text("OpenGraphURL"), text("OpenGraphType"), text("OpenGraphImageURL"),
		// (drawn by imageNode)
		text(settingImage),
		list(settingMetadata, "Property", "Content"),
	}}
}

func settingForm() *schemaform.Builder {
	return schemaform.New().FieldInfo(func(ctx *web.EventContext, path string) (i schemaform.FieldInfo) {
		segs := presets.PathSegments(path)
		if len(segs) == 0 {
			return
		}
		msgr := i18n.MustGetModuleMessages(ctx.Context(), I18nSeoKey, Messages_en_US).(*Messages)
		i.Label = map[string]string{
			settingCustomize:       msgr.Customize,
			"Title":                msgr.Title,
			"Description":          msgr.Description,
			"Keywords":             msgr.Keywords,
			settingVars:            msgr.CustomVars,
			"name":                 msgr.CustomVarName,
			"description":          msgr.Description,
			"value":                msgr.CustomVarValue,
			"OpenGraphTitle":       msgr.OpenGraphTitle,
			"OpenGraphDescription": msgr.OpenGraphDescription,
			"OpenGraphURL":         msgr.OpenGraphURL,
			"OpenGraphType":        msgr.OpenGraphType,
			"OpenGraphImageURL":    msgr.OpenGraphImageURL,
			settingImage:           msgr.OpenGraphImage,
			settingMetadata:        msgr.OpenGraphMetadata,
			"Property":             msgr.OpenGraphMetadataProperty,
			"Content":              msgr.OpenGraphMetadataContent,
		}[segs[len(segs)-1]]
		return
	})
}

// variablesPath is the presets.PathOpener of the setting variables of a
// RvqSEOSetting: each by its label.
func (b *Builder) variablesPath(field *presets.FieldContext, ctx *web.EventContext) *presets.PathNode {
	ss, ok := field.Obj.(*RvqSEOSetting)
	if !ok {
		return nil
	}
	names := map[string]bool{}
	for name := range ss.Variables {
		names[name] = true
	}
	if seo := b.GetSEO(ss.Name); seo != nil {
		for name := range seo.settingVars {
			names[name] = true
		}
	}
	s := &schemaform.Schema{}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		s.Fields = append(s.Fields, &schemaform.Field{Name: name, Type: schemaform.DefaultType})
	}
	return schemaform.New().FieldInfo(func(ctx *web.EventContext, path string) schemaform.FieldInfo {
		return schemaform.FieldInfo{Label: i18n.PT(ctx.Context(), I18nSeoKey, "SettingVar", path)}
	}).PathNode(ctx, s, jsonRecord(ss.Variables))
}

// jsonRecord is v as its JSON is read.
func jsonRecord(v any) (out map[string]any) {
	if raw, err := json.Marshal(v); err == nil {
		_ = json.Unmarshal(raw, &out)
	}
	if out == nil {
		out = map[string]any{}
	}
	return
}

// readAs is value, as JSON gives it, as a T is kept.
func readAs[T any](value any) (any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var v T
	if err = json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return v, nil
}

// sameAs: two values that are the same T.
func sameAs[T any](old, current presets.DiffValue) bool {
	var a, b T
	if json.Unmarshal(old.Raw, &a) != nil || json.Unmarshal(current.Raw, &b) != nil {
		return false
	}
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	return errX == nil && errY == nil && string(x) == string(y)
}
