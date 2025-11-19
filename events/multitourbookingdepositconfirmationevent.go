package events

type MultiTourBookingDepositConfirmationEvent struct {
	MultiTourBookingId              int
	RequestedByUserId               int
	BookingStatusBeforeConfirmation int
}

func (m *MultiTourBookingDepositConfirmationEvent) GetEventType() EventType {
	return MultiTourBookingDepositConfirmationEventEnum
}
