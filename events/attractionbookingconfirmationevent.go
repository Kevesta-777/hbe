package events

type AttractionBookingConfirmationEvent struct {
	AttractionBookingId             int
	RequestedByUserId               int
	BookingStatusBeforeConfirmation int
}

func (m *AttractionBookingConfirmationEvent) GetEventType() EventType {
	return AttractionBookingConfirmationEventEnum
}
