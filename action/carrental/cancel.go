package carrental

import (
	"roomres/model"
	// "roomres/model/carrental"
	"roomres/repository"
)

func (m *CarRentalAction) CancelCarRental(booking *repository.Booking) *model.BookingCancelResponse {

	carrentalBooking, err := model.NewCarRentalBookingDbFromBooking(booking)

	if err != nil {
		return &model.BookingCancelResponse{}
	}

	if carrentalBooking.Details.ConfirmationResponse == nil || carrentalBooking.Details.ConfirmationResponse.VehResRSCore.VehReservation == nil || len(carrentalBooking.Details.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.ConfIDs) == 0 {
		return &model.BookingCancelResponse{}
	}

	idContext := carrentalBooking.Details.ConfirmationResponse.VehResRSCore.VehReservation.VehSegmentCore.ConfIDs[0].ID_Context
	bookingCancellationResponse := m.CarRentalClient.CancelBooking(idContext, carrentalBooking.Details.BookingRequest.Lastname, booking.BookingId)

	if bookingCancellationResponse == nil {

		return &model.BookingCancelResponse{}
	}

	carrentalBooking.Details.CancellationResponse = bookingCancellationResponse

	carrentalBooking.UpdateCarRentalDetailsBookingData()

	if bookingCancellationResponse.VehCancelRSCore != nil && bookingCancellationResponse.VehCancelRSCore.CancelStatus == "Cancelled" {
		return &model.BookingCancelResponse{Success: 1}
	}

	return &model.BookingCancelResponse{}
}
