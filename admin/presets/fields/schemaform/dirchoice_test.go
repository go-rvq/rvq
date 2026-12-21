package schemaform

import (
	"context"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gad-lang/gad"
	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
)

const dirChoiceSrc = `export class default {
	[label="Formato", path="catalog/*/", include="*.gadx", ignore="_*,.*",
	 entry="card.gadx", default="catalog/abnt"]
	format dirChoice
}`

// a dirChoice of the fields of its own: the class each fields file names
const dirFieldsSrc = `export class default {
	[label="Formato", path="catalog/*/", include="*.gadx", ignore="_*,.*",
	 entry="card.gadx", fields="format.gad:Fields", default="catalog/abnt"]
	format dirChoice
}`

func dirChoiceFS() fstest.MapFS {
	return fstest.MapFS{
		"catalog/abnt/card.gadx":   {Data: []byte("abnt")},
		"catalog/abnt/format.gad":  {Data: []byte("")},
		"catalog/aacr2/card.gadx":  {Data: []byte("aacr2")},
		"catalog/aacr2/format.gad": {Data: []byte("")},
		"catalog/plain/card.gadx":  {Data: []byte("plain")},
		"catalog/_base/card.gadx":  {Data: []byte("base")},
		"catalog/.git/card.gadx":   {Data: []byte("git")},
		"catalog/empty/readme.txt": {Data: []byte("no template")},
		"catalog/file.gadx":        {Data: []byte("a file, not a directory")},
		"other/abnt/card.gadx":     {Data: []byte("out of the glob")},
	}
}

// the modules of the fields files: a label and an order of their own, and
// of abnt, the class of its fields
func dirModules(file string) (*gad.VM, gad.Dict, error) {
	switch file {
	case "catalog/abnt/format.gad":
		vm, c, err := New().runProgram(`class Fields {
	[label="Cidade"]
	city str
	[label="Colunas"]
	columns int = 2
}
return Fields`)
		if err != nil {
			return nil, nil, err
		}
		return vm, gad.Dict{"label": gad.Str("ABNT NBR 6029"), "order": gad.Int(1), "Fields": c}, nil
	case "catalog/aacr2/format.gad":
		return nil, gad.Dict{"label": gad.Str("AACR2"), "order": gad.Int(1)}, nil
	case "catalog/abnt/card.gadx", "catalog/plain/card.gadx":
		return nil, gad.Dict{"file": gad.Str(file)}, nil
	}
	return nil, nil, fs.ErrNotExist
}

func dirChoiceBuilder() *Builder {
	return New().DirChoiceFS(dirChoiceFS()).DirChoiceModule(dirModules)
}

// The options are the directories the glob finds, with what include asks and
// without what ignore leaves out, labelled and ordered by their fields file.
func TestDirChoiceOptions(t *testing.T) {
	b := dirChoiceBuilder()
	s, err := b.Parse(dirFieldsSrc)
	if err != nil {
		t.Fatal(err)
	}
	f := s.Fields[0]
	if f.Type != DirChoiceType || f.Enum == nil || !f.Enum.Options || f.DirChoice == nil {
		t.Fatalf("field = %+v", f)
	}
	dc := f.DirChoice
	if dc.Path != "catalog/*" || strings.Join(dc.Include, ",") != "*.gadx" || strings.Join(dc.Ignore, ",") != "_*,.*" ||
		dc.Entry != "card.gadx" || dc.FieldsFile != "format.gad" || dc.FieldsClass != "Fields" || f.Default.(map[string]any)[DirValuePath] != "catalog/abnt" {
		t.Fatalf("meta = %+v, default %v", dc, f.Default)
	}
	items, err := b.itemsOf(&web.EventContext{}, "format", f)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, it := range items {
		got = append(got, it.Name+"="+it.Label)
	}
	// order 0 (no fields file: its name), then order 1 by label
	if want := "catalog/plain=plain,catalog/aacr2=AACR2,catalog/abnt=ABNT NBR 6029"; strings.Join(got, ",") != want {
		t.Errorf("options = %s, want %s", strings.Join(got, ","), want)
	}
}

// DirChoiceInfo labels the options and says what goes under each (over a
// fields file's label), and leaves out the ones it refuses; none of it, the
// hint is the path.
func TestDirChoiceInfo(t *testing.T) {
	b := dirChoiceBuilder().DirChoiceInfo(func(f *Field, dir string) (string, string, bool) {
		switch dir {
		case "catalog/plain":
			return "", "", false
		case "catalog/abnt":
			return "ABNT (of the site)", "site", true
		}
		return "", "", true
	})
	s, err := b.Parse(dirFieldsSrc)
	if err != nil {
		t.Fatal(err)
	}
	items, err := b.itemsOf(&web.EventContext{}, "format", s.Fields[0])
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, it := range items {
		got = append(got, it.Name+"="+it.Label+"|"+it.Hint)
	}
	if want := "catalog/aacr2=AACR2|catalog/aacr2,catalog/abnt=ABNT (of the site)|site"; strings.Join(got, ",") != want {
		t.Errorf("options = %s, want %s", strings.Join(got, ","), want)
	}
}

// A value among the options is saved; one that is not is refused, as a choice.
func TestDirChoiceDecode(t *testing.T) {
	b := dirChoiceBuilder()
	s, err := b.Parse(dirChoiceSrc)
	if err != nil {
		t.Fatal(err)
	}
	v, err := b.DecodeForm(&web.EventContext{}, s, url.Values{"k.format": {"catalog/aacr2"}}, "k")
	if err != nil {
		t.Fatal(err)
	}
	if r, ok := v.(Record); !ok || len(r) != 1 || r[0].Value != "catalog/aacr2" {
		t.Errorf("value = %#v", v)
	}
	for _, bad := range []string{"catalog/_base", "other/abnt", "catalog/../other/abnt", "/etc", "catalog/empty"} {
		if _, err := b.DecodeForm(&web.EventContext{}, s, url.Values{"k.format": {bad}}, "k"); err == nil {
			t.Errorf("%q: saved", bad)
		}
	}
}

// Metadata that is not a path inside the FS is an error of the schema.
func TestDirChoiceBadMeta(t *testing.T) {
	for _, meta := range []string{
		``, // no path
		`path="../x/*"`,
		`path="/etc/*"`,
		`path="a\\b/*"`,
		`path="x/*", include="../*"`,
		`path="x/*", ignore="/a"`,
		`path="x/*", entry="../card.gadx"`,
		`path="x/*", fields="format.gad"`,
		`path="x/*", fields="../f.gad:F"`,
		`path="x/*", default="../y"`,
		`path="x/[*"`,
	} {
		src := "export class default {\n\t[" + meta + "]\n\tformat dirChoice\n}"
		if meta == "" {
			src = "export class default {\n\tformat dirChoice\n}"
		}
		if _, err := Parse(src); err == nil {
			t.Errorf("[%s]: read", meta)
		}
	}
	// the metadata of a dirChoice are of no other field
	if s, err := Parse("export class default {\n\t[path=\"x\"]\n\tv str\n}"); err != nil || s.Fields[0].DirChoice != nil {
		t.Errorf("str with path: %v %+v", err, s)
	}
}

// Without a FS there are no options: the form says so.
func TestDirChoiceNoFS(t *testing.T) {
	b := New()
	s, err := b.Parse(dirChoiceSrc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.itemsOf(&web.EventContext{}, "format", s.Fields[0]); err != ErrNoDirFS {
		t.Errorf("err = %v", err)
	}
	if got := render(t, b, dirChoiceSrc); !strings.Contains(got, ErrNoDirFS.Error()) {
		t.Errorf("no warning: %s", got)
	}
}

// A link out of the FS is not listed (the FS is an os.Root).
func TestDirChoiceSymlinkOut(t *testing.T) {
	dir := t.TempDir()
	out := t.TempDir()
	for _, p := range []string{filepath.Join(dir, "catalog", "in"), filepath.Join(out, "secret")} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "card.gadx"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(out, "secret"), filepath.Join(dir, "catalog", "out")); err != nil {
		t.Skip(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	b := New().DirChoiceFS(root.FS())
	s, err := b.Parse(`export class default { [path="catalog/*/", include="card.gadx"]; format dirChoice }`)
	if err != nil {
		t.Fatal(err)
	}
	opts, err := b.DirChoices(s.Fields[0])
	if err != nil || len(opts) != 1 || opts[0].Path != "catalog/in" {
		t.Errorf("options = %+v %v", opts, err)
	}
}

// The value as a module: the entry of a directory among the options; another
// path is an error, never imported.
func TestResolveDirChoice(t *testing.T) {
	b := dirChoiceBuilder()
	s, err := b.Parse(dirChoiceSrc)
	if err != nil {
		t.Fatal(err)
	}
	f := s.Fields[0]
	mod, err := b.ResolveDirChoice(f, "catalog/abnt/")
	if err != nil || mod["file"] != gad.Str("catalog/abnt/card.gadx") {
		t.Errorf("module = %v %v", mod, err)
	}
	imported := false
	b.DirChoiceModule(func(file string) (*gad.VM, gad.Dict, error) {
		if strings.HasSuffix(file, "card.gadx") {
			imported = true
		}
		return dirModules(file)
	})
	for _, bad := range []string{"other/abnt", "catalog/_base", "../catalog/abnt", "catalog/abnt/../../other/abnt", ""} {
		if _, err := b.ResolveDirChoice(f, bad); err == nil {
			t.Errorf("%q: resolved", bad)
		}
	}
	if imported {
		t.Error("a path out of the options was imported")
	}
}

// Of the fields of its own: the value is the path and the fields of the one
// chosen, read by its class — defaults filled, its types checked —; the path
// alone of one with no class.
func TestDirChoiceFields(t *testing.T) {
	b := dirChoiceBuilder()
	s, err := b.Parse(dirFieldsSrc)
	if err != nil {
		t.Fatal(err)
	}
	f := s.Fields[0]
	opts, err := b.DirChoices(f)
	if err != nil || len(opts) != 3 || opts[2].Path != "catalog/abnt" || opts[2].Fields == nil || opts[0].Fields != nil {
		t.Fatalf("options = %+v %v", opts, err)
	}
	v, err := b.DecodeForm(&web.EventContext{}, s, url.Values{
		"k.format.path": {"catalog/abnt"}, "k.format.fields.city": {"Viçosa"}, "k.format.fields.columns": {"3"},
	}, "k")
	if err != nil {
		t.Fatal(err)
	}
	dir, fields := DirValue(v.(Record)[0].Value)
	if dir != "catalog/abnt" || fmt.Sprint(fields) != "[{city Viçosa} {columns 3}]" {
		t.Errorf("value = %v %v", dir, fields)
	}
	if _, err := b.DecodeForm(&web.EventContext{}, s, url.Values{
		"k.format.path": {"catalog/abnt"}, "k.format.fields.city": {"x"}, "k.format.fields.columns": {"many"},
	}, "k"); err == nil {
		t.Error("columns many: saved")
	} else if fe, ok := err.(*FieldErrors); !ok || len(fe.Fields["k.format.fields.columns"]) == 0 {
		t.Errorf("err = %#v", err)
	}
	v, err = b.DecodeForm(&web.EventContext{}, s, url.Values{"k.format.path": {"catalog/plain"}}, "k")
	if err != nil {
		t.Fatal(err)
	}
	if dir, fields := DirValue(v.(Record)[0].Value); dir != "catalog/plain" || fields != nil {
		t.Errorf("plain = %v %v", dir, fields)
	}
	for _, bad := range []string{"catalog/_base", "other/abnt", ""} {
		if _, err := b.DecodeForm(&web.EventContext{}, s, url.Values{"k.format.path": {bad}}, "k"); err == nil {
			t.Errorf("%q: saved", bad)
		}
	}

	// the form: the select, and the fields of abnt under it while chosen
	got := render(t, b, dirFieldsSrc)
	// the fields chosen begin with the class's defaults (columns 2)
	for _, want := range []string{"catalog/plain", "ABNT NBR 6029", "Cidade", "Colunas", `=== "catalog/abnt"`,
		`{"catalog/abnt": {"city": "", "columns": 2}}`} {
		if !strings.Contains(got, want) {
			t.Errorf("form without %q", want)
		}
	}
	// shown: the label and its fields
	out, err := h.Marshal(b.DetailComponent(&web.EventContext{}, s, map[string]any{
		"format": map[string]any{"path": "catalog/abnt", "fields": map[string]any{"city": "Viçosa", "columns": 3}},
	}), context.Background())
	if err != nil {
		t.Fatal(err)
	}
	shown := string(out)
	for _, want := range []string{"ABNT NBR 6029", "Cidade", "Viçosa"} {
		if !strings.Contains(shown, want) {
			t.Errorf("detail without %q: %s", want, shown)
		}
	}
}

// DirChoiceStyle draws each option in its style, puts the CSS they need in
// a <style> Vue draws, and, a field with a sample, the sample in the style
// of the option chosen; the CSS bound as a string (no `{{` of it compiled,
// however many braces).
func TestDirChoiceStyle(t *testing.T) {
	b := dirChoiceBuilder().DirChoiceStyle(func(f *Field, dir string) (string, string) {
		if dir == "catalog/abnt" {
			return "font-family: \"ABNT\"", "@font-face { font-family: \"ABNT{{{{x}}}}\"; }\n"
		}
		return "", ""
	})
	src := `export class default {
	[label="Formato", path="catalog/*/", include="*.gadx", ignore="_*,.*", sample="Aa Bb {{1+1}}"]
	format? dirChoice
}`
	got := render(t, b, src)
	got = strings.ReplaceAll(got, "&#34;", `"`)
	got = strings.ReplaceAll(got, "&#39;", "'")
	for _, want := range []string{
		`"style":"font-family: \"ABNT\""`,
		`<component is='style' v-text='"@font-face { font-family: \"ABNT{{{{x}}}}\"; }\n"'>`,
		`data-schemaform-sample='format'`,
		`<span v-pre>Aa Bb {{1+1}}</span>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%.2000s", want, got)
		}
	}
	if n := strings.Count(got, "{{{{x"); n != 1 {
		t.Errorf("the CSS out of its v-text: %d", n)
	}
}

// A dirChoice drawn as a picker (`picker="grid"`): the choice in its style,
// its button, its dialog — the sample text the user changes (for every
// picker of the page), its size, its search, its filter by hint, a card of
// each option in its style, a card of nothing (optional) —, the CSS of the
// options once.
func TestDirChoicePicker(t *testing.T) {
	b := dirChoiceBuilder().DirChoiceStyle(func(f *Field, dir string) (string, string) {
		if dir == "catalog/abnt" {
			return "font-family: \"ABNT\"", "@font-face { font-family: \"ABNT\"; }\n"
		}
		return "", ""
	}).DirChoiceInfo(func(f *Field, dir string) (string, string, bool) {
		if dir == "catalog/abnt" {
			return "", "si{{te}}", true
		}
		return "", "program", true
	})
	src := `export class default {
	[label="Formato", path="catalog/*/", include="*.gadx", ignore="_*,.*", sample="Aa Bb", picker="grid"]
	format? dirChoice
}`
	got := render(t, b, src)
	got = strings.ReplaceAll(strings.ReplaceAll(got, "&#34;", `"`), "&#39;", "'")
	for _, want := range []string{
		`data-schemaform-picker='format'`,
		`data-schemaform-picker-open='format'`,
		`data-schemaform-picker-dialog='format'`,
		`data-schemaform-picker-sample='format'`,
		`vars.sfPickerSample ?? "Aa Bb"`,
		`"style":"font-family: \"ABNT\""`,
		`"hint":"si{{te}}"`,
		`<span v-pre>si{{te}}</span>`,
		`<span v-pre>Formato</span>`,
		`Empty (inherits)`,
		`<component is='style' v-text='"@font-face { font-family: \"ABNT\"; }\n"'>`,
		`v-model='locals.q'`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%.3000s", want, got)
		}
	}
	if strings.Count(got, "@font-face") != 1 {
		t.Errorf("the CSS not once: %d", strings.Count(got, "@font-face"))
	}
	if strings.Contains(got, "<v-select") {
		t.Error("a select besides the picker")
	}
}
