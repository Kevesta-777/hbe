package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) ConfirmSingleTransfer(bookingRequest *repository.ConfirmSingleBookingRequest) *model.TransferBookingResult {

	fmt.Printf("Booking confirmation: %v \n", bookingRequest)
	booking := m.TransferBookingRepository.Get(bookingRequest.BookingId)
	bookingData := m.BookingRepository.Get(bookingRequest.BookingId)

	if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusNew {
		return nil
	}

	if booking.BookingReference != "" {
		return nil
	}

	if bookingData.PaymentRef == "" {
		return nil
	}

	bookingConfirmResult := m.TransferAction.ConfirmTransfer(booking)

	// if bookingConfirmResult.Error == "" {
	// 	booking.Status = repository.BookingStatusConfirmed

	// 	m.TransferBookingRepository.Save(booking)
	// 	m.EventAction.RaiseEvent(
	// 		&events.TransferBookingConfirmationEvent{
	// 			TransferBookingId: booking.Id,
	// 			RequestedByUserId: bookingRequest.UserId,
	// 		},
	// 	)
	// 	return bookingConfirmResult
	// }
	return bookingConfirmResult
}
