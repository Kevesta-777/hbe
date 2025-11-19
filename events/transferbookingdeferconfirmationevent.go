package events

type TransferBookingDeferConfirmationEvent struct {
	TransferBookingId int
	RequestedByUserId int
}

func (m *TransferBookingDeferConfirmationEvent) GetEventType() EventType {
	return TransferBookingDeferConfirmationEventEnum
}

