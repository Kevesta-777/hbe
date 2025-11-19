package action

import (
	"encoding/json"
	"log"
	"roomres/action/listener"
	"roomres/events"
	"roomres/rrcontext"
)

type EventAction struct {
	Context *rrcontext.Context

	ListenerAction *listener.ListenerAction
}

func NewEventAction(context *rrcontext.Context) *EventAction {

	return &EventAction{
		Context:        context,
		ListenerAction: listener.NewListenerAction(context),
	}
}

func (m *EventAction) RaiseEvent(event events.IEvent) {

	payload, err := json.Marshal(event)

	if err != nil {
		log.Fatal(err)
	}

	intervalEvent := &events.Event{
		EventType: event.GetEventType(),
		Payload:   string(payload),
	}

	m.ListenerAction.ReceiveEvent(intervalEvent)
}
