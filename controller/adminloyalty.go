package controller

import (
	"roomres/action"
	loyalty2 "roomres/action/loyalty"
	"roomres/model/loyalty"
	"roomres/rrcontext"
)

type AdminLoyaltyController struct {
	Context       *rrcontext.Context
	LoyaltyAction *loyalty2.LoyaltyAction
	BookingAction *action.BookingAction
}

func NewAdminLoyaltyController(context *rrcontext.Context) *AdminLoyaltyController {
	return &AdminLoyaltyController{
		Context:       context,
		LoyaltyAction: loyalty2.NewLoyaltyAction(context),
		BookingAction: action.NewBookingAction(context),
	}
}

func (m *AdminLoyaltyController) GetAdminLoyalty(request *loyalty.AdminLoyaltyRequest) *JsonResponse {

	r := m.LoyaltyAction.GetAdminLoyalty(request)

	return &JsonResponse{
		Body:  r,
		Error: nil,
	}
}

func (m *AdminLoyaltyController) ListLoyaltyReport(request *loyalty.LoyaltyReportSearch) *JsonResponse {

	loyaltyReports, loyaltyReportsTotal, totalCount, err := m.LoyaltyAction.ListLoyaltyReport(request)

	if err == nil {
		return &JsonResponse{
			Body: &loyalty.LoyaltyReportPage{
				Total:              totalCount,
				Offset:             request.Offset,
				PageSize:           request.Limit,
				LoyaltyReportList:  loyaltyReports,
				LoyaltyReportTotal: loyaltyReportsTotal,
			},
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}
}
