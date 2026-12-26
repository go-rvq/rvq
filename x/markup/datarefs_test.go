package markup

import (
	"strings"
	"testing"
)

// A reference to data: a line [[data:sheet|chart:scope:name options]] — in
// Markdown, out of code — is a block marked with its kind, reference and
// options (one not valid left out); a line not of the form stays text; the
// rich text's block kept (never another attribute); made Markdown again,
// its line; drawn in its place by the host (ExpandDataRefs).
func TestDataRefs(t *testing.T) {
	md := "Antes\n\n[[data:sheet:pub:populacao]]\n\n[[data:chart:global:inflacao-anual caption=\"Inflação anual\" size=m columns=ano,variação max-rows=12 bad=x]]\n\n" +
		"```\n[[data:sheet:pub:in-code]]\n```\n\nveja [[data:sheet:pub:inline]] aqui\n\n[[data:table:pub:x]]\n\n[[data:sheet:Pub:x]]\n"
	got := Render(Markdown, md)
	for _, want := range []string{
		`<div class="mdkit-data-ref" data-kind="sheet" data-ref="pub:populacao">sheet:pub:populacao</div>`,
		`data-kind="chart" data-ref="global:inflacao-anual" data-caption="Inflação anual" data-columns="ano,variação" data-max-rows="12" data-size="m"`,
		"[[data:sheet:pub:in-code]]", "veja [[data:sheet:pub:inline]] aqui", "[[data:table:pub:x]]", "[[data:sheet:Pub:x]]",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in\n%s", want, got)
		}
	}
	if n := strings.Count(got, DataRefClass); n != 2 {
		t.Errorf("blocks: %d\n%s", n, got)
	}
	if strings.Contains(got, "bad") {
		t.Error("an option not known kept")
	}

	rich := Render(Rich, `<div class="mdkit-data-ref" data-kind="chart" data-ref="pub:vendas" data-size="xl" onclick="x()" data-caption="Vendas">x</div>`+
		`<div class="mdkit-data-ref" data-kind="script" data-ref="pub:x">y</div>`)
	if !strings.Contains(rich, `data-ref="pub:vendas"`) || strings.Contains(rich, "onclick") || strings.Contains(rich, `data-size="xl"`) ||
		strings.Contains(rich, "data-kind=\"script\"") {
		t.Errorf("rich: %s", rich)
	}
	refs := DataRefs(got)
	if len(refs) != 2 || refs[1].Caption != "Inflação anual" || refs[1].MaxRows != 12 || len(refs[1].Columns) != 2 {
		t.Fatalf("refs: %+v", refs)
	}
	if back := HTMLToMarkdown(got); !strings.Contains(back, "[[data:sheet:pub:populacao]]\n") ||
		!strings.Contains(back, `[[data:chart:global:inflacao-anual caption="Inflação anual" columns=ano,variação max-rows=12 size=m]]`) {
		t.Errorf("to Markdown: %q", back)
	}
	drawn := ExpandDataRefs(got, func(r DataRef) string { return "<figure>" + r.Kind + ":" + r.Name + "</figure>" })
	if !strings.Contains(drawn, "<figure>sheet:populacao</figure>") || !strings.Contains(drawn, "<figure>chart:inflacao-anual</figure>") ||
		strings.Contains(drawn, DataRefClass) {
		t.Errorf("drawn: %s", drawn)
	}
}
