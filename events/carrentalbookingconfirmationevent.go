package events

type CarRentalBookingConfirmationEvent struct {
	CarRentalBookingId              int
	RequestedByUserId               int
	BookingStatusBeforeConfirmation int
}

func (m *CarRentalBookingConfirmationEvent) GetEventType() EventType {
	return CarRentalBookingConfirmationEventEnum
}
