package events

type MultiTourBookingDeferConfirmationEvent struct {
	MultiTourBookingId              int
	RequestedByUserId               int
	BookingStatusBeforeConfirmation int
}

func (m *MultiTourBookingDeferConfirmationEvent) GetEventType() EventType {
	return MultiTourBookingDeferConfirmationEventEnum
}
