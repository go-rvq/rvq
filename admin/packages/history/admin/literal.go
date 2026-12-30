package admin

import (
	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/x/inert"
)

// literal is s as text, never a Vue template (inert.Text): what a revision
// recorded — a value, its author, its tag, a key of a map — is its writer's,
// and a "{{ … }}" in it would run in the browser of who reads the history.
func literal(s string) *h.HTMLTagBuilder { return inert.Text(s) }
