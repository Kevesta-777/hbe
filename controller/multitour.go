package controller

import (
	"fmt"
	"roomres/action/multitour"
	"roomres/bokun"
	"roomres/model"
	"roomres/rrcontext"
)

type MultiTourController struct {
	Context         *rrcontext.Context
	MultiTourAction *multitour.MultiTourAction
}

func NewMultiTourController(context *rrcontext.Context) *MultiTourController {
	return &MultiTourController{
		Context:         context,
		MultiTourAction: multitour.NewMultiTourAction(context),
	}
}

func (m *MultiTourController) SearchMultiTour(request []*bokun.ActivityQuery) *JsonResponse {
	//check validation
	fmt.Println("SearchMultiTour")
	return &JsonResponse{
		Body:  m.MultiTourAction.SearchMultiTours(request),
		Error: nil,
	}
}

func (m *MultiTourController) GetTopRecommended(request *bokun.ActivityTopRecommendedRequest) *JsonResponse {
	//check validation
	fmt.Println("GetTopRecommended")
	return &JsonResponse{
		Body:  m.MultiTourAction.GetTopRecommended(request),
		Error: nil,
	}
}

func (m *MultiTourController) GetDetail(request *model.MultiTourDetailRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.GetDetail(request),
		Error: nil,
	}
}

func (m *MultiTourController) GetPrice(request *model.MultiTourPriceRequest) *JsonResponse {
	//check validation
	if request.From == "" || request.RateId == 0 || request.Adults == 0 {
		return &JsonResponse{
			Error: &JsonResponseError{
				Message: fmt.Sprintf("Invalid request data"),
			},
		}
	}

	return &JsonResponse{
		Body:  m.MultiTourAction.GetPrice(request),
		Error: nil,
	}
}

func (m *MultiTourController) GetAvailabilities(request *bokun.AvailabilitiesQuery) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.GetAvailabilities(request),
		Error: nil,
	}
}

func (m *MultiTourController) PrepareBooking(request []*bokun.ActivityBookingRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.PrepareBooking(request),
		Error: nil,
	}
}

func (m *MultiTourController) GetCartDetail(request *model.MultiTourCartDetailRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.GetCartDetail(request.CartId),
		Error: nil,
	}
}

func (m *MultiTourController) GetDestinations() *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.GetDestinations(),
		Error: nil,
	}
}

func (m *MultiTourController) ReserveAndPayBooking(request *bokun.ReservePayConfirmBookingRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.ReserveAndPayBooking(request),
		Error: nil,
	}
}

func (m *MultiTourController) ConfirmBooking(request *bokun.ConfirmBookingRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.ConfirmBooking(request),
		Error: nil,
	}
}

func (m *MultiTourController) PickupPlaces(id int) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.PickupPlaces(id),
		Error: nil,
	}
}

func (m *MultiTourController) GetCart(sessionId string) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.GetCart(sessionId),
		Error: nil,
	}
}

func (m *MultiTourController) CartAddActivity(request *bokun.CartAddActivityRequest) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.CartAddActivity(request),
		Error: nil,
	}
}

func (m *MultiTourController) GetCheckoutOptions(sessionId string) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.GetCart(sessionId),
		Error: nil,
	}
}

func (m *MultiTourController) GetBookingStatus(id string) *JsonResponse {
	//check validation

	return &JsonResponse{
		Body:  m.MultiTourAction.GetBookingStatus(id),
		Error: nil,
	}
}
