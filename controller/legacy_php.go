package controller

import (
	"roomres/action"
	"roomres/model/php"
	"roomres/rrcontext"
)


type LegacyPhpController struct {
	Context *rrcontext.Context

	LegacyPhpAction *action.LegacyPhpAction
}

func NewLegacyPhpController(context *rrcontext.Context) *LegacyPhpController {
	return &LegacyPhpController{
		Context:         context,
		LegacyPhpAction: action.NewLegacyPhpAction(context),
	}
}

func (m *LegacyPhpController) SendBookingConfirmation(request *php.BookingConfirmationRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.LegacyPhpAction.SendBookingConfirmation(request),
		Error: nil,
	}
}

func (m *LegacyPhpController) SendAgencyRegistration(request *php.AgencyRegistrationEmailRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.LegacyPhpAction.SendAgencyRegistration(request),
		Error: nil,
	}
}

func (m *LegacyPhpController) SendAgentInvite(request *php.AgentInviteEmailRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.LegacyPhpAction.SendAgentInvite(request),
		Error: nil,
	}
}

func (m *LegacyPhpController) SendPasswordReset(request *php.AgentPasswordResetEmailRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.LegacyPhpAction.SendPasswordReset(request),
		Error: nil,
	}
}