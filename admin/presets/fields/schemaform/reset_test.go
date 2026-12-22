package schemaform

import (
	"html"
	"strings"
	"testing"
)

// A field of an initial value: a button that puts it back, shown while the
// value is another (its title the value); a record's too (its fields', the
// whole); none of a field of no default, of `[reset=false]`.
func TestResetToDefault(t *testing.T) {
	got := html.UnescapeString(render(t, New(), `class Page {
	paper str = "a4"
	top int = 30
}
export class default {
	size float = 1.75
	page Page = new(; paper="a5")
	name str
	[reset=false]
	fixed int = 3
}`))
	for _, want := range []string{
		`data-schemaform-reset='size'`, `title='Back to the initial value: 1.75'`,
		`form["Value"].size = JSON.parse("1.75")`,
		`data-schemaform-reset='page'`, `title='Back to the initial value'`,
		`data-schemaform-reset='paper'`, `data-schemaform-reset='top'`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in:\n%.2000s", want, got)
		}
	}
	for _, not := range []string{`data-schemaform-reset='name'`, `data-schemaform-reset='fixed'`} {
		if strings.Contains(got, not) {
			t.Errorf("%s: a button", not)
		}
	}
	// the page's default its field's (a5), not its class's — its paper's
	// too
	if !strings.Contains(got, `form["Value"].page.paper = JSON.parse("\"a5\"")`) {
		t.Errorf("the paper's initial value not the page's")
	}
	if !strings.Contains(got, `"paper":"a5"`) {
		t.Errorf("the record's default: %.600s", got[strings.Index(got, "data-schemaform-reset='page'")-600:])
	}
}

// A choice of a class of a default (an instance): no button, never its text
// ("Default{}") put back.
func TestResetChoice(t *testing.T) {
	got := html.UnescapeString(render(t, New(), `class A { x str = "1" }
class B { y str }
export class default {
	pick? A|B = A()
}`))
	if strings.Contains(got, "data-schemaform-reset='pick'") || strings.Contains(got, "A{}") {
		t.Errorf("a choice's default: %.1500s", got)
	}
}
