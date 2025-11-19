package migration

import (
	"roomres/repository"
	"roomres/rrcontext"
)

type MigrationAction struct {
	Context *rrcontext.Context

	AutocompleteRepository repository.IAutocompleteRepository
	HotelRapidMappingRepository repository.IHotelRapidMappingRepository
}

func NewMigrationAction(context *rrcontext.Context) *MigrationAction {

	return &MigrationAction{
		Context: context,

		AutocompleteRepository: context.RepositoryFactory.CreateAutocompleteRepository(),
		HotelRapidMappingRepository: context.RepositoryFactory.CreateHotelRapidMappingRepository(),
	}
}
