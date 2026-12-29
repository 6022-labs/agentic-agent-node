package controllers

import (
	"bytes"
	"net/http"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const McpEndpoint = "/mcp"

// McpController serves the MCP streamable HTTP transport behind the authenticated route group.
type McpController struct {
	httpHandler fiber.Handler
}

func NewMcpController(mcpServer *mcp.Server) *McpController {
	streamableHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return mcpServer
	}, &mcp.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
		// fiber already enforces gateway_host.body_limit_bytes.
		MaxRequestBodyBytes: -1,
	})

	controller := &McpController{}
	controller.httpHandler = adaptor.HTTPHandlerWithContext(controller.withCallerContext(streamableHandler))
	return controller
}

func (c *McpController) RegisterUnauthenticatedRoutes(_ fiber.Router) {}

func (c *McpController) RegisterAuthenticatedRoutes(app fiber.Router) {
	app.Post(McpEndpoint, c.handlePost)
	app.Get(McpEndpoint, c.httpHandler)
	app.Delete(McpEndpoint, c.httpHandler)
}

// handlePost refuses JSON-RPC batches: the rate limiter would count all their calls as one request.
func (c *McpController) handlePost(ctx fiber.Ctx) error {
	if bytes.HasPrefix(bytes.TrimSpace(ctx.BodyRaw()), []byte("[")) {
		return errors.NewBadRequestError("batch_not_supported", "send one JSON-RPC message per request")
	}
	return c.httpHandler(ctx)
}

// withCallerContext hands tools the fiber context, which carries the caller the authentication middleware proved.
func (c *McpController) withCallerContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if fiberCtx, ok := adaptor.LocalContextFromHTTPRequest(request); ok {
			request = request.WithContext(fiberCtx)
		}
		next.ServeHTTP(writer, request)
	})
}
