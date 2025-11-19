package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *ItineraryAction) HoldItineraryByAdmin(heldFailedItineraryRequest *model.HeldFailedItineraryRequest) *repository.Itinerary {

	fmt.Printf("Itinerary hold by admin: %v \n", heldFailedItineraryRequest)

	itinerary := m.LoadItinerary(heldFailedItineraryRequest.ItineraryId)
	if heldFailedItineraryRequest.BookingStatus == repository.BookingStatusItineraryHold {
		itinerary.Status = repository.ItineraryStatusHold
	} else {
		itinerary.Status = repository.ItineraryStatusDeferred
	}

	itinerary.HoldAt = utils.NullTime{Valid: true, Time: time.Now().UTC()}
	m.BookingItineraryRepository.Save(itinerary)
	itinerary = m.GetItinerary(itinerary.Id)
	itinerary = m.RecalculateItinerary(itinerary)
	m.SaveItinerary(itinerary)

	return itinerary
}
