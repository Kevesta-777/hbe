package local

import (
	"encoding/json"
	"fmt"
	rapidmodels "roomres/hbemodels/providers/rapid"
	"roomres/repository"
	"roomres/rrcontext"
)

type LocalContentAction struct {
	Context *rrcontext.Context

	RapidSettings *rapidmodels.RapidSettings

	HotelRapidMappingRepository repository.IHotelRapidMappingRepository
	RegionRepository            repository.IRegionRepository
	AutocompleteRepository      repository.IAutocompleteRepository
	RapidRegionRepository       repository.IRapidRegionRepository
	HotelRepository             repository.IHotelRepository
	CommonRepository            repository.ICommonRepository
}

func NewLocalContentAction(context *rrcontext.Context) *LocalContentAction {

	variableValue := context.Profile.GetVariableValueOrEmpty(repository.RapidSettingsEnum)

	var rapidSettings rapidmodels.RapidSettings
	err := json.Unmarshal([]byte(variableValue), &rapidSettings)
	if err != nil {
		fmt.Printf("Error : rapid settings : %s, %s \n", variableValue, err.Error())
	}

	return &LocalContentAction{
		Context: context,

		HotelRapidMappingRepository: context.RepositoryFactory.CreateHotelRapidMappingRepository(),
		RegionRepository:            context.RepositoryFactory.CreateRegionRepository(),
		AutocompleteRepository:      context.RepositoryFactory.CreateAutocompleteRepository(),
		RapidRegionRepository:       context.RepositoryFactory.CreateRapidRegionRepository(),
		HotelRepository:             context.RepositoryFactory.CreateHotelRepository(),
		CommonRepository:            context.RepositoryFactory.CreateCommonRepository(),
	}
}

// get rapid hotel record and produce ActiveProductList_tmp record
// the rest of tmp tables
// create indexes  etc

// rename tables
