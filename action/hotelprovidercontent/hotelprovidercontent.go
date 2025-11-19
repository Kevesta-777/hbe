package hotelprovidercontent

import (
	"roomres/repository"
	"roomres/rrcontext"
)

type HotelProviderContentAction struct {
	Context *rrcontext.Context

	HotelProviderContentRepository repository.IHotelProviderContentRepository
	HotelRepository                repository.IHotelRepository
	HotelDescriptionRepository     repository.IHotelDescriptionRepository
	HotelMappingRepository         repository.IHotelMappingRepository
	AutocompleteRepository         repository.IAutocompleteRepository
}

func NewHotelProviderContentAction(context *rrcontext.Context) *HotelProviderContentAction {
	return &HotelProviderContentAction{
		Context:                        context,
		HotelProviderContentRepository: context.RepositoryFactory.CreateHotelProviderContentRepository(),
		HotelRepository:                context.RepositoryFactory.CreateHotelRepository(),
		HotelMappingRepository:         context.RepositoryFactory.CreateHotelMappingRepository(),
		HotelDescriptionRepository:     context.RepositoryFactory.CreateHotelDescriptionRepository(),
		AutocompleteRepository:         context.RepositoryFactory.CreateAutocompleteRepository(),
	}
}

func (m *HotelProviderContentAction) GetContentProviderId(providerId int) int {

	if providerId == ProviderIdRapidPkg || providerId == ProviderIdHotelCollect {
		return ProviderIdRapid
	}

	return providerId
}
