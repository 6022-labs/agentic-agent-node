package responses

type ListAccessGrantsResponse struct {
	Grants []AccessGrantResponse `json:"grants"`
}
