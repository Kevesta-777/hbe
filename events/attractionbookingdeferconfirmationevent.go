package events

type AttractionBookingDeferConfirmationEvent struct {
	AttractionBookingId int
	RequestedByUserId   int
}

func (m *AttractionBookingDeferConfirmationEvent) GetEventType() EventType {
	return AttractionBookingDeferConfirmationEventEnum
}
