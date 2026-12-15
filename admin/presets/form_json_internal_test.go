package presets

import (
	"io"
	"testing"
)

// The embedded files made the parts of a request: each by its field's key
// and index, its name, type and content; over the limit, refused.
func TestEmbeddedFiles(t *testing.T) {
	refs := map[string][]FormFileRef{
		"Photo":        {{Name: "a.png", Type: "image/png", Data: []byte("png!")}},
		"Docs[0].File": {{Part: "p"}, {Name: "b.txt", Type: "text/plain", Data: []byte("text")}},
		"NoneEmbedded": {{Part: "q"}},
	}
	out, err := embeddedFiles(refs, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	check := func(key, name, typ, data string) {
		fh := out[key]
		if fh == nil {
			t.Fatalf("%s: none", key)
		}
		f, err := fh.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(f)
		f.Close()
		if fh.Filename != name || fh.Header.Get("Content-Type") != typ || string(b) != data {
			t.Errorf("%s: %s %s %q", key, fh.Filename, fh.Header.Get("Content-Type"), b)
		}
	}
	check("Photo#0", "a.png", "image/png", "png!")
	check("Docs[0].File#1", "b.txt", "text/plain", "text")
	if len(out) != 2 {
		t.Errorf("parts: %d", len(out))
	}
	if _, err = embeddedFiles(refs, 5); err == nil {
		t.Error("over the limit: taken")
	}
}
