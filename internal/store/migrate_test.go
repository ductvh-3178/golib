package store

import (
	"database/sql"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

func versions(t *testing.T, db *sql.DB) []int {
	t.Helper()
	rows, err := db.QueryContext(t.Context(), `SELECT version FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var all []int
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		all = append(all, v)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return all
}

func TestMigrateTwice(t *testing.T) {
	db := emptySchemaDB(t)
	for run := 1; run <= 2; run++ {
		if err := Migrate(t.Context(), db); err != nil {
			t.Fatalf("run %d: %v", run, err)
		}
		if got := versions(t, db); !slices.Equal(got, []int{1, 2}) {
			t.Errorf("run %d: versions = %v, want [1 2]", run, got)
		}
	}
}

func TestMigrateConcurrently(t *testing.T) {
	db := emptySchemaDB(t)
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			if err := Migrate(t.Context(), db); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if got := versions(t, db); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("versions = %v, want [1 2]", got)
	}
}

func TestMigrateFailureAppliesNothing(t *testing.T) {
	db := emptySchemaDB(t)
	good := &fstest.MapFile{Data: []byte("CREATE TABLE a (id integer); CREATE TABLE b (id integer);")}
	for name, bad := range map[string]string{"003_bad.sql": "CREATE TABLE a (id integer)", "x_bad.sql": "SELECT 1"} {
		err := migrate(t.Context(), db, fstest.MapFS{"001_good.sql": good, name: {Data: []byte(bad)}})
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("err = %v, want it to name %s", err, name)
		}
	}
	if err := migrate(t.Context(), db, fstest.MapFS{"001_good.sql": good}); err != nil {
		t.Fatalf("after the failures: %v, want a clean start", err)
	}
	if err := migrate(t.Context(), db, fstest.MapFS{"001_good.sql": good, "002_more.sql": {Data: []byte("DROP TABLE b")}}); err != nil {
		t.Fatalf("adding a migration later: %v", err)
	}
	if got := versions(t, db); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("versions = %v, want [1 2]", got)
	}
}
