package transports

import (
	"net/http"
	"sync"
)

// McpRoundTripper adds a connection's auth headers and keeps the last call status, which the SDK reports only as text.
type McpRoundTripper struct {
	signer  *CallerSigner
	base    http.RoundTripper
	headers map[string]string

	mutex      sync.Mutex
	lastStatus int
}

func NewMcpRoundTripper(base http.RoundTripper, headers map[string]string) *McpRoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &McpRoundTripper{base: base, headers: headers}
}

func (t *McpRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	for key, value := range t.headers {
		request.Header.Set(key, value)
	}

	request.Header.Del(CallerHeader)
	if t.signer != nil {
		if err := t.signer.attach(request); err != nil {
			if request.Body != nil {
				_ = request.Body.Close()
			}
			return nil, err
		}
	}
	response, err := t.base.RoundTrip(request)

	// A session-closing DELETE answers for no call, so its status must not replace the one that failed.
	if request.Method != http.MethodDelete {
		t.mutex.Lock()
		t.lastStatus = 0
		if err == nil {
			t.lastStatus = response.StatusCode
		}
		t.mutex.Unlock()
	}

	return response, err
}

// FailedStatus returns the last call's status when it was not 2xx, else 0 (also after a transport error).
func (t *McpRoundTripper) FailedStatus() int {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if t.lastStatus >= http.StatusOK && t.lastStatus < http.StatusMultipleChoices {
		return 0
	}
	return t.lastStatus
}
