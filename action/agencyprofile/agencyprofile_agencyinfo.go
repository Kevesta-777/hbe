package agencyprofile

import (
	"roomres/model/agencyprofile"
	"roomres/repository"
)

func (m *AgencyProfileAction) GetAgencyInfoView(request *agencyprofile.AgencyViewRequest) *agencyprofile.AgencyViewResponse {

	var agency = m.AgencyRepository.Get(request.AgencyId)
	var agencySettings = m.AgencyRepository.GetSettings(request.AgencyId)

	var (
		bio  = ""
		logo = ""
	)

	if agencySettings != nil {
		bio = agencySettings.Bio

		if agencySettings.AgencyLogo != nil {
			logo = agencySettings.AgencyLogo.Url
		}
	}

	return &agencyprofile.AgencyViewResponse{
		AgencyId: agency.Id,
		UserId:   request.UserId,
		Agency: &agencyprofile.AgencyView{
			Id:       agency.Id,
			Name:     agency.Name,
			Address1: agency.Address1,
			Suburb:   agency.Suburb,
			Country:  agency.Country,
			PostCode: agency.PostCode,
			Phone:    agency.Phone,
			Email:    agency.Email,
			Bio:      bio,
			Logo:     logo,
		},
	}
}

func (m *AgencyProfileAction) UpdateAgencyInfo(request *agencyprofile.AgencyUpdateRequest) *agencyprofile.AgencyUpdateResponse {

	var agency = m.AgencyRepository.Get(request.AgencyId)
	var agencySettings = m.AgencyRepository.GetSettings(request.AgencyId)

	agency.Name = request.Name
	agency.Email = request.Email
	agency.Address1 = request.Address1
	agency.Suburb = request.Suburb
	agency.Country = request.Country
	agency.PostCode = request.PostCode
	agency.Phone = request.Phone

	m.AgencyRepository.Save(agency)

	if agencySettings != nil {

		agencySettings.Bio = request.Bio

		if agencySettings.AgencyLogo == nil {
			agencySettings.AgencyLogo = &repository.AgencyLogo{}
		}

		agencySettings.AgencyLogo.Url = request.Logo

		m.AgencyRepository.SaveSettings(m.AgencyRepository.UpdateSettings(agencySettings, agencySettings.AgencyLogo))
	}

	return &agencyprofile.AgencyUpdateResponse{}
}
