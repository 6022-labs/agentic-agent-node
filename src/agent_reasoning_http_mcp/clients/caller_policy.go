package clients

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/transports"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/google/uuid"
)

type connectionIDKey struct{}

// WithConnectionID binds the database identity, never a tool argument or a mutable name.
func WithConnectionID(ctx context.Context, id uuid.UUID) context.Context {
	if helpers.A2ATurnCaller(ctx) == "" {
		return ctx
	}
	return context.WithValue(ctx, connectionIDKey{}, id)
}

type callerPolicy struct {
	endpoint string
	key      ed25519.PrivateKey
}

type CallerPolicies map[uuid.UUID]callerPolicy

// LoadCallerPolicies reads a runtime-only secret mount. Never log JSON or key material.
func LoadCallerPolicies() (CallerPolicies, error) {
	file := os.Getenv("MCP_CALLER_POLICIES_FILE")
	if file == "" {
		return CallerPolicies{}, nil
	}
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 1<<20 {
		return nil, errors.New("MCP caller policies require a private regular file (0400 or 0600, up to 1 MiB)")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, errors.New("cannot read MCP caller policies")
	}
	var entries []struct {
		ID      uuid.UUID `json:"connectionId"`
		URL     string    `json:"url"`
		Forward bool      `json:"forwardCallerIdentity"`
		Seed    string    `json:"seedHex"`
	}
	invalid := errors.New("invalid MCP caller policy")
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&entries) != nil || entries == nil || decoder.Decode(new(any)) != io.EOF {
		return nil, invalid
	}
	policies := CallerPolicies{}
	seen := map[uuid.UUID]bool{}
	for _, entry := range entries {
		if entry.ID == uuid.Nil || seen[entry.ID] {
			return nil, invalid
		}
		seen[entry.ID] = true
		if !entry.Forward {
			continue
		}
		u, err := url.Parse(entry.URL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path == "" ||
			u.String() != entry.URL || strings.ContainsAny(entry.URL, "?#") {
			return nil, invalid
		}
		seed, err := hex.DecodeString(entry.Seed)
		if err != nil || len(seed) != ed25519.SeedSize {
			return nil, invalid
		}
		policies[entry.ID] = callerPolicy{endpoint: entry.URL, key: ed25519.NewKeyFromSeed(seed)}
	}
	return policies, nil
}

func (p CallerPolicies) forCall(ctx context.Context, endpoint string) (*transports.CallerSigner, error) {
	id, _ := ctx.Value(connectionIDKey{}).(uuid.UUID)
	policy, ok := p[id]
	if !ok {
		return nil, nil
	}
	if endpoint != policy.endpoint {
		return nil, errors.New("MCP caller policy endpoint mismatch")
	}
	return transports.NewCallerSigner(endpoint, helpers.A2ATurnCaller(ctx), policy.key)
}
