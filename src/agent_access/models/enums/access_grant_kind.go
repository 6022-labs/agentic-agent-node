package enums

// AccessGrantKind says what the holder proves itself with.
type AccessGrantKind string

const (
	AccessGrantKindWallet AccessGrantKind = "wallet"
	AccessGrantKindApiKey AccessGrantKind = "api_key"
)

func (k AccessGrantKind) String() string {
	return string(k)
}
