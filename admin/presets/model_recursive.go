package presets

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
)

// AncestorsFunc are the ids of the ancestors of the record id of a recursive
// model, the outermost first (none of one at the top): a tree's
// (x/nestedset's Ancestors) — the record under parents (the ids of the
// model's parents, as the request carries them: the task of an item), else
// ErrNotUnder: a request whose path puts a record under parents it is not of
// is refused.
type AncestorsFunc func(r *http.Request, parents IDSlice, id ID) ([]ID, error)

// ErrNotUnder says a record of a recursive model is not under the parents the
// request names (AncestorsFunc).
var ErrNotUnder = errors.New("presets: the record is not under its parents")

// recursion is what makes a model the child of itself (Recursive).
type recursion struct {
	ancestors AncestorsFunc
}

// Recursive makes the model — a child of another (AddChild) — the child of
// itself too, at any depth (go-rvq/rvq#23): the records under a record of
// it. Its addresses are two, whatever the depth:
//
//	<parent>/{parent_N_id}/<model>[/{id}…]                   under its parent (the top)
//	<parent>/{parent_N_id}/<model>/{parent_M_id}/<model>[…]  under a record of itself
//
// — a record's the same at every depth. The breadcrumb goes through the
// ancestors of the record above (ancestors: a tree's, kept by the
// application — x/nestedset), each its title and its link; a row has the
// item of its children. What a level lists — the records at the top, the
// ones under a record — is the application's, by the ids of the parents
// (ParentsModelID: the last, the record above). Its other children hang from
// its top level.
func (mb *ModelBuilder) Recursive(ancestors AncestorsFunc) *ModelBuilder {
	if mb.parent == nil {
		panic(fmt.Sprintf("presets: %q is recursive with no parent: AddChild it first", mb.id))
	}
	mb.recursion = &recursion{ancestors: ancestors}
	label := mb.pluralLabel
	mb.AddRowMenuItem(label, func(ctx *RecordMenuItemContext) h.HTMLComponent {
		parents := ParentsModelID(ctx.Ctx.R)
		if d := mb.Depth(); len(parents) > d {
			parents = parents[:d]
		}
		ids := append(parents, mb.MustParseRecordID(ctx.ID))
		if mb.permissioner.Lister(ctx.Ctx.R, ids...).Denied() {
			return nil
		}
		return VListItem(
			web.Slot(VIcon(mb.menuIconOrDefault())).Name(VSlotPrepend),
			VListItemTitle(h.Text(mb.TTitlePlural(ctx.Ctx.Context()))),
		).Href(mb.Info().ListingHref(ids...)).Attr("data-recursive-children", mb.id)
	})
	return mb
}

// IsRecursive says the model is the child of itself (Recursive).
func (mb *ModelBuilder) IsRecursive() bool { return mb.recursion != nil }

func (mb *ModelBuilder) menuIconOrDefault() string {
	if mb.menuIcon != "" {
		return mb.menuIcon
	}
	return "mdi-file-tree-outline"
}

// underSelf says parentID — of a request of the model — is of its level
// under a record of itself: one id more than its parents (the last, that
// record's).
func (mb *ModelBuilder) underSelf(parentID []ID) bool {
	return mb.recursion != nil && len(parentID) > mb.Depth()
}

// selfPath is the path of the level under a record of itself: of base (the
// path of the level of its parents' ids), the record's id (or its
// placeholder) and its name.
func (mb *ModelBuilder) selfPath(base, record string) string {
	return base + "/" + record + "/" + mb.uriName
}

// selfPlaceholder is the placeholder of the record above, in the routes of
// the level under a record of itself.
func (mb *ModelBuilder) selfPlaceholder() string {
	return fmt.Sprintf("{parent_%d_id}", mb.Depth())
}

// parseSelfParent adds to ids the record above of a request of the level
// under a record of itself.
func (mb *ModelBuilder) parseSelfParent(r *http.Request, ids IDSlice) (IDSlice, error) {
	if mb.recursion == nil {
		return ids, nil
	}
	s := r.PathValue(fmt.Sprintf("parent_%d_id", mb.Depth()))
	if s == "" {
		return ids, nil
	}
	id, err := mb.ParseRecordID(s)
	if err != nil {
		return nil, err
	}
	// the record above really under the parents the path names — what the
	// permissions and the breadcrumb are decided by
	if _, err := mb.recursion.ancestors(r, ids, id); err != nil {
		return nil, err
	}
	return append(ids, id), nil
}

// guardSelf refuses (not found) a request of the level under a record of
// itself whose records — of its path ({id}), of its event (ParamID,
// ParamSelectedIds) — are not children of that record: the permissions of
// the level are that record's (ModelPermissioner), so a record named under
// another it is not of would borrow them. The ancestors of that record are
// each read by the user (a rule refusing one refuses what is under it).
func (mb *ModelBuilder) guardSelf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := mb.checkUnderSelf(r); err != nil {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// checkUnderSelf is ErrNotUnder unless each record r names (checkUnderSelf)
// is a child of the record above of its path.
func (mb *ModelBuilder) checkUnderSelf(r *http.Request) error {
	parents, err := mb.ParseParentsID(r)
	if err != nil {
		return err
	}
	d := mb.Depth()
	if len(parents) <= d {
		return nil
	}
	above := parents[len(parents)-1].String()
	// the records above it — its ancestors — each read by the user: a rule
	// that refuses one of them refuses what is under it, at any depth
	chain, err := mb.recursion.ancestors(r, parents[:d], parents[len(parents)-1])
	if err != nil {
		return ErrNotUnder
	}
	for _, a := range chain {
		if mb.permissioner.Reader(r, a, parents[:d]...).Denied() {
			return ErrNotUnder
		}
	}
	var ids []string
	if s := r.PathValue("id"); s != "" {
		ids = append(ids, s)
	}
	// every value, of the query and of the body — what the handlers read
	// (FormValue) among them
	if err := r.ParseMultipartForm(32 << 20); err != nil && !errors.Is(err, http.ErrNotMultipart) {
		return ErrNotUnder
	}
	// an id whole, as the handlers parse it; the selected ones by ","
	for _, v := range r.Form[ParamID] {
		if v != "" {
			ids = append(ids, v)
		}
	}
	for _, v := range r.Form[ParamSelectedIds] {
		for _, s := range strings.Split(v, ",") {
			if s = strings.TrimSpace(s); s != "" {
				ids = append(ids, s)
			}
		}
	}
	for _, s := range ids {
		id, err := mb.ParseRecordID(s)
		if err != nil {
			return ErrNotUnder
		}
		ancestors, err := mb.recursion.ancestors(r, parents[:d], id)
		if err != nil {
			return ErrNotUnder
		}
		if len(ancestors) == 0 || ancestors[len(ancestors)-1].String() != above {
			return ErrNotUnder
		}
	}
	return nil
}

// breadcrumbParents are the models and the ids of the breadcrumb of a
// request of the model: of its level under a record of itself, the ancestors
// of that record between its parents and it.
func (mb *ModelBuilder) breadcrumbParents(ctx *web.EventContext, parentsID IDSlice) ([]*ModelBuilder, IDSlice, error) {
	parents := mb.Parents()
	if !mb.underSelf(parentsID) {
		return parents, parentsID, nil
	}
	d := mb.Depth()
	above := parentsID[len(parentsID)-1]
	ancestors, err := mb.recursion.ancestors(ctx.R, parentsID[:d], above)
	if err != nil {
		return nil, nil, err
	}
	ids := append(append(append(IDSlice{}, parentsID[:d]...), ancestors...), above)
	for range append(ancestors, above) {
		parents = append(parents, mb)
	}
	return parents, ids, nil
}
