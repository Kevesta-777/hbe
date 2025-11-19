package action

import (
	"roomres/model"
	"strings"
)

func (m *AgentAction) UpdateEmail(request *model.UpdateEmailRequest) string {

	valid := m.MfaAction.SubmitCode(request.MfaCode)
	if !valid {
		return "mfa_error"
	}
	error := m.UserRepository.UpdateEmail(request.UserId, request.AgencyId, strings.ToLower(request.Email))
	if error != nil {
		return "update_error"
	}
	return "success"
}

func (m *AgentAction) UpdatePassword(request *model.UpdatePasswordRequest) string {

	valid := m.MfaAction.SubmitCode(request.MfaCode)
	if !valid {
		return "mfa_error"
	}
	error := m.UserRepository.UpdatePasswordAfterMfa(request.UserId, request.AgencyId, request.NewPassword)
	if error != nil {
		return "update_error"
	}
	return "success"
}

func (m *AgentAction) SendEmailUpdateActionMfa() bool {

	return m.MfaAction.SendMfaActionCode()
}
