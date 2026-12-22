package store

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"
)

const testDSNEnv = "GOLIB_TEST_DATABASE_URL"

func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv(testDSNEnv)
	if dsn == "" {
		t.Skip(testDSNEnv + " chưa đặt")
	}
	if dsn == os.Getenv("DATABASE_URL") {
		t.Fatal(testDSNEnv + " trùng DATABASE_URL: test sẽ xoá sạch dữ liệu")
	}
	return dsn
}

func openTestDB(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	db, err := OpenDB(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// testDB returns the database in GOLIB_TEST_DATABASE_URL, migrated and emptied
// of everything but members 1 and 2. It wipes that database, and tests in
// different packages would wipe each other's rows, hence go test -p 1.
func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db := openTestDB(t, testDSN(t))
	if err := Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, `TRUNCATE books, members, loans RESTART IDENTITY`)
	mustExec(t, db, `INSERT INTO members (name, email) VALUES ('Alice', 'alice@example.com'), ('Bob', 'bob@example.com')`)
	return db
}

// emptySchemaDB returns a connection to a new schema with no tables, dropped
// after the test.
func emptySchemaDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := testDSN(t)
	admin := openTestDB(t, dsn)
	schema := fmt.Sprintf("golib_test_%d", time.Now().UnixNano())
	mustExec(t, admin, "CREATE SCHEMA "+schema)
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return openTestDB(t, u.String())
}

func mustExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func countLoans(t *testing.T, s *PGStore) int {
	t.Helper()
	var n int
	if err := s.db.QueryRowContext(t.Context(), `SELECT count(*) FROM loans`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
