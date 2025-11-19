package agencyprofile

import (
	"roomres/model/agencyprofile"
	"roomres/repository"
)

func (m *AgencyProfileAction) GetAgencyW9(request *agencyprofile.AgencyW9GetRequest) *agencyprofile.AgencyW9GetResponse {

	var companySettings = m.AgencyRepository.GetCompanySettings(request.AgencyId)

	if companySettings == nil || companySettings.Profile == nil || companySettings.Profile.W9 == nil {

		return &agencyprofile.AgencyW9GetResponse{}
	}

	w9 := companySettings.Profile.W9

	return &agencyprofile.AgencyW9GetResponse{
		W9: *w9,
	}
}

func (m *AgencyProfileAction) UpdateAgencyW9(request *agencyprofile.AgencyW9UpdateRequest) *agencyprofile.AgencyW9UpdateResponse {

	var companySettings = m.AgencyRepository.GetCompanySettings(request.AgencyId)

	if companySettings == nil {
		companySettings = &repository.SettingCompany{
			Id:           request.AgencyId,
			SettingsJson: "",
			Profile: &repository.ProfileAgencyDetails{
				W9: &repository.W9{},
			},
		}
	}

	if companySettings.Profile == nil {
		companySettings.Profile = &repository.ProfileAgencyDetails{
			W9: &repository.W9{},
		}
	}

	companySettings.Profile.W9 = &request.W9

	m.AgencyRepository.EncodeSettingCompany(companySettings)

	m.AgencyRepository.UpdateAgencySettingsJson(request.AgencyId, companySettings.SettingsJson)

	return &agencyprofile.AgencyW9UpdateResponse{}
}
