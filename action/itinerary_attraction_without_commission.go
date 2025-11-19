package action

import (
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) BookAttractionsWithoutCommission(itinerary *repository.Itinerary, status int) (attractionConfirmations []*model.AttractionBookingConfirmation, allConfirmed bool) {

	allConfirmed = true

	for _, attractionBooking := range itinerary.AttractionBookings {

		attractionBookingDb, err := model.NewAttractionBookingDbFromBooking(attractionBooking)

		if err != nil {
			// do something
			continue
		}

		attractionConfirmations = append(attractionConfirmations, &model.AttractionBookingConfirmation{Booking: attractionBookingDb})
	}

	for _, attractionConfirmation := range attractionConfirmations {

		attractionConfirmation.Booking = m.AttractionAction.ConfirmAttractionWithoutCommission(attractionConfirmation.Booking)

		if !attractionConfirmation.Booking.Details.IsConfirmed() {

			allConfirmed = false

			//failed attraction booking

			attractionConfirmation.Failed = true

			break
		} else {

			attractionConfirmation.Confirmed = true

			attractionConfirmation.Booking.Booking.Status = status

			m.BookingRepository.Save(attractionConfirmation.Booking.Booking)
		}
	}

	return
}
