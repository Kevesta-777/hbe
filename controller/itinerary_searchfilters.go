package controller

import (
	"roomres/model"
)

func (m *ItineraryController) SearchFilters(filterRequest *model.FilterRequest) *JsonResponse {

	if filterRequest.AgencyId != m.Context.Agency.Id || filterRequest.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}
	filterResponse := m.SearchFilterAction.GetSearchFilters(filterRequest)

	return &JsonResponse{
		Body: filterResponse,
	}
}
