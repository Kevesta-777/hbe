package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type PendoController struct {
	Context     *rrcontext.Context
	PendoAction *action.PendoAction
}

func NewPendoController(context *rrcontext.Context) *PendoController {
	return &PendoController{
		Context:     context,
		PendoAction: action.NewPendoAction(context),
	}
}

func (m *PendoController) CheckUserTracking(request *model.CheckUserTrackingRequest) *JsonResponse {

	if request.AgencyId == 0 || request.UserId == 0 {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.PendoAction.CheckUserTracking(request),
		Error: nil,
	}
}
