package action

import (
	"errors"
	"fmt"
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) AddTransferBookingToItinerary(itineraryRequest *model.TransferItineraryRequest) (*repository.Itinerary, error) {

	fmt.Printf("itinerary request   %v\n", *itineraryRequest)

	itineraryRecord := m.BookingItineraryRepository.Get(itineraryRequest.BookingRequest.ItineraryId)

	if itineraryRecord.Status != repository.ItineraryStatusCreated && itineraryRecord.Status != repository.ItineraryStatusTemplateDraft {
		return nil, errors.New("Unable to add booking to a Processed Itinerary")
	}

	itineraryRequest.BookingRequest.ItineraryId = itineraryRecord.Id
	itineraryRequest.BookingRequest.ItineraryCode = itineraryRecord.Code

	status := repository.BookingStatusItineraryDraft
	if itineraryRequest.UseTemplate {
		status = repository.BookingStatusItineraryTemplateDraft
	}
	booking := m.TransferAction.CreateTransferBooking(itineraryRequest.BookingRequest, status)
	m.TransferBookingRepository.Save(booking)
	m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.Id}})

	err := m.RefreshTransferBooking(booking)

	if err != nil {

		// set booking in deleted ( or failed ) status

		return nil, err
	}

	m.RefreshItineraryByItineraryId(itineraryRequest.BookingRequest.ItineraryId)

	itinerary := m.GetItinerary(itineraryRequest.BookingRequest.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	//itinerary.TotalChargeAmount = itinerary.Total
	m.SaveItinerary(itinerary)

	//itinerary = m.RecalculateItinerary(itinerary)

	return itinerary, nil
}
