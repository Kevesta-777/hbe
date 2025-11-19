package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type DashboardController struct {
	Context         *rrcontext.Context
	DashboardAction *action.DashboardAction
}

func NewDashboardController(context *rrcontext.Context) *DashboardController {
	return &DashboardController{
		Context:         context,
		DashboardAction: action.NewDashboardAction(context),
	}
}

func (m *DashboardController) GetDashboardInfo(request *model.DashboardRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.DashboardAction.GetDashboardInfo(request),
		Error: nil,
	}
}
