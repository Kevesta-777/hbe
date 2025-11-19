package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type AgentCarRentalBookingDeferConfirmationListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentCarRentalBookingDeferConfirmationListener(context *rrcontext.Context) *AgentCarRentalBookingDeferConfirmationListener {
	return &AgentCarRentalBookingDeferConfirmationListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentCarRentalBookingDeferConfirmationListener) ReceiveEvent(event events.IEvent) {

	attractionBookingDeferConfirmationEvent := event.(*events.CarRentalBookingDeferConfirmationEvent)

	m.EmailAction.SendAgentCarRentalBookingDeferConfirmation(
		attractionBookingDeferConfirmationEvent.CarRentalBookingId,
		attractionBookingDeferConfirmationEvent.RequestedByUserId,
	)
}

type AdminCarRentalBookingDeferConfirmationListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAdminCarRentalBookingDeferConfirmationListener(context *rrcontext.Context) *AdminCarRentalBookingDeferConfirmationListener {
	return &AdminCarRentalBookingDeferConfirmationListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AdminCarRentalBookingDeferConfirmationListener) ReceiveEvent(event events.IEvent) {

	attractionBookingDeferConfirmationEvent := event.(*events.CarRentalBookingDeferConfirmationEvent)

	m.EmailAction.SendAdminCarRentalConfirmation(
		attractionBookingDeferConfirmationEvent.CarRentalBookingId,
		attractionBookingDeferConfirmationEvent.RequestedByUserId,
		"",
	)
}
