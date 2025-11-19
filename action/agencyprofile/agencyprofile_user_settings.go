package agencyprofile

import (
	"roomres/model/agencyprofile"
	"roomres/repository"
)

func (m *AgencyProfileAction) GetUserSettings(request *agencyprofile.UserSettingsRequest) *agencyprofile.UserSettingsResponse {

	userProfile := m.Context.Profile

	settingData := userProfile.Variables[repository.StripePublicApiKyEnum]

	return &agencyprofile.UserSettingsResponse{
		UserId:   request.UserId,
		StripePk: settingData.Value,
	}
}
