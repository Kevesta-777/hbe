package controller

import (
	"roomres/action"
	"roomres/action/auth"
	"roomres/model"
	"roomres/rrcontext"
)

type AgentExtendProfileController struct {
	Context *rrcontext.Context

	AgentExtendProfileAction *action.AgentExtendProfileAction
	AuthAction               *auth.AuthAction
}

func NewAgentExtendProfileController(context *rrcontext.Context) *AgentExtendProfileController {
	return &AgentExtendProfileController{
		Context:                  context,
		AgentExtendProfileAction: action.NewAgentExtendProfileAction(context),
		AuthAction:               auth.NewAuthAction(context),
	}
}

func (m *AgentExtendProfileController) AddAgentExtendProfile(request *model.UserProfileExtend) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)

	if user == nil || user.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgentExtendProfileAction.AddAgentExtendProfile(request),
		Error: nil,
	}
}

func (m *AgentExtendProfileController) GetAgentExtendProfile(request *model.UserProfileExtendRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)

	if user == nil || user.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgentExtendProfileAction.GetAgentExtendProfile(request),
		Error: nil,
	}
}

func (m *AgentExtendProfileController) ListState(request *model.StateRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.AgentExtendProfileAction.ListState(request),
		Error: nil,
	}
}
