package controller

import (
	"roomres/model"
)

func (m *ItineraryController) CreateHotelPayBooking(bookingRequest *model.HotelPayBookingRequest) *JsonResponse {

	if bookingRequest.AgencyId != m.Context.Agency.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	booking, err := m.ItineraryAction.CreateHotelPayBooking(bookingRequest)

	return &JsonResponse{
		Body:  booking,
		Error: GenerateJsonError(err),
	}
}
