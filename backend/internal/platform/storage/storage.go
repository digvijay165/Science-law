// Package storage keeps uploaded documents encrypted with AES-256-GCM, on local disk by default
// or in the database's stored_objects table after UseDatabase (hosted servers have temporary disks).
//
// Envelope encryption: every file gets its own random 256-bit data key. The data key is
// encrypted ("wrapped") with the MASTER_KEY from the environment and stored in the database;
// the stored file is only ciphertext. Deleting the database row destroys the wrapped key,
// so a leftover file can no longer be decrypted.
//
// Limitation (prototype): anyone holding both MASTER_KEY and the database can decrypt files.
// Part 1 describes a later upgrade to per-user password-derived keys.
package storage

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"gorm.io/gorm"
)

type Store struct {
	objectsDir    string
	quarantineDir string
	masterKey     []byte
	db            *gorm.DB // when set, ciphertext goes to stored_objects instead of objectsDir
}

var keyPattern = regexp.MustCompile(`^[a-f0-9]{48}$`)

// New prepares STORAGE_DIR/objects (encrypted, released files) and STORAGE_DIR/quarantine
// (files waiting for a malware scan). Both are created with owner-only permissions.
func New(dir string, masterKey []byte) (*Store, error) {
	if len(masterKey) != 32 {
		return nil, errors.New("master key must be 32 bytes")
	}
	s := &Store{objectsDir: filepath.Join(dir, "objects"), quarantineDir: filepath.Join(dir, "quarantine"), masterKey: masterKey}
	for _, d := range []string{s.objectsDir, s.quarantineDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// UseDatabase stores encrypted objects in the stored_objects table instead of on disk.
// Quarantine (uploads waiting for a scan) stays on local disk; those files are short-lived.
func (s *Store) UseDatabase(db *gorm.DB) { s.db = db }

// InDatabase reports whether objects are kept in the database.
func (s *Store) InDatabase() bool { return s.db != nil }

// NewKey returns a random, unguessable storage key (also the on-disk filename, no extension).
func NewKey() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// QuarantinePath returns where an incoming upload is written before scanning. The name is random
// and has no extension, so the file can never be executed or served by type sniffing.
func (s *Store) QuarantinePath(key string) (string, error) {
	if !keyPattern.MatchString(key) {
		return "", errors.New("invalid storage key")
	}
	return filepath.Join(s.quarantineDir, key), nil
}

func (s *Store) objectPath(key string) (string, error) {
	if !keyPattern.MatchString(key) { // blocks path traversal: only hex names are ever used
		return "", errors.New("invalid storage key")
	}
	return filepath.Join(s.objectsDir, key), nil
}

// SealAndStore encrypts plaintext with a fresh data key, writes it to objects/<key> and
// returns the wrapped data key to persist in the database.
func (s *Store) SealAndStore(key string, plaintext []byte) (wrappedKey []byte, err error) {
	path, err := s.objectPath(key)
	if err != nil {
		return nil, err
	}
	dataKey := make([]byte, 32)
	if _, err := rand.Read(dataKey); err != nil {
		return nil, err
	}
	ct, err := seal(dataKey, plaintext, []byte(key))
	if err != nil {
		return nil, err
	}
	wrappedKey, err = seal(s.masterKey, dataKey, []byte("wrap:"+key))
	if err != nil {
		return nil, err
	}
	if s.db != nil {
		if err := s.db.Exec(`INSERT INTO stored_objects(object_key, data, created_at) VALUES (?, ?, ?)`,
			key, ct, time.Now().UTC()).Error; err != nil {
			return nil, err
		}
		return wrappedKey, nil
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, ct, 0o600); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return nil, err
	}
	return wrappedKey, nil
}

// Open decrypts objects/<key>. GCM authentication also proves the file was not modified on disk.
func (s *Store) Open(key string, wrappedKey []byte) ([]byte, error) {
	path, err := s.objectPath(key)
	if err != nil {
		return nil, err
	}
	dataKey, err := open(s.masterKey, wrappedKey, []byte("wrap:"+key))
	if err != nil {
		return nil, fmt.Errorf("unwrap key: %w", err)
	}
	ct, err := s.read(key, path)
	if err != nil {
		return nil, err
	}
	return open(dataKey, ct, []byte(key))
}

func (s *Store) read(key, path string) ([]byte, error) {
	if s.db == nil {
		return os.ReadFile(path)
	}
	var rows []struct{ Data []byte }
	if err := s.db.Raw(`SELECT data FROM stored_objects WHERE object_key = ?`, key).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, os.ErrNotExist
	}
	return rows[0].Data, nil
}

// EncryptSmall / DecryptSmall protect short fields (e.g. OCR text) stored in the database.
func (s *Store) EncryptSmall(context string, plaintext []byte) ([]byte, error) {
	return seal(s.masterKey, plaintext, []byte("field:"+context))
}

func (s *Store) DecryptSmall(context string, ciphertext []byte) ([]byte, error) {
	return open(s.masterKey, ciphertext, []byte("field:"+context))
}

// Delete removes the encrypted object. Missing files are not an error (idempotent).
func (s *Store) Delete(key string) error {
	path, err := s.objectPath(key)
	if err != nil {
		return err
	}
	if s.db != nil {
		return s.db.Exec(`DELETE FROM stored_objects WHERE object_key = ?`, key).Error
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// RemoveQuarantined deletes a file from quarantine (after release or rejection).
func (s *Store) RemoveQuarantined(key string) {
	if p, err := s.QuarantinePath(key); err == nil {
		_ = os.Remove(p)
	}
}

// ObjectsDir is exposed for backups.
func (s *Store) ObjectsDir() string { return s.objectsDir }

func seal(key, plaintext, aad []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, aad), nil
}

func open(key, ciphertext, aad []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < gcm.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}
	nonce, ct := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ct, aad)
}
