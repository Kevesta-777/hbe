package controller

import (
	"roomres/action"
	"roomres/rrcontext"

	rrmodel "roomres/model"
)

type UsersTimecountController struct {
	Context *rrcontext.Context

	UsersTimecountAction *action.UsersTimecountAction
}

func NewUsersTimecountController(context *rrcontext.Context) *UsersTimecountController {
	return &UsersTimecountController{
		Context: context,

		UsersTimecountAction: action.NewUsersTimecountAction(context),
	}
}

func (m *UsersTimecountController) ListAll(request *rrmodel.UsersTimecountSearchRequest) *JsonResponse {

	dashboardreports := m.UsersTimecountAction.ListAll(request)

	return &JsonResponse{
		Body: dashboardreports,
	}
}
