package adapters

import (
	"context"
	"electrodocs/internal/shared/storage"
	"electrodocs/internal/client_notification/app/model"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
)

type BlobStorageApprovedDocumentsRepository struct {
	azureClient   *storage.AzureBlobClient
	containerName string
}

func NewBlobStorageApprovedDocumentsRepository(server model.ServerCredentials) (*BlobStorageApprovedDocumentsRepository, error) {
	client, err := storage.NewAzureBlobClient(server)
	if err != nil {
		return nil, err
	}

	containerName := os.Getenv("AZURE_STORAGE_CONTAINER")
	if containerName == "" {
		containerName = "myfacturas1"
	}

	return &BlobStorageApprovedDocumentsRepository{
		azureClient:   client,
		containerName: containerName,
	}, nil
}

func NewBlobStorageApprovedDocumentsRepositoryFromEnv() (*BlobStorageApprovedDocumentsRepository, error) {
	client, err := storage.NewAzureBlobClientFromEnv()
	if err != nil {
		return nil, err
	}

	containerName := os.Getenv("AZURE_STORAGE_CONTAINER")
	if containerName == "" {
		containerName = "myfacturas1"
	}

	return &BlobStorageApprovedDocumentsRepository{
		azureClient:   client,
		containerName: containerName,
	}, nil
}

func (r *BlobStorageApprovedDocumentsRepository) Get(
	ctx context.Context,
	document model.FileLocation,
) ([]byte, error) {
	blobName := document.Path()
	
	if os.Getenv("USE_LOCAL_STORAGE") == "true" {
		basePath := os.Getenv("LOCAL_STORAGE_PATH")
		if basePath == "" {
			basePath = "./storage"
		}
		fullPath := filepath.Join(basePath, blobName)
		fmt.Printf("Fetching from local storage: %s\n", fullPath)
		return os.ReadFile(fullPath)
	}

	fmt.Println("Attempting to fetch from container:", r.containerName, "blob:", blobName)

	// Print connection string details (without sensitive info)
	fmt.Println("Using client with endpoint:", r.azureClient.Client.URL())

	// Download the blob
	downloadResponse, downloadErr := r.azureClient.Client.DownloadStream(ctx, r.containerName, blobName, nil)
	if downloadErr != nil {
		// Print detailed error information
		fmt.Printf("ERROR TYPE: %T\n", downloadErr)
		fmt.Printf("ERROR MESSAGE: %v\n", downloadErr)

		var respErr *azcore.ResponseError
		if errors.As(downloadErr, &respErr) {
			// Print more details about the response error
			fmt.Printf("STATUS CODE: %d\n", respErr.StatusCode)
			fmt.Printf("ERROR CODE: %s\n", respErr.ErrorCode)
			fmt.Printf("SERVICE ERROR: %s\n", respErr.RawResponse.Status)

			// Check for specific HTTP status codes
			switch respErr.StatusCode {
			case 404:
				return nil, fmt.Errorf("blob not found: %s", blobName)
			case 400:
				return nil, fmt.Errorf("container not found or invalid request: %s", r.containerName)
			}
		}

		return nil, fmt.Errorf("failed to download blob: %w", downloadErr)
	}

	// Read the blob data
	data, err := io.ReadAll(downloadResponse.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read blob data: %w", err)
	}
	defer downloadResponse.Body.Close()

	fmt.Printf("Successfully downloaded %d bytes from %s/%s\n", len(data), r.containerName, blobName)
	return data, nil
}

func (r *BlobStorageApprovedDocumentsRepository) Store(ctx context.Context, filePath string, content []byte) error {
	if os.Getenv("USE_LOCAL_STORAGE") == "true" {
		basePath := os.Getenv("LOCAL_STORAGE_PATH")
		if basePath == "" {
			basePath = "./storage"
		}
		fullPath := filepath.Join(basePath, filePath)
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
		if err := os.WriteFile(fullPath, content, 0644); err != nil {
			return fmt.Errorf("failed to write file: %w", err)
		}
		fmt.Printf("Saved file locally: %s\n", fullPath)
		return nil
	}

	fmt.Printf("Uploading to container: %s, blob: %s (%d bytes)\n", r.containerName, filePath, len(content))
	
	// Upload the blob
	_, err := r.azureClient.Client.UploadBuffer(ctx, r.containerName, filePath, content, nil)
	if err != nil {
		return fmt.Errorf("failed to upload blob: %w", err)
	}
	
	fmt.Printf("Successfully uploaded %d bytes to %s/%s\n", len(content), r.containerName, filePath)
	return nil
}
