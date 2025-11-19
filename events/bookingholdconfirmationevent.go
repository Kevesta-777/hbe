package events

type BookingHoldConfirmationEvent struct {
	RequestedByUserId int
	BookingId         int
}

func (m *BookingHoldConfirmationEvent) GetEventType() EventType {
	return BookingHoldConfirmationEventEnum
}
