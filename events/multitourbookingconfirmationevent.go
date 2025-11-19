package events

type MultiTourBookingConfirmationEvent struct {
	MultiTourBookingId              int
	RequestedByUserId               int
	BookingStatusBeforeConfirmation int
}

func (m *MultiTourBookingConfirmationEvent) GetEventType() EventType {
	return MultiTourBookingConfirmationEventEnum
}
