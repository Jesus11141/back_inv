package storage

import (
	"fmt"
	"os"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

type ServerCredentials interface {
	GetHost() string
	GetUser() string
	GetPass() string
}

type AzureBlobClient struct {
	Client *azblob.Client
}

func NewAzureBlobClient(server interface{}) (*AzureBlobClient, error) {
	type credProvider interface {
		GetHost() string
		GetUser() string
		GetPass() string
	}
	
	creds, ok := server.(credProvider)
	if !ok {
		return nil, fmt.Errorf("server must implement GetHost(), GetUser(), GetPass()")
	}
	
	connectionString := BuildConnectionString(creds)
	client, err := azblob.NewClientFromConnectionString(connectionString, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}
	return &AzureBlobClient{Client: client}, nil
}

func NewAzureBlobClientFromEnv() (*AzureBlobClient, error) {
	if os.Getenv("USE_LOCAL_STORAGE") == "true" {
		return &AzureBlobClient{}, nil
	}

	account := os.Getenv("AZURE_STORAGE_ACCOUNT")
	key := os.Getenv("AZURE_STORAGE_KEY")
	
	if account == "" || key == "" {
		return nil, fmt.Errorf("AZURE_STORAGE_ACCOUNT and AZURE_STORAGE_KEY required")
	}

	connectionString := fmt.Sprintf(
		"DefaultEndpointsProtocol=https;AccountName=%s;AccountKey=%s;EndpointSuffix=core.windows.net",
		account, key,
	)

	client, err := azblob.NewClientFromConnectionString(connectionString, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}
	return &AzureBlobClient{Client: client}, nil
}

func BuildConnectionString(server interface{ GetHost() string; GetUser() string; GetPass() string }) string {
	host := server.GetHost()
	host = strings.TrimPrefix(host, "http://")
	host = strings.TrimPrefix(host, "https://")

	isAzurite := strings.Contains(host, "127.0.0.1") ||
		strings.Contains(host, "localhost") ||
		strings.Contains(host, "10000")

	if isAzurite {
		protocol := "http"
		if strings.HasPrefix(server.GetHost(), "https://") {
			protocol = "https"
		}
		return fmt.Sprintf(
			"DefaultEndpointsProtocol=%s;AccountName=%s;AccountKey=%s;BlobEndpoint=%s://%s/%s;",
			protocol, server.GetUser(), server.GetPass(), protocol, host, server.GetUser(),
		)
	}

	return fmt.Sprintf(
		"DefaultEndpointsProtocol=https;AccountName=%s;AccountKey=%s;EndpointSuffix=core.windows.net",
		server.GetUser(), server.GetPass(),
	)
}

func PointerToString(s string) *string {
	return &s
}
