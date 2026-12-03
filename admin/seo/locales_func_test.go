package seo

import (
	"testing"

	"gorm.io/gorm"
)

// The locales of the SEOs made read when they are made (WithLocalesFunc):
// the site's (pt-BR), not the ones fixed before (en-US, a default the site
// has not); none read, none made.
func TestLocalesFunc(t *testing.T) {
	resetDB()
	t.Cleanup(resetDB)
	site := []string{"pt-BR"}
	b := New(dbForTest, WithLocales("en-US"), WithLocalesFunc(func(*gorm.DB) ([]string, error) { return site, nil }))
	if err := b.seedGlobal(dbForTest); err != nil {
		t.Fatal(err)
	}
	var codes []string
	dbForTest.Model(&RvqSEOSetting{}).Pluck("locale_code", &codes)
	if len(codes) != 1 || codes[0] != "pt-BR" {
		t.Errorf("made of %v, want [pt-BR]", codes)
	}
	resetDB()
	site = nil
	if err := b.seedGlobal(dbForTest); err != nil {
		t.Fatal(err)
	}
	var n int64
	dbForTest.Model(&RvqSEOSetting{}).Count(&n)
	if n != 0 {
		t.Errorf("%d made of no locale", n)
	}
}
