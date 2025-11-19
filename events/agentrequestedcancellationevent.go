package events

type AgentRequestedCancellationEvent struct {

  RequestedByUserId int
  BookingId int
}

func (m *AgentRequestedCancellationEvent)  GetEventType() EventType {
  return AgentRequestedCancellationEventEnum
}
