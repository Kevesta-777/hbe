package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type AgentAttractionBookingHoldConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentAttractionBookingHoldConfirmationEmailListener(context *rrcontext.Context) *AgentAttractionBookingHoldConfirmationEmailListener {
	return &AgentAttractionBookingHoldConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentAttractionBookingHoldConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	bookingHoldConfirmationEvent := event.(*events.AttractionBookingHoldConfirmationEvent)

	m.EmailAction.SendAgentAttractionBookingHoldConfirmation(bookingHoldConfirmationEvent.AttractionBookingId, bookingHoldConfirmationEvent.RequestedByUserId)
}
