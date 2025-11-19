package events

type HoldFinalizationEvent struct {
	RequestedByUserId int
	BookingId         int
}

func (m *HoldFinalizationEvent) GetEventType() EventType {
	return HoldFinalizationEventEnum
}
