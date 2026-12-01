package x402

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Sign-In-With-X (specs/extensions/sign-in-with-x.md): a wallet proves who it is without paying.
const (
	SignInWithXExtensionKey = "sign-in-with-x"
	SignInWithXHeader       = "SIGN-IN-WITH-X"
	SignInWithXVersion      = "1"
	SignInWithXTypeEip191   = "eip191"
)

const (
	// maxSignInWithXLifetime caps how long a peer may ask a signed sign-in to stay valid.
	maxSignInWithXLifetime  = time.Hour
	maxSignInWithXStatement = 256
	maxSignInWithXResources = 16
)

// signInWithXNonce is EIP-4361's nonce: at least 8 alphanumerics, capped to bound the message.
var signInWithXNonce = regexp.MustCompile(`^[A-Za-z0-9]{8,64}$`)

// SignInWithXInfo holds the server-issued CAIP-122 fields; timestamps stay the exact strings that were signed.
type SignInWithXInfo struct {
	Domain         string   `json:"domain"`
	Uri            string   `json:"uri"`
	Version        string   `json:"version"`
	Nonce          string   `json:"nonce"`
	IssuedAt       string   `json:"issuedAt"`
	ExpirationTime string   `json:"expirationTime,omitempty"`
	Statement      string   `json:"statement,omitempty"`
	NotBefore      string   `json:"notBefore,omitempty"`
	RequestId      string   `json:"requestId,omitempty"`
	Resources      []string `json:"resources,omitempty"`
}

type SignInWithXChain struct {
	ChainId         string `json:"chainId"`
	Type            string `json:"type"`
	SignatureScheme string `json:"signatureScheme,omitempty"`
}

// SignInWithXChallenge is the 402's extensions["sign-in-with-x"] entry.
type SignInWithXChallenge struct {
	Info            SignInWithXInfo    `json:"info"`
	SupportedChains []SignInWithXChain `json:"supportedChains"`
	Schema          map[string]any     `json:"schema,omitempty"`
}

// SignInWithXProof is the decoded SIGN-IN-WITH-X header: the echoed info plus the signer's answer.
type SignInWithXProof struct {
	SignInWithXInfo

	Address         string `json:"address"`
	ChainId         string `json:"chainId"`
	Type            string `json:"type"`
	SignatureScheme string `json:"signatureScheme,omitempty"`
	Signature       string `json:"signature"`
}

// BuildSignInWithXMessage renders the EIP-4361 text an eip191 proof signs.
func BuildSignInWithXMessage(info *SignInWithXInfo, address string, chainId uint64) string {
	var builder strings.Builder
	builder.WriteString(info.Domain + " wants you to sign in with your Ethereum account:\n")
	builder.WriteString(address + "\n\n")
	if len(info.Statement) != 0 {
		builder.WriteString(info.Statement + "\n")
	}
	builder.WriteString("\nURI: " + info.Uri)
	builder.WriteString("\nVersion: " + info.Version)
	builder.WriteString(fmt.Sprintf("\nChain ID: %d", chainId))
	builder.WriteString("\nNonce: " + info.Nonce)
	builder.WriteString("\nIssued At: " + info.IssuedAt)
	if len(info.ExpirationTime) != 0 {
		builder.WriteString("\nExpiration Time: " + info.ExpirationTime)
	}
	if len(info.NotBefore) != 0 {
		builder.WriteString("\nNot Before: " + info.NotBefore)
	}
	if len(info.RequestId) != 0 {
		builder.WriteString("\nRequest ID: " + info.RequestId)
	}
	if len(info.Resources) != 0 {
		builder.WriteString("\nResources:")
		for _, resource := range info.Resources {
			builder.WriteString("\n- " + resource)
		}
	}
	return builder.String()
}

// Validate refuses info that is not plain EIP-4361, so a peer cannot smuggle other text into what gets signed.
func (i *SignInWithXInfo) Validate() error {
	fields := append([]string{
		i.Domain, i.Uri, i.Version, i.Nonce, i.IssuedAt, i.ExpirationTime, i.Statement, i.NotBefore, i.RequestId,
	}, i.Resources...)
	for _, field := range fields {
		if strings.ContainsAny(field, "\r\n") {
			return errors.New("sign-in-with-x field holds a line break")
		}
	}
	if i.Version != SignInWithXVersion {
		return fmt.Errorf("sign-in-with-x version %q is not supported", i.Version)
	}
	if !signInWithXNonce.MatchString(i.Nonce) {
		return errors.New("sign-in-with-x nonce is not 8 to 64 alphanumerics")
	}
	if len(i.Statement) > maxSignInWithXStatement || len(i.Resources) > maxSignInWithXResources {
		return errors.New("sign-in-with-x statement or resources are too long")
	}
	if err := i.validateTimes(); err != nil {
		return err
	}
	for _, resource := range i.Resources {
		if parsed, err := url.Parse(resource); err != nil || !parsed.IsAbs() {
			return fmt.Errorf("sign-in-with-x resource %q is not an absolute URI", resource)
		}
	}
	return nil
}

func (i *SignInWithXInfo) validateTimes() error {
	issuedAt, err := time.Parse(time.RFC3339, i.IssuedAt)
	if err != nil {
		return errors.New("sign-in-with-x issuedAt is not RFC 3339")
	}
	expiresAt, err := time.Parse(time.RFC3339, i.ExpirationTime)
	if err != nil {
		return errors.New("sign-in-with-x expirationTime is missing or not RFC 3339")
	}
	if !expiresAt.After(issuedAt) || expiresAt.Sub(issuedAt) > maxSignInWithXLifetime {
		return errors.New("sign-in-with-x validity is empty or longer than an hour")
	}
	if len(i.NotBefore) != 0 {
		if _, err := time.Parse(time.RFC3339, i.NotBefore); err != nil {
			return errors.New("sign-in-with-x notBefore is not RFC 3339")
		}
	}
	return nil
}

// DecodeSignInWithXProof parses a SIGN-IN-WITH-X header value.
func DecodeSignInWithXProof(header string) (*SignInWithXProof, error) {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(header))
	if err != nil {
		return nil, fmt.Errorf("sign-in-with-x header is not valid base64: %w", err)
	}
	var proof SignInWithXProof
	if err := json.Unmarshal(decoded, &proof); err != nil {
		return nil, fmt.Errorf("sign-in-with-x header is not valid JSON: %w", err)
	}
	return &proof, nil
}
