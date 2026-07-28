package signedinvoices

import (
	"context"
	"electrodocs/internal/shared/storage"
	"electrodocs/internal/notification/app/model"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
)

type BlobStorageSignedDocumentsRepository struct {
	azureClient   *storage.AzureBlobClient
	containerName string
}

func NewBlobStorageDocumentsRepository(server model.ServerCredentials) (BlobStorageSignedDocumentsRepository, error) {
	client, err := storage.NewAzureBlobClient(server)

	if err != nil {
		return BlobStorageSignedDocumentsRepository{}, fmt.Errorf("failed to create client: %w", err)
	}

	containerName := os.Getenv("AZURE_STORAGE_CONTAINER")
	if containerName == "" {
		containerName = "myfacturas1"
	}

	return BlobStorageSignedDocumentsRepository{
		azureClient:   client,
		containerName: containerName,
	}, nil
}

func NewBlobStorageDocumentsRepositoryFromEnv() (BlobStorageSignedDocumentsRepository, error) {
	client, err := storage.NewAzureBlobClientFromEnv()
	if err != nil {
		return BlobStorageSignedDocumentsRepository{}, fmt.Errorf("failed to create client: %w", err)
	}

	containerName := os.Getenv("AZURE_STORAGE_CONTAINER")
	if containerName == "" {
		containerName = "myfacturas1"
	}

	return BlobStorageSignedDocumentsRepository{
		azureClient:   client,
		containerName: containerName,
	}, nil
}

func (r BlobStorageSignedDocumentsRepository) Get(
	ctx context.Context,
	path string,
) ([]byte, error) {
	if os.Getenv("USE_LOCAL_STORAGE") == "true" {
		basePath := os.Getenv("LOCAL_STORAGE_PATH")
		if basePath == "" {
			basePath = "./storage"
		}
		fullPath := filepath.Join(basePath, path)
		fmt.Printf("Fetching signed document from local storage: %s\n", fullPath)
		return os.ReadFile(fullPath)
	}

	fmt.Println("Attempting to fetch from container:", r.containerName, "blob:", path)

	fmt.Println("Using client with endpoint:", r.azureClient.Client.URL())

	// Download the blob
	downloadResponse, downloadErr := r.azureClient.Client.DownloadStream(
		ctx,
		r.containerName,
		path,
		nil,
	)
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
				return nil, fmt.Errorf("blob not found: %s", path)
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

	fmt.Printf("Successfully downloaded %d bytes from %s/%s\n", len(data), r.containerName, path)
	return data, nil
}
