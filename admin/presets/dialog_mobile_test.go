package presets

import (
	"context"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// SetMobileFullscreen: the dialog on the whole screen of a phone (and by its
// button); without it, by its button alone.
func TestDialogMobileFullscreen(t *testing.T) {
	draw := func(d *DialogBuilder) string {
		return h.MustString(d.Component(h.Div(h.Text("x"))), context.Background())
	}
	if s := draw(Dialog("p").SetMobileFullscreen(true)); !strings.Contains(s, "closer.fullscreen || $vuetify.display.smAndDown") {
		t.Errorf("mobile fullscreen: %s", s)
	}
	if s := draw(Dialog("p")); strings.Contains(s, "smAndDown") || !strings.Contains(s, "closer.fullscreen") {
		t.Errorf("by its button alone: %s", s)
	}
}
