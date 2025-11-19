package controller

import "roomres/model"

func (m *ItineraryController) UpdateGuestTotalPrice(request *model.RequestItineraryUpdateGuestTotalPrice) *JsonResponse {
	if request.AgencyId != m.Context.Agency.Id || request.UserId == 0 {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Invalid Access"},
		}
	}

	var booking = m.BookingAction.GetBooking(request.BookingId)

	if booking == nil || booking.AgencyId != request.AgencyId {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Invalid Access"},
		}
	}

	ret := m.ItineraryAction.UpdateGuestTotalPrice(request)

	return &JsonResponse{
		Body: ret,
	}
}
