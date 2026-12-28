package presets

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/web"
)

type ModelInfo struct {
	mb        *ModelBuilder
	parent    *ModelInfo
	parentObj interface{}

	slice interface{}
	index int
}

func (i *ModelInfo) Root() *ModelInfo {
	for i.parent != nil {
		i = i.parent
	}
	return i
}

func (i *ModelInfo) Builder() *ModelBuilder {
	return i.mb
}

func (i ModelInfo) ChildOf(parent *ModelInfo, obj any) *ModelInfo {
	i.parent = parent
	i.parentObj = obj
	return &i
}

func (i ModelInfo) ItemOf(slice interface{}, index int) *ModelInfo {
	i.slice = slice
	i.index = index
	return &i
}

func (i *ModelInfo) Parent() (*ModelInfo, interface{}) {
	return i.parent, i.parentObj
}

func (i *ModelInfo) Slice() (interface{}, int) {
	return i.slice, i.index
}

func (i *ModelInfo) GetID(obj interface{}) (id ID, err error) {
	return i.mb.RecordID(obj)
}

func (i *ModelInfo) LookupID(obj interface{}) (id ID, level int, err error) {
	if id, err = i.mb.RecordID(obj); err != nil {
		return
	}

	if len(id.Schema.PrimaryFields()) == 0 && i.parent != nil {
		if i.parent != nil {
			return i.parent.LookupID(i.parentObj)
		}
	}
	return
}

func (i *ModelInfo) MustID(obj interface{}) (id ID) {
	id = i.mb.MustRecordID(obj)

	if id.IsZero() && i.parent != nil {
		if i.parent != nil {
			return i.parent.MustID(obj)
		}
	}
	return
}

// Schema is nil-safe: a FieldsBuilder can be rendered without a model behind it
// (ToComponent with a nil info), and then there is no schema to consult.
func (i *ModelInfo) Schema() model.Schema {
	if i == nil {
		return nil
	}
	return i.mb.Schema()
}

func (i ModelInfo) ListingHref(parentID ...ID) string {
	if i.mb.underSelf(parentID) {
		// under a record of itself: of its parents' level, that record
		d := i.mb.Depth()
		return i.mb.selfPath(i.ListingHref(parentID[:d]...), parentID[len(parentID)-1].String())
	}
	s := i.mb.p.prefix + "/" + i.mb.URI()
	for i, id := range parentID {
		s = strings.Replace(s, "{parent_"+strconv.Itoa(i)+"_id}", id.String(), 1)
	}
	return s
}

func (i ModelInfo) ListingHrefParts() (r []any) {
	return append([]any{i.mb.p.prefix}, i.mb.SplitedURI()...)
}

func (i ModelInfo) ListingHrefCtx(ctx *web.EventContext) string {
	return i.ListingHref(ParentsModelID(ctx.R)...)
}

func (i ModelInfo) UpdateHref(parentID ...ID) string {
	if i.mb.underSelf(parentID) && i.mb.editing.mb == i.mb && i.mb.saveURI == "" {
		d := i.mb.Depth()
		return i.mb.selfPath(i.UpdateHref(parentID[:d]...), parentID[len(parentID)-1].String())
	}
	s := i.mb.p.prefix + "/" + i.mb.SaveURI()
	for i, id := range parentID {
		s = strings.Replace(s, "{parent_"+strconv.Itoa(i)+"_id}", id.String(), 1)
	}
	return s
}

func (i ModelInfo) UpdateHrefCtx(ctx *web.EventContext) string {
	return i.UpdateHref(ParentsModelID(ctx.R)...)
}

func (i ModelInfo) EditingHref(id any, parentID ...ID) string {
	return path.Join(i.UpdateHref(parentID...), fmt.Sprint(id), "edit")
}

func (i ModelInfo) EditingHrefCtx(ctx *web.EventContext, id any) string {
	return i.EditingHref(id, ParentsModelID(ctx.R)...)
}

// DetailingHref is the address of the detail of the record id under the
// parents parentID: the model's DetailingHrefFunc when it has one, else its
// listing's and the id.
func (i ModelInfo) DetailingHref(id any, parentID ...ID) string {
	if f := i.mb.detailingHrefFunc; f != nil {
		return f(id, parentID...)
	}
	s := i.ListingHref(parentID...)
	if id != nil {
		s = path.Join(s, fmt.Sprint(id))
	}
	return s
}

func (i ModelInfo) DetailingHrefCtx(ctx *web.EventContext, id any) string {
	return i.DetailingHref(id, ParentsModelID(ctx.R)...)
}

// HasDetailing says a record of the model has a detail: its own, or the
// address of its DetailingHrefFunc (its own disabled too).
func (i ModelInfo) HasDetailing() bool {
	return i.mb.hasDetailing || i.mb.detailingHrefFunc != nil
}

func (i ModelInfo) PresetsPrefix() string {
	return i.mb.p.prefix
}

func (i ModelInfo) URIName() string {
	return i.mb.uriName
}

func (i ModelInfo) URI() string {
	return i.mb.URI()
}

func (i ModelInfo) Label() string {
	return i.mb.label
}
