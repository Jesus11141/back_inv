package signing

import (
	"context"
	"fmt"
	"os"
)

// EnvSecretManager implements SecretManager using environment variables
type EnvSecretManager struct{}

func (e *EnvSecretManager) GetSecret(ctx context.Context, name string) (string, error) {
	var envVar string
	switch name {
	case "signature-password":
		envVar = "SIGNATURE_PASSWORD"
	case "signature-file":
		envVar = "SIGNATURE_FILE"
	case "storage-connection-string":
		envVar = "BLOB_CONNECTION_STRING"
	default:
		return "", fmt.Errorf("unknown secret: %s", name)
	}

	value := os.Getenv(envVar)
	if value == "" {
		return "", fmt.Errorf("environment variable %s not set", envVar)
	}

	return value, nil
}

func (e *EnvSecretManager) SetSecret(ctx context.Context, name, value string) error {
	return fmt.Errorf("setting secrets not supported in environment manager")
}