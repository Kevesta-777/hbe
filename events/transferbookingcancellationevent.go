package events

type TransferBookingCancellationEvent struct {
	TransferBookingId int
}

func (m *TransferBookingCancellationEvent) GetEventType() EventType {
	return TransferBookingCancellationEventEnum
}
