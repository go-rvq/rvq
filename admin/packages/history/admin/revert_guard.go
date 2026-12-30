package admin

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// What a revert may write, asked as its preview is drawn and again as it is
// confirmed: the fields the user may edit, of the record as the preview showed
// it.

const (
	// revertStateKey is the form key of the signed state of the fields of the
	// history of a model with no UpdatedAt: the stamp of its form
	// (presets.RecordStampFormKey) covers those of the form alone.
	revertStateKey = "__revertSign"
	// revertFieldsKey are the fields the preview said it reverts.
	revertFieldsKey = "revert_fields"
)

// fieldAccess says whether the user may read, and write, the value f of obj: it
// and each field it is in, as the detail and the form of the record ask it; of an
// ID, the field of its record too.
func (mh *ModelHistory) fieldAccess(obj any, f string, ctx *web.EventContext) (read, write bool) {
	info := mh.mb.Info()
	read, write = true, true
	check := func(f string) {
		var (
			segs = presets.PathSegments(f)
			fb   = &mh.mb.Editing().FieldsBuilder
			name string
		)
		for _, seg := range segs {
			if seg[0] == '[' {
				continue
			}
			if name != "" {
				name += "."
			}
			name += seg
			if fb == nil {
				read = read && info.CanReadField(ctx.R, obj, name)
				write = write && info.CanWriteField(ctx.R, obj, name)
				continue
			}
			read = read && fb.CanReadField(ctx.R, info, obj, name)
			write = write && fb.CanWriteField(ctx.R, info, obj, name)
			fb = nestedFields(fb, seg)
		}
	}
	check(f)
	if g := mh.groupOf(f); g != nil {
		// one value: denied where any part of it is
		for _, n := range append(g.names(), g.path) {
			check(n)
		}
	}
	if r := recordField(f); r != "" && mh.mb.Editing().HasField(topField(r)) {
		check(r)
	}
	return read, write && read
}

// nestedFields are the fields of the field name of fb; nil, it has none.
func nestedFields(fb *presets.FieldsBuilder, name string) *presets.FieldsBuilder {
	if f := fb.GetField(name); f != nil && f.GetNested() != nil {
		return f.GetNested().FieldsBuilder()
	}
	return nil
}

// mayWrite says the user may write all of the value f, put back whole: with no
// field inside it (of each item of a list) they may not.
func (mh *ModelHistory) mayWrite(obj any, f string, ctx *web.EventContext) bool {
	if _, write := mh.fieldAccess(obj, f, ctx); !write {
		return false
	}
	fb := &mh.mb.Editing().FieldsBuilder
	var name string
	for _, seg := range presets.PathSegments(f) {
		if seg[0] == '[' {
			continue
		}
		if fb = nestedFields(fb, seg); fb == nil {
			return true
		}
		name = strings.TrimPrefix(name+"."+seg, ".")
	}
	var all func(fb *presets.FieldsBuilder, at string, depth int) bool
	all = func(fb *presets.FieldsBuilder, at string, depth int) bool {
		for _, x := range fb.FieldNames() {
			name := x.(string)
			if !fb.CanWriteField(ctx.R, mh.mb.Info(), obj, at+"."+name) {
				return false
			}
			if in := nestedFields(fb, name); in != nil && depth < 8 && !all(in, at+"."+name, depth+1) {
				return false
			}
		}
		return true
	}
	return all(fb, name, 0)
}

// checkRequested refuses a revert that names a field the user may not edit: in
// what it was asked for, what was edited, or what its preview said.
func (mh *ModelHistory) checkRequested(obj any, edits map[string]string, ctx *web.EventContext) error {
	var asked []string
	whole := map[string]bool{}
	for f := range edits {
		asked, whole[f] = append(asked, f), true
	}
	for f := range pendingParam(ctx) {
		asked, whole[f] = append(asked, f), true
	}
	for _, f := range splitCSV(ctx.R.FormValue(revertFieldsKey)) {
		asked, whole[f] = append(asked, f), true
	}
	if f := ctx.R.FormValue("field"); f != "" {
		asked = append(asked, f)
		whole[f] = whole[f] || ctx.R.FormValue("hunks") != ""
	}
	asked = append(asked, splitCSV(ctx.R.FormValue("fields"))...)
	slices.Sort(asked)

	var denied []string
	for _, f := range slices.Compact(asked) {
		read, write := mh.fieldAccess(obj, f, ctx)
		if write && whole[f] {
			write = mh.mayWrite(obj, f, ctx)
		}
		switch {
		case !read:
			// (not what it is)
			denied = append(denied, f)
		case !write:
			denied = append(denied, strings.Join(mh.pathLabels(f, ctx), LabelSep))
		}
	}
	if len(denied) == 0 {
		return nil
	}
	var verr web.ValidationErrors
	verr.GlobalError(fmt.Sprintf(getMessages(ctx.Context()).RevertDenied, strings.Join(denied, ", ")))
	return &verr
}

// stateOf is the state of the fields of the history of obj, for a model its form
// guards by its state; "", it is not.
func (mh *ModelHistory) stateOf(obj any) string {
	if _, timed := presets.RecordUpdatedAt(obj); timed || !mh.mb.RecordStateStamp() {
		return ""
	}
	snap, _, err := mh.snapshot(obj)
	if err != nil {
		return ""
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// stampFields are the hidden fields of the preview of a revert of obj, as it is
// now: the signed stamp its form carries. again keeps the ones the request sent —
// the preview drawn again, its errors in it —: new ones would let what changed
// meanwhile be written over.
func (mh *ModelHistory) stampFields(obj any, again bool, ctx *web.EventContext) h.HTMLComponent {
	keep := func(key string) h.HTMLComponent {
		if sent := ctx.R.FormValue(key); sent != "" {
			return h.Input("").Type("hidden").Attr(web.VField(key, sent)...)
		}
		return nil
	}
	if again {
		return h.Components(keep(presets.RecordStampFormKey), keep(revertStateKey))
	}
	var state h.HTMLComponent
	if s := mh.stateOf(obj); s != "" {
		state = h.Input("").Type("hidden").Attr(web.VField(revertStateKey, mh.mb.Builder().FormSigner().Sign(s))...)
	}
	return h.Components(mh.mb.Editing().RecordStampField(obj), state)
}

// verifyStamp says obj, as it is stored now, is the record the preview of the
// revert showed: by the stamp of its form. The error is the form's.
func (mh *ModelHistory) verifyStamp(obj any, ctx *web.EventContext) error {
	if web.SkipFormSign(ctx.R) {
		return nil
	}
	err := mh.mb.Editing().VerifyRecordStampOf(obj, ctx)
	if state := mh.stateOf(obj); err == nil && state != "" {
		msgr := presets.MustGetMessages(ctx.Context())
		sent, serr := mh.mb.Builder().FormSigner().Unsign(ctx.R.FormValue(revertStateKey))
		switch {
		case serr != nil:
			err = msgr.ErrRecordStampMissing
		case sent != state:
			err = msgr.ErrRecordChangedUnknownWhen
		}
	}
	if err == nil {
		return nil
	}
	var verr web.ValidationErrors
	verr.GlobalError(err.Error())
	return &verr
}

// reopen is what the preview shows once the record changed under it: the button
// that opens the revert again, of the record as it is.
func (mh *ModelHistory) reopen(ctx *web.EventContext) h.HTMLComponent {
	q := ctx.R.FormValue
	return h.Div(v.VBtn(getMessages(ctx.Context()).RevertReopen).PrependIcon("mdi-refresh").Color("primary").Variant(v.VariantTonal).
		Attr("data-history-reopen", true).
		Attr("@click", mh.revertButtonClick(ctx, q("record"), targetHash(ctx), q("field"), q("fields"), h.JSONString(q("hunks"))))).Class("mb-3")
}

// deniedNote says, over a field compared in a revert, that the user may not edit
// it.
func deniedNote(msgr *Messages) h.HTMLComponent {
	return v.VAlert(h.Text(msgr.RevertFieldDenied)).Type("info").Icon("mdi-lock-outline").Variant(v.VariantTonal).
		Density(v.DensityCompact).Class("ma-2").Attr("data-history-denied", true)
}
