package workspace

import (
	"github.com/go-rvq/rvq/admin/model"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/go-rvq/rvq/admin/packages/user"
	"github.com/go-rvq/rvq/x/account"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// BrowserCookie is the cookie of the workspace this browser begins in (its
// name; of the account: x/account.CookieName).
const BrowserCookie = "rvq_ws"

// Store is the workspaces of db.
type Store struct {
	DB *gorm.DB
	// system are the workspaces of the application (System)
	system []*Workspace
}

// systemNS is the namespace of the ids of the workspaces of the
// application: an id of its slug, the same at every start (a default of a
// user names it).
var systemNS = uuid.MustParse("6f0c8f0e-6f7a-4d43-9a8e-1c2b5e7d9a10")

// System registers w, a workspace of the application: every user sees it
// (after theirs and their groups'), none changes it — its menu narrowed
// as any (Items, Menu, Home); the permissions as ever. Its slug, of its name
// when none; its id, of its slug.
func (s *Store) System(w Workspace) *Workspace {
	if w.Slug == "" {
		w.Slug = SlugOf(w.Name)
	}
	w.ID = uuid.NewSHA1(systemNS, []byte(w.Slug))
	w.OwnerID = model.UUID{}
	w.System = true
	s.system = append(s.system, &w)
	return &w
}

// groupsOf are the ids of the groups of the user, in the user's order.
func (s *Store) groupsOf(u uuid.UUID) (ids []uuid.UUID, err error) {
	groups, err := user.GroupsOf(s.DB, u)
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		ids = append(ids, g.ID)
	}
	return
}

// Visible are the workspaces the user u sees: theirs, then the ones of their
// groups — each by its position, then its name —, then the application's
// (System).
func (s *Store) Visible(u uuid.UUID) (out []*Workspace, err error) {
	var own []*Workspace
	if err = s.DB.Where("owner_id = ?", u).Order("position, name").Find(&own).Error; err != nil {
		return
	}
	out = append(out, own...)
	groups, err := s.groupsOf(u)
	if err != nil {
		return out, err
	}
	if len(groups) > 0 {
		var shared []*Workspace
		if err = s.DB.Where("owner_id IS NULL AND id IN (?)",
			s.DB.Model(&WorkspaceGroup{}).Select("workspace_id").Where("group_id IN ?", groups)).
			Order("position, name").Find(&shared).Error; err != nil {
			return out, err
		}
		out = append(out, shared...)
	}
	for _, w := range s.system {
		c := *w
		out = append(out, &c)
	}
	return out, nil
}

// ByName is the workspace named name (its slug) the user u sees — theirs
// before one of a group of the same name —; nil when none.
func (s *Store) ByName(u uuid.UUID, name string) (*Workspace, error) {
	all, err := s.Visible(u)
	if err != nil {
		return nil, err
	}
	for _, w := range all {
		if w.Slug == name {
			return w, nil
		}
	}
	return nil, nil
}

// ByID is the workspace id the user u sees; nil when none.
func (s *Store) ByID(u, id uuid.UUID) (*Workspace, error) {
	all, err := s.Visible(u)
	if err != nil {
		return nil, err
	}
	for _, w := range all {
		if w.ID == id {
			return w, nil
		}
	}
	return nil, nil
}

// DeviceKind is the kind of device of r: its Client Hints
// (Sec-CH-UA-Form-Factors, Sec-CH-UA-Mobile), else its User-Agent.
func DeviceKind(r *http.Request) string {
	ff := strings.ToLower(r.Header.Get("Sec-CH-UA-Form-Factors"))
	switch {
	case strings.Contains(ff, "tablet"):
		return DeviceTablet
	case strings.Contains(ff, "mobile"):
		return DevicePhone
	case ff != "" && strings.Contains(ff, "desktop"):
		return DeviceComputer
	}
	if r.Header.Get("Sec-CH-UA-Mobile") == "?1" {
		return DevicePhone
	}
	ua := r.UserAgent()
	switch {
	case strings.Contains(ua, "iPad") || strings.Contains(ua, "Tablet") ||
		(strings.Contains(ua, "Android") && !strings.Contains(ua, "Mobile")):
		return DeviceTablet
	case strings.Contains(ua, "Mobi") || strings.Contains(ua, "iPhone"):
		return DevicePhone
	}
	return DeviceComputer
}

// DefaultOf is the workspace the user u begins in on r: this browser's
// (its cookie; AdminName, the admin whole), the user's of this kind of device, the user's of any, the one
// of the first of their groups that has one (of this kind of device, then of
// any) — a default the user sees no more skipped —; nil when none (the admin
// whole).
func (s *Store) DefaultOf(r *http.Request, u uuid.UUID) (*Workspace, error) {
	all, err := s.Visible(u)
	if err != nil || len(all) == 0 {
		return nil, err
	}
	byID := make(map[uuid.UUID]*Workspace, len(all))
	bySlug := make(map[string]*Workspace, len(all))
	for _, w := range all {
		byID[w.ID] = w
		if _, ok := bySlug[w.Slug]; !ok {
			bySlug[w.Slug] = w
		}
	}
	// this browser's (the admin whole: none)
	if c, err := r.Cookie(account.CookieName(BrowserCookie, account.IndexOf(r))); err == nil {
		if c.Value == AdminName {
			return nil, nil
		}
		if w := bySlug[c.Value]; w != nil {
			return w, nil
		}
	}
	device := DeviceKind(r)
	groups, err := s.groupsOf(u)
	if err != nil {
		return nil, err
	}
	var defs []*WorkspaceDefault
	q := s.DB.Where("owner_kind = ? AND owner_id = ?", OwnerUser, u)
	if len(groups) > 0 {
		q = q.Or("owner_kind = ? AND owner_id IN ?", OwnerGroup, groups)
	}
	if err = q.Find(&defs).Error; err != nil {
		return nil, err
	}
	rank := func(d *WorkspaceDefault) int {
		at := 0
		if d.OwnerKind == OwnerGroup {
			at = 4
			for i, g := range groups {
				if g == d.OwnerID {
					at += 4 * i
					break
				}
			}
		}
		if d.Device != device {
			at += 1 // of any: after the device's
		}
		return at
	}
	sort.SliceStable(defs, func(i, j int) bool { return rank(defs[i]) < rank(defs[j]) })
	for _, d := range defs {
		if d.Device != DeviceAny && d.Device != device {
			continue
		}
		if w := byID[d.WorkspaceID]; w != nil {
			return w, nil
		}
	}
	return nil, nil
}

// SetDefault makes w the default of the owner (a user, a group) on the kind
// of device ("" any); nil w undoes it.
func (s *Store) SetDefault(kind string, owner uuid.UUID, device string, w *Workspace) error {
	if w == nil {
		return s.DB.Where("owner_kind = ? AND owner_id = ? AND device = ?", kind, owner, device).
			Delete(&WorkspaceDefault{}).Error
	}
	// inserted or its workspace replaced (Save would take the device "" — of
	// any — for a key not given, and insert a second)
	return s.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "owner_kind"}, {Name: "owner_id"}, {Name: "device"}},
		DoUpdates: clause.AssignmentColumns([]string{"workspace_id"}),
	}).Create(&WorkspaceDefault{OwnerKind: kind, OwnerID: owner, Device: device, WorkspaceID: w.ID}).Error
}

// DefaultsOf are the devices the workspace w is the default of the user u
// on.
func (s *Store) DefaultsOf(u, w uuid.UUID) (devices []string, err error) {
	err = s.DB.Model(&WorkspaceDefault{}).
		Where("owner_kind = ? AND owner_id = ? AND workspace_id = ?", OwnerUser, u, w).
		Pluck("device", &devices).Error
	return
}

// UniqueSlug is the slug of w unique among the workspaces of its owner — of
// its groups when it has none —: its name's, -2, -3… when taken.
func (s *Store) UniqueSlug(w *Workspace) (string, error) {
	base := SlugOf(w.Name)
	var taken []string
	q := s.DB.Model(&Workspace{}).Where("id <> ?", w.ID)
	if w.OfGroups() {
		q = q.Where("owner_id IS NULL")
	} else {
		q = q.Where("owner_id = ?", w.OwnerID)
	}
	if err := q.Where("slug = ? OR slug LIKE ?", base, base+"-%").Pluck("slug", &taken).Error; err != nil {
		return "", err
	}
	used := make(map[string]bool, len(taken))
	for _, t := range taken {
		used[t] = true
	}
	// the application's are every user's: their slugs taken for all
	for _, sw := range s.system {
		used[sw.Slug] = true
	}
	slug := base
	for i := 2; used[slug]; i++ {
		slug = base + "-" + strconv.Itoa(i)
	}
	return slug, nil
}
