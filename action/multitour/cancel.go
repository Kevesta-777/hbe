package multitour

import (
	"roomres/bokun"
	"roomres/model"
	"roomres/repository"
)

func (m *MultiTourAction) CancelMultiTour(booking *repository.Booking) *model.BookingCancelResponse {

	multitourBooking, err := model.NewMultiTourBookingDbFromBooking(booking)

	if err != nil {

		return &model.BookingCancelResponse{}
	}

	err, bookingCancellationResponse := m.BokunApiClient.CancelBooking(&bokun.CancelBookingRequest{
		ConfirmationCode: multitourBooking.Details.BookingDetail.ConfirmationCode,
		Body: &bokun.CancelBooking{
			Note:   "Cancel by Room-Res",
			Notify: true,
			Refund: true,
		},
	}, booking.BookingId)

	multitourBooking.Details.CancellationResponse = bookingCancellationResponse

	multitourBooking.UpdateMultiTourDetailsBookingData()

	if bookingCancellationResponse.Message == "OK" || bookingCancellationResponse.Message == "Booking is not confirmed." {
		return &model.BookingCancelResponse{Success: 1}
	}

	return &model.BookingCancelResponse{}
}
