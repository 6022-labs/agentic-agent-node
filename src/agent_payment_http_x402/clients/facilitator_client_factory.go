package clients

import (
	"net/http"

	"go.uber.org/dig"
)

type FacilitatorClientFactoryInterface interface {
	// For builds a client for one facilitator: each network configures its own base url.
	For(baseUrl string) (ClientInterface, error)
}

type FacilitatorClientFactory struct {
	httpClient *http.Client
}

type NewFacilitatorClientFactoryParams struct {
	dig.In

	HTTPClient *http.Client `name:"x402-facilitator-http-client"`
}

func NewFacilitatorClientFactory(params NewFacilitatorClientFactoryParams) *FacilitatorClientFactory {
	return &FacilitatorClientFactory{httpClient: params.HTTPClient}
}

func (f *FacilitatorClientFactory) For(baseUrl string) (ClientInterface, error) {
	return NewClient(baseUrl, WithHTTPClient(f.httpClient))
}
