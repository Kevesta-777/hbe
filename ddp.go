package roomres

import (
	"agodasdk"
	"roomresint"
)

type DynamicDataProvider struct {
}

func New() *DynamicDataProvider {
	return &DynamicDataProvider{}
}

func CreateProviders() []IProvider {

	providers := []IProvider{}

	providers = append(providers, agodasdk.New())
	providers = append(providers, agodasdk.New())

	return providers
}

func (m *DynamicDataProvider) Search(searchRequest *roomresint.HotelSearchRequest) *roomresint.HotelSearchResponse {

	providers := CreateProviders()

	// send requests in parallel

}
