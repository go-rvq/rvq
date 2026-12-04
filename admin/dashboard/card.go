package dashboard

import (
	h "github.com/go-rvq/htmlgo"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// widgetCard is the card of a widget: a soft border, round corners and a
// layered shadow — not Vuetify's outline, the color of the text, that stood
// out of the page —, raised a little under the pointer (cardStyle).
func widgetCard(children ...h.HTMLComponent) *v.VCardBuilder {
	return v.VCard(children...).Variant(v.VariantFlat).Class("dashboard-card h-100")
}

// cardStyle is the look of the cards of the widgets, in the light theme and
// in the dark one; in the root of every page of a panel.
var cardStyle = h.Tag("component").Attr(":is", "'style'").Children(h.RawHTML(`
.dashboard .dashboard-card {
  background: rgb(var(--v-theme-surface));
  border: 1px solid rgba(var(--v-border-color), .07);
  border-radius: 12px;
  box-shadow: 0 1px 2px rgba(16, 24, 40, .04), 0 4px 16px -4px rgba(16, 24, 40, .08);
  transition: box-shadow .2s ease, transform .2s ease;
}
.dashboard .dashboard-card:hover {
  box-shadow: 0 2px 4px rgba(16, 24, 40, .05), 0 12px 28px -6px rgba(16, 24, 40, .14);
}
.v-theme--dark .dashboard .dashboard-card, .v-theme--dark.dashboard .dashboard-card {
  border-color: rgba(255, 255, 255, .06);
  box-shadow: 0 1px 2px rgba(0, 0, 0, .35), 0 4px 16px -4px rgba(0, 0, 0, .45);
}
.v-theme--dark .dashboard .dashboard-card:hover, .v-theme--dark.dashboard .dashboard-card:hover {
  box-shadow: 0 2px 4px rgba(0, 0, 0, .4), 0 12px 28px -6px rgba(0, 0, 0, .6);
}
`))
