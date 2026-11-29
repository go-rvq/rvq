package mail_sender

import (
	"context"
	"testing"
)

// A kind of a family registered: the family's label; of none, the kind.
func TestKindLabel(t *testing.T) {
	RegisterSubjectFamily("kindlabel", func(context.Context) string { return "Contato" })
	if got := KindLabel(context.Background(), "kindlabel.received"); got != "Contato" {
		t.Errorf("of a family: %q", got)
	}
	if got := KindLabel(context.Background(), "nofamily.sent"); got != "nofamily.sent" {
		t.Errorf("of none: %q", got)
	}
}
