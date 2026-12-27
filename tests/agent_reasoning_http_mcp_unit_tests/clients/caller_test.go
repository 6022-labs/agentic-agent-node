package clients_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/clients"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/transports"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/server_builders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestCallerPolicies(t *testing.T) {
	t.Setenv("MCP_CALLER_POLICIES_FILE", "")
	policies, err := clients.LoadCallerPolicies()
	require.NoError(t, err)
	require.Empty(t, policies)
	file := filepath.Join(t.TempDir(), "policy.json")
	t.Setenv("MCP_CALLER_POLICIES_FILE", file)
	id := uuid.NewString()
	disabled := fmt.Sprintf(`[{"connectionId":%q,"forwardCallerIdentity":false}]`, id)
	require.NoError(t, os.WriteFile(file, []byte(disabled), 0600))
	policies, err = clients.LoadCallerPolicies()
	require.NoError(t, err)
	require.Empty(t, policies)
	require.NoError(t, os.Chmod(file, 0644))
	_, err = clients.LoadCallerPolicies()
	require.Error(t, err)
	require.NoError(t, os.Chmod(file, 0600))
	for _, url := range []string{"http://example.org/a", "https://example.org/a?q=1", "https://u@example.org/a"} {
		data := fmt.Sprintf(`[{"connectionId":%q,"url":%q,"forwardCallerIdentity":true,"seedHex":%q}]`,
			id, url, strings.Repeat("12", 32))
		require.NoError(t, os.WriteFile(file, []byte(data), 0600))
		_, err = clients.LoadCallerPolicies()
		require.Error(t, err)
	}
}

func TestCallerOverTLS(t *testing.T) {
	const wallet = "0x1111111111111111111111111111111111111111"
	const auth = "Bearer fixture"
	public, key, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	var signed, redirected atomic.Int32
	echo := server_builders.NewMcpServerBuilder().WithEchoTool().Build()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
			return
		}
		if r.URL.Path != "/mcp" {
			redirected.Add(1)
			w.WriteHeader(403)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(raw))
		var rpc struct{ Method string }
		_ = json.Unmarshal(raw, &rpc)
		if header := r.Header.Get(transports.CallerHeader); header != "" {
			fields := strings.Split(header, ".")
			if len(fields) != 4 || fields[0] != wallet || len(fields[2]) != 32 || rpc.Method != "tools/call" {
				t.Error("unexpected attestation")
				w.WriteHeader(401)
				return
			}
			sig, _ := hex.DecodeString(fields[3])
			msg := fmt.Sprintf("6022 A2A v1\nPOST https://%s/mcp\n%s\n%x\n%x", r.Host,
				strings.Join(fields[:3], "."), sha256.Sum256([]byte(auth)), sha256.Sum256(raw))
			if !ed25519.Verify(public, []byte(msg), sig) {
				t.Error("invalid signature")
			}
			signed.Add(1)
		}
		echo.ServeHTTP(w, r)
	}))
	defer server.Close()
	file := filepath.Join(t.TempDir(), "policy.json")
	t.Setenv("MCP_CALLER_POLICIES_FILE", file)
	id, other := uuid.New(), uuid.New()
	row := func(id uuid.UUID, path string) string {
		return fmt.Sprintf(`{"connectionId":%q,"url":%q,"forwardCallerIdentity":true,"seedHex":%q}`,
			id.String(), server.URL+path, hex.EncodeToString(key.Seed()))
	}
	data := "[" + row(id, "/mcp") + "," + row(other, "/redirect") + "]"
	require.NoError(t, os.WriteFile(file, []byte(data), 0600))
	policies, err := clients.LoadCallerPolicies()
	require.NoError(t, err)
	c := clients.NewMcpClient(clients.NewMcpClientParams{
		Logger: zap.NewNop(), HttpClient: server.Client(), Policies: policies,
	})
	caller := helpers.ContextWithCallerId(t.Context(), wallet)
	turn := helpers.WithA2ATurn(caller)
	headers := map[string]string{"Authorization": auth, transports.CallerHeader: "forged"}
	args := map[string]any{"value": "hello"}
	for _, tc := range []struct {
		id        uuid.UUID
		path      string
		a2a, fail bool
		count     int32
	}{
		{id, "/mcp", false, false, 0}, {uuid.New(), "/mcp", true, false, 0},
		{id, "/other", true, true, 0}, {other, "/redirect", true, true, 0}, {id, "/mcp", true, false, 1},
	} {
		ctx := caller
		if tc.a2a {
			ctx = turn
		}
		ctx = clients.WithConnectionID(ctx, tc.id)
		_, err = c.CallTool(ctx, server.URL+tc.path, "echo", args, headers)
		if tc.fail {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
		}
		require.Equal(t, tc.count, signed.Load())
		require.Zero(t, redirected.Load())
	}
}
