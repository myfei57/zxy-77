package store

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type File struct {
	dir string
	mu  sync.Mutex
}

func NewFile(dir string) (*File, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &File{dir: dir}, nil
}

func (f *File) path(key string) string {
	return filepath.Join(f.dir, strings.ReplaceAll(key, "/", "_")+".bin")
}

func (f *File) Save(key string, value []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return os.WriteFile(f.path(key), CloneBytes(value), 0o644)
}

func (f *File) Load(key string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, err := os.ReadFile(f.path(key))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return data, nil
}

func (f *File) Delete(key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	err := os.Remove(f.path(key))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (f *File) Keys() ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	entries, err := os.ReadDir(f.dir)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".bin") {
			continue
		}
		keys = append(keys, strings.ReplaceAll(strings.TrimSuffix(entry.Name(), ".bin"), "_", "/"))
	}
	sort.Strings(keys)
	return keys, nil
}

func (f *File) Snapshot() (map[string][]byte, error) {
	keys, err := f.Keys()
	if err != nil {
		return nil, err
	}
	snapshot := make(map[string][]byte, len(keys))
	for _, key := range keys {
		value, err := f.Load(key)
		if err != nil {
			return nil, err
		}
		snapshot[key] = value
	}
	return snapshot, nil
}

func (f *File) Restore(snapshot map[string][]byte) error {
	for key, value := range snapshot {
		if err := f.Save(key, value); err != nil {
			return err
		}
	}
	return nil
}
