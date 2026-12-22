package schemaform

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/gad-lang/gad"
)

// A choice of a DIRECTORY (`dirChoice`, go-rvq/rvq#32): one of the
// directories a glob finds in a file system — the one the application's VM
// imports its modules from —, like an enum whose members are directories.
// The value is the directory's path; the application imports its entry as a
// module (Builder.ResolveDirChoice).
//
//		[label="Formato", path="catalog/*/", include="*/card.gadx", ignore="_*,.*",
//		 entry="card.gadx", fields="format.gad:Fields", default="catalog/aacr2-abnt"]
//		format dirChoice
//
//	  - path: the glob of the directories (a "/" at its end: directories only);
//	    each one found is an option. Required.
//	  - include: patterns, relative to a directory found, it must have to be
//	    one (`*/card.gadx`); several by commas, each one needed.
//	  - ignore: patterns of the names left out (`_*`, `.*`); several by commas.
//	  - entry: the file of the directory imported when the value becomes a
//	    module.
//	  - fields: `file:Class` inside the chosen directory: its module says the
//	    option's label (`label`), its order (`order`) and the class of its own
//	    fields (Class).
//	  - default: the path chosen when nothing was saved.
//
// Always safe: the options are only what a glob finds in the FS given
// (Builder.DirChoiceFS) — never the disk —, every path of the metadata and
// the value saved is clean, relative and inside it (fs.ValidPath), a value
// not among the options is refused (decoding: a choice) and is never
// imported. Without a FS the field has no options, and the form says so.
const DirChoiceType = "dirChoice"

// The metadata of a dirChoice.
const (
	MetaDirPath    = "path"
	MetaDirInclude = "include"
	MetaDirIgnore  = "ignore"
	MetaDirEntry   = "entry"
	MetaDirFields  = "fields"
	MetaDirDefault = "default"
)

// DirChoice is what a dirChoice field declares (its metadata).
type DirChoice struct {
	// Path is the glob of the directories, without its "/".
	Path string
	// Include are the patterns a directory found must have, each; Ignore,
	// the patterns of the names left out.
	Include, Ignore []string
	// Entry is the file imported of the chosen directory.
	Entry string
	// FieldsFile and FieldsClass are the `fields="file:Class"`.
	FieldsFile, FieldsClass string
	// Default is the path chosen when nothing was saved.
	Default string
}

// DirOption is a directory a dirChoice offers: its path (the value), its
// label and its order (of the module of its fields file, or DirChoiceInfo),
// its hint (DirChoiceInfo: the line under it; its path when none), and the
// form of its own fields — the class its fields file names, read — (nil,
// none).
type DirOption struct {
	Path   string
	Label  string
	Hint   string
	Order  int
	Fields *Schema
	// labels is Label by language: its module's `export label = {_pt_BR:
	// …, en_US: …}` (go-rvq/rvq#47)
	labels *Texts
}

// DirInfoFunc says, of a directory a dirChoice field f offers (dir, its
// path), its label and its hint ("" each: the builder's own — the
// directory's name, its path); ok false leaves it out.
type DirInfoFunc func(f *Field, dir string) (label, hint string, ok bool)

// DirStyleFunc says, of a directory a dirChoice field f offers (dir), the
// CSS style it is drawn with and the CSS the page needs for it (a family of
// fonts: its font-family, its @font-face); "" each, none. The CSS is data,
// never a template (styleTag).
type DirStyleFunc func(f *Field, dir string) (style, css string)

// DirChoiceStyle sets how the options of a dirChoice are drawn: each item in
// its style; a field with a `sample` meta, under its select, the sample
// drawn in the style of the option chosen.
func (b *Builder) DirChoiceStyle(f DirStyleFunc) *Builder {
	b.dirStyle = f
	return b
}

// MetaDirSample is the text a dirChoice draws in the style of its option
// chosen (DirChoiceStyle), under its select.
const MetaDirSample = "sample"

// DirChoiceInfo sets what labels the options of a dirChoice and what goes
// under each (a family of fonts: its name, where it is from), over a fields
// file's label.
func (b *Builder) DirChoiceInfo(f DirInfoFunc) *Builder {
	b.dirInfo = f
	return b
}

// DirModuleFunc imports a module of the FS of the choices, by its path in it
// ("catalog/aacr2-abnt/format.gad"), answering its exports and the VM that
// ran it: the application's importer, the same FS.
type DirModuleFunc func(file string) (*gad.VM, gad.Dict, error)

// The keys of the value of a dirChoice of its own fields (a `fields` meta):
// `{"path": "catalog/abnt", "fields": {…}}`.
const (
	DirValuePath   = "path"
	DirValueFields = "fields"
)

// HasDirFields says the value of f is a record of the path and the fields of
// the directory chosen (a dirChoice with a `fields` meta), not its path
// alone.
func (f *Field) HasDirFields() bool {
	return f != nil && f.DirChoice != nil && f.DirChoice.FieldsFile != ""
}

// ErrNoDirFS is the options of a dirChoice when the builder was given no FS.
var ErrNoDirFS = errors.New("no file system to choose a directory from")

// DirChoiceFS sets the FS the directories of a dirChoice are found in: the
// one the application's VM imports its modules from.
func (b *Builder) DirChoiceFS(fsys fs.FS) *Builder {
	b.dirFS = fsys
	return b
}

// dirOptions is DirChoices for a Decoder: nil without a FS.
func (b *Builder) dirOptions() func(f *Field) ([]DirOption, error) {
	if b.dirFS == nil {
		return nil
	}
	return b.DirChoices
}

// DirChoiceModule sets how a module of that FS is imported (DirModuleFunc):
// the label, the order and the fields of each option, and ResolveDirChoice.
func (b *Builder) DirChoiceModule(f DirModuleFunc) *Builder {
	b.dirModule = f
	return b
}

// cleanRel is p cleaned, refused when it is not a path inside a FS: empty,
// absolute, with a "\" or a "..", or not valid (fs.ValidPath). Glob
// patterns pass: their "*", "?", "[…]" are names of the FS's syntax.
func cleanRel(p string) (string, error) {
	if p == "" {
		return "", errors.New("empty")
	}
	if strings.Contains(p, `\`) {
		return "", fmt.Errorf("%q: a \\ is not a separator here", p)
	}
	if strings.HasPrefix(p, "/") {
		return "", fmt.Errorf("%q: absolute", p)
	}
	c := path.Clean(p)
	if !fs.ValidPath(c) || c == "." {
		return "", fmt.Errorf("%q: not a path inside the file system", p)
	}
	for _, e := range strings.Split(c, "/") {
		if e == ".." {
			return "", fmt.Errorf("%q: goes up (..)", p)
		}
	}
	return c, nil
}

// patterns are the comma separated patterns of v, each checked.
func patterns(key, v string) ([]string, error) {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		c, err := cleanRel(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		if _, err := path.Match(c, ""); err != nil {
			return nil, fmt.Errorf("%s: %q: %w", key, p, err)
		}
		out = append(out, c)
	}
	return out, nil
}

// dirChoiceMeta reads a key of the metadata of a dirChoice field.
func dirChoiceMeta(f *Field, key string, v gad.Object) error {
	if f.Type != DirChoiceType {
		return fmt.Errorf("%s: only a dirChoice has it, not %s", key, f.Type)
	}
	dc := f.DirChoice
	if dc == nil {
		dc = &DirChoice{}
		f.DirChoice = dc
	}
	s := v.ToString()
	switch key {
	case MetaDirPath:
		c, err := cleanRel(strings.TrimSuffix(s, "/"))
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if _, err := path.Match(c, ""); err != nil {
			return fmt.Errorf("%s: %q: %w", key, s, err)
		}
		dc.Path = c
	case MetaDirInclude, MetaDirIgnore:
		ps, err := patterns(key, s)
		if err != nil {
			return err
		}
		if key == MetaDirInclude {
			dc.Include = ps
		} else {
			dc.Ignore = ps
		}
	case MetaDirEntry:
		c, err := cleanRel(s)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		dc.Entry = c
	case MetaDirFields:
		file, class, ok := strings.Cut(s, ":")
		if !ok || class == "" {
			return fmt.Errorf("%s: %q: want file:Class (\"format.gad:Fields\")", key, s)
		}
		c, err := cleanRel(file)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		dc.FieldsFile, dc.FieldsClass = c, class
	case MetaDirDefault:
		c, err := cleanRel(strings.TrimSuffix(s, "/"))
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		dc.Default = c
	}
	return nil
}

// checkDirChoice ends the reading of a dirChoice field: its path is
// required, and it is a closed list of values (its options) drawn as a
// select.
func checkDirChoice(f *Field) error {
	if f.Type != DirChoiceType {
		return nil
	}
	if f.DirChoice == nil || f.DirChoice.Path == "" {
		return fmt.Errorf("%s: a dirChoice needs its %s (the glob of the directories)", f.Name, MetaDirPath)
	}
	f.Enum = &Enum{Options: true}
	if f.Default == nil && f.DirChoice.Default != "" {
		if f.HasDirFields() {
			f.Default = map[string]any{DirValuePath: f.DirChoice.Default}
		} else {
			f.Default = f.DirChoice.Default
		}
	}
	return nil
}

// DirChoices are the options of a dirChoice field: the directories its glob
// finds in the builder's FS, with what its include and ignore say, labelled
// and ordered by the module of their fields file — by order, then by label.
func (b *Builder) DirChoices(f *Field) ([]DirOption, error) {
	if f == nil || f.DirChoice == nil {
		return nil, nil
	}
	if b == nil || b.dirFS == nil {
		return nil, ErrNoDirFS
	}
	dc := f.DirChoice
	matches, err := fs.Glob(b.dirFS, dc.Path)
	if err != nil {
		return nil, err
	}
	var out []DirOption
next:
	for _, m := range matches {
		st, err := fs.Stat(b.dirFS, m)
		if err != nil || !st.IsDir() {
			// gone, a file, or a link out of the FS (os.Root refuses it)
			continue
		}
		base := path.Base(m)
		for _, ig := range dc.Ignore {
			if ok, _ := path.Match(ig, base); ok {
				continue next
			}
		}
		for _, inc := range dc.Include {
			found, err := fs.Glob(b.dirFS, path.Join(m, inc))
			if err != nil || len(found) == 0 {
				continue next
			}
		}
		o := DirOption{Path: m, Label: base}
		if dc.FieldsFile != "" && b.dirModule != nil {
			// a directory without its fields file is an option all the
			// same, of no fields of its own; one that does not read is an
			// error of the application's: said where the field is
			vm, mod, err := b.dirModule(path.Join(m, dc.FieldsFile))
			switch {
			case errors.Is(err, fs.ErrNotExist):
			case err != nil:
				return nil, fmt.Errorf("%s: %w", path.Join(m, dc.FieldsFile), err)
			default:
				switch l := mod["label"].(type) {
				case gad.Str:
					if l != "" {
						o.Label = string(l)
					}
				case gad.Dict:
					// by language: its default, the others at the draw
					if t := textsOf(metaValue(l)); t != nil {
						o.Label, o.labels = t.Default(), t
					}
				}
				if n, ok := mod["order"].(gad.Int); ok {
					o.Order = int(n)
				}
				if c, ok := mod[dc.FieldsClass].(*gad.Class); ok {
					if o.Fields, err = b.Class(vm, c); err != nil {
						return nil, fmt.Errorf("%s: %s: %w", path.Join(m, dc.FieldsFile), dc.FieldsClass, err)
					}
				}
			}
		}
		if b.dirInfo != nil {
			label, hint, ok := b.dirInfo(f, m)
			if !ok {
				continue next
			}
			if label != "" {
				o.Label = label
			}
			o.Hint = hint
		}
		out = append(out, o)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].Label < out[j].Label
	})
	return out, nil
}

// dirChoiceItems are the options of a dirChoice as the items of a select.
func (b *Builder) dirChoiceItems(f *Field) ([]EnumItem, error) {
	opts, err := b.DirChoices(f)
	if err != nil {
		return nil, err
	}
	items := make([]EnumItem, len(opts))
	for i, o := range opts {
		hint := o.Hint
		if hint == "" {
			hint = o.Path
		}
		items[i] = EnumItem{Name: o.Path, Label: o.Label, Hint: hint, labels: o.labels}
		if b.dirStyle != nil {
			items[i].Style, items[i].CSS = b.dirStyle(f, o.Path)
		}
	}
	return items, nil
}

// DirChoiceOf is the option of value among the options of f: refused when
// it is not one (never a path read off the value itself).
func (b *Builder) DirChoiceOf(f *Field, value string) (*DirOption, error) {
	c, err := cleanRel(strings.TrimSuffix(value, "/"))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.Name, err)
	}
	opts, err := b.DirChoices(f)
	if err != nil {
		return nil, err
	}
	for i := range opts {
		if opts[i].Path == c {
			return &opts[i], nil
		}
	}
	return nil, fmt.Errorf("%s: %q is not one of the directories offered", f.Name, value)
}

// ResolveDirChoice is the module of the directory chosen (value): checked
// against the options, its entry imported by the application's importer
// (DirChoiceModule) — a path not among them is an error, never a file read.
func (b *Builder) ResolveDirChoice(f *Field, value string) (gad.Dict, error) {
	o, err := b.DirChoiceOf(f, value)
	if err != nil {
		return nil, err
	}
	if f.DirChoice.Entry == "" {
		return nil, fmt.Errorf("%s: no %s to import", f.Name, MetaDirEntry)
	}
	if b.dirModule == nil {
		return nil, fmt.Errorf("%s: no importer of the directories (DirChoiceModule)", f.Name)
	}
	_, mod, err := b.dirModule(path.Join(o.Path, f.DirChoice.Entry))
	return mod, err
}

// DirValue is the path and the fields of a value of a dirChoice — its path
// alone, or the record of a dirChoice of its own fields (HasDirFields) —,
// as it was saved or decoded; "" when none.
func DirValue(v any) (dir string, fields any) {
	switch t := v.(type) {
	case string:
		return t, nil
	case map[string]any:
		dir, _ = t[DirValuePath].(string)
		return dir, t[DirValueFields]
	case Record:
		for _, rf := range t {
			switch rf.Name {
			case DirValuePath:
				dir, _ = rf.Value.(string)
			case DirValueFields:
				fields = rf.Value
			}
		}
	}
	return
}

// dirChoice reads the value of a dirChoice of its own fields (HasDirFields):
// its path one of the options, its fields read by the form of the one
// chosen — a record of the two; the path alone when it has none.
func (d *Decoder) dirChoice(f *Field, raw any, at string) any {
	m, _ := raw.(map[string]any)
	dir, _ := m[DirValuePath].(string)
	if Blank(dir) {
		if !f.Nullable {
			d.failOf(f, at, CodeRequired, "")
		}
		return nil
	}
	if d.NoFetch {
		return Record{{Name: DirValuePath, Value: dir}, {Name: DirValueFields, Value: m[DirValueFields]}}
	}
	if d.DirOptions == nil {
		d.issues = append(d.issues, Issue{Path: at, Code: CodeItems, Field: f, Value: dir, Err: ErrNoDirFS})
		return nil
	}
	opts, err := d.DirOptions(f)
	if err != nil {
		d.issues = append(d.issues, Issue{Path: at, Code: CodeItems, Field: f, Value: dir, Err: err})
		return nil
	}
	var o *DirOption
	for i := range opts {
		if opts[i].Path == dir {
			o = &opts[i]
		}
	}
	if o == nil {
		d.failOf(f, at, CodeChoice, dir)
		return nil
	}
	rec := Record{{Name: DirValuePath, Value: dir}}
	if o.Fields == nil {
		return rec
	}
	sub, _ := m[DirValueFields].(map[string]any)
	p := join(at, DirValueFields)
	// its fields are of the module that declared them: their functions
	// called by its VM, not the form's
	vm, scope := d.VM, d.scope
	d.VM, d.scope = o.Fields.vm, nil
	sr := d.record(o.Fields.Fields, sub, p)
	d.recordValidations(o.Fields.Validations, p, sr)
	d.VM, d.scope = vm, scope
	return append(rec, RecordField{Name: DirValueFields, Value: sr})
}
