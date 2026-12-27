package transports

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const CallerHeader = "X-6022-Caller-Attestation"

var callerAddress = regexp.MustCompile("^0x[0-9a-f]{40}$")

type CallerSigner struct {
	endpoint, caller string
	key              ed25519.PrivateKey
}

func NewCallerSigner(endpoint, caller string, key ed25519.PrivateKey) (*CallerSigner, error) {
	if !callerAddress.MatchString(caller) || caller == "0x0000000000000000000000000000000000000000" ||
		len(key) != ed25519.PrivateKeySize {
		return nil, errors.New("MCP attestation requires an A2A wallet and key")
	}
	return &CallerSigner{endpoint: endpoint, caller: caller, key: key}, nil
}

// SetCallerSigner is scoped to a single exchange, before any HTTP traffic.
func (t *McpRoundTripper) SetCallerSigner(s *CallerSigner) { t.signer = s }

func (s *CallerSigner) attach(r *http.Request) error {
	if r.URL.Scheme != "https" || r.URL.String() != s.endpoint || (r.Host != "" && r.Host != r.URL.Host) {
		return errors.New("unexpected MCP attestation target")
	}
	if r.Method != http.MethodPost || r.Body == nil {
		return nil
	}
	const limit = 1 << 20
	body, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil || len(body) > limit {
		return errors.New("invalid MCP request body")
	}
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))
	var rpc struct {
		Method string `json:"method"`
	}
	if json.Unmarshal(body, &rpc) != nil {
		return errors.New("expected one MCP request")
	}
	if rpc.Method != "tools/call" {
		return nil
	}
	auth := r.Header.Get("Authorization")
	if len(r.Header.Values("Authorization")) != 1 || auth == "" {
		return errors.New("missing MCP authorization")
	}
	var nonce [16]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return err
	}
	fields := fmt.Sprintf("%s.%d.%x", s.caller, time.Now().Unix(), nonce)
	msg := fmt.Sprintf("6022 A2A v1\nPOST %s\n%s\n%x\n%x", s.endpoint, fields,
		sha256.Sum256([]byte(auth)), sha256.Sum256(body))
	r.Header.Set(CallerHeader, fmt.Sprintf("%s.%x", fields, ed25519.Sign(s.key, []byte(msg))))
	return nil
}
