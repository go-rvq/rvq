package admin

import (
	"errors"
	"net/http"
	"reflect"
	"sync"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/google/uuid"
	"github.com/sunfmin/reflectutils"
	"gorm.io/gorm"
)

// OrganizacaoModel returns the registered Organizacao model builder, or nil when
// the orgs module has not been configured on b.
func OrganizacaoModel(b *presets.Builder) *presets.ModelBuilder {
	return b.GetModelByID(OrganizacaoModelID)
}

// MountUnderOrg registers child as a resource nested under the organization, so
// its routes live at /orgs/{orgID}/<group>/<child> and its records are scoped to
// the organization taken from the request path (see ScopeToOrg). When group is
// non-empty it becomes the path segment between the org id and the resource
// (e.g. "finance" -> /orgs/{id}/finance/<child>). The child model must have an
// OrganizacaoID uuid field.
func MountUnderOrg(orgMb, child *presets.ModelBuilder, group string) {
	orgMb.AddChild(child)
	if group != "" {
		child.SetMenuGroupName(group)
	}
	ScopeToOrg(child)
}

// ScopeToOrg stamps a model's OrganizacaoID from the organization id in the
// request path on save, and scopes every read to that organization. The model
// must expose an OrganizacaoID uuid field. Use it on resources mounted under the
// organization (see MountUnderOrg).
func ScopeToOrg(mb *presets.ModelBuilder) {
	// wrapped: the post setters of the model kept (ScopeToParent's, its own)
	mb.Editing().WrapPostSetterFunc(func(in presets.SetterFunc) presets.SetterFunc {
		return func(obj interface{}, ctx *web.EventContext) {
			// a global record edited stays global (GlobalRecords): its save
			// is refused, never made the organization's
			global := IsGlobalRecords(mb) && IsGlobalRecord(obj) && !mb.MustRecordID(obj).IsZero()
			if id, ok := OrgIDFromRequest(ctx.R); ok && !global {
				setOrgID(obj, id)
			}
			in(obj, ctx)
		}
	})

	mb.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).
			// the global records (GlobalRecords) read in every organization,
			// changed by none: an update of one refused, a delete only of the
			// organization's own
			WithUpdateCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
				cb.Pre(func(state *gorm2op.CallbackState) error {
					if _, ok := OrgIDFromRequest(state.Ctx.R); ok && IsGlobalRecords(mb) && IsGlobalRecord(state.Obj) {
						return ErrGlobalRecord
					}
					return nil
				})
			}).
			WithDeleteCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
				cb.Pre(func(state *gorm2op.CallbackState) error {
					if id, ok := OrgIDFromRequest(state.Ctx.R); ok && IsGlobalRecords(mb) {
						col := "organizacao_id"
						if tbl := statementTable(state.DB); tbl != "" {
							col = tbl + `.organizacao_id`
						}
						state.DB = state.DB.Where(col+" = ?", id)
					}
					return nil
				})
			}).
			WithReadCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
				cb.Pre(func(state *gorm2op.CallbackState) (err error) {
					if id, ok := OrgIDFromRequest(state.Ctx.R); ok {
						// an organization the user does not see: nothing
						if !orgVisible(state.Ctx.R, id) {
							state.DB = state.DB.Where("1 = 0")
							return nil
						}
						// qualify with the model's table so the filter is
						// unambiguous when the query joins other org-scoped
						// tables (which also have an organizacao_id column).
						col := "organizacao_id"
						if tbl := statementTable(state.DB); tbl != "" {
							col = tbl + `.organizacao_id`
						}
						if IsGlobalRecords(mb) {
							// its own and the shared ones (GlobalRecords)
							state.DB = state.DB.Where(col+" IN ?", []uuid.UUID{id, uuid.Nil})
						} else {
							state.DB = state.DB.Where(col+" = ?", id)
						}
					}
					return nil
				})
			})
	})
}

// ScopeToParent stamps a model's field (its column, column) from the id of
// its parent in the request path on save, and scopes every read to that
// parent — a project's movements: ScopeToParent(mb, "ProjetoID",
// "projeto_id"). Use it on a model mounted as a child of a model under the
// organization (AddChild), with ScopeToOrg.
func ScopeToParent(mb *presets.ModelBuilder, field, column string) {
	parentID := func(r *http.Request) (any, bool) {
		p := mb.Parent()
		if p == nil {
			return nil, false
		}
		ids := presets.ParentsModelID(r)
		if d := p.Depth(); d < len(ids) {
			switch v := ids[d].Value().(type) {
			case uuid.UUID:
				return v, true
			case string:
				if u, err := uuid.Parse(v); err == nil {
					return u, true
				}
				return v, v != ""
			default:
				return v, v != nil
			}
		}
		return nil, false
	}
	mb.Editing().WrapPostSetterFunc(func(in presets.SetterFunc) presets.SetterFunc {
		return func(obj interface{}, ctx *web.EventContext) {
			if id, ok := parentID(ctx.R); ok {
				reflectutils.Set(obj, field, id)
			}
			in(obj, ctx)
		}
	})
	mb.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).
			WithReadCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
				cb.Pre(func(state *gorm2op.CallbackState) (err error) {
					if id, ok := parentID(state.Ctx.R); ok {
						col := column
						if tbl := statementTable(state.DB); tbl != "" {
							col = tbl + "." + column
						}
						state.DB = state.DB.Where(col+" = ?", id)
					}
					return nil
				})
			})
	})
}

// statementTable returns the main table name of the query's model, parsing the
// statement when needed (so the org filter can be table-qualified).
func statementTable(db *gorm.DB) string {
	if db.Statement.Table != "" {
		return db.Statement.Table
	}
	if db.Statement.Model != nil {
		if err := db.Statement.Parse(db.Statement.Model); err == nil {
			return db.Statement.Table
		}
	}
	return ""
}

// OrgIDFromRequest extracts the organization UUID from the first parent id in the request path (/orgs/{orgID}/...). Exported so modules mounted under the org (e.g. finance) can resolve the current org, e.g. for the sharing template scope.
// request path (/orgs/{orgID}/...).
func OrgIDFromRequest(r *http.Request) (uuid.UUID, bool) {
	ids := presets.ParentsModelID(r)
	if len(ids) == 0 {
		return uuid.Nil, false
	}
	switch v := ids.First().Value().(type) {
	case uuid.UUID:
		return v, true
	case string:
		if u, err := uuid.Parse(v); err == nil {
			return u, true
		}
	}
	return uuid.Nil, false
}

// ErrGlobalRecord: a record of no organization (GlobalRecords) is not changed
// under an organization.
var ErrGlobalRecord = errors.New("orgs: a global record is not changed by an organization")

// globalRecords are the models whose reads under an organization also find
// the records of none (GlobalRecords).
var globalRecords sync.Map

// GlobalRecords makes the reads of mb under an organization (ScopeToOrg) find
// also the records of no organization — OrganizacaoID the nil UUID —: records
// shared by all of them, as the currencies an application seeds. Shown and
// chosen in every organization; the model says who may change them
// (IsGlobalRecord).
func GlobalRecords(mb *presets.ModelBuilder) { globalRecords.Store(mb, true) }

// IsGlobalRecords says the reads of mb find the records of no organization
// too (GlobalRecords).
func IsGlobalRecords(mb *presets.ModelBuilder) bool {
	_, ok := globalRecords.Load(mb)
	return ok
}

// IsGlobalRecord says obj is a record of no organization: its OrganizacaoID
// the nil UUID (GlobalRecords).
func IsGlobalRecord(obj any) bool {
	v, err := reflectutils.Get(obj, "OrganizacaoID")
	if err != nil {
		return false
	}
	switch id := v.(type) {
	case uuid.UUID:
		return id == uuid.Nil
	case interface{ UUID() uuid.UUID }:
		return id.UUID() == uuid.Nil
	}
	return false
}

// setOrgID stamps obj's OrganizacaoID with id: a uuid.UUID, or a type of its
// (model.UUID — the people's —) converted. A model with none, untouched.
func setOrgID(obj any, id uuid.UUID) {
	v := reflect.ValueOf(obj)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	f := v.FieldByName("OrganizacaoID")
	if !f.IsValid() || !f.CanSet() {
		return
	}
	idv := reflect.ValueOf(id)
	switch {
	case idv.Type().AssignableTo(f.Type()):
		f.Set(idv)
	case idv.Type().ConvertibleTo(f.Type()):
		f.Set(idv.Convert(f.Type()))
	}
}
