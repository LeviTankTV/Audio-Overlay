package local

import (
	"XORosho/internal/storage"
	"context"
	"io"
	"os"
	"path/filepath"
)

type LocalStorage struct {
	BaseDir string
}

func NewLocalStorage(baseDir string) storage.Storage {
	// Создаем директорию, если не существует
	os.MkdirAll(baseDir, 0755)
	return &LocalStorage{BaseDir: baseDir}
}

func (s *LocalStorage) Get(_ context.Context, fileID string) (io.ReadCloser, error) {
	path := filepath.Join(s.BaseDir, fileID)
	return os.Open(path)
}

func (s *LocalStorage) Put(_ context.Context, fileID string) (io.WriteCloser, error) {
	path := filepath.Join(s.BaseDir, fileID)
	// Создаем все родительские директории
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	return os.Create(path)
}

func (s *LocalStorage) Delete(_ context.Context, fileID string) error {
	path := filepath.Join(s.BaseDir, fileID)
	return os.Remove(path)
}
