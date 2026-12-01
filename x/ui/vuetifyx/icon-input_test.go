package vuetifyx

import (
	"context"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
)

// The builder of an icon chosen: its tag and what it is told.
func TestVXIconInput(t *testing.T) {
	out := h.MustString(VXIconInput().Label("Ícone").ModelValue("mdi-web").Icons("mdi-web", "home").PageSize(60), context.Background())
	for _, want := range []string{"<vx-icon-input", `label='Ícone'`, `:model-value='"mdi-web"'`, `:icons='["mdi-web","home"]'`, `:page-size='60'`} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s in %s", want, out)
		}
	}
}
