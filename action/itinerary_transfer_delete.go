package action

import (
	"roomres/repository"
)

func (m *ItineraryAction) DeleteItineraryTransfer(itineraryTransferRequest *repository.ItineraryBookingRequest) (*repository.Itinerary, error) {

	transfer := m.TransferBookingRepository.Get(itineraryTransferRequest.BookingId)

	transfer.ItineraryId = 0
	transfer.Status = repository.BookingStatusItineraryDeleted

	m.TransferBookingRepository.Save(transfer)

	m.RefreshItineraryByItineraryId(itineraryTransferRequest.ItineraryId)

	itinerary := m.GetItinerary(itineraryTransferRequest.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) DeleteTransfer(request *repository.ItineraryBookingRequest) *repository.Itinerary {

	transferBooking := m.TransferBookingRepository.Get(request.BookingId)

	//update record
	transferBooking.ItineraryId = 0
	transferBooking.Status = repository.TransferBookingStatusItineraryDeleted
	m.TransferBookingRepository.Save(transferBooking)

	m.RefreshItineraryByItineraryId(request.ItineraryId)

	itinerary := m.GetItinerary(request.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	m.SaveItinerary(itinerary)

	itinerary = m.GetItinerary(request.ItineraryId)

	return itinerary
}
