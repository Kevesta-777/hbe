package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type AgentMultiTourBookingDeferConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentMultiTourBookingDeferConfirmationEmailListener(context *rrcontext.Context) *AgentMultiTourBookingDeferConfirmationEmailListener {
	return &AgentMultiTourBookingDeferConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentMultiTourBookingDeferConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	bookingDeferConfirmationEvent := event.(*events.MultiTourBookingDeferConfirmationEvent)

	m.EmailAction.SendAgentMultiTourBookingDeferConfirmation(bookingDeferConfirmationEvent.MultiTourBookingId, bookingDeferConfirmationEvent.RequestedByUserId /*, bookingDeferConfirmationEvent.BookingStatusBeforeConfirmation*/)
}
