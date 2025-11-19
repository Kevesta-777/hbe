package controller

import "roomres/model"

func (m *ItineraryController) GetCustomerQuotes(request *model.RequestItineraryCustomerQuotes) *JsonResponse {
	if request.AgencyId != m.Context.Agency.Id || request.UserId == 0 {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Invalid Access"},
		}
	}

	ret, err := m.ItineraryCustomerQuotesAction.GetCustomerQuotes(request)

	return &JsonResponse{
		Body:  ret,
		Error: GenerateJsonError(err),
	}
}

func (m *ItineraryController) ChangeQuota(request *model.RequestUpdateQuota) *JsonResponse {
	if request.AgencyId != m.Context.Agency.Id || request.UserId == 0 {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Invalid Access"},
		}
	}

	err := m.ItineraryCustomerQuotesAction.ChangeQuota(request)

	return &JsonResponse{
		Error: GenerateJsonError(err),
	}
}
