package config

import (
	"context"
	"electrodocs/internal/security/secrets"
	"fmt"
	"sync"
)

type SecureConfig struct {
	secretManager secrets.SecretManager
	cache         map[string]string
	mutex         sync.RWMutex
}

func NewSecureConfig(secretManager secrets.SecretManager) *SecureConfig {
	return &SecureConfig{
		secretManager: secretManager,
		cache:         make(map[string]string),
	}
}

func (sc *SecureConfig) GetSignaturePassword(ctx context.Context) (string, error) {
	return sc.getSecret(ctx, "signature-password")
}

func (sc *SecureConfig) GetSignatureFile(ctx context.Context) (string, error) {
	return sc.getSecret(ctx, "signature-file")
}

func (sc *SecureConfig) GetStorageConnectionString(ctx context.Context) (string, error) {
	return sc.getSecret(ctx, "storage-connection-string")
}

func (sc *SecureConfig) getSecret(ctx context.Context, name string) (string, error) {
	sc.mutex.RLock()
	if value, exists := sc.cache[name]; exists {
		sc.mutex.RUnlock()
		return value, nil
	}
	sc.mutex.RUnlock()

	value, err := sc.secretManager.GetSecret(ctx, name)
	if err != nil {
		return "", fmt.Errorf("failed to get secret %s: %w", name, err)
	}

	sc.mutex.Lock()
	sc.cache[name] = value
	sc.mutex.Unlock()

	return value, nil
}

func (sc *SecureConfig) ClearCache() {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()
	sc.cache = make(map[string]string)
}