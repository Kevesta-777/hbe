package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type AgentAttractionBookingDeferConfirmationListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentAttractionBookingDeferConfirmationListener(context *rrcontext.Context) *AgentAttractionBookingDeferConfirmationListener {
	return &AgentAttractionBookingDeferConfirmationListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentAttractionBookingDeferConfirmationListener) ReceiveEvent(event events.IEvent) {

	attractionBookingDeferConfirmationEvent := event.(*events.AttractionBookingDeferConfirmationEvent)

	m.EmailAction.SendAgentAttractionBookingDeferConfirmation(
		attractionBookingDeferConfirmationEvent.AttractionBookingId,
		attractionBookingDeferConfirmationEvent.RequestedByUserId,
		)
}


type AdminAttractionBookingDeferConfirmationListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAdminAttractionBookingDeferConfirmationListener(context *rrcontext.Context) *AdminAttractionBookingDeferConfirmationListener {
	return &AdminAttractionBookingDeferConfirmationListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AdminAttractionBookingDeferConfirmationListener) ReceiveEvent(event events.IEvent) {

	attractionBookingDeferConfirmationEvent := event.(*events.AttractionBookingDeferConfirmationEvent)

	m.EmailAction.SendAdminAttractionConfirmation(
		attractionBookingDeferConfirmationEvent.AttractionBookingId,
		attractionBookingDeferConfirmationEvent.RequestedByUserId,
		"",
		)
}