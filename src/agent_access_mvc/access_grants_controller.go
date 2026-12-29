package agent_access_mvc

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/gofiber/fiber/v3"
)

const (
	InternalAccessGrantsEndpoint    = "/internal/access/grants"
	InternalAccessGrantByIdEndpoint = "/internal/access/grants/:id"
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

func (c *AccessGrantsController) RegisterRoutes(app fiber.Router) {
	app.Get(InternalAccessGrantsEndpoint, c.List)
	app.Post(InternalAccessGrantsEndpoint, c.Create)
	app.Put(InternalAccessGrantByIdEndpoint, c.Update)
	app.Delete(InternalAccessGrantByIdEndpoint, c.Delete)
}

// List returns every grant, the owner and agent wallets included.
// @Summary Internal list access grants
// @Tags Internal
// @Produce json
// @Success 200 {object} responses.ListAccessGrantsResponse
// @Failure 500 {object} errors.InternalError "list_failed"
// @Router /internal/access/grants [get]
func (c *AccessGrantsController) List(ctx fiber.Ctx) error {
	response, err := c.listAccessGrants.Execute(ctx.Context())
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(response)
}

// Create grants a wallet or a new API key, whose value is returned this once.
// @Summary Internal create access grant
// @Tags Internal
// @Accept json
// @Produce json
// @Param request body requests.CreateAccessGrantRequest true "Access grant"
// @Success 201 {object} responses.CreateAccessGrantResponse
// @Failure 400 {object} errors.ValidationError
// @Failure 401 {object} errors.UnauthorizedError "missing_caller_id"
// @Failure 409 {object} errors.ConflictError "agent_not_minted or access_grant_exists"
// @Failure 500 {object} errors.InternalError "create_failed"
// @Security CallerId
// @Router /internal/access/grants [post]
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
// @Summary Internal update access grant
// @Tags Internal
// @Accept json
// @Produce json
// @Param id path string true "access grant id"
// @Param request body requests.UpdateAccessGrantRequest true "Access grant"
// @Success 200 {object} responses.AccessGrantResponse
// @Failure 400 {object} errors.ValidationError
// @Failure 404 {object} errors.NotFoundError "access_grant_not_found"
// @Failure 409 {object} errors.ConflictError "system_grant or access_expired"
// @Failure 500 {object} errors.InternalError "access_lookup_failed or update_failed"
// @Router /internal/access/grants/{id} [put]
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
// @Summary Internal delete access grant
// @Tags Internal
// @Produce json
// @Param id path string true "access grant id"
// @Success 204 "No content"
// @Failure 400 {object} errors.BadRequestError "invalid_params"
// @Failure 404 {object} errors.NotFoundError "access_grant_not_found"
// @Failure 409 {object} errors.ConflictError "system_grant"
// @Failure 500 {object} errors.InternalError "access_lookup_failed or delete_failed"
// @Router /internal/access/grants/{id} [delete]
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
