package events

type BookingFailedEvent struct {
	RequestedByUserId int
	BookingId         int
	Message           string
	Subject           string
}

func (m *BookingFailedEvent) GetEventType() EventType {
	return BookingFailedEventEnum
}
