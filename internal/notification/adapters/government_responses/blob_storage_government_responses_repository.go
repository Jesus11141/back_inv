package governmentresponses

import (
	"context"
	"electrodocs/internal/shared/storage"
	"electrodocs/internal/notification/app/model"
	"errors"
	"fmt"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

type BlobStorageSignedDocumentsRepository struct {
	azureClient *storage.AzureBlobClient
}

func NewBlobStorageGovResponsesRepository(server model.ServerCredentials) (BlobStorageSignedDocumentsRepository, error) {
	client, err := storage.NewAzureBlobClient(server)
	if err != nil {
		return BlobStorageSignedDocumentsRepository{}, fmt.Errorf("failed to create client: %w", err)
	}

	return BlobStorageSignedDocumentsRepository{
		azureClient: client,
	}, nil
}

func NewBlobStorageGovResponsesRepositoryFromEnv() (BlobStorageSignedDocumentsRepository, error) {
	client, err := storage.NewAzureBlobClientFromEnv()
	if err != nil {
		return BlobStorageSignedDocumentsRepository{}, fmt.Errorf("failed to create client: %w", err)
	}

	return BlobStorageSignedDocumentsRepository{
		azureClient: client,
	}, nil
}

func (r BlobStorageSignedDocumentsRepository) Store(
	ctx context.Context,
	governmentResponseFile model.GovernmentResponse,
	data []byte,
) (bool, error) {
	path := governmentResponseFile.GetLocation().Path()
	containerName := os.Getenv("AZURE_STORAGE_CONTAINER")
	if containerName == "" {
		containerName = "myfacturas1"
	}

	fmt.Println("Attempting to save authorized file to container:", containerName, "blob:", path)

	// Upload the blob
	_, uploadErr := r.azureClient.Client.UploadBuffer(ctx, containerName, path, data, &azblob.UploadBufferOptions{
		Metadata: map[string]*string{
			"signed": storage.PointerToString("true"),
			"type":   storage.PointerToString(string(governmentResponseFile.GetFileType())),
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

		fmt.Errorf("failed to upload signed file: %w", uploadErr)
		return false, nil
	}

	fmt.Printf("Successfully uploaded %d bytes to %s/%s\n", len(data), containerName, path)
	return true, nil
}
