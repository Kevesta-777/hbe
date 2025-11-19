package events

type AttractionBookingCancellationEvent struct {
	AttractionBookingId int
}

func (m *AttractionBookingCancellationEvent) GetEventType() EventType {
	return AttractionBookingCancellationEventEnum
}
