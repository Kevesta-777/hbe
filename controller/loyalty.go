package controller

import (
	"roomres/action"
	loyalty2 "roomres/action/loyalty"
	"roomres/model"
	"roomres/model/loyalty"
	"roomres/rrcontext"
)

type LoyaltyController struct {
	Context       *rrcontext.Context
	LoyaltyAction *loyalty2.LoyaltyAction
	BookingAction *action.BookingAction
}

func NewLoyaltyController(context *rrcontext.Context) *LoyaltyController {
	return &LoyaltyController{
		Context:       context,
		LoyaltyAction: loyalty2.NewLoyaltyAction(context),
		BookingAction: action.NewBookingAction(context),
	}
}

func (m *LoyaltyController) GetUserLoyaltyInfo(request *model.LoyaltyInfoRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.LoyaltyAction.GetUserLoyaltyInfo(request),
		Error: nil,
	}
}

func (m *LoyaltyController) GetHotelLoyaltyInfo(request *model.LoyaltyHotelRequest) *JsonResponse {

	if request.Context.AgencyId != m.Context.Agency.Id || request.Context.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	//fmt.Printf("1>>>>>> %v \n", *request)

	r := m.LoyaltyAction.GetHotelLoyaltyInfo(request)

	//fmt.Printf("2>>>>>> %v \n", *r)

	return &JsonResponse{
		Body:  r,
		Error: nil,
	}
}

func (m *LoyaltyController) GetLoyaltyDashboard(request *loyalty.DashboardRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	r := m.LoyaltyAction.GetLoyaltyDashboard(request)

	return &JsonResponse{
		Body:  r,
		Error: nil,
	}
}

func (m *LoyaltyController) GetLoyaltyDashboardByLimit(request *loyalty.DashboardRequestByLimit) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	r := m.LoyaltyAction.GetLoyaltyDashboardByLimit(request)

	return &JsonResponse{
		Body:  r,
		Error: nil,
	}
}

func (m *LoyaltyController) PreserveBookingScope(request *model.SingleBookingScopeRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	r := m.BookingAction.PreserveBookingsLoyaltyScopeSingleBooking(request)

	return &JsonResponse{
		Body:  r,
		Error: nil,
	}
}
