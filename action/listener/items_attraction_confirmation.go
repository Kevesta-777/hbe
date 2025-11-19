package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type AttractionBookingConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAttractionBookingConfirmationEmailListener(context *rrcontext.Context) *AttractionBookingConfirmationEmailListener {
	return &AttractionBookingConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AttractionBookingConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	confirmationEvent := event.(*events.AttractionBookingConfirmationEvent)

	m.EmailAction.SendAgentAttractionConfirmation(confirmationEvent.AttractionBookingId, confirmationEvent.RequestedByUserId, confirmationEvent.BookingStatusBeforeConfirmation)
}

type AdminAttractionBookingConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAdminAttractionBookingConfirmationEmailListener(context *rrcontext.Context) *AdminAttractionBookingConfirmationEmailListener {
	return &AdminAttractionBookingConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AdminAttractionBookingConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	confirmationEvent := event.(*events.AttractionBookingConfirmationEvent)

	m.EmailAction.SendAdminAttractionConfirmation(confirmationEvent.AttractionBookingId, confirmationEvent.RequestedByUserId, "")
}
