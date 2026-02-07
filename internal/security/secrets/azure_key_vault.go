package secrets

import (
	"context"
	"fmt"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/keyvault/azsecrets"
)

type SecretManager interface {
	GetSecret(ctx context.Context, name string) (string, error)
	SetSecret(ctx context.Context, name, value string) error
}

type AzureKeyVaultManager struct {
	client *azsecrets.Client
}

func NewAzureKeyVaultManager() (*AzureKeyVaultManager, error) {
	keyVaultURL := os.Getenv("AZURE_KEY_VAULT_URL")
	if keyVaultURL == "" {
		return nil, fmt.Errorf("AZURE_KEY_VAULT_URL environment variable is required")
	}

	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create Azure credential: %w", err)
	}

	client, err := azsecrets.NewClient(keyVaultURL, cred, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create Key Vault client: %w", err)
	}

	return &AzureKeyVaultManager{
		client: client,
	}, nil
}

func (kv *AzureKeyVaultManager) GetSecret(ctx context.Context, name string) (string, error) {
	resp, err := kv.client.GetSecret(ctx, name, "", nil)
	if err != nil {
		return "", fmt.Errorf("failed to get secret %s: %w", name, err)
	}

	if resp.Value == nil {
		return "", fmt.Errorf("secret %s has no value", name)
	}

	return *resp.Value, nil
}

func (kv *AzureKeyVaultManager) SetSecret(ctx context.Context, name, value string) error {
	_, err := kv.client.SetSecret(ctx, name, azsecrets.SetSecretParameters{
		Value: &value,
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to set secret %s: %w", name, err)
	}

	return nil
}