package presets

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

// Every page of the admin draws the cards with an outline softly, as the
// widgets of the dashboards, and not in the color of the text.
func TestCardStyleInPages(t *testing.T) {
	b := New(i18n.New())
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil), Injector: &web.PageInjector{}}
	b.InjectAssets(ctx)
	if head := h.MustString(ctx.Injector.GetHeadHTMLComponent(), context.Background()); !strings.Contains(head, ".v-card.v-card--variant-outlined {") || !strings.Contains(head, ".v-theme--dark.v-card") {
		t.Errorf("no style of the cards: %.600s", head)
	}
}
