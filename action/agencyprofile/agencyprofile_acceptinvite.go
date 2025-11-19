package agencyprofile

import (
	"roomres/model/agencyprofile"
	"roomres/repository"
)

func (m *AgencyProfileAction) CheckInviteLink(request *agencyprofile.CheckInviteLinkRequest) *agencyprofile.CheckInviteLinkResponse {

	agencyInviteCodes := m.AgencyInviteCodeRepository.ListByCode(request.Token)

	if len(agencyInviteCodes) == 0 {
		return &agencyprofile.CheckInviteLinkResponse{
			ErrorCode: "invalid_token",
			Error:     "Invalid invite token.",
		}
	}

	var agency = m.AgencyRepository.Get(agencyInviteCodes[0].AgencyId)

	if agency == nil || !agency.IsActive() {
		return &agencyprofile.CheckInviteLinkResponse{
			ErrorCode: "invalid_token",
			Error:     "Invalid invite token.",
		}
	}

	if agencyInviteCodes[0].DeletedAt.Valid {
		return &agencyprofile.CheckInviteLinkResponse{
			ErrorCode: "expired",
			Error:     "Token expired.",
		}
	}

	return &agencyprofile.CheckInviteLinkResponse{
		Agency: &agencyprofile.AcceptInviteAgency{
			Id:   agency.Id,
			Name: agency.Name,
		},
	}
}

func (m *AgencyProfileAction) CheckAgentInviteLink(request *agencyprofile.CheckInviteLinkRequest) *agencyprofile.CheckInviteLinkResponse {

	users := m.UserRepository.ListByInviteToken(request.Token)

	if len(users) == 0 {

		return &agencyprofile.CheckInviteLinkResponse{
			ErrorCode: "invalid_token",
			Error:     "Invalid invite token.",
		}
	}

	user := users[0]
	var agency = m.AgencyRepository.Get(user.AgencyId)

	agent := &agencyprofile.AcceptInviteAgent{
		Id:        user.Id,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Phone:     user.Phone,
		Agency: &agencyprofile.AcceptInviteAgency{
			Id:   agency.Id,
			Name: agency.Name,
		},
	}

	if users[0].Status != repository.USER_STATUS_INVITED {

		return &agencyprofile.CheckInviteLinkResponse{
			ErrorCode: "activated",
			Error:     "Your account has already been activated.",
			Agent:     agent,
		}
	}

	return &agencyprofile.CheckInviteLinkResponse{
		Agent: agent,
	}
}
