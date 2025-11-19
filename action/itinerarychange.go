package action

import (
	"errors"
	"roomres/model"
)

func (m *ItineraryAction) ChangeItinerary(request *model.ItineraryChangeRequest) (*model.ItineraryChangeResponse, error) {

	//itinerary := m.BookingItineraryRepository.Get(request.Id)

	itinerary := m.LoadItinerary(request.Id)

	itinerary.Code = request.Code

	err := m.BookingItineraryRepository.Save(itinerary)

	if err != nil {
		return nil, errors.New("Failed to update Itinerary Code")
	}

	/*
	for _, booking := range itinerary.Bookings {

		booking.BookingGroupCode = request.Code

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.TransferBookings {

		booking.ItineraryCode = request.Code

		m.TransferBookingRepository.Save(booking)
	}


	for _, booking := range itinerary.AttractionBookings {

		booking.BookingGroupCode = request.Code

		m.BookingRepository.Save(booking)
	}*/

	m.BookingRepository.UpdateBookingGroupCodeByItineraryId(itinerary.Id, request.Code, m.LoadItineraryStatuses())


	return &model.ItineraryChangeResponse{Id: itinerary.Id}, nil
}
