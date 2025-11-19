package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type TransferController struct {
	Context              *rrcontext.Context
	TransferAction       *action.TransferAction
	GeneralBookingAction *action.GeneralBookingAction
}

func NewTransferController(context *rrcontext.Context) *TransferController {
	return &TransferController{
		Context:              context,
		TransferAction:       action.NewTransferAction(context),
		GeneralBookingAction: action.NewGeneralBookingAction(context),
	}
}

func (m *TransferController) SearchTransferDestinations(request *model.TransferDestinationSearchRequest) *JsonResponse {

	if request.Query == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.TransferAction.SearchTransferDestination(request.Query),
		Error: nil,
	}
}

func (m *TransferController) SearchTransfer(request *model.TransferSearchRequest) *JsonResponse {
	//check validation
	// FromType,FromCode,ToType,ToCode,TravelTime,Adults

	if request.FromType == "" || request.FromCode == "" || request.ToType == "" || request.ToCode == "" || request.TravelTime == "" || request.Adults <= 0 {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	if request.IsReturn && request.ReturnTime == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.TransferAction.SearchTransfer(request),
		Error: nil,
	}
}

func (m *TransferController) GetBooking(request *model.GetTransferBookingRequest) *JsonResponse {
	if request.BookingId == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}
	return &JsonResponse{
		Body:  m.TransferAction.GetBooking(request),
		Error: nil,
	}
}

func (m *TransferController) MakeBooking(request *model.TransferBookingRequest) *JsonResponse {
	return &JsonResponse{
		Body:  m.TransferAction.MakeBooking(request),
		Error: nil,
	}
}

func (m *TransferController) CancelBooking(request *model.TransferBookingCancelRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.TransferAction.CancelBooking(request),
		Error: nil,
	}
}

func (m *TransferController) CancelBookingInternal(request *model.TransferBookingCancelRequestInternal) *JsonResponse {

	return &JsonResponse{
		Body:  m.TransferAction.CancelBookingInternal(request),
		Error: nil,
	}
}

func (m *TransferController) UpdateBooking(request *model.TransferBookingUpdateRequest) *JsonResponse {
	return &JsonResponse{
		Body:  m.TransferAction.UpdateBooking(request),
		Error: nil,
	}
}

func (m *TransferController) GetAllRoutes(request *model.GetAllRoutesRequest) *JsonResponse {
	if request.Type == "" || request.Code == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.TransferAction.GetAllRoutes(request),
		Error: nil,
	}
}

func (m *TransferController) GetAllCountries() *JsonResponse {
	return &JsonResponse{
		Body:  m.TransferAction.GetAllCountries(),
		Error: nil,
	}
}

func (m *TransferController) GetAirportsByCountry(countryCode string) *JsonResponse {
	if countryCode == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.TransferAction.GetAirportsByCountry(countryCode),
		Error: nil,
	}
}

func (m *TransferController) GetAirport(airportCode string) *JsonResponse {
	if airportCode == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	return &JsonResponse{
		Body:  m.TransferAction.GetAirport(airportCode),
		Error: nil,
	}
}

func (m *TransferController) GetPickupLocations(request *model.GetLocationRequest) *JsonResponse {
	if request.Query == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	result, err := m.TransferAction.GetPickupLocations(request)

	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Failed to get result"},
		}
	}

	return &JsonResponse{
		Body:  result,
		Error: nil,
	}
}

func (m *TransferController) GetDropoffLocations(request *model.GetLocationRequest) *JsonResponse {
	if request.Query == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	result, err := m.TransferAction.GetDropoffLocations(request)

	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Failed to get result"},
		}
	}

	return &JsonResponse{
		Body:  result,
		Error: nil,
	}
}

func (m *TransferController) GetPickupLocations2(request *model.GetLocationRequest2) *JsonResponse {
	if request.Query == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	result := m.TransferAction.GetPickupLocations2(request)

	return &JsonResponse{
		Body:  result,
		Error: nil,
	}
}

func (m *TransferController) GetDropoffLocations2(request *model.GetLocationRequest2) *JsonResponse {
	if request.Query == "" {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	result := m.TransferAction.GetDropoffLocations2(request)

	return &JsonResponse{
		Body:  result,
		Error: nil,
	}
}

func (m *TransferController) MakeCoupon(request *model.TransferCouponRequest) *JsonResponse {

	var booking = m.GeneralBookingAction.BookingRepository.Get(request.BookingId)

	if booking == nil || booking.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	//coupon := m.TransferAction.MakeCoupon(request)
	coupon := m.GeneralBookingAction.GenerateCoupon(request.BookingId)

	return &JsonResponse{
		Body: coupon,
	}
}

func (m *TransferController) MakeTransferCouponForAdmin(request *model.TransferCouponRequest) *JsonResponse {

	transfer := m.TransferAction.TransferBookingRepository.Get(request.BookingId)

	if transfer == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	coupon := m.TransferAction.MakeCoupon(request)

	return &JsonResponse{
		Body: coupon,
	}
}

func (m *TransferController) ResendTransferConfirm(request *model.TransferConfirmRequest) *JsonResponse {

	transfer := m.TransferAction.TransferBookingRepository.Get(request.BookingId)

	if transfer == nil {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	coupon := m.TransferAction.ResendTransferConfirm(request)

	return &JsonResponse{
		Body: coupon,
	}
}
