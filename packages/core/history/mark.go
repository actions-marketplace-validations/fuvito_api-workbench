package history

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

const markKeySize = 32

// Marker makes marks that say whether files changed between two runs. A mark is keyed, because a
// scenario may hold a password, which a plain hash would let someone guess from a copy of the
// database. The key does not protect against someone who can read the folder it is in.
type Marker struct{ key []byte }

// OpenMarker reads the key at path, making a random one the first time.
func OpenMarker(path string) (*Marker, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	switch {
	case err == nil:
		key := make([]byte, markKeySize)
		_, err = rand.Read(key)
		if err == nil {
			_, err = f.Write(key)
		}
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			os.Remove(path)
			return nil, fmt.Errorf("writing mark key: %w", err)
		}
		return &Marker{key: key}, nil
	case !errors.Is(err, fs.ErrExist):
		return nil, fmt.Errorf("creating mark key: %w", err)
	}
	key, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading mark key: %w", err)
	}
	if len(key) != markKeySize {
		return nil, fmt.Errorf("the mark key %s is damaged; delete it to make a new one", path)
	}
	return &Marker{key: key}, nil
}

// Mark returns one mark for the parts together, or "" without a marker or parts.
func (m *Marker) Mark(parts ...[]byte) string {
	if m == nil || len(parts) == 0 {
		return ""
	}
	h := hmac.New(sha256.New, m.key)
	var size [8]byte
	for _, p := range parts {
		binary.BigEndian.PutUint64(size[:], uint64(len(p)))
		h.Write(size[:])
		h.Write(p)
	}
	return hex.EncodeToString(h.Sum(nil))
}
