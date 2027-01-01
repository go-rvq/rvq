package presets

// cardStyle is the look of a card with an outline (v.VariantOutlined), the one
// of the widgets of the dashboards (dashboard's cardStyle): a soft border,
// round corners and a light shadow, in the light theme and in the dark one.
// Vuetify draws the outline in the color of the text, black, which stands out
// of the page; its stylesheets come after the theme's: two classes, to win.
// An annotation chosen (vx-annot-card--active) keeps the color of its author.
const cardStyle = `
				.v-card.v-card--variant-outlined {
					border: 1px solid rgba(var(--v-border-color), .07);
					border-radius: 12px;
				}
				.v-card--variant-outlined:not(.vx-annot-card--active) {
					background: rgb(var(--v-theme-surface));
					box-shadow: 0 1px 2px rgba(16, 24, 40, .04), 0 4px 16px -4px rgba(16, 24, 40, .08);
				}
				.v-theme--dark.v-card.v-card--variant-outlined {
					border-color: rgba(255, 255, 255, .06);
				}
				.v-theme--dark.v-card--variant-outlined:not(.vx-annot-card--active) {
					box-shadow: 0 1px 2px rgba(0, 0, 0, .35), 0 4px 16px -4px rgba(0, 0, 0, .45);
				}
`
