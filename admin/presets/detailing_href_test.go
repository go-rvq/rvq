package presets

import (
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/presets/actions"

	"github.com/go-rvq/rvq/x/i18n"
)

type hrefCliente struct{ ID uint }
type hrefPedido struct {
	ID        uint
	ClienteID uint
}

// A child that lists records of another model (the orders of a client):
// its detail the other model's, by SetDetailingHrefFunc — ModelInfo's
// DetailingHref and HasDetailing reflect it; none, its own.
func TestDetailingHrefFunc(t *testing.T) {
	p := New(i18n.New())
	clientes := p.Model(&hrefCliente{}).URIName("clientes")
	pedidos := p.Model(&hrefPedido{}).URIName("pedidos")
	filho := NewModelBuilder(p, &hrefPedido{}, ModelWithID("cliente_pedidos")).URIName("pedidos")
	clientes.AddChild(filho)
	cliente := ID{Values: []any{"7"}}

	if got := filho.Info().DetailingHref(3, cliente); !strings.HasSuffix(got, "/clientes/7/pedidos/3") {
		t.Fatalf("its own: %s", got)
	}
	filho.SetDetailingDisabled(true)
	filho.SetDetailingHrefFunc(func(id any, parentID ...ID) string {
		return pedidos.Info().DetailingHref(id, parentID[:len(parentID)-1]...)
	})
	if got := filho.Info().DetailingHref(3, cliente); !strings.HasSuffix(got, "/pedidos/3") || strings.Contains(got, "clientes") {
		t.Fatalf("the other model's: %s", got)
	}
	if !filho.Info().HasDetailing() || filho.DetailingHrefFunc() == nil {
		t.Fatal("no detail with a detailing href func")
	}
	filho.SetDetailingHrefFunc(nil)
	if filho.Info().HasDetailing() != filho.HasDetailing() {
		t.Fatal("HasDetailing without a func")
	}
}

// The click of a row of a detail of an address: that detail in the overlay
// of the listing (the event Detailing of the listing of its model, the id,
// the overlay's Up), with Ctrl or Cmd the address in a new tab; no address,
// the row opens nothing.
func TestDetailingHrefOpen(t *testing.T) {
	open, ok := detailingHrefOpen("/admin/pedidos/3", actions.Content, "", "")
	if !ok {
		t.Fatal("not opened")
	}
	for _, want := range []string{`"/admin/pedidos"`, actions.Detailing, `"3"`, string(actions.Content.Up()),
		"$event.ctrlKey || $event.metaKey", `window.open("/admin/pedidos/3"`} {
		if !strings.Contains(open, want) {
			t.Errorf("no %s in %s", want, open)
		}
	}
	if strings.Contains(open, "pushState") {
		t.Errorf("gone to, not opened in the overlay: %s", open)
	}
	if _, ok := detailingHrefOpen("", actions.Content, "", ""); ok {
		t.Fatal("a row with no address opens")
	}
}
