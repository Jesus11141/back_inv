package documents

import (
	"context"
	"electrodocs/internal/shared/storage"
	"electrodocs/internal/signing/app/model"
	"electrodocs/internal/signing/app/ports"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
)

type BlobStorageDocumentsRepository struct {
	azureClient *storage.AzureBlobClient
}

func NewBlobStorageDocumentsRepository(server model.ServerCredentials) (ports.DocumentsRepository, error) {
	client, err := storage.NewAzureBlobClient(server)
	if err != nil {
		return nil, err
	}

	return &BlobStorageDocumentsRepository{
		azureClient: client,
	}, nil
}

func NewBlobStorageDocumentsRepositoryFromEnv() (ports.DocumentsRepository, error) {
	client, err := storage.NewAzureBlobClientFromEnv()
	if err != nil {
		return nil, err
	}

	return &BlobStorageDocumentsRepository{
		azureClient: client,
	}, nil
}

func (r *BlobStorageDocumentsRepository) Get(
	ctx context.Context,
	document model.FileLocation,
) ([]byte, error) {
	path := document.Path()
	
	if os.Getenv("USE_LOCAL_STORAGE") == "true" {
		basePath := os.Getenv("LOCAL_STORAGE_PATH")
		if basePath == "" {
			basePath = "./storage"
		}
		fullPath := filepath.Join(basePath, path)
		fmt.Printf("Fetching from local storage: %s\n", fullPath)
		return os.ReadFile(fullPath)
	}

	containerName := os.Getenv("AZURE_STORAGE_CONTAINER")
	if containerName == "" {
		containerName = "myfacturas1"
	}
	blobName := path
	
	fmt.Println("Attempting to fetch from container:", containerName, "blob:", blobName)

	// Print connection string details (without sensitive info)
	fmt.Println("Using client with endpoint:", r.azureClient.Client.URL())

	// Download the blob
	downloadResponse, downloadErr := r.azureClient.Client.DownloadStream(ctx, containerName, blobName, nil)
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
				return nil, fmt.Errorf("container not found or invalid request: %s", containerName)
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

	fmt.Printf("Successfully downloaded %d bytes from %s/%s\n", len(data), containerName, blobName)
	return data, nil
}

func splitPath(path string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			if i > start {
				parts = append(parts, path[start:i])
			}
			start = i + 1
		}
	}
	if start < len(path) {
		parts = append(parts, path[start:])
	}
	return parts
}

func joinPath(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += "/" + parts[i]
	}
	return result
}
