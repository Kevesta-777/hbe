package controller

import (
	"roomres/action"
	"roomres/model/unicaapi"
	"roomres/rrcontext"
)

type VerificationBookingController struct {
	Context *rrcontext.Context

	VerificationBookingAction *action.VerificationBookingAction
}

func NewVerificationBookingController(context *rrcontext.Context) *VerificationBookingController {
	return &VerificationBookingController{
		Context: context,

		VerificationBookingAction: action.NewVerificationBookingAction(context),
	}
}

func (m *VerificationBookingController) GetVerificationBookings(searchItem *unicaapi.VerificationBookingSearch) *JsonResponse {

	verificationBookings, totalCount, err := m.VerificationBookingAction.GetVerificationBookings(searchItem)

	if err == nil {
		return &JsonResponse{
			Body: &unicaapi.VerificationBookingPage{
				Total:                   totalCount,
				Offset:                  searchItem.Offset,
				PageSize:                searchItem.Limit,
				VerificationBookingList: verificationBookings,
			},
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

}

func (m *VerificationBookingController) GetVerificationBooking(verificationbooking *unicaapi.VerifiedBooking) *JsonResponse {

	verificationbooking = m.VerificationBookingAction.GetVerificationBooking(verificationbooking)

	return &JsonResponse{
		Body: verificationbooking,
	}
}

func (m *VerificationBookingController) CreateVerificationBooking(verificationbooking *unicaapi.VerifiedBooking) *JsonResponse {

	res := m.VerificationBookingAction.CreateVerificationBooking(verificationbooking)

	return &JsonResponse{
		Body: res,
	}
}

func (m *VerificationBookingController) UpdateVerificationBooking(verificationbooking *unicaapi.VerifiedBooking) *JsonResponse {

	verificationbooking = m.VerificationBookingAction.UpdateVerificationBooking(verificationbooking)

	return &JsonResponse{
		Body: verificationbooking,
	}
}
