package action

import (
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) CreateTransferItinerary(itineraryRequest *model.TransferItineraryRequest) (*repository.Itinerary, error) {

	/*validationResult := m.ValidateBookingRequest(itineraryRequest.BookingRequest)

	if !validationResult.Success {
		return nil, errors.New("Validation Error")
	}*/

	if itineraryRequest.UseTemplate {
		itinerary, _ := m.CreateItineraryFirstTransfer(itineraryRequest, repository.BookingStatusItineraryTemplateDraft)
		return itinerary, nil
	} else {
		itinerary, _ := m.CreateItineraryFirstTransfer(itineraryRequest, repository.BookingStatusItineraryDraft)
		return itinerary, nil
	}
}
