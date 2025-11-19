package events

type MultiTourBookingHoldConfirmationEvent struct {
	MultiTourBookingId int
	RequestedByUserId  int
}

func (m *MultiTourBookingHoldConfirmationEvent) GetEventType() EventType {
	return MultiTourBookingHoldConfirmationEventEnum
}
