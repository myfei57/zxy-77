package store

import "errors"

var ErrNotFound = errors.New("store: key not found")

type Store interface {
	Save(key string, value []byte) error
	Load(key string) ([]byte, error)
	Delete(key string) error
	Keys() ([]string, error)
	Snapshot() (map[string][]byte, error)
	Restore(snapshot map[string][]byte) error
}

func CloneBytes(value []byte) []byte {
	if value == nil {
		return nil
	}
	out := make([]byte, len(value))
	copy(out, value)
	return out
}
