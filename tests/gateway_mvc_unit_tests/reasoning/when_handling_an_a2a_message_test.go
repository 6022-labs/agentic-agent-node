package reasoning_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mvc/reasoning"
	use_cases_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/reasoning_mocks/use_cases_mocks"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

const a2aVersionHeader = "A2A-Version"

const a2aBody = `{"jsonrpc":"2.0","id":"1","method":"SendMessage","params":{}}`

type WhenHandlingAnA2AMessageTestingSuite struct {
	sut *reasoning.A2AMessageController

	mockSendA2AMessage *use_cases_mocks.MockSendA2AMessageInterface
}

func WhenHandlingAnA2AMessageBeforeEach(t *testing.T) *WhenHandlingAnA2AMessageTestingSuite {
	mockController := gomock.NewController(t)
	mockSendA2AMessage := use_cases_mocks.NewMockSendA2AMessageInterface(mockController)
	errorWriter := mvc.NewErrorWriter(zap.NewNop())

	return &WhenHandlingAnA2AMessageTestingSuite{
		sut:                reasoning.NewA2AMessageController(mockSendA2AMessage, nil, errorWriter),
		mockSendA2AMessage: mockSendA2AMessage,
	}
}

// handle posts the request and returns what the use case received.
func (s *WhenHandlingAnA2AMessageTestingSuite) handle(t *testing.T, request *http.Request) *requests.A2ARequest {
	t.Helper()
	var received *requests.A2ARequest
	s.mockSendA2AMessage.EXPECT().Execute(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, req *requests.A2ARequest) (*responses.A2AResponse, error) {
			received = req
			return &responses.A2AResponse{JsonRpc: "2.0", Id: req.Id, Billable: true}, nil
		})

	app := fiber.New()
	app.Post(reasoning.A2AMessageEndpoint, s.sut.Handle)
	resp, err := app.Test(request)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	return received
}

func (s *WhenHandlingAnA2AMessageTestingSuite) newRequest(target string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(a2aBody))
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	return request
}

func TestWhenHandlingAnA2AMessage(t *testing.T) {
	t.Parallel()

	t.Run("Given an A2A-Version header", func(t *testing.T) {
		t.Parallel()

		t.Run("Should pass its version to the use case", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			request := suite.newRequest(reasoning.A2AMessageEndpoint)
			request.Header.Set(a2aVersionHeader, "1.0")

			assert.Equal(t, "1.0", suite.handle(t, request).Version)
		})
	})

	t.Run("Given an A2A-Version query parameter only", func(t *testing.T) {
		t.Parallel()

		t.Run("Should pass its version to the use case", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			request := suite.newRequest(reasoning.A2AMessageEndpoint + "?A2A-Version=0.3")

			assert.Equal(t, "0.3", suite.handle(t, request).Version)
		})
	})

	t.Run("Given both an A2A-Version header and query parameter", func(t *testing.T) {
		t.Parallel()

		t.Run("Should prefer the header", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			request := suite.newRequest(reasoning.A2AMessageEndpoint + "?A2A-Version=0.3")
			request.Header.Set(a2aVersionHeader, "1.0")

			assert.Equal(t, "1.0", suite.handle(t, request).Version)
		})
	})

	t.Run("Given no A2A-Version", func(t *testing.T) {
		t.Parallel()

		t.Run("Should pass an empty version", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)

			assert.Empty(t, suite.handle(t, suite.newRequest(reasoning.A2AMessageEndpoint)).Version)
		})
	})

	t.Run("Given headers and query parameters named like body fields", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep the body's values", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingAnA2AMessageBeforeEach(t)
			request := suite.newRequest(reasoning.A2AMessageEndpoint + "?Method=CancelTask&JsonRpc=1.0")
			request.Header.Set("Method", "GetTask")
			request.Header.Set("Id", "7")

			received := suite.handle(t, request)

			assert.Equal(t, requests.A2AMethodSendMessage, received.Method)
			assert.Equal(t, "2.0", received.JsonRpc)
			assert.JSONEq(t, `"1"`, string(received.Id))
		})
	})
}
