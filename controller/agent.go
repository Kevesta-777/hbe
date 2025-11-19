package controller

import (
	"roomres/action"
	"roomres/action/auth"
	"roomres/model"
	php "roomres/model/php"
	"roomres/rrcontext"
)

type AgentController struct {
	Context *rrcontext.Context

	AgentAction     *action.AgentAction
	AuthAction      *auth.AuthAction
	LegacyPhpAction *action.LegacyPhpAction
}

func NewAgentController(context *rrcontext.Context) *AgentController {
	return &AgentController{
		Context:         context,
		AgentAction:     action.NewAgentAction(context),
		AuthAction:      auth.NewAuthAction(context),
		LegacyPhpAction: action.NewLegacyPhpAction(context),
	}
}

func (m *AgentController) GetAgent(request *model.AgentSearchRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.Id)

	if user == nil || user.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgentAction.GetAgent(request),
		Error: nil,
	}
}

func (m *AgentController) UpdateAgent(request *model.PermissionRequest) *JsonResponse {

	var user = m.AuthAction.GetUser(request.UserId)

	if user == nil || user.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.AgentAction.UpdateAgent(request),
		Error: nil,
	}
}

func (m *AgentController) GetMatrix(request *model.UserMatrixRequest) *model.UserMatrixResponse {

	return m.AgentAction.GetMatrix(request)
}

func (m *AgentController) GetAgencyUsers(request *model.UserSearchRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.AgentAction.GetAgencyUsers(request),
		Error: nil,
	}
}

func (m *AgentController) GetAgencyUsersWithAdmin() *JsonResponse {

	return &JsonResponse{
		Body:  m.AgentAction.GetAgencyUsersWithAdmin(),
		Error: nil,
	}
}

func (m *AgentController) SendPasswordResetEmail(request *php.AgentPasswordResetEmailRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.LegacyPhpAction.SendPasswordReset(request),
		Error: nil,
	}
}
