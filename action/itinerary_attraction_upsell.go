package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"time"
)

func (m *ItineraryAction) CreateAttractionUpsell(request *model.AttractionUpsellRequest) (error, *repository.EventSchedule) {
	//create custom quote from itinerary hotel
	itinerary := m.LoadConfirmedItinerary(request.ItineraryId)
	if itinerary == nil {
		return fmt.Errorf("Itinerary not found"), nil
	}

	if len(itinerary.Bookings) == 0 {
		return fmt.Errorf("Itinerary must include hotel booking."), nil
	}

	//check first checkin
	if itinerary.FirstCheckIn.Time.Before(time.Now().AddDate(0, 0, 7)) {
		return fmt.Errorf("Itinerary's first check in must be 1 week later."), nil
	}

	event := m.EventScheduleRepository.Save(&repository.EventSchedule{
		EventTypeId: repository.AttractionUpsellEvent,
		ObjectId:    itinerary.Id,
		EventStatus: repository.EventStatusActive,
		EventAt:     itinerary.FirstCheckIn.Time.AddDate(0, 0, -7),
		CreatedAt:   time.Now(),

		AttractionUpsellEventData: &repository.AttractionUpsellEventData{
			AgencyId:      request.AgencyId,
			UserId:        request.UserId,
			MerchPageId:   request.MerchPageId,
			BookingId:     itinerary.Bookings[0].BookingId,
			CustomerName:  request.Name,
			CustomerEmail: request.Email,
		},
	})

	return nil, event
}

func (m *ItineraryAction) CancelAttractionUpsell(request *model.CancelAttractionUpsellRequest) error {

	event := m.EventScheduleRepository.Get(request.EventId)
	if event == nil {
		return fmt.Errorf("Wrong event cancellation request")
	}

	event.EventStatus = repository.EventStatusCancelled
	m.EventScheduleRepository.Save(event)

	return nil
}
