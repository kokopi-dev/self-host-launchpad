package helpers

import (
	"fmt"
	"os"
	"path/filepath"
)

type JSONCRUD[V any] interface {
	ReadJSONFile() ([]byte, error)
	WriteJSONFile([]byte) error
	AddJSONKeyValue(map[string]V, string, V)
	RemoveJSONKeyValue(map[string]V, string)
}

type JSONFile[V any] struct {
	path string
}

func NewJSONFile[V any](path string) *JSONFile[V] {
	return &JSONFile[V]{path: path}
}

func (f *JSONFile[V]) ReadJSONFile() ([]byte, error) {
	return os.ReadFile(f.path)
}

func (f *JSONFile[V]) WriteJSONFile(data []byte) error {
	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create JSON directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".json-*")
	if err != nil {
		return fmt.Errorf("create temporary JSON file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write temporary JSON file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temporary JSON file: %w", err)
	}
	if err := os.Rename(tmpPath, f.path); err != nil {
		return fmt.Errorf("replace JSON file: %w", err)
	}
	return nil
}

func (f *JSONFile[V]) AddJSONKeyValue(values map[string]V, key string, value V) {
	values[key] = value
}

func (f *JSONFile[V]) RemoveJSONKeyValue(values map[string]V, key string) {
	delete(values, key)
}
