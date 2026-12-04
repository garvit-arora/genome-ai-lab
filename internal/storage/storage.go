// Package storage implements a local content-addressed artifact store. Bytes
// are immutable once written; paths are derived only from verified SHA-256 keys.
package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var ErrTooLarge = errors.New("artifact exceeds size limit")
var shaRe = regexp.MustCompile(`^[0-9a-f]{64}$`)

type Store struct {
	Root     string
	MaxBytes int64
}

func New(root string, maxBytes int64) (*Store, error) {
	if maxBytes <= 0 {
		maxBytes = 32 << 20
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &Store{Root: root, MaxBytes: maxBytes}, nil
}

type PutResult struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size_bytes"`
	Key    string `json:"storage_key"`
}

// Put streams r into the store, enforcing MaxBytes, and returns the hash.
func (s *Store) Put(r io.Reader) (PutResult, error) {
	tmp, err := os.CreateTemp(s.Root, "ingest-*")
	if err != nil {
		return PutResult{}, err
	}
	tmpName := tmp.Name()
	defer func() {
		tmp.Close()
		_ = os.Remove(tmpName)
	}()
	h := sha256.New()
	limited := io.LimitReader(r, s.MaxBytes+1)
	n, err := io.Copy(io.MultiWriter(tmp, h), limited)
	if err != nil {
		return PutResult{}, err
	}
	if n > s.MaxBytes {
		return PutResult{}, fmt.Errorf("%w: > %d bytes", ErrTooLarge, s.MaxBytes)
	}
	if err := tmp.Sync(); err != nil {
		return PutResult{}, err
	}
	if err := tmp.Close(); err != nil {
		return PutResult{}, err
	}
	sum := hex.EncodeToString(h.Sum(nil))
	key := sum[:2] + "/" + sum
	dest := filepath.Join(s.Root, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return PutResult{}, err
	}
	if _, err := os.Stat(dest); err == nil {
		return PutResult{SHA256: sum, Size: n, Key: key}, nil
	}
	if err := os.Rename(tmpName, dest); err != nil {
		return PutResult{}, err
	}
	return PutResult{SHA256: sum, Size: n, Key: key}, nil
}

// PutBytes is a convenience wrapper.
func (s *Store) PutBytes(b []byte) (PutResult, error) {
	return s.Put(&byteReader{b: b})
}

type byteReader struct {
	b []byte
	i int
}

func (r *byteReader) Read(p []byte) (int, error) {
	if r.i >= len(r.b) {
		return 0, io.EOF
	}
	n := copy(p, r.b[r.i:])
	r.i += n
	return n, nil
}

// Get opens a stored artifact, refusing arbitrary keys.
func (s *Store) Get(key string) (io.ReadCloser, int64, error) {
	if !validKey(key) {
		return nil, 0, fmt.Errorf("invalid artifact key")
	}
	f, err := os.Open(filepath.Join(s.Root, filepath.FromSlash(key)))
	if err != nil {
		return nil, 0, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	return f, st.Size(), nil
}

// Verify checks an existing artifact's hash and size.
func (s *Store) Verify(key, expectedSHA string, expectedSize int64) error {
	if !shaRe.MatchString(expectedSHA) {
		return fmt.Errorf("invalid expected hash")
	}
	rc, size, err := s.Get(key)
	if err != nil {
		return err
	}
	defer rc.Close()
	if size != expectedSize {
		return fmt.Errorf("size mismatch: %d != %d", size, expectedSize)
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(rc, s.MaxBytes+1)); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != expectedSHA {
		return fmt.Errorf("hash mismatch")
	}
	return nil
}

func validKey(key string) bool {
	clean := path.Clean(key)
	if clean != key || strings.Contains(key, "\\") || len(clean) != 67 {
		return false
	}
	return regexp.MustCompile(`^[0-9a-f]{2}/[0-9a-f]{64}$`).MatchString(key)
}
