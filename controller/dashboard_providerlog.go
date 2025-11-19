package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type ProviderlogController struct {
	Context           *rrcontext.Context
	ProviderlogAction *action.ProviderlogAction
}

func NewProviderlogController(context *rrcontext.Context) *ProviderlogController {
	return &ProviderlogController{
		Context:           context,
		ProviderlogAction: action.NewProviderlogAction(context),
	}
}

func (m *ProviderlogController) GetProviderlogs(request *model.ProviderlogSearch) *JsonResponse {

	// if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
	// 	return &JsonResponse{
	// 		Error: &JsonResponseError{Message: "Operation is not allowed"},
	// 	}
	// }

	return &JsonResponse{
		Body:  m.ProviderlogAction.GetProviderlogs(request),
		Error: nil,
	}
}

func (m *ProviderlogController) GetProviderActionLog(request *model.ProviderActionLogSearch) *JsonResponse {

	return &JsonResponse{
		Body:  m.ProviderlogAction.GetProviderActionLog(request),
		Error: nil,
	}
}
