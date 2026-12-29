package identity

import (
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/mvc"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases/requests"
	"github.com/gofiber/fiber/v3"
)

const (
	AgentRegistrationEndpoint          = "/agent/registration"
	AgentRegistrationMintInfoEndpoint  = "/agent/registration/mint-info"
	AgentRegistrationMintCheckEndpoint = "/agent/registration/mint/check"
	AgentRegistrationEnsInfoEndpoint   = "/agent/registration/ens-info"
	AgentRegistrationEnsCheckEndpoint  = "/agent/registration/ens/check"
	AgentRegistrationSelfEndpoint      = "/agent/registration/self"
)

// AgentRegistrationController is the mint + ENS registration API.
type AgentRegistrationController struct {
	saveAgentRegistration *use_cases.SaveAgentRegistration
	getAgentRegistration  *use_cases.GetAgentRegistration
	getAgentMintInfo      *use_cases.GetAgentMintInfo
	checkAgentMint        *use_cases.CheckAgentMint
	getAgentEnsInfo       *use_cases.GetAgentEnsInfo
	checkAgentEns         *use_cases.CheckAgentEns
	selfRegisterAgent     *use_cases.SelfRegisterAgent
	errorWriter           *mvc.ErrorWriter
}

func NewAgentRegistrationController(
	saveAgentRegistration *use_cases.SaveAgentRegistration,
	getAgentRegistration *use_cases.GetAgentRegistration,
	getAgentMintInfo *use_cases.GetAgentMintInfo,
	checkAgentMint *use_cases.CheckAgentMint,
	getAgentEnsInfo *use_cases.GetAgentEnsInfo,
	checkAgentEns *use_cases.CheckAgentEns,
	selfRegisterAgent *use_cases.SelfRegisterAgent,
	errorWriter *mvc.ErrorWriter,
) *AgentRegistrationController {
	return &AgentRegistrationController{
		saveAgentRegistration: saveAgentRegistration,
		getAgentRegistration:  getAgentRegistration,
		getAgentMintInfo:      getAgentMintInfo,
		checkAgentMint:        checkAgentMint,
		getAgentEnsInfo:       getAgentEnsInfo,
		checkAgentEns:         checkAgentEns,
		selfRegisterAgent:     selfRegisterAgent,
		errorWriter:           errorWriter,
	}
}

func (c *AgentRegistrationController) RegisterUnauthenticatedRoutes(_ fiber.Router) {}

func (c *AgentRegistrationController) RegisterAuthenticatedRoutes(app fiber.Router) {
	app.Post(AgentRegistrationEndpoint, c.Save)
	app.Get(AgentRegistrationEndpoint, c.Get)
	app.Get(AgentRegistrationMintInfoEndpoint, c.MintInfo)
	app.Post(AgentRegistrationMintCheckEndpoint, c.CheckMint)
	app.Get(AgentRegistrationEnsInfoEndpoint, c.EnsInfo)
	app.Post(AgentRegistrationEnsCheckEndpoint, c.CheckEns)
	app.Post(AgentRegistrationSelfEndpoint, c.Self)
}

// Save persists the agent draft filled by the connected wallet.
// @Summary Save agent registration draft
// @Tags AgentRegistration
// @Accept multipart/form-data
// @Produce json
// @Param collectionAddress formData string true "Collection address"
// @Param name formData string true "Agent name"
// @Param cloneOf formData int false "Token id this agent clones"
// @Param attributes formData string true "Attributes as a JSON object string; must include the required attributes"
// @Param image formData file true "Base image to frame"
// @Success 200 {object} responses.AgentRegistrationResponse
// @Failure 400 {object} errors.ValidationError
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 409 {object} errors.ConflictError "registration_changed"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /agent/registration [post]
func (c *AgentRegistrationController) Save(ctx fiber.Ctx) error {
	body := new(requests.SaveAgentRegistrationRequest)
	if err := ctx.Bind().Body(body); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}
	if image, err := ctx.FormFile("image"); err == nil {
		body.Image = image
	}
	resp, err := c.saveAgentRegistration.Execute(ctx.Context(), body)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}

// Get returns the stored draft to pre-fill the form on retry.
// @Summary Get agent registration draft
// @Tags AgentRegistration
// @Produce json
// @Success 200 {object} responses.AgentRegistrationResponse
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 404 {object} errors.NotFoundError "draft_not_found"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /agent/registration [get]
func (c *AgentRegistrationController) Get(ctx fiber.Ctx) error {
	resp, err := c.getAgentRegistration.Execute(ctx.Context())
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}

// MintInfo returns the mint() calldata + moderator state.
// @Summary Get mint calldata
// @Tags AgentRegistration
// @Produce json
// @Success 200 {object} responses.MintInfoResponse
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 404 {object} errors.NotFoundError "draft_not_found"
// @Failure 409 {object} errors.ConflictError "owner_missing"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /agent/registration/mint-info [get]
func (c *AgentRegistrationController) MintInfo(ctx fiber.Ctx) error {
	resp, err := c.getAgentMintInfo.Execute(ctx.Context())
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}

// CheckMint reconciles the mint status from chain after a browser-wallet tx.
// @Summary Check mint status
// @Tags AgentRegistration
// @Produce json
// @Success 200 {object} responses.RegistrationStatusResponse
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 404 {object} errors.NotFoundError "draft_not_found"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /agent/registration/mint/check [post]
func (c *AgentRegistrationController) CheckMint(ctx fiber.Ctx) error {
	resp, err := c.checkAgentMint.Execute(ctx.Context())
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}

// EnsInfo returns the initAgentTexts calldata.
// @Summary Get ENS calldata
// @Tags AgentRegistration
// @Produce json
// @Success 200 {object} responses.EnsInfoResponse
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 404 {object} errors.NotFoundError "draft_not_found"
// @Failure 409 {object} errors.ConflictError "not_minted"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /agent/registration/ens-info [get]
func (c *AgentRegistrationController) EnsInfo(ctx fiber.Ctx) error {
	resp, err := c.getAgentEnsInfo.Execute(ctx.Context())
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}

// CheckEns reconciles ENS provisioning from chain after a browser-wallet tx.
// @Summary Check ENS status
// @Tags AgentRegistration
// @Produce json
// @Success 200 {object} responses.RegistrationStatusResponse
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 409 {object} errors.ConflictError "not_minted"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /agent/registration/ens/check [post]
func (c *AgentRegistrationController) CheckEns(ctx fiber.Ctx) error {
	resp, err := c.checkAgentEns.Execute(ctx.Context())
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}

// Self mints + ENS-registers with the node wallet after a gas donation.
// @Summary Self mint + ENS register
// @Tags AgentRegistration
// @Produce json
// @Success 200 {object} responses.RegistrationStatusResponse
// @Failure 401 {object} errors.UnauthorizedError "missing or refused token or API key, or not_authorized"
// @Failure 403 {object} errors.ForbiddenError "permission_denied"
// @Failure 404 {object} errors.NotFoundError "draft_not_found"
// @Failure 409 {object} errors.ConflictError "owner_missing"
// @Failure 502 {object} errors.UnavailableError "runtime_unavailable"
// @Security BearerAuth
// @Router /agent/registration/self [post]
func (c *AgentRegistrationController) Self(ctx fiber.Ctx) error {
	resp, err := c.selfRegisterAgent.Execute(ctx.Context())
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}
