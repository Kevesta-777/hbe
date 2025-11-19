package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	// "github.com/dustin/go-humanize"
)

type CountryStateAction struct {
	Context                *rrcontext.Context
	CountryStateRepository repository.ICountryStateRepository
}

func NewCountryStateAction(context *rrcontext.Context) *CountryStateAction {

	return &CountryStateAction{
		Context:                context,
		CountryStateRepository: context.RepositoryFactory.CreateCountryStateRepository(),
	}
}

func (m *CountryStateAction) ListStatesByCountryCode(country_code string) []*model.CountryState {

	response := []*model.CountryState{}

	countryStates := m.CountryStateRepository.ListStatesByCountryCode(country_code)

	for _, countryState := range countryStates {
		response = append(response, &model.CountryState{
			Id:          countryState.Id,
			CountryCode: countryState.CountryCode,
			StateCode:   countryState.StateCode,
			StateName:   countryState.StateName,
		})
	}

	return response
}
