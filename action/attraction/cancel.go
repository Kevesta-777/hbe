package attraction

import (
	"roomres/model"
	"roomres/model/attraction"
	"roomres/repository"
)

func(m *AttractionAction) CancelAttraction(booking *repository.Booking) *model.BookingCancelResponse {

	attractionBooking, err := model.NewAttractionBookingDbFromBooking(booking)

	if err != nil {

		return &model.BookingCancelResponse{}
	}

	errCancellation, bookingCancellationResponse := m.AttractionClient.BookingCancel(&attraction.CancelRequest{
		ClientReference: attractionBooking.Booking.ProviderBookingRef,
		Language:        "en",
	})

	if errCancellation != nil {

		return &model.BookingCancelResponse{}
	}

	attractionBooking.Details.CancellationResponse = bookingCancellationResponse

	attractionBooking.UpdateAttractionDetailsBookingData()

	if bookingCancellationResponse.Booking != nil && bookingCancellationResponse.Booking.Status == "CANCELLED" {
		return &model.BookingCancelResponse{Success: 1}
	}

	return &model.BookingCancelResponse{}
}
