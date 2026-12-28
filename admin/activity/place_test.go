package activity

import (
	"context"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/x/place"
)

// The address of an action: with the application locating addresses
// (PlaceFunc), its place — its map, the address in its tooltip —; without,
// the address. Text, never a Vue template (the address is the client's).
func TestOriginChip(t *testing.T) {
	freshPresets()
	builder := New(db, &TestActivityLog{})
	mb := builder.RegisterModel(pageModel)
	msgr := Messages_en_US
	render := func(c h.HTMLComponent) string { return h.MustString(c, context.Background()) }

	if got := render(mb.originChip(msgr, "{{x}}")); !strings.Contains(got, "IP Address: {{x}}") || !strings.Contains(got, "v-pre") {
		t.Errorf("no place: %s", got)
	}
	lat, lng := -20.75, -42.88
	builder.PlaceFunc(func(ip string) place.Place {
		return place.Place{City: "Viçosa", Region: "Minas Gerais", CountryName: "Brazil", Latitude: &lat, Longitude: &lng}
	})
	got := render(mb.originChip(msgr, "200.1.2.3"))
	for _, want := range []string{"Place: Viçosa, Minas Gerais, Brazil", "IP Address: 200.1.2.3", "openstreetmap", "v-pre", "data-activity-place"} {
		if !strings.Contains(got, want) {
			t.Errorf("located: no %s in %s", want, got)
		}
	}
	builder.PlaceFunc(func(string) place.Place { return place.Place{} })
	if got := render(mb.originChip(msgr, "10.0.0.1")); strings.Contains(got, "Place:") {
		t.Errorf("not located, a place: %s", got)
	}
}
