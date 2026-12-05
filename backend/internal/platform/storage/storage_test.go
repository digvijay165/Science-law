package storage

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
)

func newStore(t *testing.T) *Store {
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	s, err := New(t.TempDir(), key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSealOpenRoundTrip(t *testing.T) {
	s := newStore(t)
	k := NewKey()
	plain := []byte("affidavit contents – शपथ पत्र")
	wk, err := s.SealAndStore(k, plain)
	if err != nil {
		t.Fatal(err)
	}
	onDisk, _ := os.ReadFile(filepath.Join(s.ObjectsDir(), k))
	if len(onDisk) == 0 {
		// objects may be sharded; find the file
		_ = filepath.Walk(s.ObjectsDir(), func(p string, fi os.FileInfo, _ error) error {
			if fi != nil && !fi.IsDir() {
				onDisk, _ = os.ReadFile(p)
			}
			return nil
		})
	}
	if bytes.Contains(onDisk, plain) {
		t.Fatal("plaintext found on disk")
	}
	got, err := s.Open(k, wk)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("round trip failed: %v", err)
	}
}

func TestTamperDetected(t *testing.T) {
	s := newStore(t)
	k := NewKey()
	wk, _ := s.SealAndStore(k, []byte("hello world"))
	var path string
	_ = filepath.Walk(s.ObjectsDir(), func(p string, fi os.FileInfo, _ error) error {
		if fi != nil && !fi.IsDir() {
			path = p
		}
		return nil
	})
	b, _ := os.ReadFile(path)
	b[len(b)-1] ^= 0xff
	_ = os.WriteFile(path, b, 0o600)
	if _, err := s.Open(k, wk); err == nil {
		t.Fatal("tampered ciphertext decrypted")
	}
}

func TestKeysRejectTraversal(t *testing.T) {
	s := newStore(t)
	if _, err := s.QuarantinePath("../../etc/passwd"); err == nil {
		t.Fatal("path traversal key accepted")
	}
	if _, err := s.Open("..\\x", nil); err == nil {
		t.Fatal("path traversal key accepted by Open")
	}
}

func TestEncryptSmallBindsContext(t *testing.T) {
	s := newStore(t)
	ct, err := s.EncryptSmall("doc:1", []byte("ocr text"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DecryptSmall("doc:2", ct); err == nil {
		t.Fatal("ciphertext moved to another record decrypted")
	}
	pt, err := s.DecryptSmall("doc:1", ct)
	if err != nil || string(pt) != "ocr text" {
		t.Fatal("small round trip failed")
	}
}
