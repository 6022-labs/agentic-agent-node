package responses

// CreateAccessGrantResponse carries the API key itself, this once only.
type CreateAccessGrantResponse struct {
	AccessGrantResponse
	ApiKey *string `json:"apiKey,omitempty"`
}
