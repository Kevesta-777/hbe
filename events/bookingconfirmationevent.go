package events

type BookingConfirmationEvent struct {
	RequestedByUserId               int
	BookingId                       int
	BookingStatusBeforeConfirmation int
}

func (m *BookingConfirmationEvent) GetEventType() EventType {
	return BookingConfirmationEventEnum
}
