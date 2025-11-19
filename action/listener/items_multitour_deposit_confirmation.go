package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type MultiTourBookingDepositConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewMultiTourBookingDepositConfirmationEmailListener(context *rrcontext.Context) *MultiTourBookingDepositConfirmationEmailListener {
	return &MultiTourBookingDepositConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *MultiTourBookingDepositConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	confirmationEvent := event.(*events.MultiTourBookingDepositConfirmationEvent)

	m.EmailAction.SendAgentMultiTourDepositConfirmation(confirmationEvent.MultiTourBookingId, confirmationEvent.RequestedByUserId, confirmationEvent.BookingStatusBeforeConfirmation)
}

type AdminMultiTourBookingDepositConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAdminMultiTourBookingDepositConfirmationEmailListener(context *rrcontext.Context) *AdminMultiTourBookingDepositConfirmationEmailListener {
	return &AdminMultiTourBookingDepositConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AdminMultiTourBookingDepositConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	confirmationEvent := event.(*events.MultiTourBookingDepositConfirmationEvent)

	m.EmailAction.SendAdminMultiTourDepositConfirmation(confirmationEvent.MultiTourBookingId, confirmationEvent.RequestedByUserId, "")
}
