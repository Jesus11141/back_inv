package ports

import (
	"context"
)

// FileStorage defines the interface for storing generated invoice files
type FileStorage interface {
	Store(
		ctx context.Context,
		path string,
		documentBytes []byte,
	) (string, error)
}

// FileStorageResult contains information about the stored file
type FileStorageResult struct {
	URL      string
	FileName string
	Size     int64
}
