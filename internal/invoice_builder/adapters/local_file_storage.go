package adapters

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"electrodocs/internal/invoice_builder/app/ports"
)

type LocalFileStorage struct {
	basePath string
}

func NewLocalFileStorage(basePath string) ports.FileStorage {
	return &LocalFileStorage{
		basePath: basePath,
	}
}

func (s *LocalFileStorage) Store(ctx context.Context, fileName string, content []byte) (string, error) {
	// Ensure directory exists
	if err := os.MkdirAll(s.basePath, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Generate unique filename with timestamp
	timestamp := time.Now().Format("20060102-150405")
	uniqueFilename := fmt.Sprintf("%s-%s", timestamp, fileName)
	fullPath := filepath.Join(s.basePath, uniqueFilename)

	// Write file
	if err := os.WriteFile(fullPath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return fullPath, nil
}

func (s *LocalFileStorage) GetURL(containerName, filename string) string {
	return filepath.Join(s.basePath, filename)
}
