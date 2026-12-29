package interfaces

// GeneratedApiKey is a new key; Key is shown once and only Hash is stored.
type GeneratedApiKey struct {
	Key    string
	Hash   string
	Prefix string
}

// ApiKeyGeneratorInterface makes API keys and hashes the ones callers present.
type ApiKeyGeneratorInterface interface {
	Generate() (*GeneratedApiKey, error)
	Hash(key string) string
}
