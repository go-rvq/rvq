package presets

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// The values of a form given as JSON (go-rvq/rvq#40).
//
// The setters of a form read what the browser submits — url.Values under the
// keys of the presets' convention: a nested field "Parent.Child", an item of a
// list "List[i]", the list editor's flags of each item (__new, __index, __pos,
// __deleted) and its "List.__present", a field submitted under another key
// (FormKeySuffixes: "Type" as "TypeID"). FormValuesOf turns a JSON object of
// the record's fields into those values, led by the form itself (its layout),
// so a JSON save runs the very save of a form: the conversion of each field,
// the validators, the order (__pos), the permissions.

// FormFileRefKey is the key of a reference to a file in a form's JSON: a part
// of the multipart request (`{"$file": "part"}`, `{"$file": ["a", "b"]}`).
const FormFileRefKey = "$file"

// FormJSONPartName is the part of a multipart request that carries the
// form's JSON, beside the parts of its files.
const FormJSONPartName = "__json"

// FormJSON is a form's JSON as the form's values: Values under the keys the
// setters read; Files, the parts of the request each key takes (a reference
// $file).
type FormJSON struct {
	Values url.Values
	Files  map[string][]FormFileRef
}

// FormFileRef is a file of a form's JSON: Part, the part of the multipart
// request it is (`{"$file": "part"}`); or embedded — Name, Type, Data
// (`{"$file": {"name": "a.png", "type": "image/png", "data": "<base64>"}}`).
type FormFileRef struct {
	Part string
	Name string
	Type string
	Data []byte
}

// FormJSONError is a value of the JSON its field does not take: Path, the
// field's key in the form.
type FormJSONError struct {
	Path string
	Msg  string
}

func (e *FormJSONError) Error() string { return e.Path + ": " + e.Msg }

// ErrFormJSONUnknownFields is the error of a form's JSON with names that are
// not fields of the form (FormJSONUnknownError).
var ErrFormJSONUnknownFields = errors.New("fields not in the form")

// FormJSONUnknownError says the names of a form's JSON that are not fields
// of it (their keys in the form): nothing is written.
type FormJSONUnknownError struct {
	Names []string
}

func (e *FormJSONUnknownError) Error() string {
	return ErrFormJSONUnknownFields.Error() + ": " + strings.Join(e.Names, ", ")
}

func (e *FormJSONUnknownError) Unwrap() error { return ErrFormJSONUnknownFields }

// FormValuesOf is the JSON object v — a record's fields by name — as the
// values of the form of fb (its layout), by the convention alone: no record
// behind it. The JSON is strict — it says what the browser would post, and
// nothing is inferred:
//
//   - a field of the form: its value ("Name": "Ana" → Name=Ana; null, empty;
//     a number as written); a list of values, each by its index (Tags[0]) —
//     `[]` or null, the field carried empty: its values cleared —;
//     a field submitted under another key (FormKeySuffixes) by that key —
//     "Type": 2 → TypeID=2 —, or by it ("TypeID": 2);
//   - a nested struct: an object (Address.City);
//   - a list editor: a list of objects, each by its index (Items[0].Label),
//     the list present (Items.__present=1) — `[]` or null, present with no
//     item: the list emptied, the record's items removed; omitted, the list
//     as it is —; its order, the list's (each its __pos and __index, its
//     place). Its items are the list editor's: the
//     record's each with its primary key (the save takes it by its key, not
//     its place); one removed, flagged ("__deleted": true); a new one,
//     flagged ("__new": true);
//   - a name starting with "__" — a control value of the form (the record's
//     stamp, RecordStampFormKey; an item's flags) — as it comes;
//   - a file: a reference to a part of the request ({"$file": "part"}), in
//     Files.
//
// A name that is no field of the form is an error (FormJSONUnknownError),
// and so a value its field does not take (FormJSONError).
func FormValuesOf(fb *FieldsBuilder, v map[string]any) (r *FormJSON, err error) {
	r = &FormJSON{Values: url.Values{}, Files: map[string][]FormFileRef{}}
	var unknown []string
	if err = r.object(fb, "", v, &unknown); err != nil {
		return nil, err
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, &FormJSONUnknownError{Names: unknown}
	}
	return
}

// DecodeFormJSON is the JSON object of data, its numbers kept as written
// (json.Number: no float between the text and the field).
func DecodeFormJSON(data []byte) (v map[string]any, err error) {
	d := json.NewDecoder(strings.NewReader(string(data)))
	d.UseNumber()
	if err = d.Decode(&v); err != nil {
		return nil, fmt.Errorf("the form's JSON: %w", err)
	}
	return
}

// object writes v, the fields of fb, under prefix ("" the root, "Address.",
// "Items[0].").
func (r *FormJSON) object(fb *FieldsBuilder, prefix string, v map[string]any, unknown *[]string) error {
	inForm := map[string]bool{}
	for _, name := range fb.CurrentLayout().Names() {
		inForm[name] = true
	}
	// the other keys of a field: "TypeID" of "Type"
	bySuffix := map[string]*FieldBuilder{}
	for _, f := range fb.fields {
		if !inForm[f.name] || f.disabled {
			continue
		}
		for _, s := range f.formKeySuffixes {
			bySuffix[f.name+s] = f
		}
	}

	for _, name := range sortedMapKeys(v) {
		val := v[name]
		key := prefix + name
		if strings.HasPrefix(name, "__") {
			// a control value of the form
			if err := r.scalar(key, val); err != nil {
				return err
			}
			continue
		}
		f := fb.GetField(name)
		if f == nil || !inForm[name] || f.disabled {
			if bySuffix[name] != nil {
				// the field by the key it is submitted under
				if err := r.scalar(key, val); err != nil {
					return err
				}
				continue
			}
			*unknown = append(*unknown, key)
			continue
		}
		if f.nested != nil {
			var err error
			if f.rt != nil && f.rt.Kind() == reflect.Slice {
				err = r.list(f, key, val, unknown)
			} else {
				err = r.nested(f, key, val, unknown)
			}
			if err != nil {
				return err
			}
			continue
		}
		if len(f.formKeySuffixes) > 0 {
			// submitted under its other key (a selector of a belongs-to: the
			// key of the record chosen)
			if _, isObj := val.(map[string]any); !isObj {
				key += f.formKeySuffixes[0]
			}
		}
		if val == nil && f.rt != nil && f.rt.Kind() == reflect.Slice {
			// a list of values: null as [] — the field carried, empty
			val = []any{}
		}
		if err := r.value(key, val); err != nil {
			return err
		}
	}
	return nil
}

// nested writes val, the fields of the nested struct of f.
func (r *FormJSON) nested(f *FieldBuilder, key string, val any, unknown *[]string) error {
	if val == nil {
		return nil
	}
	m, ok := val.(map[string]any)
	if !ok {
		return &FormJSONError{Path: key, Msg: "expected an object"}
	}
	return r.object(f.nested.FieldsBuilder(), key+".", m, unknown)
}

// list writes val, the items of the list editor of f, each by its index —
// or its patch (an object of $prepend, $append, $update, $remove).
func (r *FormJSON) list(f *FieldBuilder, key string, val any, unknown *[]string) error {
	var items []any
	switch x := val.(type) {
	case nil:
		// as []: present, empty
	case []any:
		items = x
	case map[string]any:
		return r.patch(f, key, x, unknown)
	default:
		return &FormJSONError{Path: key, Msg: "expected a list"}
	}
	// present: [] (or null) the list empty — the record's items removed
	r.Values.Set(key+"."+ListEditorPresentField, "1")
	for i, raw := range items {
		ik := fmt.Sprintf("%s[%d]", key, i)
		m, ok := raw.(map[string]any)
		if !ok {
			return &FormJSONError{Path: ik, Msg: "expected an object"}
		}
		// its primary key: of the item, not always a field of its form
		pks := map[string]bool{}
		for _, pk := range f.nested.Model().Info().Schema().PrimaryFields() {
			pks[pk.Name()] = true
		}
		rest := map[string]any{}
		for name, x := range m {
			if pks[name] && f.nested.FieldsBuilder().GetField(name) == nil {
				if err := r.scalar(ik+"."+name, x); err != nil {
					return err
				}
				continue
			}
			rest[name] = x
		}
		if err := r.object(f.nested.FieldsBuilder(), ik+".", rest, unknown); err != nil {
			return err
		}
		// its order: its place in the list
		r.Values.Set(ik+"."+ListEditorIndexField, strconv.Itoa(i))
		r.Values.Set(ik+"."+ListEditorPositionField, strconv.Itoa(i))
	}
	return nil
}

// FormJSONPatch* are the operators of the patch of a list editor's items in
// a form's JSON: new items before the record's, after them, items of the
// record changed, removed.
const (
	FormJSONPatchPrepend = "$prepend"
	FormJSONPatchAppend  = "$append"
	FormJSONPatchUpdate  = "$update"
	FormJSONPatchRemove  = "$remove"
	FormJSONPatchMove    = "$move"
)

// patch writes ops, the patch of the items of the list editor of f: the
// list present and a patch (__patch: the record's items not posted kept);
// the new of $prepend and $append (__new) with where they go (__at), those
// of $update with their key, those of $remove their key and __deleted.
func (r *FormJSON) patch(f *FieldBuilder, key string, ops map[string]any, unknown *[]string) error {
	if len(ops) == 0 {
		return &FormJSONError{Path: key, Msg: "expected a list or its patch"}
	}
	for op := range ops {
		switch op {
		case FormJSONPatchPrepend, FormJSONPatchAppend, FormJSONPatchUpdate, FormJSONPatchRemove, FormJSONPatchMove:
		default:
			return &FormJSONError{Path: key, Msg: fmt.Sprintf("%s: not an operator of a patch", op)}
		}
	}
	var pks []string
	if s := f.nested.Model().Info().Schema(); s != nil {
		for _, pk := range s.PrimaryFields() {
			pks = append(pks, pk.Name())
		}
	}
	listOf := func(op string) ([]any, error) {
		v, ok := ops[op]
		if !ok || v == nil {
			return nil, nil
		}
		l, ok := v.([]any)
		if !ok {
			return nil, &FormJSONError{Path: key + "." + op, Msg: "expected a list"}
		}
		return l, nil
	}
	// keyOf is the key of an item of the record: of m, its primary key's
	// fields; "" none
	keyOf := func(m map[string]any) string {
		var parts []string
		for _, pk := range pks {
			s, ok := formJSONScalar(m[pk])
			if !ok || s == "" {
				return ""
			}
			parts = append(parts, s)
		}
		return strings.Join(parts, "\x00")
	}

	r.Values.Set(key+"."+ListEditorPresentField, "1")
	r.Values.Set(key+"."+ListEditorPatchField, "1")
	i := 0
	// the item key of the record's of each key posted (a move joins its update)
	itemOf := map[string]string{}
	item := func(path string, m map[string]any, flags map[string]string) error {
		ik := fmt.Sprintf("%s[%d]", key, i)
		i++
		if k := keyOf(m); k != "" {
			itemOf[k] = ik
		}
		rest := map[string]any{}
		for name, x := range m {
			if slices.Contains(pks, name) && f.nested.FieldsBuilder().GetField(name) == nil {
				if err := r.scalar(ik+"."+name, x); err != nil {
					return err
				}
				continue
			}
			rest[name] = x
		}
		if err := r.object(f.nested.FieldsBuilder(), ik+".", rest, unknown); err != nil {
			return err
		}
		r.Values.Set(ik+"."+ListEditorIndexField, strconv.Itoa(i-1))
		for k, v := range flags {
			r.Values.Set(ik+"."+k, v)
		}
		return nil
	}

	// the new: no key
	for _, op := range []string{FormJSONPatchPrepend, FormJSONPatchAppend} {
		l, err := listOf(op)
		if err != nil {
			return err
		}
		at := ListEditorAtStart
		if op == FormJSONPatchAppend {
			at = ListEditorAtEnd
		}
		for j, raw := range l {
			path := fmt.Sprintf("%s.%s[%d]", key, op, j)
			m, ok := raw.(map[string]any)
			if !ok {
				return &FormJSONError{Path: path, Msg: "expected an object"}
			}
			if len(pks) > 0 && keyOf(m) != "" {
				return &FormJSONError{Path: path, Msg: "a new item has no key"}
			}
			if err = item(path, m, map[string]string{ListEditorNewField: "true", ListEditorAtField: at}); err != nil {
				return err
			}
		}
	}

	// of the record: by its key
	updates, err := listOf(FormJSONPatchUpdate)
	if err != nil {
		return err
	}
	removes, err := listOf(FormJSONPatchRemove)
	if err != nil {
		return err
	}
	if len(pks) == 0 && (len(updates) > 0 || len(removes) > 0) {
		return &FormJSONError{Path: key, Msg: "its items have no key: no update nor remove"}
	}
	updated := map[string]bool{}
	for j, raw := range updates {
		path := fmt.Sprintf("%s.%s[%d]", key, FormJSONPatchUpdate, j)
		m, ok := raw.(map[string]any)
		if !ok {
			return &FormJSONError{Path: path, Msg: "expected an object"}
		}
		k := keyOf(m)
		if k == "" {
			return &FormJSONError{Path: path, Msg: "an item of the record has its key"}
		}
		updated[k] = true
		if err = item(path, m, nil); err != nil {
			return err
		}
	}
	for j, raw := range removes {
		path := fmt.Sprintf("%s.%s[%d]", key, FormJSONPatchRemove, j)
		m, ok := raw.(map[string]any)
		if !ok {
			// a key of one field: the key itself
			if len(pks) != 1 {
				return &FormJSONError{Path: path, Msg: "expected the fields of its key"}
			}
			m = map[string]any{pks[0]: raw}
		}
		if len(m) != len(pks) {
			return &FormJSONError{Path: path, Msg: "expected the fields of its key"}
		}
		k := keyOf(m)
		if k == "" {
			return &FormJSONError{Path: path, Msg: "expected the fields of its key"}
		}
		if updated[k] {
			return &FormJSONError{Path: path, Msg: "updated and removed"}
		}
		if err = item(path, m, map[string]string{ListEditorDeletedField: "true"}); err != nil {
			return err
		}
		updated[k] = false // removed
	}

	// moved: an item of the record, by its key, to the start, the end, or
	// after / before another by its key
	moves, err := listOf(FormJSONPatchMove)
	if err != nil {
		return err
	}
	if len(pks) == 0 && len(moves) > 0 {
		return &FormJSONError{Path: key, Msg: "its items have no key: no move"}
	}
	keyFields := func(path string, raw any) (map[string]any, error) {
		m, ok := raw.(map[string]any)
		if !ok {
			if len(pks) != 1 {
				return nil, &FormJSONError{Path: path, Msg: "expected the fields of its key"}
			}
			m = map[string]any{pks[0]: raw}
		}
		if len(m) != len(pks) || keyOf(m) == "" {
			return nil, &FormJSONError{Path: path, Msg: "expected the fields of its key"}
		}
		return m, nil
	}
	if len(moves) > ListEditorMaxMoves {
		return &FormJSONError{Path: key + "." + FormJSONPatchMove, Msg: fmt.Sprintf("more than %d moves", ListEditorMaxMoves)}
	}
	moved := map[string]bool{}
	for j, raw := range moves {
		path := fmt.Sprintf("%s.%s[%d]", key, FormJSONPatchMove, j)
		m, ok := raw.(map[string]any)
		if !ok {
			return &FormJSONError{Path: path, Msg: "expected an object"}
		}
		own := map[string]any{}
		var (
			where string
			ref   any
			n     int
		)
		for name, x := range m {
			switch name {
			case "to":
				n++
				s, _ := x.(string)
				if s != ListEditorAtStart && s != ListEditorAtEnd {
					return &FormJSONError{Path: path + ".to", Msg: `expected "start" or "end"`}
				}
				where = s
			case ListEditorMoveAfter, ListEditorMoveBefore:
				n++
				where, ref = name, x
			default:
				own[name] = x
			}
		}
		if n != 1 {
			return &FormJSONError{Path: path, Msg: `expected one of "to", "after", "before"`}
		}
		if _, err = keyFields(path, own); err != nil {
			return err
		}
		k := keyOf(own)
		if v, seen := updated[k]; seen && !v {
			return &FormJSONError{Path: path, Msg: "removed and moved"}
		}
		if moved[k] {
			return &FormJSONError{Path: path, Msg: "moved twice"}
		}
		moved[k] = true
		ik, ok := itemOf[k]
		if !ok {
			if err = item(path, own, nil); err != nil {
				return err
			}
			ik = itemOf[k]
		}
		r.Values.Set(ik+"."+ListEditorMoveField, where)
		if ref != nil {
			rm, err := keyFields(path+"."+where, ref)
			if err != nil {
				return err
			}
			if keyOf(rm) == k {
				return &FormJSONError{Path: path, Msg: "moved by itself"}
			}
			for name, x := range rm {
				s, _ := formJSONScalar(x)
				r.Values.Set(ik+"."+ListEditorMoveRefField+"."+name, s)
			}
		}
	}
	return nil
}

// value writes val, of a field that is no nested one: a value, a list of
// them (Tags[0], Tags[1]), or a reference to files.
func (r *FormJSON) value(key string, val any) error {
	switch x := val.(type) {
	case []any:
		for i, it := range x {
			if err := r.scalar(fmt.Sprintf("%s[%d]", key, i), it); err != nil {
				return err
			}
		}
		if len(x) == 0 {
			// none: the field carried, empty
			r.Values[key] = []string{}
		}
		return nil
	case map[string]any:
		ref, ok := x[FormFileRefKey]
		if !ok || len(x) != 1 {
			return &FormJSONError{Path: key, Msg: "expected a value"}
		}
		refs := []any{ref}
		if l, ok := ref.([]any); ok {
			refs = l
		}
		for _, it := range refs {
			f, err := formFileRef(key, it)
			if err != nil {
				return err
			}
			r.Files[key] = append(r.Files[key], f)
		}
		return nil
	}
	return r.scalar(key, val)
}

// formFileRef is the file v of a field's $file: the name of a part, or an
// embedded one (name, type, data in base64).
func formFileRef(key string, v any) (f FormFileRef, err error) {
	switch x := v.(type) {
	case string:
		if x == "" {
			return f, &FormJSONError{Path: key, Msg: "expected the name of a part"}
		}
		f.Part = x
		return f, nil
	case map[string]any:
		for name := range x {
			if name != "name" && name != "type" && name != "data" {
				return f, &FormJSONError{Path: key, Msg: fmt.Sprintf("%s: not of an embedded file (name, type, data)", name)}
			}
		}
		f.Name, _ = x["name"].(string)
		f.Type, _ = x["type"].(string)
		data, _ := x["data"].(string)
		if f.Name == "" || strings.ContainsAny(f.Name, "/\\") {
			return f, &FormJSONError{Path: key, Msg: "an embedded file has its name (no path)"}
		}
		if f.Type == "" {
			f.Type = "application/octet-stream"
		}
		if f.Data, err = base64.StdEncoding.DecodeString(data); err != nil {
			if f.Data, err = base64.RawStdEncoding.DecodeString(data); err != nil {
				return f, &FormJSONError{Path: key, Msg: "the data of an embedded file: not base64"}
			}
		}
		return f, nil
	}
	return f, &FormJSONError{Path: key, Msg: "expected the name of a part or an embedded file"}
}

func (r *FormJSON) scalar(key string, val any) error {
	s, ok := formJSONScalar(val)
	if !ok {
		return &FormJSONError{Path: key, Msg: "expected a value"}
	}
	r.Values.Set(key, s)
	return nil
}

// formJSONScalar is the text of a value of the JSON (or of a field of a
// record): null, empty; a number as written.
func formJSONScalar(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "", true
	case string:
		return x, true
	case bool:
		return strconv.FormatBool(x), true
	case json.Number:
		return x.String(), true
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), true
	case map[string]any, []any:
		return "", false
	case fmt.Stringer:
		return x.String(), true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Ptr:
		if rv.IsNil() {
			return "", true
		}
		return formJSONScalar(rv.Elem().Interface())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.String, reflect.Bool, reflect.Float32, reflect.Float64:
		return fmt.Sprint(v), true
	}
	return "", false
}
