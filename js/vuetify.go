package js

import "embed"

// Vuetify is the page's one Vuetify (vuetify/dist, built by js/vuetify):
// vuetify/vuetify.js, its CSS and the font of the icons in vuetify/assets.
//
//go:embed vuetify/dist
var Vuetify embed.FS
