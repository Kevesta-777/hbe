package action

import (
	"fmt"
	"roomres/action/email"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type AgencyAction struct {
	Context *rrcontext.Context

	EmailAction             *email.EmailAction
	AgencyRepository        repository.IAgencyRepository
	PaymentMethodRepository repository.IPaymentMethodRepository
}

func NewAgencyAction(context *rrcontext.Context) *AgencyAction {
	return &AgencyAction{
		Context: context,

		EmailAction:             email.NewEmailAction(context),
		AgencyRepository:        context.RepositoryFactory.CreateAgencyRepository(),
		PaymentMethodRepository: context.RepositoryFactory.CreatePaymentMethodRepository(),
	}
}

func (m *AgencyAction) GetAgencies(request *model.AgencySearchRequest) *model.AgencySearchResponse {

	response := &model.AgencySearchResponse{}

	//agencies := m.AgencyRepository.ListByProfileAndStatus([]int{request.ProfileId}, request.Statuses)
	//agencies := m.AgencyRepository.List()
	agencies := m.AgencyRepository.ListShort()

	for _, agency := range agencies {
		response.Agencies = append(response.Agencies, &model.Agency{
			Id:        agency.Id,
			ProfileId: agency.ProfileId,
			Name:      agency.Name,
			Status:    agency.Status,
		})
	}

	return response
}

func (m *AgencyAction) GetAgencyCurrencyCode(agencyId int) string {

	agency := m.AgencyRepository.Get(agencyId)

	return m.Context.Profiles[agency.ProfileId].CurrencyCode
}

func (m *AgencyAction) UpdateAgencyLogos(request *model.RequestAgencyLogos) error {

	agencyDb, err := model.NewAgencyDbFromAgency(m.AgencyRepository.Get(request.Id))
	if err != nil {
		return err
	}
	logos := []*model.LogoItem{}
	for _, url := range request.Logos {
		logos = append(logos, &model.LogoItem{
			Url: url,
		})
	}
	if agencyDb.Details == nil {
		agencyDb.Details = &model.AgencyDetails{
			LogoLibrary: &model.LogoLibrary{},
		}
	}
	agencyDb.Details.LogoLibrary.Items = logos
	agencyDb.UpdateAgencyDetailsAgencyData()

	return m.AgencyRepository.UpdateAgencyDetail(agencyDb.Agency)
}

func (m *AgencyAction) UpdateAgencyLogo(request *model.RequestAgencyLogo) error {

	agencySettings := m.AgencyRepository.GetSettings(request.Id)

	fmt.Println(request)
	fmt.Println(agencySettings)

	if agencySettings.AgencyLogo == nil {
		agencySettings.AgencyLogo = &repository.AgencyLogo{}
	}

	agencySettings.AgencyLogo.Url = request.AgencyLogo

	agencySettings = m.AgencyRepository.UpdateSettings(agencySettings, agencySettings.AgencyLogo)

	fmt.Println(agencySettings.SettingsJson)

	return m.AgencyRepository.UpdateAgencySettings(request.Id, agencySettings)
}

func (m *AgencyAction) FetchAgencyLogos(id int) (error, *model.LogoLibrary) {

	agencyDb, err := model.NewAgencyDbFromAgency(m.AgencyRepository.Get(id))
	if err != nil {
		return err, nil
	}

	if agencyDb.Details == nil {
		return nil, nil
	}

	return nil, agencyDb.Details.LogoLibrary
}

func (m *AgencyAction) UpdateAgencyBookings3MonthsCounters() {
	m.AgencyRepository.UpdateAgencyBookings3MonthsCounters()
}
