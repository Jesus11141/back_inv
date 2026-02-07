package adapters

import (
	"bytes"
	"context"
	"electrodocs/internal/invoice_builder/app/model"
	"electrodocs/internal/shared/storage"
	"fmt"
	"os"
	"path/filepath"
)

type AzureBlobStorage struct {
	azureClient *storage.AzureBlobClient
	server      model.ServerCredentials
}

func NewAzureBlobStorage(server model.ServerCredentials) (*AzureBlobStorage, error) {
	azureClient, err := storage.NewAzureBlobClient(server)
	if err != nil {
		return nil, fmt.Errorf("failed to create Azure client: %w", err)
	}

	return &AzureBlobStorage{
		azureClient: azureClient,
		server:      server,
	}, nil
}

func NewAzureBlobStorageFromEnv() (*AzureBlobStorage, error) {
	azureClient, err := storage.NewAzureBlobClientFromEnv()
	if err != nil {
		return nil, fmt.Errorf("failed to create Azure client: %w", err)
	}

	return &AzureBlobStorage{
		azureClient: azureClient,
	}, nil
}

func (a *AzureBlobStorage) Store(
	ctx context.Context,
	path string,
	documentBytes []byte,
) (string, error) {
	normalizedPath := filepath.ToSlash(path)
	containerName := os.Getenv("AZURE_STORAGE_CONTAINER")
	if containerName == "" {
		containerName = "myfacturas1"
	}

	fmt.Printf("[INVOICE] Storing document: %s (size: %d bytes)\n", normalizedPath, len(documentBytes))
	fmt.Printf("[INVOICE] Container: %s\n", containerName)
	fmt.Printf("[INVOICE] Azure endpoint: %s\n", a.azureClient.Client.URL())

	if err := a.ensureContainerExists(ctx, containerName); err != nil {
		fmt.Printf("[INVOICE] ERROR: Container check failed: %v\n", err)
		return "", fmt.Errorf("failed to ensure container exists: %w", err)
	}

	fmt.Println("[INVOICE] Container exists, uploading...")

	reader := bytes.NewReader(documentBytes)
	_, err := a.azureClient.Client.UploadStream(
		ctx,
		containerName,
		normalizedPath,
		reader,
		nil,
	)

	if err != nil {
		fmt.Printf("[INVOICE] ERROR: Upload failed: %v\n", err)
		return "", fmt.Errorf("failed to upload document: %w", err)
	}

	fmt.Printf("[INVOICE] SUCCESS: Document uploaded to %s/%s\n", containerName, normalizedPath)
	return normalizedPath, nil
}

func (a *AzureBlobStorage) ensureContainerExists(ctx context.Context, containerName string) error {
	containerClient := a.azureClient.Client.ServiceClient().NewContainerClient(containerName)

	_, err := containerClient.GetProperties(ctx, nil)
	if err != nil {
		return fmt.Errorf("container '%s' does not exist: %w", containerName, err)
	}

	return nil
}
