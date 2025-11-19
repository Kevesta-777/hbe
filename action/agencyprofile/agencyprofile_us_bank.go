package agencyprofile

import (
	"roomres/model/agencyprofile"
	"roomres/repository"
)

func (m *AgencyProfileAction) GetAgencyBankAccount(request *agencyprofile.AgencyBankGetRequest) *agencyprofile.AgencyBankGetResponse {

	var companySettings = m.AgencyRepository.GetCompanySettings(request.AgencyId)

	if companySettings == nil || companySettings.Profile == nil || companySettings.Profile.Bank == nil {

		return &agencyprofile.AgencyBankGetResponse{}
	}

	//bank := companySettings.Profile.Bank

	return &agencyprofile.AgencyBankGetResponse{
		Bank: *companySettings.Profile.Bank,
		/*Bank: repository.Bank{
			PaymentMethod: bank.PaymentMethod,
			Country:       bank.Country,
			Name:          bank.Name,
			Swift:         bank.Swift,
			AccountNo:     bank.AccountNo,
			Address:       bank.Address,
			Suburb:        bank.Suburb,
			State:         bank.State,
			Postcode:      bank.Postcode,
		}*/}
}

func (m *AgencyProfileAction) UpdateAgencyBankAccount(request *agencyprofile.AgencyBankUpdateRequest) *agencyprofile.AgencyBankUpdateResponse {

	var companySettings = m.AgencyRepository.GetCompanySettings(request.AgencyId)

	if companySettings == nil {
		companySettings = &repository.SettingCompany{
			Id:           request.AgencyId,
			SettingsJson: "",
			Profile: &repository.ProfileAgencyDetails{
				Bank: &repository.Bank{},
			},
		}
	}

	if companySettings.Profile == nil {
		companySettings.Profile = &repository.ProfileAgencyDetails{
			Bank: &repository.Bank{},
		}
	}

	companySettings.Profile.Bank = &request.Bank

	/*
		bank := companySettings.Profile.Bank

		bank.AccountNo = request.AccountNo
		bank.State = request.State
		bank.Name = request.Name
		bank.Swift = request.Swift
		bank.Suburb = request.Suburb
		bank.Postcode = request.Postcode
		bank.Address = request.Address
		bank.Country = request.Country
		bank.PaymentMethod = request.PaymentMethod

	*/

	m.AgencyRepository.EncodeSettingCompany(companySettings)

	m.AgencyRepository.UpdateAgencySettingsJson(request.AgencyId, companySettings.SettingsJson)

	return &agencyprofile.AgencyBankUpdateResponse{}
}
