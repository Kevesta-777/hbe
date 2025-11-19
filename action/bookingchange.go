package action

import (
	"roomres/model"
)

func (m *BookingAction) ChangeBooking(request *model.BookingChangeRequest) *model.BookingChangeResponse {

	booking := m.BookingRepository.Get(request.BookingId)

	booking.BookingGroupCode = request.ItineraryCode

	m.BookingRepository.Save(booking)

	return &model.BookingChangeResponse{BookingId: booking.BookingId, ItineraryCode: booking.BookingGroupCode}
}
