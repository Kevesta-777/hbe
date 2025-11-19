package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type AgentCarRentalBookingHoldConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentCarRentalBookingHoldConfirmationEmailListener(context *rrcontext.Context) *AgentCarRentalBookingHoldConfirmationEmailListener {
	return &AgentCarRentalBookingHoldConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentCarRentalBookingHoldConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	bookingHoldConfirmationEvent := event.(*events.CarRentalBookingHoldConfirmationEvent)

	m.EmailAction.SendAgentCarRentalBookingHoldConfirmation(bookingHoldConfirmationEvent.CarRentalBookingId, bookingHoldConfirmationEvent.RequestedByUserId)
}
