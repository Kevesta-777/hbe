package events

type CarRentalBookingHoldConfirmationEvent struct {
	CarRentalBookingId int
	RequestedByUserId  int
}

func (m *CarRentalBookingHoldConfirmationEvent) GetEventType() EventType {
	return CarRentalBookingHoldConfirmationEventEnum
}
