package action

import (
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) DeleteItinerary(request *model.ItineraryDeleteRequest) *model.ItineraryDeleteResponse {

	itinerary := m.BookingItineraryRepository.Get(request.Id)

	var statuses = []int{
		repository.BookingStatusHeld,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusConfirmed,
		repository.BookingStatusDepositTaken,
		repository.BookingStatusItineraryDeferredNew,
		repository.BookingStatusItineraryHoldNew,
		repository.BookingStatusItineraryHoldPending,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusNew,
		repository.BookingStatusDepositTaken,
	}
	numBookings := m.BookingRepository.CountByItineraryIdAndStatus(request.Id, statuses)

	if numBookings > 0 {
		return &model.ItineraryDeleteResponse{
			Id:           0,
			Unsuccessful: "Cannot delete an Itinerary with valid or in-progress bookings. Please contact support.",
		}
	}

	itinerary.Status = repository.ItineraryStatusDeleted

	m.BookingItineraryRepository.Save(itinerary)

	return &model.ItineraryDeleteResponse{Id: itinerary.Id}
}

func (m *ItineraryAction) DeleteItineraryTemplate(request *model.ItineraryDeleteRequest) *model.ItineraryDeleteResponse {
	//Endpoint disabled, as page no longer exists. Template deletion is done with /itinerary/delete instead
	itinerary := m.BookingItineraryRepository.Get(request.Id)
	itinerary.Status = repository.ItineraryStatusTemplateDeleted

	//m.BookingItineraryRepository.Save(itinerary)

	return &model.ItineraryDeleteResponse{Id: itinerary.Id}
}
