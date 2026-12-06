package storage_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"legalease/backend/internal/db"
	"legalease/backend/internal/platform/storage"
)

// With UseDatabase, ciphertext goes to stored_objects and nothing is written to the objects folder.
func TestDatabaseBackedObjects(t *testing.T) {
	dir := t.TempDir()
	gdb, err := db.Open(filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := gdb.DB()
	t.Cleanup(func() { sqlDB.Close() }) // Windows cannot delete an open database file
	if err := db.Migrate(gdb); err != nil {
		t.Fatal(err)
	}
	s, err := storage.New(filepath.Join(dir, "storage"), bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	s.UseDatabase(gdb)

	key := storage.NewKey()
	plain := []byte("synthetic test document 123")
	wrapped, err := s.SealAndStore(key, plain)
	if err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(s.ObjectsDir()); len(entries) != 0 {
		t.Fatalf("expected no files on disk, found %d", len(entries))
	}
	var stored []byte
	gdb.Raw(`SELECT data FROM stored_objects WHERE object_key = ?`, key).Row().Scan(&stored)
	if len(stored) == 0 || bytes.Contains(stored, plain) {
		t.Fatal("database must hold ciphertext only")
	}
	got, err := s.Open(key, wrapped)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("round trip failed: %v", err)
	}

	// Tampering with the stored ciphertext must be detected.
	stored[len(stored)-1] ^= 1
	gdb.Exec(`UPDATE stored_objects SET data = ? WHERE object_key = ?`, stored, key)
	if _, err := s.Open(key, wrapped); err == nil {
		t.Fatal("tampered object was accepted")
	}

	if err := s.Delete(key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(key, wrapped); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("after delete: got %v, want not-exist", err)
	}
	if err := s.Delete(key); err != nil {
		t.Fatalf("second delete must be a no-op: %v", err)
	}
}
