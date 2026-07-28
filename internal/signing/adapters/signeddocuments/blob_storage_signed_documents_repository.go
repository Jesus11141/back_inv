package signeddocuments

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
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

type BlobStorageSignedDocumentsRepository struct {
	azureClient *storage.AzureBlobClient
}

func NewBlobStorageSignedDocumentsRepository(server model.ServerCredentials) (ports.SignedDocumentsRepository, error) {
	client, err := storage.NewAzureBlobClient(server)
	if err != nil {
		return nil, err
	}

	return &BlobStorageSignedDocumentsRepository{
		azureClient: client,
	}, nil
}

func NewBlobStorageSignedDocumentsRepositoryFromEnv() (ports.SignedDocumentsRepository, error) {
	client, err := storage.NewAzureBlobClientFromEnv()
	if err != nil {
		return nil, err
	}

	return &BlobStorageSignedDocumentsRepository{
		azureClient: client,
	}, nil
}

func (r *BlobStorageSignedDocumentsRepository) Store(ctx context.Context, signedFile model.SignedFile, data []byte) error {
	blobName := signedFile.GetLocation().GetURL()
	
	if os.Getenv("USE_LOCAL_STORAGE") == "true" {
		basePath := os.Getenv("LOCAL_STORAGE_PATH")
		if basePath == "" {
			basePath = "./storage"
		}
		fullPath := filepath.Join(basePath, blobName)
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
		if err := os.WriteFile(fullPath, data, 0644); err != nil {
			return fmt.Errorf("failed to write file: %w", err)
		}
		fmt.Printf("Saved signed file locally: %s\n", fullPath)
		return nil
	}

	containerName := os.Getenv("AZURE_STORAGE_CONTAINER")
	if containerName == "" {
		containerName = "myfacturas1"
	}
	
	// Remove container name from path if it's included
	if len(blobName) > len(containerName) && blobName[:len(containerName)+1] == containerName+"/" {
		blobName = blobName[len(containerName)+1:]
	}

	fmt.Println("Attempting to save signed file to container:", containerName, "blob:", blobName)

	// Upload the blob
	_, uploadErr := r.azureClient.Client.UploadBuffer(ctx, containerName, blobName, data, &azblob.UploadBufferOptions{
		Metadata: map[string]*string{
			"signed": storage.PointerToString("true"),
			"type":   storage.PointerToString(string(signedFile.GetFileType())),
		},
	})

	if uploadErr != nil {
		// Print detailed error information
		fmt.Printf("ERROR TYPE: %T\n", uploadErr)
		fmt.Printf("ERROR MESSAGE: %v\n", uploadErr)

		var respErr *azcore.ResponseError
		if errors.As(uploadErr, &respErr) {
			// Print more details about the response error
			fmt.Printf("STATUS CODE: %d\n", respErr.StatusCode)
			fmt.Printf("ERROR CODE: %s\n", respErr.ErrorCode)
			fmt.Printf("SERVICE ERROR: %s\n", respErr.RawResponse.Status)
		}

		return fmt.Errorf("failed to upload signed file: %w", uploadErr)
	}

	fmt.Printf("Successfully uploaded %d bytes to %s/%s\n", len(data), containerName, blobName)
	return nil
}

func (r *BlobStorageSignedDocumentsRepository) Get(ctx context.Context, location model.SignedFileLocation) ([]byte, error) {
	containerName := "signeddocs"
	blobName := location.GetURL()

	fmt.Println("Attempting to fetch signed file from container:", containerName, "blob:", blobName)

	// Get blob client
	blobClient := r.azureClient.Client.ServiceClient().NewContainerClient(containerName).NewBlobClient(blobName)

	// Download blob content
	downloadResponse, err := blobClient.DownloadStream(ctx, nil)
	if err != nil {
		var respErr *azcore.ResponseError
		if errors.As(err, &respErr) && respErr.StatusCode == 404 {
			return nil, fmt.Errorf("signed file not found: %s", blobName)
		}
		return nil, fmt.Errorf("failed to download blob content: %w", err)
	}

	// Read the downloaded content
	data, err := io.ReadAll(downloadResponse.Body)
	closeErr := downloadResponse.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("failed to read blob content: %w", err)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("failed to close response body: %w", closeErr)
	}

	fmt.Printf("Successfully downloaded %d bytes from %s/%s\n", len(data), containerName, blobName)
	return data, nil
}
