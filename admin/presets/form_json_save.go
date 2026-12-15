package presets

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"sort"
	"strings"

	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// The save of the edit and of the new as JSON (go-rvq/rvq#40): the body
// `application/json` — or a multipart request with the JSON in its part
// FormJSONPartName and its files in others, each referred to by a field
// (`{"$file": "part"}`) —, turned into the values of the form (FormValuesOf)
// before the setters run: from there on the save of a form, the same. A
// request of JSON is answered in JSON (EventResponse.Data, FormJSONResponse).

// FormJSONResponse is the answer to a request of JSON (EventResponse.Data):
// the record's id and its stamp (RecordStampFormKey, for the next save of its
// edit), or the errors — by the keys of the form — and the unknown names.
type FormJSONResponse struct {
	ID      string              `json:"id,omitempty"`
	Stamp   string              `json:"stamp,omitempty"`
	Errors  map[string][]string `json:"errors,omitempty"`
	Global  []string            `json:"global,omitempty"`
	Unknown []string            `json:"unknown,omitempty"`
}

type formJSONAppliedKey struct{}

// IsFormJSONRequest reports whether r carries a form as JSON: its body
// `application/json`, or a multipart one with the part FormJSONPartName; or
// asks for JSON (Accept).
func IsFormJSONRequest(r *http.Request) bool {
	if r.Context().Value(formJSONAppliedKey{}) != nil {
		return true
	}
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if ct == "application/json" {
		return true
	}
	if ct == "multipart/form-data" && r.MultipartForm != nil {
		if _, ok := r.MultipartForm.Value[FormJSONPartName]; ok {
			return true
		}
		if _, ok := r.MultipartForm.File[FormJSONPartName]; ok {
			return true
		}
	}
	accept, _, _ := mime.ParseMediaType(r.Header.Get("Accept"))
	return accept == "application/json"
}

// formJSONMaxSize is the limit of a form's JSON when the editing has no
// maxPostSize.
const formJSONMaxSize = 32 << 20

// applyFormJSON makes the request of ctx — a form as JSON — the request of
// the form it says: its values in
// Form, PostForm and MultipartForm.Value, its files in MultipartForm.File
// under the keys of their fields. Once (a request of no JSON, untouched).
func (b *EditingBuilder) applyFormJSON(ctx *web.EventContext) error {
	r := ctx.R
	if r.Context().Value(formJSONAppliedKey{}) != nil {
		return nil
	}
	limit := b.maxPostSize
	if limit <= 0 {
		limit = formJSONMaxSize
	}
	var (
		data  []byte
		parts map[string][]*multipart.FileHeader
	)
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	switch ct {
	case "application/json":
		var err error
		if data, err = io.ReadAll(io.LimitReader(r.Body, limit+1)); err != nil {
			return err
		}
		if int64(len(data)) > limit {
			return fmt.Errorf("the form's JSON: larger than %d bytes", limit)
		}
	case "multipart/form-data":
		if err := b.ParseMultipartForm(ctx); err != nil {
			return err
		}
		mf := r.MultipartForm
		if vs := mf.Value[FormJSONPartName]; len(vs) > 0 {
			data = []byte(vs[0])
		} else if fs := mf.File[FormJSONPartName]; len(fs) > 0 {
			f, err := fs[0].Open()
			if err != nil {
				return err
			}
			data, err = io.ReadAll(io.LimitReader(f, limit+1))
			f.Close()
			if err != nil {
				return err
			}
		} else {
			// a form as the browser posts it
			return nil
		}
		parts = mf.File
	default:
		return nil
	}

	v, err := DecodeFormJSON(data)
	if err != nil {
		return err
	}
	conv, err := FormValuesOf(&b.FieldsBuilder, v)
	if err != nil {
		return err
	}

	// the files: each part referred to, under its field's key; none sent
	// that no field refers to; the embedded ones, made parts (in memory)
	files := map[string][]*multipart.FileHeader{}
	used := map[string]bool{}
	embedded, err := embeddedFiles(conv.Files, limit)
	if err != nil {
		return err
	}
	for _, key := range sortedMapKeys(conv.Files) {
		for j, ref := range conv.Files[key] {
			if ref.Part == "" {
				files[key] = append(files[key], embedded[fmt.Sprintf("%s#%d", key, j)])
				continue
			}
			fs := parts[ref.Part]
			if len(fs) == 0 {
				return &FormJSONError{Path: key, Msg: fmt.Sprintf("the part %q was not sent", ref.Part)}
			}
			files[key] = append(files[key], fs...)
			used[ref.Part] = true
		}
	}
	var orphans []string
	for name := range parts {
		if name != FormJSONPartName && !used[name] {
			orphans = append(orphans, name)
		}
	}
	if len(orphans) > 0 {
		sort.Strings(orphans)
		return fmt.Errorf("the form's JSON: parts no field refers to: %s", strings.Join(orphans, ", "))
	}

	// the form: the values of the JSON, with the address' (the event, the id)
	form := url.Values{}
	for k, vs := range r.URL.Query() {
		form[k] = vs
	}
	for k, vs := range conv.Values {
		form[k] = vs
	}
	r = r.WithContext(context.WithValue(r.Context(), formJSONAppliedKey{}, true))
	r.Form = form
	r.PostForm = conv.Values
	r.MultipartForm = &multipart.Form{Value: conv.Values, File: files}
	ctx.R = r
	return nil
}

// formJSONErrors are the errors of applying a form's JSON as the errors of
// the form: a field's under its key, an unknown name's in the answer.
func formJSONErrors(err error) (vErr web.ValidationErrors) {
	var fe *FormJSONError
	if errors.As(err, &fe) {
		vErr.FieldError(fe.Path, fe.Msg)
		return
	}
	vErr.GlobalError(err.Error())
	return
}

// respondFormJSON answers a request of JSON: the record obj saved (its id,
// its stamp), or the error err — 400 for a JSON the form does not take, 422
// for what its validation refused, 403 for no permission.
func (b *EditingBuilder) respondFormJSON(ctx *web.EventContext, r *web.EventResponse, obj any, err error) {
	var out FormJSONResponse
	status := http.StatusOK
	if err == nil {
		out.ID = vx.ObjectID(obj)
		if value, ok := b.mb.Editing().recordStamp(obj); ok {
			out.Stamp = b.mb.p.FormSigner().Sign(value)
		}
	} else {
		var (
			unknown *FormJSONUnknownError
			jsonErr *FormJSONError
			vErr    *web.ValidationErrors
		)
		switch {
		case errors.As(err, &unknown):
			status = http.StatusBadRequest
			out.Unknown = unknown.Names
			out.Global = []string{ErrFormJSONUnknownFields.Error()}
		case errors.As(err, &jsonErr):
			status = http.StatusBadRequest
			out.Errors = map[string][]string{jsonErr.Path: {jsonErr.Msg}}
		case errors.As(err, &vErr):
			status = http.StatusUnprocessableEntity
			out.Errors = vErr.AllFieldErrors()
			out.Global = vErr.GetGlobalErrors()
		case errors.Is(err, errFormJSONBad):
			status = http.StatusBadRequest
			out.Global = []string{strings.TrimPrefix(err.Error(), errFormJSONBad.Error()+": ")}
		default:
			if errors.Is(err, perm.PermissionDenied) {
				status = http.StatusForbidden
			} else {
				status = http.StatusUnprocessableEntity
			}
			out.Global = []string{err.Error()}
		}
	}
	// what the form's response drew is not for a request of JSON
	*r = web.EventResponse{Data: out}
	if ctx.W != nil {
		ctx.W.SetStatusCode(status)
	}
}

// errFormJSONBad marks an error of reading a form's JSON (not of its
// validation): answered 400.
var errFormJSONBad = errors.New("bad form JSON")

// ctxCreatedRecordKey holds, in the request of a save of a new record, where
// doCreate puts the record created (a *any).
type ctxCreatedRecordKey struct{}

// formJSONApply applies the form's JSON of ctx (applyFormJSON), its errors
// of reading marked errFormJSONBad.
func (b *EditingBuilder) formJSONApply(ctx *web.EventContext) error {
	err := b.applyFormJSON(ctx)
	if err == nil {
		return nil
	}
	var (
		unknown *FormJSONUnknownError
		jsonErr *FormJSONError
	)
	if errors.As(err, &unknown) || errors.As(err, &jsonErr) {
		return err
	}
	return fmt.Errorf("%w: %v", errFormJSONBad, err)
}

// updateJSON is the save of the edit of a request of JSON: the JSON
// applied, the save of the form; answered in JSON.
func (b *EditingBuilder) updateJSON(ctx *web.EventContext) (r web.EventResponse) {
	err := b.formJSONApply(ctx)
	if err == nil {
		err = b.doUpdate(ctx, &r, true)
	}
	saved := b.mb.NewModel()
	if err == nil {
		var mid ID
		if mid, err = b.mb.ParseRecordID(ctx.Queries().Get(ParamID)); err == nil {
			err = b.Fetcher(saved, mid, ctx)
		}
	}
	b.respondFormJSON(ctx, &r, saved, err)
	return
}

// createJSON is the save of a new record of a request of JSON; answered in
// JSON.
func (b *EditingBuilder) createJSON(ctx *web.EventContext) (r web.EventResponse) {
	created := new(any)
	ctx.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), ctxCreatedRecordKey{}, created))
	err := b.formJSONApply(ctx)
	if err == nil {
		err = b.doCreate(ctx, &r, true)
	}
	obj := *created
	b.respondFormJSON(ctx, &r, obj, err)
	return
}

// embeddedFiles are the embedded files of refs (FormFileRef with no Part) as
// the parts of a request, by "<key>#<index>": a multipart body made of them
// in memory and read back — a *multipart.FileHeader comes of it alone —,
// of limit bytes at most.
func embeddedFiles(refs map[string][]FormFileRef, limit int64) (map[string]*multipart.FileHeader, error) {
	var (
		buf  bytes.Buffer
		mw   = multipart.NewWriter(&buf)
		size int64
		n    int
	)
	for _, key := range sortedMapKeys(refs) {
		for j, ref := range refs[key] {
			if ref.Part != "" {
				continue
			}
			size += int64(len(ref.Data))
			if size > limit {
				return nil, fmt.Errorf("the form's JSON: its embedded files larger than %d bytes", limit)
			}
			h := textproto.MIMEHeader{}
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, fmt.Sprintf("%s#%d", key, j), ref.Name))
			h.Set("Content-Type", ref.Type)
			w, err := mw.CreatePart(h)
			if err != nil {
				return nil, err
			}
			if _, err = w.Write(ref.Data); err != nil {
				return nil, err
			}
			n++
		}
	}
	if n == 0 {
		return nil, nil
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	form, err := multipart.NewReader(&buf, mw.Boundary()).ReadForm(limit)
	if err != nil {
		return nil, err
	}
	out := map[string]*multipart.FileHeader{}
	for name, fs := range form.File {
		if len(fs) > 0 {
			out[name] = fs[0]
		}
	}
	return out, nil
}
