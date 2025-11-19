package events

type BookingDeferConfirmationEvent struct {
	RequestedByUserId int
	BookingId         int
}

func (m *BookingDeferConfirmationEvent) GetEventType() EventType {
	return BookingDeferConfirmationEventEnum
}
