package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type MfaController struct {
	Context              *rrcontext.Context
	MfaAction            *action.MfaAction
	GeneralBookingAction *action.GeneralBookingAction
}

func NewMfaController(context *rrcontext.Context) *MfaController {
	return &MfaController{
		Context:              context,
		MfaAction:            action.NewMfaAction(context),
		GeneralBookingAction: action.NewGeneralBookingAction(context),
	}
}

func (m *MfaController) SendCode() *JsonResponse {

	res := m.MfaAction.SendCode()
	return &JsonResponse{
		Body: res,
	}
}

func (m *MfaController) SubmitCode(request *model.SubmitCodeRequest) *JsonResponse {

	res := m.MfaAction.SubmitCode(request.Code)
	return &JsonResponse{
		Body: res,
	}
}
