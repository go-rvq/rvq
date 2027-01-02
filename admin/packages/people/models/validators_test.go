package models

import (
	"errors"
	"testing"

	"github.com/gad-lang/gad"
	validators "github.com/go-rvq/rvq/admin/packages/validators/models"
	"github.com/go-rvq/rvq/admin/presets/fields/schemaform"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := SeedDocumentValidators(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestDocumentValidatorsSeeded(t *testing.T) {
	db := testDB(t)
	for _, name := range []string{CPFValidatorName, CNPJValidatorName} {
		if _, err := validators.Get(db, name); err != nil {
			t.Errorf("validator %q not seeded: %v", name, err)
		}
	}
	// idempotent re-seed
	if err := SeedDocumentValidators(db); err != nil {
		t.Fatalf("re-seed: %v", err)
	}
	var n int64
	db.Model(&validators.Validator{}).Count(&n)
	if n != 2 {
		t.Errorf("expected 2 validators after re-seed, got %d", n)
	}
}

func TestCPFViaEngine(t *testing.T) {
	db := testDB(t)
	if err := validators.Check(db, CPFValidatorName, "529.982.247-25", "pt-BR"); err != nil {
		t.Errorf("valid CPF: %v", err)
	}
	// invalid CPF returns the translated message
	if err := validators.Check(db, CPFValidatorName, "529.982.247-26", "en-US"); err == nil || err.Error() != "Invalid CPF." {
		t.Errorf("invalid CPF (en-US) = %v, want \"Invalid CPF.\"", err)
	}
	if err := validators.Check(db, CPFValidatorName, "111.111.111-11", "pt-BR"); err == nil || err.Error() != "CPF inválido." {
		t.Errorf("repeated CPF (pt-BR) = %v, want \"CPF inválido.\"", err)
	}
}

func TestCNPJViaEngine(t *testing.T) {
	db := testDB(t)
	if err := validators.Check(db, CNPJValidatorName, "11.222.333/0001-81", "pt-BR"); err != nil {
		t.Errorf("valid CNPJ: %v", err)
	}
	if err := validators.Check(db, CNPJValidatorName, "11.222.333/0001-80", "en-US"); err == nil || err.Error() != "Invalid CNPJ." {
		t.Errorf("invalid CNPJ = %v, want \"Invalid CNPJ.\"", err)
	}
}

// The alphanumeric CNPJ (since July 2026): the example of the Receita Federal,
// in lower case too.
func TestCNPJAlphanumeric(t *testing.T) {
	db := testDB(t)
	for _, d := range []string{"12.ABC.345/01DE-35", "12.abc.345/01de-35", "11.222.333/0001-81"} {
		if err := validators.Check(db, CNPJValidatorName, d, "pt-BR"); err != nil {
			t.Errorf("CNPJ %q should be valid: %v", d, err)
		}
	}
	for _, d := range []string{"12.ABC.345/01DE-36", "12.ABD.345/01DE-35", "00.000.000/0000-00"} {
		if err := validators.Check(db, CNPJValidatorName, d, "pt-BR"); err == nil || err.Error() != "CNPJ inválido." {
			t.Errorf("CNPJ %q = %v, want \"CNPJ inválido.\"", d, err)
		}
	}
}

// A document is accepted only as it is written by its mask: not without its
// punctuation, nor with anything else.
func TestDocumentsFormatRequired(t *testing.T) {
	db := testDB(t)
	for name, c := range map[string]struct {
		msg  string
		docs []string
	}{
		CPFValidatorName: {"Escreva o CPF no formato 000.000.000-00.",
			[]string{"52998224725", "x529.982.247-25", "529.982.247-2５", "529/982/247-25", " 529.982.247-25", "529.982.24725", ""}},
		CNPJValidatorName: {"Escreva o CNPJ no formato 00.000.000/0000-00.",
			[]string{"12ABC34501DE35", "11222333000181", "12.ABC.345/01DE-3A", "12.ABC.345/01DÉ-35", "12.ABC.345/01D-351", "11.222.333-0001/81", ""}},
	} {
		for _, d := range c.docs {
			if err := validators.Check(db, name, d, "pt-BR"); err == nil || err.Error() != c.msg {
				t.Errorf("%s %q = %v, want %q", name, d, err, c.msg)
			}
		}
	}
}

// A person's CPF and CNPJ are kept formatted, whatever they came as.
func TestPersonDocumentFormatted(t *testing.T) {
	for _, c := range []struct {
		t        DocumentType
		in, want string
	}{
		{DocumentCPF, "52998224725", "529.982.247-25"},
		{DocumentCPF, "529.982.247-25", "529.982.247-25"},
		{DocumentCPF, "123", "123"},
		{DocumentCPF, "x52998224725", "x52998224725"},
		{DocumentCNPJ, "11222333000181", "11.222.333/0001-81"},
		{DocumentCNPJ, "12abc34501de35", "12.ABC.345/01DE-35"},
		{DocumentOther, "52998224725", "52998224725"},
		{DocumentOther, "", ""},
	} {
		p := &Person{DocumentType: c.t, Document: c.in}
		if err := p.BeforeSave(nil); err != nil || p.Document != c.want {
			t.Errorf("%s %q: %q %v, want %q", c.t, c.in, p.Document, err, c.want)
		}
	}
}

// The validators of the documents are of the system: changed, never deleted,
// what the user changed kept as they are registered again.
func TestDocumentValidatorsOfSystem(t *testing.T) {
	db := testDB(t)
	v, err := validators.Get(db, CPFValidatorName)
	if err != nil || !v.System {
		t.Fatalf("not of the system: %v", err)
	}
	for _, del := range []func() error{
		func() error { return db.Delete(v).Error },
		func() error { return db.Delete(&validators.Validator{}, "name = ?", CPFValidatorName).Error },
		func() error { return db.Where("id = ?", v.ID).Delete(&validators.Validator{}).Error },
	} {
		if err := del(); !errors.Is(err, validators.ErrSystemDelete) {
			t.Errorf("deleted: %v", err)
		}
	}
	v.Value = "export validation(value) { return nil }"
	if err := db.Save(v).Error; err != nil {
		t.Fatal(err)
	}
	if err := SeedDocumentValidators(db); err != nil {
		t.Fatal(err)
	}
	if err := validators.Check(db, CPFValidatorName, "any", "pt-BR"); err != nil {
		t.Errorf("the override lost: %v", err)
	}
	// saved as it is registered: no override
	v.Value = v.InitialValue + "\n"
	if err := db.Save(v).Error; err != nil || v.Value != "" {
		t.Errorf("an override of what is registered: %v", err)
	}
	// another's is deleted
	outro := &validators.Validator{Name: "outro", Value: "export validation(value) { return nil }"}
	if err := db.Create(outro).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(outro).Error; err != nil {
		t.Errorf("one of a user not deleted: %v", err)
	}
}

// The module of a validator is the metadata of a field of a schemaform: its
// mask, its validation.
func TestDocumentValidatorsAsFieldMetadata(t *testing.T) {
	for _, v := range DocumentValidators() {
		good := map[string]string{CPFValidatorName: "529.982.247-25", CNPJValidatorName: "12.ABC.345/01DE-35"}[v.Name]
		mm := gad.NewModuleMap()
		mm.AddSourceModule("v", []byte(v.InitialValue))
		b := schemaform.New()
		bi := b.Builtins()
		res, err := gad.Compile(gad.NewSymbolTable(bi.NameSet),
			[]byte("const v = import(\"v\")\nclass Form { [label=\"Doc\", **v] doc str }\nreturn Form"),
			gad.CompileOptions{CompilerOptions: gad.CompilerOptions{ModuleMap: mm}})
		if err != nil {
			t.Fatalf("%s: %v", v.Name, err)
		}
		vm := gad.NewVM(bi.Build(), res.Bytecode)
		cls, err := vm.Run()
		if err != nil {
			t.Fatalf("%s: %v", v.Name, err)
		}
		s, err := b.Class(vm, cls.(*gad.Class))
		if err != nil {
			t.Fatalf("%s: %v", v.Name, err)
		}
		if f := s.Fields[0]; f.Mask == "" || len(f.Validations) != 1 || f.Meta.String("label") != "Doc" {
			t.Errorf("%s: mask %q, %d validations, label %q", v.Name, f.Mask, len(f.Validations), f.Meta.String("label"))
		}
		for value, issues := range map[string]int{good: 0, good[:len(good)-1] + "0": 1} {
			_, got := (&schemaform.Decoder{Schema: s, VM: vm}).Decode(map[string]any{"doc": value})
			if len(got) != issues || (issues > 0 && got[0].Message != v.Name) {
				t.Errorf("%s: %q: %v, want %d issues", v.Name, value, got, issues)
			}
		}
	}
}

func TestValidatorNameForDocumentType(t *testing.T) {
	if ValidatorNameForDocumentType(DocumentCPF) != CPFValidatorName ||
		ValidatorNameForDocumentType(DocumentCNPJ) != CNPJValidatorName ||
		ValidatorNameForDocumentType(DocumentOther) != "" {
		t.Errorf("document type → validator name mapping wrong")
	}
}
