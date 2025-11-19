package listener

import (
	"roomres/events"
	"roomres/rrcontext"
)

type ListenerAction struct {
	Context *rrcontext.Context

	Subscriptions map[events.EventType][]func(context *rrcontext.Context) IListener
}

func NewListenerAction(context *rrcontext.Context) *ListenerAction {

	return &ListenerAction{
		Context: context,

		Subscriptions: Subscriptions,
	}
}

func (m *ListenerAction) ReceiveEvent(event *events.Event) {

	if funcs, ok := m.Subscriptions[event.EventType]; ok {

		for _, f := range funcs {

			if eventCreator, found := EventCreators[event.EventType]; found {

				customEvent := eventCreator([]byte(event.Payload))

				listener := f(m.Context)
				listener.ReceiveEvent(customEvent)
			}
		}
	}

}

type IListener interface {
	ReceiveEvent(event events.IEvent)
}
