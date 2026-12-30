package seo

import (
	"context"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/x/i18n"
)

// SettingParts are the parts of a field Setting (presets FieldBuilder.Parts),
// drawn by the component of the whole.
func SettingParts(ctx context.Context) []presets.FieldPart {
	msgr := i18n.MustGetModuleMessages(ctx, I18nSeoKey, Messages_en_US).(*Messages)
	return []presets.FieldPart{
		{Name: "Title", Label: msgr.Title},
		{Name: "Description", Label: msgr.Description},
		{Name: "Keywords", Label: msgr.Keywords},
		{Name: "OpenGraphTitle", Label: msgr.OpenGraphTitle},
		{Name: "OpenGraphDescription", Label: msgr.OpenGraphDescription},
		{Name: "OpenGraphURL", Label: msgr.OpenGraphURL},
		{Name: "OpenGraphType", Label: msgr.OpenGraphType},
		{Name: "OpenGraphImageURL", Label: msgr.OpenGraphImageURL},
		{Name: "OpenGraphImageFromMediaLibrary", Label: msgr.OpenGraphImage},
		{Name: "OpenGraphMetadata", Label: msgr.OpenGraphMetadata},
		{Name: "EnabledCustomize", Label: msgr.Customize},
	}
}
