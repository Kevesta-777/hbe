package events

type TransferBookingConfirmationEvent struct {
	TransferBookingId               int
	RequestedByUserId               int
	BookingStatusBeforeConfirmation int
}

func (m *TransferBookingConfirmationEvent) GetEventType() EventType {
	return TransferBookingConfirmationEventEnum
}
