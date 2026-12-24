// Package dbtest is the database of a test: PostgreSQL — the database of the
// applications — in a schema of the test's own, dropped after it, or SQLite
// in memory (see developer.md, "Tests against PostgreSQL").
//
// RVQ_TEST_DB holds the params of a PostgreSQL to test against (a DSN of
// key=value: "user=… password=… dbname=… host=… port=… sslmode=disable").
// Each test that asks for it gets a schema of its own (dbtest_<random>),
// made when it starts and dropped with all it holds when it ends: tests run
// in parallel, in packages run at once, never see one another's rows, and
// nothing is left in the database.
//
//	db := dbtest.Postgres(t) // PostgreSQL, or the test skipped
//	db := dbtest.Open(t)     // PostgreSQL when RVQ_TEST_DB is set, else SQLite
//
// Postgres is for what SQLite cannot tell (its types, its constraints, its
// SQL); Open, for a package whose code is the same in both — run in SQLite
// by default, in PostgreSQL by the gate when RVQ_TEST_DB is set (make check
// RVQ_TEST_DB=…).
package dbtest

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Env is the variable of the params of the PostgreSQL of the tests.
const Env = "RVQ_TEST_DB"

// Params are the params of the PostgreSQL of the tests ("" none).
func Params() string { return strings.TrimSpace(os.Getenv(Env)) }

func config() *gorm.Config { return &gorm.Config{Logger: logger.Discard} }

// Postgres is a database of PostgreSQL in a schema of the test t's own
// (dropped when it ends); of no RVQ_TEST_DB, t skipped.
func Postgres(t testing.TB) *gorm.DB {
	t.Helper()
	params := Params()
	if params == "" {
		t.Skip(Env + ": the PostgreSQL of the tests")
	}
	var b [6]byte
	_, _ = rand.Read(b[:])
	schema := "dbtest_" + hex.EncodeToString(b[:])
	admin, err := gorm.Open(postgres.Open(params), config())
	if err != nil {
		t.Fatalf("dbtest: %s: %v", Env, err)
	}
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatalf("dbtest: a schema: %v", err)
	}
	db, err := gorm.Open(postgres.Open(params+" search_path="+schema), config())
	if err != nil {
		admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		t.Fatalf("dbtest: %v", err)
	}
	t.Cleanup(func() {
		if sql, err := db.DB(); err == nil {
			_ = sql.Close()
		}
		admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		if sql, err := admin.DB(); err == nil {
			_ = sql.Close()
		}
	})
	return db
}

// SQLite is a database of SQLite in memory of the test t's own (by its name:
// shared by its connections, apart from the other tests').
func SQLite(t testing.TB) *gorm.DB {
	t.Helper()
	name := strings.NewReplacer("/", "_", " ", "_").Replace(t.Name())
	db, err := gorm.Open(sqlite.Open("file:"+name+"?mode=memory&cache=shared"), config())
	if err != nil {
		t.Fatalf("dbtest: %v", err)
	}
	t.Cleanup(func() {
		if sql, err := db.DB(); err == nil {
			_ = sql.Close()
		}
	})
	return db
}

// Open is Postgres when RVQ_TEST_DB is set, else SQLite.
func Open(t testing.TB) *gorm.DB {
	t.Helper()
	if Params() != "" {
		return Postgres(t)
	}
	return SQLite(t)
}

// IsPostgres says db is of PostgreSQL.
func IsPostgres(db *gorm.DB) bool { return db.Dialector.Name() == "postgres" }
