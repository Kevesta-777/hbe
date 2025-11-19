package controller

import (
	"roomres/model/loyalty"
)

func (m *AdminLoyaltyController) ListLoyaltyEarning(request *loyalty.LoyaltyReportSearch) *JsonResponse {

	loyaltyReports, totalCount, err := m.LoyaltyAction.ListLoyaltyEarning(request)

	if err == nil {
		return &JsonResponse{
			Body: &loyalty.LoyaltyEarningReportPage{
				Total:              totalCount,
				Offset:             request.Offset,
				PageSize:           request.Limit,
				LoyaltyEarningList: loyaltyReports,
			},
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}
}

func (m *AdminLoyaltyController) CreateLoyaltyEarning(loyaltyEarning *loyalty.LoyaltyEarning) *JsonResponse {

	res := m.LoyaltyAction.CreateLoyaltyEarning(loyaltyEarning)

	return &JsonResponse{
		Body: res,
	}
}

func (m *AdminLoyaltyController) UpdateLoyaltyEarning(loyaltyEarning *loyalty.LoyaltyEarning) *JsonResponse {

	loyaltyEarning = m.LoyaltyAction.UpdateLoyaltyEarning(loyaltyEarning)

	return &JsonResponse{
		Body: loyaltyEarning,
	}
}
