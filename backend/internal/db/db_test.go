package db

import (
	"io/fs"
	"os"
	"strings"
	"testing"
)

func TestIsPostgresURL(t *testing.T) {
	for in, want := range map[string]bool{
		"postgres://u:p@host/db":    true,
		"postgresql://u:p@host/db":  true,
		"./data/legalease.db":       false,
		"file:memdb?mode=memory":    false,
		"C:/data/postgres/legal.db": false,
	} {
		if got := IsPostgresURL(in); got != want {
			t.Errorf("IsPostgresURL(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestOpenRejectsOtherURLs(t *testing.T) {
	_, err := Open("https://console.neon.tech/app/projects/x?secret=1")
	if err == nil || !strings.Contains(err.Error(), "postgresql://") || strings.Contains(err.Error(), "secret") {
		t.Fatalf("want a clear error that does not echo the value, got %v", err)
	}
}

func TestForPostgres(t *testing.T) {
	got := ForPostgres("a DATETIME NOT NULL, b DATETIME, c BLOB NOT NULL, updated_datetime_note TEXT, blobby TEXT")
	want := "a TIMESTAMPTZ NOT NULL, b TIMESTAMPTZ, c BYTEA NOT NULL, updated_datetime_note TEXT, blobby TEXT"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// Every migration must be free of SQLite-only syntax once translated, so the same files work on both.
func TestMigrationsPortable(t *testing.T) {
	files, _ := fs.Glob(migrationsFS, "migrations/*.sql")
	if len(files) == 0 {
		t.Fatal("no migrations embedded")
	}
	banned := []string{"DATETIME", "BLOB", "AUTOINCREMENT", "PRAGMA", "datetime(", "WITHOUT ROWID", "INSERT OR"}
	for _, f := range files {
		body, _ := migrationsFS.ReadFile(f)
		pg := ForPostgres(string(body))
		for _, b := range banned {
			if strings.Contains(pg, b) {
				t.Errorf("%s: still contains %q after translation", f, b)
			}
		}
	}
}

// TestPostgresMigrate runs every migration on a real PostgreSQL database, twice (the second run
// must be a no-op). Skipped unless TEST_DATABASE_URL points at a throwaway database.
func TestPostgresMigrate(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	gdb, err := Open(url)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := Migrate(gdb); err != nil {
			t.Fatalf("run %d: %v", i+1, err)
		}
	}
	var n int64
	if err := gdb.Raw(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n).Error; err != nil || n < 3 {
		t.Fatalf("schema_migrations rows = %d, err = %v", n, err)
	}
}
