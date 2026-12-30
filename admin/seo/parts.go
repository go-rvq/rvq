package seo

import (
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

// settingPath is the presets.PathOpener of a field Setting: what is inside it, by
// its words; it is drawn by the component of the whole.
func settingPath(field *presets.FieldContext, ctx *web.EventContext) *presets.PathNode {
	msgr := i18n.MustGetModuleMessages(ctx.Context(), I18nSeoKey, Messages_en_US).(*Messages)
	labels := map[string]string{
		"Title":                          msgr.Title,
		"Description":                    msgr.Description,
		"Keywords":                       msgr.Keywords,
		"OpenGraphTitle":                 msgr.OpenGraphTitle,
		"OpenGraphDescription":           msgr.OpenGraphDescription,
		"OpenGraphURL":                   msgr.OpenGraphURL,
		"OpenGraphType":                  msgr.OpenGraphType,
		"OpenGraphImageURL":              msgr.OpenGraphImageURL,
		"OpenGraphImageFromMediaLibrary": msgr.OpenGraphImage,
		"OpenGraphMetadata":              msgr.OpenGraphMetadata,
		"EnabledCustomize":               msgr.Customize,
	}
	return &presets.PathNode{Kind: presets.PathStruct, Value: field.Value(), Open: func(name string) *presets.PathNode {
		if label := labels[name]; label != "" {
			return &presets.PathNode{Label: label}
		}
		return nil
	}}
}
