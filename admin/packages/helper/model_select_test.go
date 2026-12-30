package helper

import (
	"context"
	"net/http"
	"net/url"

	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/google/uuid"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	gormutils "github.com/go-rvq/rvq/thirdpart/gorm/utils"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func selEventContext() *web.EventContext {
	return &web.EventContext{R: httptestRequest()}
}

func httptestRequest() *http.Request {
	r, _ := http.NewRequest(http.MethodPost, "/", nil)
	return r
}

// postFormRequest builds a POST request whose urlencoded body carries the given
// form values, so EditingBuilder.RunSetterFunc → ParseForm populates PostForm.
func postFormRequest(vals url.Values) *http.Request {
	r, _ := http.NewRequest(http.MethodPost, "/", strings.NewReader(vals.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

// selType is a foreign model with a COMPOSITE primary key (ID + LocaleCode) and
// a slug decoder, standing in for a locale-scoped model whose record is named
// "<id>_<locale>" (e.g. "1_pt-BR") — the form the admin uses in its URLs.
type selType struct {
	ID         uint   `gorm:"primaryKey"`
	LocaleCode string `gorm:"primaryKey;type:varchar(8)"`
	Name       string
}

// PrimaryColumnValuesBySlug splits "1_pt-BR" into its key columns, so a model
// selector can resolve a record chosen by that slug (SlugDecoder).
func (selType) PrimaryColumnValuesBySlug(slug string) map[string]string {
	parts := strings.SplitN(slug, "_", 2)
	m := map[string]string{"ID": parts[0]}
	if len(parts) > 1 {
		m["LocaleCode"] = parts[1]
	}
	return m
}

// selOwner belongs to selType through a composite foreign key.
type selOwner struct {
	ID             uint     `gorm:"primaryKey"`
	Type           *selType `gorm:"foreignKey:TypeID,TypeLocaleCode;references:ID,LocaleCode"`
	TypeID         uint
	TypeLocaleCode string
}

// selManyType and selManyOwner model a many-to-many with NO "<Field>ID" column.
type selManyType struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}

type selManyOwner struct {
	ID    uint           `gorm:"primaryKey"`
	Types []*selManyType `gorm:"many2many:selmany_owner_types"`
}

// selSimpleType is a foreign model with a single integer primary key.
type selSimpleType struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}

type selSimpleOwner struct {
	ID     uint `gorm:"primaryKey"`
	Type   *selSimpleType
	TypeID uint
}

func newSelDB(t *testing.T, models ...any) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(models...); err != nil {
		t.Fatal(err)
	}
	return db
}

// TestForeignKeyFields_Single resolves the single FK column of a belongs-to.
func TestForeignKeyFields_Single(t *testing.T) {
	db := newSelDB(t, &selSimpleType{}, &selSimpleOwner{})
	got := gormutils.ForeignKeyFields(db, &selSimpleOwner{}, "Type")
	if len(got) != 1 || got[0] != "TypeID" {
		t.Fatalf("ForeignKeyFields = %v, want [TypeID]", got)
	}
}

// TestForeignKeyFields_Composite resolves BOTH FK columns of a composite
// belongs-to, in related-primary-key order.
func TestForeignKeyFields_Composite(t *testing.T) {
	db := newSelDB(t, &selType{}, &selOwner{})
	got := gormutils.ForeignKeyFields(db, &selOwner{}, "Type")
	want := map[string]bool{"TypeID": true, "TypeLocaleCode": true}
	if len(got) != 2 || !want[got[0]] || !want[got[1]] {
		t.Fatalf("ForeignKeyFields = %v, want [TypeID TypeLocaleCode] (any order)", got)
	}
}

// TestModelSelector_SlugMultiFieldKey is the core behaviour the selector relies
// on: a record chosen by a multi-field slug ("1_pt-BR") is parsed into its key
// columns and mapped onto the owner's composite foreign key — exactly what the
// selector's setter does with the submitted value.
func TestModelSelector_SlugMultiFieldKey(t *testing.T) {
	db := newSelDB(t, &selType{}, &selOwner{})
	b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
	ownerMB := b.Model(&selOwner{})
	typeMB := b.Model(&selType{})

	// The value the form carries for the select is the record's slug.
	id, err := typeMB.ParseRecordID("1_pt-BR")
	if err != nil {
		t.Fatalf("ParseRecordID(%q): %v", "1_pt-BR", err)
	}
	if id.IsZero() {
		t.Fatal("ParseRecordID returned a zero id")
	}

	// Map the related record's composite key onto the owner's FK columns, in
	// related-primary-key order — the mapping the selector performs on save.
	fks := gormutils.ForeignKeyFields(db, &selOwner{}, "Type")
	owner := &selOwner{}
	id.Related(ownerMB.Schema(), fks...).SetTo(owner)

	if owner.TypeID != 1 {
		t.Errorf("owner.TypeID = %d, want 1", owner.TypeID)
	}
	if owner.TypeLocaleCode != "pt-BR" {
		t.Errorf("owner.TypeLocaleCode = %q, want %q", owner.TypeLocaleCode, "pt-BR")
	}
}

// TestModelSelector_ManyReadsAssociationKey is the regression for the
// many-to-many form key. A many selector has no "<Field>ID" column, so its
// values are submitted under the association field key itself ("Types") and the
// setter reads exactly that key. A hardcoded "ID" suffix in the component put the
// values under "TypesID" (which the setter never reads), so a selection was never
// applied and the association was cleared on save. The submitted "Types" values
// must land in owner.Types.
func TestModelSelector_ManyReadsAssociationKey(t *testing.T) {
	db := newSelDB(t, &selManyType{}, &selManyOwner{})
	// the records chosen are read (fetchByID): they are there
	for _, id := range []uint{1, 2} {
		if err := db.Create(&selManyType{ID: id}).Error; err != nil {
			t.Fatal(err)
		}
	}
	b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&selManyOwner{})
	NewModelSelectorBuilder(mb, "Types").SetMany(true).
		SetForeignModel(b.Model(&selManyType{})).Build()

	ctx := &web.EventContext{R: postFormRequest(url.Values{"Types": {"1", "2"}})}

	owner := &selManyOwner{ID: 10}
	if vErr := mb.Editing().RunSetterFunc(&presets.FieldsSetterOptions{}, ctx, false, owner); vErr.HaveErrors() {
		t.Fatalf("setter: %s", vErr.Error())
	}

	if len(owner.Types) != 2 {
		t.Fatalf("owner.Types = %d entries, want 2 (values must be read under %q, not %q)",
			len(owner.Types), "Types", "TypesID")
	}
	got := map[uint]bool{}
	for _, ty := range owner.Types {
		got[ty.ID] = true
	}
	if !got[1] || !got[2] {
		t.Fatalf("owner.Types ids = %v, want {1,2}", got)
	}

	// The other half of the contract: the rendered editor must submit under the
	// same key the setter reads. web.VField binds v-model="form[\"<key>\"]"; a
	// many field must bind form["Types"], never form["TypesID"] — otherwise the
	// selection is submitted under a key the setter ignores.
	var buf strings.Builder
	comp := mb.Editing().ToComponent(&presets.ToComponentOptions{SkipPermVerify: true},
		&selManyOwner{ID: 10}, presets.FieldModeStack{presets.EDIT}, ctx)
	if err := h.Fprint(&buf, comp, ctx.Context()); err != nil {
		t.Fatalf("render edit form: %v", err)
	}
	html := buf.String()
	if !strings.Contains(html, `form["Types"]`) {
		t.Errorf("edit form does not bind form[%q]", "Types")
	}
	if strings.Contains(html, `form["TypesID"]`) {
		t.Errorf("edit form binds form[%q]; a many field has no such column and the setter never reads it", "TypesID")
	}
}

// TestModelSelector_OmitsAssociationOnSave proves the selector writes the FK from
// its column, not from a loaded (possibly stale) association: an owner carrying
// TypeID=2 but a Type struct pointing at id 1 must persist type 2.
func TestModelSelector_OmitsAssociationOnSave(t *testing.T) {
	db := newSelDB(t, &selSimpleType{}, &selSimpleOwner{})
	db.Create(&selSimpleType{ID: 1, Name: "one"})
	db.Create(&selSimpleType{ID: 2, Name: "two"})
	db.Create(&selSimpleOwner{ID: 10, TypeID: 1})

	b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&selSimpleOwner{})
	NewModelSelectorBuilder(mb, "Type").SetForeignModel(b.Model(&selSimpleType{})).Build()

	// The FK says type 2; the loaded association still points at type 1 (stale).
	owner := &selSimpleOwner{ID: 10, TypeID: 2, Type: &selSimpleType{ID: 1, Name: "one"}}
	if err := mb.Editing().Saver(owner, mb.MustRecordID(owner), selEventContext()); err != nil {
		t.Fatalf("save: %v", err)
	}

	var stored selSimpleOwner
	if err := db.First(&stored, 10).Error; err != nil {
		t.Fatal(err)
	}
	if stored.TypeID != 2 {
		t.Fatalf("stored TypeID = %d, want 2 (FK authoritative, stale association omitted)", stored.TypeID)
	}
}

// TestModelSelector_SingleReadsColumnKey is the regression for the belongs-to
// form key: the component submits the selection under "<Field>ID" (TypeID), and
// the setter must read it there — not only under the association key (Type) —,
// even when the editing lists the association alone (Only("Type"), no TypeID
// field to bind the column).
func TestModelSelector_SingleReadsColumnKey(t *testing.T) {
	db := newSelDB(t, &selSimpleType{}, &selSimpleOwner{})
	b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&selSimpleOwner{})
	NewModelSelectorBuilder(mb, "Type").SetForeignModel(b.Model(&selSimpleType{})).Build()
	mb.Editing().Only("Type")
	// the record chosen (the setter reads it again: one the user does not
	// reach is refused — TestModelSelector_RefusesUnreachable)
	db.Create(&selSimpleType{ID: 2})

	for _, key := range []string{"TypeID", "Type"} {
		ctx := &web.EventContext{R: postFormRequest(url.Values{key: {"2"}})}
		owner := &selSimpleOwner{ID: 10, TypeID: 1}
		if vErr := mb.Editing().RunSetterFunc(&presets.FieldsSetterOptions{}, ctx, false, owner); vErr.HaveErrors() {
			t.Fatalf("%s: setter: %s", key, vErr.Error())
		}
		if owner.TypeID != 2 {
			t.Errorf("submitted as %q: owner.TypeID = %d, want 2", key, owner.TypeID)
		}
	}
}

// selUUIDType and selUUIDOwner: a belongs-to optional, its key a pointer to
// a uuid (NULL when none).
type selUUIDType struct {
	ID   uuid.UUID `gorm:"primaryKey;type:uuid"`
	Name string
}

type selUUIDOwner struct {
	ID     uint `gorm:"primaryKey"`
	Type   *selUUIDType
	TypeID *uuid.UUID `gorm:"type:uuid"`
}

// None chosen — the key empty, or the zero key the component sends for none
// — is no record: the foreign key nil (NULL), never a pointer to the zero
// key, which a foreign key constraint refuses.
func TestModelSelector_NoneIsNil(t *testing.T) {
	db := newSelDB(t, &selUUIDType{}, &selUUIDOwner{})
	b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&selUUIDOwner{})
	NewModelSelectorBuilder(mb, "Type").SetForeignModel(b.Model(&selUUIDType{})).Build()
	mb.Editing().Only("Type")

	chosen := uuid.New()
	for _, sent := range []string{"", uuid.Nil.String()} {
		ctx := &web.EventContext{R: postFormRequest(url.Values{"TypeID": {sent}})}
		owner := &selUUIDOwner{ID: 10, TypeID: &chosen}
		if vErr := mb.Editing().RunSetterFunc(&presets.FieldsSetterOptions{}, ctx, false, owner); vErr.HaveErrors() {
			t.Fatalf("%q: setter: %s", sent, vErr.Error())
		}
		if owner.TypeID != nil {
			t.Errorf("none sent as %q: owner.TypeID = %v, want nil", sent, *owner.TypeID)
		}
	}
}

// selTree hangs from another of its own locale: a column of its key is one of
// the foreign key.
type selTree struct {
	ID         uint     `gorm:"primaryKey"`
	LocaleCode string   `gorm:"primaryKey;type:varchar(8)"`
	Parent     *selTree `gorm:"foreignKey:ParentID,LocaleCode;references:ID,LocaleCode"`
	ParentID   uint
}

func (selTree) PrimaryColumnValuesBySlug(slug string) map[string]string {
	return selType{}.PrimaryColumnValuesBySlug(slug)
}

// None chosen leaves the key of the record as it is.
func TestModelSelector_NoneKeepsTheKey(t *testing.T) {
	db := newSelDB(t, &selTree{})
	b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&selTree{})
	NewModelSelectorBuilder(mb, "Parent").Build()
	mb.Editing().Only("Parent")
	rec := &selTree{ID: 2, LocaleCode: "pt-BR", ParentID: 1}
	ctx := &web.EventContext{R: postFormRequest(url.Values{"ParentID": {""}})}
	if vErr := mb.Editing().RunSetterFunc(&presets.FieldsSetterOptions{}, ctx, false, rec); vErr.HaveErrors() {
		t.Fatal(vErr.Error())
	}
	if rec.ID != 2 || rec.LocaleCode != "pt-BR" || rec.ParentID != 0 {
		t.Errorf("none chosen: %+v", rec)
	}
}

// A key the user does not reach — none such, or forged — is refused under
// the field (the setter reads it again: RecordSelect.Chosen), the foreign key
// left as it was.
func TestModelSelector_RefusesUnreachable(t *testing.T) {
	db := newSelDB(t, &selSimpleType{}, &selSimpleOwner{})
	b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&selSimpleOwner{})
	NewModelSelectorBuilder(mb, "Type").SetForeignModel(b.Model(&selSimpleType{})).Build()
	mb.Editing().Only("Type")
	db.Create(&selSimpleType{ID: 2})

	ctx := &web.EventContext{R: postFormRequest(url.Values{"TypeID": {"99"}})}
	owner := &selSimpleOwner{ID: 10, TypeID: 1}
	vErr := mb.Editing().RunSetterFunc(&presets.FieldsSetterOptions{}, ctx, false, owner)
	if !vErr.HaveErrors() || !strings.Contains(vErr.Error(), Messages_en_US.SelectorNotReachable) {
		t.Fatalf("a key not reached: no error under the field (%v)", vErr.Error())
	}
	if owner.TypeID != 1 {
		t.Errorf("the foreign key changed: %d", owner.TypeID)
	}
}

// In a listing (not in a dialog), the record chosen is a link to its detail —
// its click its own (presets.RowClick ignores it), not the row's.
func TestModelSelector_ListingLink(t *testing.T) {
	db := newSelDB(t, &selSimpleType{}, &selSimpleOwner{})
	b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&selSimpleOwner{})
	tm := b.Model(&selSimpleType{})
	tm.Detailing("Name")
	sb := NewModelSelectorBuilder(mb, "Type").SetForeignModel(tm)
	sb.Build()
	db.Create(&selSimpleType{ID: 2, Name: "Two"})

	ctx := &web.EventContext{R: postFormRequest(url.Values{})}
	owner := &selSimpleOwner{ID: 10, TypeID: 2, Type: &selSimpleType{ID: 2, Name: "Two"}}
	field := mb.Listing().Field("Type").NewContextBuilder(mb.Info(), ctx, nil, owner).Build()
	field.Mode = presets.FieldModeStack{presets.LIST}
	out := h.MustString(sb.ReadonlyComponent(field, ctx), context.Background())
	for _, want := range []string{"<a", "data-listing-record-link", "rvq-record-link", tm.Info().DetailingHref("2"), "@click.prevent.stop"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s in %s", want, out)
		}
	}
	// the row's click: not of a link in its cell
	if js := presets.RowClick("open()"); !strings.Contains(js, "closest(") || !strings.Contains(js, "open()") ||
		!strings.Contains(presets.RowClickIgnore, "a,") {
		t.Errorf("RowClick: %s", js)
	}
}

// Several records of a cell of a listing: each a chip (a link to its
// detail), side by side; as their labels (SetListingLabels), their titles
// only, a comma between — no chip, no link.
func TestModelSelector_ListingLabels(t *testing.T) {
	db := newSelDB(t, &selManyType{}, &selManyOwner{})
	owner := &selManyOwner{ID: 10, Types: []*selManyType{{ID: 1, Name: "T1"}, {ID: 2, Name: "T2"}}}
	draw := func(labels bool) string {
		b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
		tm := b.Model(&selManyType{})
		tm.Detailing("ID")
		mb := b.Model(&selManyOwner{})
		sb := NewModelSelectorBuilder(mb, "Types").SetMany(true).SetForeignModel(tm).SetListingLabels(labels)
		sb.Build()
		ctx := &web.EventContext{R: postFormRequest(url.Values{})}
		field := mb.Listing().Field("Types").NewContextBuilder(mb.Info(), ctx, nil, owner).Build()
		field.Mode = presets.FieldModeStack{presets.LIST}
		return h.MustString(sb.ReadonlyComponent(field, ctx), context.Background())
	}
	if out := draw(false); strings.Count(out, "rvq-record-link") != 2 || !strings.Contains(out, "data-listing-record-links") {
		t.Errorf("chips: %s", out)
	}
	if out := draw(true); !strings.Contains(out, "Sel Many Type#1, Sel Many Type#2") || strings.Contains(out, "<a") || strings.Contains(out, "rvq-record-link") {
		t.Errorf("labels: %s", out)
	}
}

// selFreeOwner has a list of records that is no relation of gorm
// (`gorm:"-"`): the application loads and saves it.
type selFreeOwner struct {
	ID    uint `gorm:"primaryKey"`
	Name  string
	Types []*selManyType `gorm:"-"`
}

// TestModelSelector_ManyNotARelation: a selector of many on a field that is no
// relation of gorm does not preload it — the record is read and saved.
func TestModelSelector_ManyNotARelation(t *testing.T) {
	db := newSelDB(t, &selManyType{}, &selFreeOwner{})
	db.Create(&selManyType{ID: 1, Name: "one"})
	db.Create(&selFreeOwner{ID: 10, Name: "owner"})

	b := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&selFreeOwner{})
	NewModelSelectorBuilder(mb, "Types").SetMany(true).
		SetForeignModel(b.Model(&selManyType{})).Build()

	owner := &selFreeOwner{ID: 10}
	if err := mb.Editing().Fetcher(owner, mb.MustRecordID(owner), selEventContext()); err != nil || owner.Name != "owner" {
		t.Fatalf("fetch: %v %+v", err, owner)
	}
	owner.Name = "renamed"
	if err := mb.Editing().Saver(owner, mb.MustRecordID(owner), selEventContext()); err != nil {
		t.Fatalf("save: %v", err)
	}
	var stored selFreeOwner
	if db.First(&stored, 10); stored.Name != "renamed" {
		t.Fatalf("stored %q", stored.Name)
	}
}
