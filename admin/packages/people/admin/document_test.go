package admin

import (
	"testing"

	"github.com/go-rvq/rvq/admin/packages/people/models"
	"github.com/go-rvq/rvq/admin/presets"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// A field that takes a CPF or a CNPJ: what is wrong is said of the one the
// value looks like.
func TestCPFOrCNPJValidator(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = models.SeedDocumentValidators(db); err != nil {
		t.Fatal(err)
	}
	const cpf, cnpj = "Escreva o CPF no formato 000.000.000-00.", "Escreva o CNPJ no formato 00.000.000/0000-00."
	check := CPFOrCNPJValidator(db)
	for doc, want := range map[string]string{
		"":                   "",
		"529.982.247-25":     "",
		"11.222.333/0001-81": "",
		"12.ABC.345/01DE-35": "",
		"529.982.247-26":     "CPF inválido.",
		"11.222.333/0001-80": "CNPJ inválido.",
		"52998224725":        cpf,
		"11222333000181":     cnpj,
		"12ABC34501DE35":     cnpj,
		"123":                cpf,
	} {
		p := &models.Person{Document: doc}
		errs := check(&presets.FieldContext{Name: "Document", Obj: p})
		got := ""
		if l := errs.GetFieldErrors("Document"); len(l) > 0 {
			got = l[0]
		}
		if got != want {
			t.Errorf("%q: %q, want %q", doc, got, want)
		}
	}
}
