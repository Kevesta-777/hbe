package events

type MultiTourBookingCancellationEvent struct {
	MultiTourBookingId int
}

func (m *MultiTourBookingCancellationEvent) GetEventType() EventType {
	return MultiTourBookingCancellationEventEnum
}
