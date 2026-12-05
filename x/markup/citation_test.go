package markup

import "testing"

// A citation of the rich text editor (its plugin citations) kept as it is:
// its data-*, its class, its text (Pandoc's); made Markdown, its text.
func TestCitationKept(t *testing.T) {
	in := `<p>a <span data-type="citation" data-key="silva2020" data-locator="p. 23" data-prefix="ver" class="citation">[ver @silva2020, p. 23]</span></p>`
	if got := Render(Rich, in); got != in {
		t.Errorf("rendered:\n got %s\nwant %s", got, in)
	}
	if got := Convert(Rich, Markdown, in); got != "a [ver @silva2020, p. 23]" && got != "a [ver @silva2020, p. 23]\n" {
		t.Errorf("as Markdown: %q", got)
	}
}
