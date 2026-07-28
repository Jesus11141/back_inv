package signatures

import (
	"context"
	"electrodocs/internal/shared/storage"
	"electrodocs/internal/signing/app/model"
	"electrodocs/internal/signing/app/ports"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
)

type BlobStorageSignaturesRepository struct {
	azureClient *storage.AzureBlobClient
}

func NewBlobStorageSignaturesRepository(server model.ServerCredentials) (ports.SignaturesRepository, error) {
	client, err := storage.NewAzureBlobClient(server)
	if err != nil {
		return nil, err
	}

	return &BlobStorageSignaturesRepository{
		azureClient: client,
	}, nil
}

func NewBlobStorageSignaturesRepositoryFromEnv() (ports.SignaturesRepository, error) {
	client, err := storage.NewAzureBlobClientFromEnv()
	if err != nil {
		return nil, err
	}

	return &BlobStorageSignaturesRepository{
		azureClient: client,
	}, nil
}

func (r *BlobStorageSignaturesRepository) Get(ctx context.Context, signature model.SignatureLocation) ([]byte, error) {
	blobName := signature.Path()

	if len(blobName) > 4 && blobName[:4] == "http" {
		fmt.Printf("Fetching signature from URL: %s\n", blobName)
		resp, err := http.Get(blobName)
		if err != nil {
			return nil, fmt.Errorf("failed to download signature from URL: %w", err)
		}
		defer resp.Body.Close()
		return io.ReadAll(resp.Body)
	}

	if os.Getenv("USE_LOCAL_STORAGE") == "true" {
		basePath := os.Getenv("LOCAL_STORAGE_PATH")
		if basePath == "" {
			basePath = "./storage"
		}
		fullPath := filepath.Join(basePath, "signature", blobName)
		fmt.Printf("Fetching signature from local storage: %s\n", fullPath)
		return os.ReadFile(fullPath)
	}

	containerName := "signature"
	fmt.Println("Attempting to fetch signature from container:", containerName, "blob:", blobName)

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
				return nil, fmt.Errorf("signature not found: %s", blobName)
			case 400:
				return nil, fmt.Errorf("container not found or invalid request: %s", containerName)
			}
		}

		return nil, fmt.Errorf("failed to download signature: %w", downloadErr)
	}

	// Read the blob data
	data, err := io.ReadAll(downloadResponse.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read signature data: %w", err)
	}
	defer downloadResponse.Body.Close()

	fmt.Printf("Successfully downloaded %d bytes from %s/%s\n", len(data), containerName, blobName)
	return data, nil
}
