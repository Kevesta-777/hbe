package events

type AttractionBookingHoldConfirmationEvent struct {
	AttractionBookingId int
	RequestedByUserId   int
}

func (m *AttractionBookingHoldConfirmationEvent) GetEventType() EventType {
	return AttractionBookingHoldConfirmationEventEnum
}
