package action

import (
	"roomres/events"
	"roomres/repository"
	"roomres/utils"
)

func (m *ItineraryAction) CancelTransfer(request *repository.ItineraryBookingRequest) *repository.Itinerary {

	transferBooking := m.TransferBookingRepository.Get(request.BookingId)

	itineraryRaw := m.BookingItineraryRepository.Get(request.ItineraryId)

	//update record

	if itineraryRaw.Status == repository.ItineraryStatusHold || itineraryRaw.Status == repository.ItineraryStatusDeferred {
		transferBooking.Status = repository.BookingStatusItineraryReadyToAutoCancel
	} else {
		transferBooking.Status = repository.TransferBookingStatusRequestCancellation
	}

	transferBooking.CancelledAt = utils.GetCurrentLocalCompanyTime()

	m.TransferBookingRepository.Save(transferBooking)

	m.RefreshItineraryByItineraryId(request.ItineraryId)

	itinerary := m.GetItinerary(request.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	m.EventAction.RaiseEvent(&events.TransferBookingCancellationEvent{
		TransferBookingId: transferBooking.Id,
	})

	return itinerary
}
