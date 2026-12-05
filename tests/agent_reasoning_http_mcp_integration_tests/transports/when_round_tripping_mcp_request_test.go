package transports_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/transports"
	"github.com/stretchr/testify/assert"
)

type WhenRoundTrippingMcpRequestTestingSuite struct {
	sut    *transports.McpRoundTripper
	server *httptest.Server
}

func WhenRoundTrippingMcpRequestBeforeEach(
	t *testing.T,
	handler http.HandlerFunc,
) *WhenRoundTrippingMcpRequestTestingSuite {
	t.Helper()
	return &WhenRoundTrippingMcpRequestTestingSuite{
		sut:    transports.NewMcpRoundTripper(nil, map[string]string{"Authorization": "Bearer token"}),
		server: httptest.NewServer(handler),
	}
}

func WhenRoundTrippingMcpRequestAfterEach(suite *WhenRoundTrippingMcpRequestTestingSuite) {
	suite.server.Close()
}

func (suite *WhenRoundTrippingMcpRequestTestingSuite) send(t *testing.T, method string, url string) {
	t.Helper()
	request, err := http.NewRequest(method, url, nil)
	if !assert.NoError(t, err) {
		return
	}

	response, err := suite.sut.RoundTrip(request)
	if err == nil {
		_ = response.Body.Close()
	}
}

func TestWhenRoundTrippingMcpRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given the server requires the connection headers", func(t *testing.T) {
		t.Parallel()

		handler := func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer token" {
				w.WriteHeader(http.StatusUnauthorized)
			}
		}

		t.Run("Should send the connection headers", func(t *testing.T) {
			t.Parallel()

			suite := WhenRoundTrippingMcpRequestBeforeEach(t, handler)
			defer WhenRoundTrippingMcpRequestAfterEach(suite)

			suite.send(t, http.MethodPost, suite.server.URL)

			assert.Zero(t, suite.sut.FailedStatus())
		})
	})

	t.Run("Given the server answers a non-2xx", func(t *testing.T) {
		t.Parallel()

		handler := func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}

		t.Run("Should report the status", func(t *testing.T) {
			t.Parallel()

			suite := WhenRoundTrippingMcpRequestBeforeEach(t, handler)
			defer WhenRoundTrippingMcpRequestAfterEach(suite)

			suite.send(t, http.MethodPost, suite.server.URL)

			assert.Equal(t, http.StatusInternalServerError, suite.sut.FailedStatus())
		})
	})

	t.Run("Given a successful call follows a failed one", func(t *testing.T) {
		t.Parallel()

		handler := func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/failing" {
				w.WriteHeader(http.StatusNotFound)
			}
		}

		t.Run("Should report no failed status", func(t *testing.T) {
			t.Parallel()

			suite := WhenRoundTrippingMcpRequestBeforeEach(t, handler)
			defer WhenRoundTrippingMcpRequestAfterEach(suite)

			suite.send(t, http.MethodPost, suite.server.URL+"/failing")
			suite.send(t, http.MethodPost, suite.server.URL)

			assert.Zero(t, suite.sut.FailedStatus())
		})
	})

	t.Run("Given a session-closing DELETE follows a failed call", func(t *testing.T) {
		t.Parallel()

		handler := func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusUnauthorized)
			}
		}

		t.Run("Should keep the failed call's status", func(t *testing.T) {
			t.Parallel()

			suite := WhenRoundTrippingMcpRequestBeforeEach(t, handler)
			defer WhenRoundTrippingMcpRequestAfterEach(suite)

			suite.send(t, http.MethodPost, suite.server.URL)
			suite.send(t, http.MethodDelete, suite.server.URL)

			assert.Equal(t, http.StatusUnauthorized, suite.sut.FailedStatus())
		})
	})

	t.Run("Given the transport fails after a failed call", func(t *testing.T) {
		t.Parallel()

		handler := func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}

		t.Run("Should report no failed status", func(t *testing.T) {
			t.Parallel()

			suite := WhenRoundTrippingMcpRequestBeforeEach(t, handler)
			defer WhenRoundTrippingMcpRequestAfterEach(suite)

			unreachable := httptest.NewServer(http.NotFoundHandler())
			unreachable.Close()

			suite.send(t, http.MethodPost, suite.server.URL)
			suite.send(t, http.MethodPost, unreachable.URL)

			assert.Zero(t, suite.sut.FailedStatus())
		})
	})
}
