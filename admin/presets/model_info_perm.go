package presets

import (
	"net/http"
	"strings"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/x/perm"
)

type ModelPermissioner struct {
	mb     *ModelBuilder
	parent *ModelPermissioner
}

func (i *ModelInfo) Permissioner() *ModelPermissioner {
	if i.parent != nil {
		return &ModelPermissioner{
			mb:     i.mb,
			parent: i.parent.Permissioner(),
		}
	}
	return i.mb.permissioner
}

func (p *ModelPermissioner) Verifier(id ID, parentID ...ID) (v *perm.Verifier) {
	if v = p.fieldViewVerifier(parentID); v != nil {
		return
	}
	switch {
	case p.parent == nil && p.mb.underSelf(parentID):
		// under a record of itself (Recursive): that record's
		n := len(parentID)
		v = p.Verifier(parentID[n-1], parentID[:p.mb.Depth()]...)
		v.SnakeOn(p.mb.id)
	case p.parent != nil:
		v = p.parent.Verifier(id, parentID...)
		v.SnakeOn(p.mb.id)
	case p.mb.parent != nil:
		var pid ID
		pid, parentID = p.parentOf(parentID)
		// under its parent's record: by its groups and by its unique name
		v = p.mb.parent.Info().Permissioner().Verifier(pid, parentID...)
		v.SnakeOn(p.mb.id)
	default:
		v = p.rootVerifier()
	}

	if !p.mb.singleton && !id.IsZero() {
		if id := id.GetValue("ID"); id != nil {
			v.On(RecordPermPart(id))
		}
	}
	return
}

// fieldViewVerifier is the verifier of a view of a field (FieldView): the
// field of its parent's record ("…:<id>:#Body"), no part of its own; nil, the
// model is none.
func (p *ModelPermissioner) fieldViewVerifier(parentID []ID) *perm.Verifier {
	if p.mb.fieldView == nil || p.mb.parent == nil {
		return nil
	}
	pid, rest := p.parentOf(parentID)
	pp := p.mb.parent.Info().Permissioner()
	return pp.Verifier(pid, rest...).On(pp.FieldPermParts(p.mb.fieldView.field)...)
}

// rootVerifier is the verifier of a model of the menu: its resource by the
// chain of its groups ("site/:seo/") and its id, and the one by its unique
// name (its id, UniquePermName), which decides before (perm.Verifier.Prefer).
func (p *ModelPermissioner) rootVerifier() *perm.Verifier {
	mb := p.mb.GetVerifierModel()
	v := mb.p.verifier.Spawn()
	base := v.ResourceParts()
	for _, name := range mb.MenuGroup().PathNames() {
		v.On(GroupPermPart(name))
	}
	v.SnakeOn(p.mb.id)
	return v.Prefer(append(base, p.mb.UniquePermName())...)
}

func (p *ModelPermissioner) ListVerifier(parentID ...ID) (v *perm.Verifier) {
	if v = p.fieldViewVerifier(parentID); v != nil {
		return
	}
	if p.mb.underSelf(parentID) {
		// under a record of itself (Recursive): that record's
		n := len(parentID)
		v = p.Verifier(parentID[n-1], parentID[:p.mb.Depth()]...)
		v.SnakeOn(p.mb.id)
		return
	}
	if p.mb.parent != nil {
		var pid ID
		pid, parentID = p.parentOf(parentID)
		v = p.mb.parent.Info().Permissioner().Verifier(pid, parentID...)
		v.SnakeOn(p.mb.id)
		return
	}
	return p.rootVerifier()
}

// parentOf is the id of the parent of the model — of parentID, the ids of
// its parents the outermost first (as the request carries them, its
// path's): the last — and the ids of the parents above it. A list of one id
// a parent (the request's) gives up the one of a singleton too; a shorter
// one, ids only of the parents not singletons.
func (p *ModelPermissioner) parentOf(parentID []ID) (pid ID, rest []ID) {
	n := len(parentID)
	if n == 0 {
		return pid, nil
	}
	if p.mb.parent.singleton && n != len(p.mb.Parents()) {
		return pid, parentID
	}
	if !p.mb.parent.singleton {
		pid = parentID[n-1]
	}
	return pid, parentID[:n-1]
}

func (p *ModelPermissioner) ReqObjector(r *http.Request, obj any) *perm.Verifier {
	return p.Objector(r, p.mb.MustRecordID(obj), ParentsModelID(r)...)
}

func (p *ModelPermissioner) ReqObjectFielder(r *http.Request, obj any, field string) *perm.Verifier {
	return p.ReqObjector(r, obj).On(p.FieldPermParts(field)...)
}

// FieldPermParts are the parts of the resource of the field of path field
// ("Title", "Config.Title"): a field "#Title"; a field holding a model edited
// in place "&Config", its fields under it ("&Config", "#Title"); a field of
// a nested struct under it too ("#Gmail", "#User").
func (p *ModelPermissioner) FieldPermParts(field string) (parts []string) {
	// a view of a field: its field is its resource already
	if p.mb.fieldView != nil && field == p.mb.fieldView.field {
		return nil
	}
	fbs := []*FieldsBuilder{&p.mb.editing.FieldsBuilder, &p.mb.detailing.FieldsBuilder}
	segs := strings.Split(field, ".")
	for i, seg := range segs {
		var nested *FieldsBuilder
		inline := false
		for _, fb := range fbs {
			if fb == nil {
				continue
			}
			if f := fb.GetField(seg); f != nil {
				if n := f.GetNested(); n != nil && n.FieldsBuilder() != nil {
					nested, inline = n.FieldsBuilder(), n.Model() != nil
					break
				}
			}
		}
		if inline {
			parts = append(parts, InlinePerm(seg))
		} else {
			parts = append(parts, FieldPerm(seg))
		}
		if i == len(segs)-1 {
			return
		}
		fbs = []*FieldsBuilder{nested}
	}
	return
}

// ReqObjectFieldReader verifies reading a field of obj, and
// ReqObjectFieldWriter writing it: creating, when obj is a record not saved
// yet, else updating. field is the field's path from the record: "Title",
// "Tags.Name" (no indexes) — the same whether the field is written by the
// edit form or by a section of the detail page.
func (p *ModelPermissioner) ReqObjectFieldReader(r *http.Request, obj any, field string) *perm.Verifier {
	return p.ReqObjectFielder(r, obj, field).Do(PermGet)
}

func (p *ModelPermissioner) ReqObjectFieldWriter(r *http.Request, obj any, field string) *perm.Verifier {
	return p.ReqObjectFielder(r, obj, field).Do(p.writeAction(obj))
}

// ReqObjectSectionReader verifies seeing the section name of obj's detail
// page, and ReqObjectSectionWriter editing it in place (creating or updating,
// as for a field).
func (p *ModelPermissioner) ReqObjectSectionReader(r *http.Request, obj any, name string) *perm.Verifier {
	return p.ReqObjector(r, obj).On(SectionPerm(name)).Do(PermGet)
}

func (p *ModelPermissioner) ReqObjectSectionWriter(r *http.Request, obj any, name string) *perm.Verifier {
	return p.ReqObjector(r, obj).On(SectionPerm(name)).Do(p.writeAction(obj))
}

// writeAction is what writing obj is: creating a record not saved yet (no
// key), else updating it. A singleton is always updated.
func (p *ModelPermissioner) writeAction(obj any) string {
	if !p.mb.singleton && p.mb.MustRecordID(obj).IsZero() {
		return PermCreate
	}
	return PermUpdate
}

func (p *ModelPermissioner) ReqObjectFieldConder(r *http.Request, obj any, ok bool, field string) *perm.Verifier {
	v := p.ReqObjector(r, obj)
	if ok {
		return v.On(p.FieldPermParts(field)...)
	}
	return v
}

func (p *ModelPermissioner) ReqObjectUpdater(r *http.Request, obj any) *perm.Verifier {
	return p.Updater(r, p.mb.MustRecordID(obj), ParentsModelID(r)...)
}

func (p *ModelPermissioner) ReqObjectReader(r *http.Request, obj any) *perm.Verifier {
	return p.Reader(r, p.mb.MustRecordID(obj), ParentsModelID(r)...)
}

func (p *ModelPermissioner) ReqObjectDeleter(r *http.Request, obj any) *perm.Verifier {
	return p.Deleter(r, p.mb.MustRecordID(obj), ParentsModelID(r)...)
}

func (p *ModelPermissioner) ReqObjectWithRelatedDeleter(r *http.Request, obj any) *perm.Verifier {
	return p.WithRelatedDeleter(r, p.mb.MustRecordID(obj), ParentsModelID(r)...)
}

func (p *ModelPermissioner) ReqObjectActioner(r *http.Request, obj any, action string) *perm.Verifier {
	return p.ReqObjectReader(r, obj).Do(action)
}

// ReqAnyUpdater says the user may edit any record of the model (of its
// parents) — "<*>:@edit", as the permissions list it: no record yet, the
// form of a new one (SaveContinueBtn).
func (p *ModelPermissioner) ReqAnyUpdater(r *http.Request) *perm.Verifier {
	anyRecord := ID{Fields: []model.Field{model.SingleField("ID")}, Values: []any{perm.Anything}}
	return p.Updater(r, anyRecord, ParentsModelID(r)...)
}

func (p *ModelPermissioner) ReqCreator(r *http.Request) *perm.Verifier {
	return p.Creator(r, ParentsModelID(r)...)
}

func (p *ModelPermissioner) Actioner(r *http.Request, action string, id ID, parentID ...ID) *perm.Verifier {
	return p.Reader(r, id, parentID...).Do(ActionPerm(action))
}

func (p *ModelPermissioner) ReqList(r *http.Request) *perm.Verifier {
	return p.List(r, ParentsModelID(r)...)
}

func (p *ModelPermissioner) ReqListDo(r *http.Request, action string) *perm.Verifier {
	return p.ReqList(r).Do(action)
}

func (p *ModelPermissioner) ReqLister(r *http.Request) *perm.Verifier {
	return p.Lister(r, ParentsModelID(r)...)
}

func (p *ModelPermissioner) ReqListActioner(r *http.Request, action string) *perm.Verifier {
	return p.ReqLister(r).Do(action)
}

func (p *ModelPermissioner) Objector(r *http.Request, id ID, parentID ...ID) *perm.Verifier {
	return p.Verifier(id, parentID...).WithReq(r)
}

func (p *ModelPermissioner) ObjectDo(r *http.Request, action string, id ID, parentID ...ID) *perm.Verifier {
	return p.Objector(r, id, parentID...).Do(action)
}

// ObjectsDo asks action of the records ids, each distinct resource once, in
// their order: the first id denied, nil when every one is allowed. The
// versions of a record in each language are one resource (its id, not its
// locale): one question.
func (p *ModelPermissioner) ObjectsDo(r *http.Request, action string, ids []ID, parentID ...ID) *ID {
	type ask struct {
		v  *perm.Verifier
		at int
	}
	var (
		asks []ask
		seen = map[string]bool{}
	)
	// the distinct resources, in order — then each asked
	for i := range ids {
		v := p.ObjectDo(r, action, ids[i], parentID...)
		if res := v.Resource(); !seen[res] {
			seen[res] = true
			asks = append(asks, ask{v, i})
		}
	}
	for _, a := range asks {
		if a.v.Denied() {
			return &ids[a.at]
		}
	}
	return nil
}

func (p *ModelPermissioner) List(r *http.Request, parentID ...ID) *perm.Verifier {
	return p.ListVerifier(parentID...).WithReq(r)
}

func (p *ModelPermissioner) ListDo(r *http.Request, action string, parentID ...ID) *perm.Verifier {
	return p.List(r, parentID...).Do(action)
}

func (p *ModelPermissioner) ObjectFielder(r *http.Request, field string, id ID, parentID ...ID) *perm.Verifier {
	return p.ObjectDo(r, FieldPerm(field), id, parentID...)
}

func (p *ModelPermissioner) ObjectReadActioner(r *http.Request, action string, id model.ID, parentID ...ID) *perm.Verifier {
	return p.Reader(r, id, parentID...).Do(action)
}

func (p *ModelPermissioner) Updater(r *http.Request, id ID, parentID ...ID) *perm.Verifier {
	return p.ObjectDo(r, PermUpdate, id, parentID...)
}

func (p *ModelPermissioner) Reader(r *http.Request, id ID, parentID ...ID) *perm.Verifier {
	return p.ObjectDo(r, PermGet, id, parentID...)
}

func (p *ModelPermissioner) Deleter(r *http.Request, id ID, parentID ...ID) *perm.Verifier {
	return p.ObjectDo(r, PermDelete, id, parentID...)
}

func (p *ModelPermissioner) WithRelatedDeleter(r *http.Request, id ID, parentID ...ID) *perm.Verifier {
	return p.ObjectDo(r, PermDeleteWithRelated, id, parentID...)
}

func (p *ModelPermissioner) Creator(r *http.Request, parentID ...ID) *perm.Verifier {
	return p.ListDo(r, PermCreate, parentID...)
}

// Lister verifies listing the records; a singleton's, seeing its record
// (it has no listing: its page is its record).
func (p *ModelPermissioner) Lister(r *http.Request, parentID ...ID) *perm.Verifier {
	if p.mb.singleton {
		return p.ListDo(r, PermGet, parentID...)
	}
	return p.ListDo(r, PermList, parentID...)
}

func (p *ModelPermissioner) Default() *perm.Verifier {
	var (
		listing = p.mb.singleton
		parents []ID
		id      = ID{
			Fields: []model.Field{model.SingleField("ID")},
			Values: []any{"*"},
		}
	)

	mb := p.mb
	for mb.parent != nil {
		parents = append(parents, id)
		mb = mb.parent
	}

	if listing {
		id = ID{}
	}

	return p.Verifier(id, parents...)
}

// CanReadField and CanWriteField say whether the request may read, or write,
// the field of obj (a record of this model; field its path from it). See
// ReqObjectFieldReader and ReqObjectFieldWriter.
func (i *ModelInfo) CanReadField(r *http.Request, obj any, field string) bool {
	return i.Permissioner().ReqObjectFieldReader(r, obj, field).Allowed()
}

func (i *ModelInfo) CanWriteField(r *http.Request, obj any, field string) bool {
	return i.Permissioner().ReqObjectFieldWriter(r, obj, field).Allowed()
}

// CanReadSection and CanWriteSection say whether the request may see, or edit
// in place, the section name of obj's detail page. See ReqObjectSectionReader.
func (i *ModelInfo) CanReadSection(r *http.Request, obj any, name string) bool {
	return i.Permissioner().ReqObjectSectionReader(r, obj, name).Allowed()
}

func (i *ModelInfo) CanWriteSection(r *http.Request, obj any, name string) bool {
	return i.Permissioner().ReqObjectSectionWriter(r, obj, name).Allowed()
}
