package events

type CarRentalBookingCancellationEvent struct {
	CarRentalBookingId int
}

func (m *CarRentalBookingCancellationEvent) GetEventType() EventType {
	return CarRentalBookingCancellationEventEnum
}
