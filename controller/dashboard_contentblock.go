package controller

import (
	"roomres/model"
)

func (m *DashboardController) GetContentBlock(request *model.ContentBlockRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.DashboardAction.GetContentBlock(request),
		Error: nil,
	}
}
