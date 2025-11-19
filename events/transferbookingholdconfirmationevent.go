package events

type TransferBookingHoldConfirmationEvent struct {
	TransferBookingId int
	RequestedByUserId int
}

func (m *TransferBookingHoldConfirmationEvent) GetEventType() EventType {
	return TransferBookingHoldConfirmationEventEnum
}

