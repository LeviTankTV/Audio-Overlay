package storage

import (
    "context"
    "io"
)

// Storage общий интерфейс для работы с файлами
type Storage interface {
    Get(ctx context.Context, fileID string) (io.ReadCloser, error)
    Put(ctx context.Context, fileID string) (io.WriteCloser, error)
    Delete(ctx context.Context, fileID string) error
}