package dbtest

import (
	"testing"
)

type row struct {
	ID   int `gorm:"primaryKey"`
	Name string
}

// A database of a test: its tables its own (two tests never see each
// other's rows); of PostgreSQL, its schema dropped when it ends.
func TestOpen(t *testing.T) {
	var schema string
	t.Run("one", func(t *testing.T) {
		db := Open(t)
		if err := db.AutoMigrate(&row{}); err != nil {
			t.Fatal(err)
		}
		db.Create(&row{ID: 1, Name: "a"})
		if IsPostgres(db) {
			db.Raw("SELECT current_schema()").Scan(&schema)
		}
	})
	t.Run("two", func(t *testing.T) {
		db := Open(t)
		if err := db.AutoMigrate(&row{}); err != nil {
			t.Fatal(err)
		}
		var n int64
		db.Model(&row{}).Count(&n)
		if n != 0 {
			t.Errorf("another test's rows: %d", n)
		}
	})
	if schema != "" {
		db := Postgres(t)
		var n int64
		db.Raw("SELECT count(*) FROM information_schema.schemata WHERE schema_name = ?", schema).Scan(&n)
		if n != 0 {
			t.Errorf("the schema %s left", schema)
		}
	}
}

// Postgres, of no RVQ_TEST_DB: the test skipped.
func TestPostgresSkips(t *testing.T) {
	if Params() != "" {
		t.Skip("RVQ_TEST_DB set")
	}
	skipped := false
	t.Run("pg", func(t *testing.T) {
		defer func() { skipped = t.Skipped() }()
		Postgres(t)
	})
	if !skipped {
		t.Error("not skipped")
	}
}
