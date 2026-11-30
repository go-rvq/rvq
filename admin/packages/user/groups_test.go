package user

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/role"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/login"
	"github.com/go-rvq/rvq/x/perm"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

func groupsDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := stackDB(t)
	if err := AutoMigrateGroups(db); err != nil {
		t.Fatal(err)
	}
	return db
}

// The groups of a user in their order (joined last, reordered); a member
// joining and leaving told to the hooks; the generation changed.
func TestGroupsMembers(t *testing.T) {
	db := groupsDB(t)
	ana := uuid.New()
	a, _ := CreateGroup(db, "A", "")
	b, _ := CreateGroup(db, "B", "")
	if _, err := CreateGroup(db, " ", ""); err == nil {
		t.Error("a group with no name")
	}
	var told []string
	OnMemberChange(func(_ *gorm.DB, g, u uuid.UUID, added bool, by string) error {
		told = append(told, fmt.Sprintf("%v %v %s", g == b.ID, added, by))
		return nil
	})
	gen := GroupGeneration()
	for _, g := range []*Group{b, a, b} {
		if err := AddMember(db, g.ID, ana, "root"); err != nil {
			t.Fatal(err)
		}
	}
	names := func() string {
		gs, err := GroupsOf(db, ana)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, g := range gs {
			out = append(out, g.Name)
		}
		return strings.Join(out, ",")
	}
	if got := names(); got != "B,A" {
		t.Errorf("joined: %s", got)
	}
	if err := SetGroupPositions(db, ana, []uuid.UUID{a.ID, b.ID}); err != nil || names() != "A,B" {
		t.Errorf("reordered: %s %v", names(), err)
	}
	if err := RemoveMember(db, b.ID, ana, "root"); err != nil || names() != "A" {
		t.Errorf("left: %s %v", names(), err)
	}
	if GroupGeneration() == gen {
		t.Error("the generation")
	}
	if !slices.Equal(told, []string{"true true root", "false true root", "true false root"}) {
		t.Errorf("told %v", told)
	}
}

// The stack of a user: the user's roles, then each group's in the user's
// order of their groups, each group's in its order; the lines of the
// database for the groups' subjects.
func TestStackWithGroups(t *testing.T) {
	db := groupsDB(t)
	mk := func(name string, perms ...string) *role.Role {
		r := &role.Role{ID: uuid.New(), Name: name, Permissions: pq.StringArray(perms)}
		if err := db.Create(r).Error; err != nil {
			t.Fatal(err)
		}
		return r
	}
	own, g1, g2a, g2b := mk("Own", "admin:a:list"), mk("G1", "admin:b:list"), mk("G2a", "admin:c:list"), mk("G2b", "admin:d:list")
	u := &stackUser{ID: uuid.New(), Name: "Ana", Roles: []*role.Role{own}}
	u.Account = "ana"
	if err := db.Create(u).Error; err != nil {
		t.Fatal(err)
	}
	x, _ := CreateGroup(db, "X", "")
	y, _ := CreateGroup(db, "Y", "")
	_ = SetGroupRoles(db, x.ID, []uuid.UUID{g1.ID})
	_ = SetGroupRoles(db, y.ID, []uuid.UUID{g2b.ID, g2a.ID})
	_ = AddMember(db, y.ID, u.ID, "")
	_ = AddMember(db, x.ID, u.ID, "")
	b := &Builder{db: db, lb: login.New(i18n.New())}
	s := b.Stack(perm.New(), u)
	var got []string
	for _, l := range s.Lines {
		got = append(got, l.Origin)
	}
	want := []string{"role: Own", "role: G2b", "role: G2a", "role: G1"}
	if !slices.Equal(got, want) {
		t.Errorf("origins %v, want %v", got, want)
	}
	r := httptest.NewRequest("GET", "/", nil)
	r = r.WithContext(context.WithValue(r.Context(), login.UserKey, u))
	_, v1, _ := b.StackSource(perm.New()).StackOf(r)
	_ = SetGroupRoles(db, x.ID, nil)
	if _, v2, _ := b.StackSource(perm.New()).StackOf(r); v1 == v2 {
		t.Error("a group changed: the same version")
	}
}

// The default language of a user; the e-mail of a user.
func TestPreferenceAndEmail(t *testing.T) {
	db := groupsDB(t)
	id := uuid.New()
	if LanguageOf(db, id) != "" {
		t.Error("none chosen")
	}
	_ = SetLanguage(db, id, "pt-BR")
	_ = SetLanguage(db, id, "en-US")
	if LanguageOf(db, id) != "en-US" {
		t.Errorf("chosen: %q", LanguageOf(db, id))
	}
	u := &stackUser{}
	u.Account = "ana@x.test"
	if EmailOf(u) != "ana@x.test" {
		t.Error("the account as the address")
	}
	u.Account = "admin"
	if EmailOf(u) != "" {
		t.Error("an account that is no address")
	}
}

// The groups of a user put in another order: the hooks of the order told,
// in its transaction, with the order — an error of one, the order kept as
// before.
func TestGroupOrderHook(t *testing.T) {
	db := groupsDB(t)
	eva := uuid.New()
	a, _ := CreateGroup(db, "OA", "")
	b, _ := CreateGroup(db, "OB", "")
	for _, g := range []*Group{a, b} {
		if err := AddMember(db, g.ID, eva, "root"); err != nil {
			t.Fatal(err)
		}
	}
	var told []uuid.UUID
	var fail bool
	OnGroupOrderChange(func(_ *gorm.DB, u uuid.UUID, groups []uuid.UUID) error {
		if u != eva {
			return nil
		}
		told = slices.Clone(groups)
		if fail {
			return fmt.Errorf("refused")
		}
		return nil
	})
	if err := SetGroupPositions(db, eva, []uuid.UUID{b.ID, a.ID}); err != nil || !slices.Equal(told, []uuid.UUID{b.ID, a.ID}) {
		t.Fatalf("told %v %v", told, err)
	}
	fail = true
	if err := SetGroupPositions(db, eva, []uuid.UUID{a.ID, b.ID}); err == nil {
		t.Fatal("a hook's error: no error")
	}
	gs, _ := GroupsOf(db, eva)
	if len(gs) != 2 || gs[0].ID != b.ID {
		t.Errorf("a hook's error: the order changed anyway (%s first)", gs[0].Name)
	}

	// not the user's groups: refused, nothing changed, no hook told
	fail = false
	told = nil
	other, _ := CreateGroup(db, "OC", "")
	for name, ids := range map[string][]uuid.UUID{
		"a group they are not in": {a.ID, other.ID},
		"one twice":               {a.ID, a.ID},
		"one left out":            {a.ID},
		"one more":                {a.ID, b.ID, other.ID},
	} {
		if err := SetGroupPositions(db, eva, ids); !errors.Is(err, ErrGroupOrder) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if gs, _ = GroupsOf(db, eva); gs[0].ID != b.ID || told != nil {
		t.Errorf("an order refused: changed (%s first) or told (%v)", gs[0].Name, told)
	}
}
