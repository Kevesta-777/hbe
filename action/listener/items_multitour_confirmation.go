package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type MultiTourBookingConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewMultiTourBookingConfirmationEmailListener(context *rrcontext.Context) *MultiTourBookingConfirmationEmailListener {
	return &MultiTourBookingConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *MultiTourBookingConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	confirmationEvent := event.(*events.MultiTourBookingConfirmationEvent)

	m.EmailAction.SendAgentMultiTourConfirmation(confirmationEvent.MultiTourBookingId, confirmationEvent.RequestedByUserId, confirmationEvent.BookingStatusBeforeConfirmation)
}

type AdminMultiTourBookingConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAdminMultiTourBookingConfirmationEmailListener(context *rrcontext.Context) *AdminMultiTourBookingConfirmationEmailListener {
	return &AdminMultiTourBookingConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AdminMultiTourBookingConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	confirmationEvent := event.(*events.MultiTourBookingConfirmationEvent)

	m.EmailAction.SendAdminMultiTourConfirmation(confirmationEvent.MultiTourBookingId, confirmationEvent.RequestedByUserId, "")
}
