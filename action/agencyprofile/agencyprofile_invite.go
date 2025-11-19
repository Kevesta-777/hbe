package agencyprofile

import (
	"fmt"
	"roomres/model/agencyprofile"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *AgencyProfileAction) GetAgencyInviteInfo(request *agencyprofile.AgencyInviteInfoRequest) *agencyprofile.AgencyInviteInfoResponse {

	var agencySettings = m.AgencyRepository.GetSettings(request.AgencyId)
	var agencyInviteCodes = m.AgencyInviteCodeRepository.ListEnabledByAgency(request.AgencyId)

	response := &agencyprofile.AgencyInviteInfoResponse{
		EnableInvite: false,
		InviteLink:   "",
	}

	if agencySettings != nil {
		response.EnableInvite = agencySettings.EnableInvite
	}

	if len(agencyInviteCodes) > 0 {

		response.InviteLink = utils.GenerateInviteLink(
			m.Context.Profile.GetVariableValueOrEmpty(repository.WebSiteUrlEnum),
			agencyInviteCodes[0].Code)
	}

	return response
}

func (m *AgencyProfileAction) GenerateAgencyInviteLink(request *agencyprofile.AgencyInviteLinkRequest) *agencyprofile.AgencyInviteLinkResponse {

	inviteCode := utils.GenerateInviteCode(request.AgencyId)

	err := m.AgencyInviteCodeRepository.RegenerateInviteCode(&repository.AgencyInviteCode{
		AgencyId:  request.AgencyId,
		Code:      inviteCode,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		DeletedAt: utils.NullTime{},
	})

	if err != nil {

		var agencyInviteCodes = m.AgencyInviteCodeRepository.ListEnabledByAgency(request.AgencyId)

		if len(agencyInviteCodes) > 0 {

			inviteCode = agencyInviteCodes[0].Code
		}

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("GenerateAgencyInviteLink -> db Generation error"),
			fmt.Sprintf("%s", err),
		)
	}

	return &agencyprofile.AgencyInviteLinkResponse{
		InviteLink: utils.GenerateInviteLink(
			m.Context.Profile.GetVariableValueOrEmpty(repository.WebSiteUrlEnum),
			inviteCode)}
}
