package presets

import (
	"context"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
)

// ParamFieldAsk is the key of the value a component asks of its field
// (FieldContext.AskEvent).
const ParamFieldAsk = "presets_fieldAsk"

// FieldAsk is what the component of a field asks the server while its form is
// edited: Key, the key in the form of the value it is about. The form of the
// record is drawn again for it — by who may edit it, nothing of it sent —, and
// the component of the field answers (Answer) instead, by the values of the
// form as they are (ctx.R.Form).
type FieldAsk struct {
	Key      string
	answer   any
	answered bool
}

type fieldAskKey struct{}

// FieldAskOf is what the request asks of a field; nil, nothing: the form is
// drawn to be shown.
func FieldAskOf(ctx *web.EventContext) *FieldAsk {
	if ctx == nil || ctx.R == nil {
		return nil
	}
	a, _ := ctx.R.Context().Value(fieldAskKey{}).(*FieldAsk)
	return a
}

// Answer is the answer, as JSON gives it to the page (the event's r.data).
func (a *FieldAsk) Answer(v any) { a.answer, a.answered = v, true }

// AskEvent is the event of the page that asks the field of the value of key (a
// JavaScript expression), its answer in r.data — null when the form has no such
// field any more. Nil out of the form of a record (a preview, an action's).
func (fc *FieldContext) AskEvent(key string) *web.VueEventTagBuilder {
	top := fc
	for top != nil && top.Parent != nil {
		top = top.Parent
	}
	if top == nil || top.ModelInfo == nil || top.ModelInfo.mb == nil || top.Obj == nil || top.EventContext == nil || top.EventContext.R == nil {
		return nil
	}
	info, obj := top.ModelInfo, top.Obj
	for info.parent != nil {
		info, obj = info.parent, info.parentObj
	}
	if info.mb == nil || obj == nil {
		return nil
	}
	e := web.Plaid().URL(info.ListingHrefCtx(top.EventContext)).EventFunc(actions.AskField).
		Query(ParamFieldAsk, web.Var(key))
	if id, err := info.mb.RecordID(obj); err == nil && !id.IsZero() {
		e.Query(ParamID, id.String())
	}
	return e
}

func (mb *ModelBuilder) askField(ctx *web.EventContext) (r web.EventResponse, err error) {
	ask := &FieldAsk{Key: ctx.R.FormValue(ParamFieldAsk)}
	ctx.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), fieldAskKey{}, ask))
	form := mb.editing.formEdit
	if ctx.R.FormValue(ParamID) == "" && !mb.singleton {
		form = mb.editing.formNew
	}
	drawn, err := form(ctx)
	if err != nil {
		return
	}
	// (a component may be made only as it is written)
	comps := h.HTMLComponents{drawn.Body}
	for _, p := range drawn.UpdatePortals {
		comps = append(comps, p.Body)
	}
	if !ask.answered {
		if _, err = h.Marshal(comps, web.ContextWithEventContext(ctx.R.Context(), ctx)); err != nil {
			return
		}
	}
	r.Data = ask.answer
	return
}
