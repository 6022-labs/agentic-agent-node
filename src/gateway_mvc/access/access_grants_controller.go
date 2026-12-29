package access

import (
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/gofiber/fiber/v3"
)

const (
	AccessGrantsEndpoint    = "/access/grants"
	AccessGrantByIdEndpoint = "/access/grants/:id"
)

type AccessGrantsController struct {
	listAccessGrants  *use_cases.ListAccessGrants
	createAccessGrant *use_cases.CreateAccessGrant
	updateAccessGrant *use_cases.UpdateAccessGrant
	deleteAccessGrant *use_cases.DeleteAccessGrant
	errorWriter       *mvc.ErrorWriter
}

func NewAccessGrantsController(
	listAccessGrants *use_cases.ListAccessGrants,
	createAccessGrant *use_cases.CreateAccessGrant,
	updateAccessGrant *use_cases.UpdateAccessGrant,
	deleteAccessGrant *use_cases.DeleteAccessGrant,
	errorWriter *mvc.ErrorWriter,
) *AccessGrantsController {
	return &AccessGrantsController{
		listAccessGrants:  listAccessGrants,
		createAccessGrant: createAccessGrant,
		updateAccessGrant: updateAccessGrant,
		deleteAccessGrant: deleteAccessGrant,
		errorWriter:       errorWriter,
	}
}

func (c *AccessGrantsController) RegisterUnauthenticatedRoutes(_ fiber.Router) {}

func (c *AccessGrantsController) RegisterAuthenticatedRoutes(app fiber.Router) {
	app.Get(AccessGrantsEndpoint, c.List)
	app.Post(AccessGrantsEndpoint, c.Create)
	app.Put(AccessGrantByIdEndpoint, c.Update)
	app.Delete(AccessGrantByIdEndpoint, c.Delete)
}

// List returns every wallet and API key with access.
// @Summary List access grants
// @Tags Access
// @Produce json
// @Success 200 {object} responses.ListAccessGrantsResponse
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /access/grants [get]
func (c *AccessGrantsController) List(ctx fiber.Ctx) error {
	response, err := c.listAccessGrants.Execute(ctx.Context())
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(response)
}

// Create gives access to a wallet or a new API key.
// @Summary Create access grant
// @Description apiKey is returned this once and cannot be read again.
// @Tags Access
// @Accept json
// @Produce json
// @Param request body requests.CreateAccessGrantRequest true "Access grant"
// @Success 201 {object} responses.CreateAccessGrantResponse
// @Failure 400 {object} errors.ValidationError
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 409 {object} errors.ConflictError "agent_not_minted or access_grant_exists"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /access/grants [post]
func (c *AccessGrantsController) Create(ctx fiber.Ctx) error {
	request := new(requests.CreateAccessGrantRequest)
	if err := ctx.Bind().Body(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}
	response, err := c.createAccessGrant.Execute(ctx.Context(), request)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.Status(fiber.StatusCreated).JSON(response)
}

// Update replaces a grant's name and permissions.
// @Summary Update access grant
// @Description Replaces the name and permissions. The expiry set at creation cannot change.
// @Tags Access
// @Accept json
// @Produce json
// @Param id path string true "access grant id"
// @Param request body requests.UpdateAccessGrantRequest true "Access grant"
// @Success 200 {object} responses.AccessGrantResponse
// @Failure 400 {object} errors.ValidationError
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 404 {object} errors.NotFoundError "access_grant_not_found"
// @Failure 409 {object} errors.ConflictError "system_grant or access_expired"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /access/grants/{id} [put]
func (c *AccessGrantsController) Update(ctx fiber.Ctx) error {
	request := new(requests.UpdateAccessGrantRequest)
	if err := ctx.Bind().URI(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_params", err.Error()))
	}
	if err := ctx.Bind().Body(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}
	response, err := c.updateAccessGrant.Execute(ctx.Context(), request)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(response)
}

// Delete removes a grant; its holder is refused from the next request.
// @Summary Delete access grant
// @Tags Access
// @Produce json
// @Param id path string true "access grant id"
// @Success 204 "No content"
// @Failure 400 {object} errors.BadRequestError "invalid_params"
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 404 {object} errors.NotFoundError "access_grant_not_found"
// @Failure 409 {object} errors.ConflictError "system_grant"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /access/grants/{id} [delete]
func (c *AccessGrantsController) Delete(ctx fiber.Ctx) error {
	request := new(requests.DeleteAccessGrantRequest)
	if err := ctx.Bind().URI(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_params", err.Error()))
	}
	if err := c.deleteAccessGrant.Execute(ctx.Context(), request); err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.SendStatus(fiber.StatusNoContent)
}
