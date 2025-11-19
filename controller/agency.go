package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type AgencyController struct {
	Context *rrcontext.Context

	AgencyAction *action.AgencyAction
}

func NewAgencyController(context *rrcontext.Context) *AgencyController {
	return &AgencyController{
		Context:      context,
		AgencyAction: action.NewAgencyAction(context),
	}
}

func (m *AgencyController) GetAgencies(request *model.AgencySearchRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.AgencyAction.GetAgencies(request),
		Error: nil,
	}
}
