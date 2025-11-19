package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type AgentMultiTourBookingHoldConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentMultiTourBookingHoldConfirmationEmailListener(context *rrcontext.Context) *AgentMultiTourBookingHoldConfirmationEmailListener {
	return &AgentMultiTourBookingHoldConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentMultiTourBookingHoldConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	bookingHoldConfirmationEvent := event.(*events.MultiTourBookingHoldConfirmationEvent)

	m.EmailAction.SendAgentMultiTourBookingHoldConfirmation(bookingHoldConfirmationEvent.MultiTourBookingId, bookingHoldConfirmationEvent.RequestedByUserId)
}
