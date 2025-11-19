package events

type CarRentalBookingDeferConfirmationEvent struct {
	CarRentalBookingId int
	RequestedByUserId  int
}

func (m *CarRentalBookingDeferConfirmationEvent) GetEventType() EventType {
	return CarRentalBookingDeferConfirmationEventEnum
}
