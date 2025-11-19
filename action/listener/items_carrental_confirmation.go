package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type CarRentalBookingConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewCarRentalBookingConfirmationEmailListener(context *rrcontext.Context) *CarRentalBookingConfirmationEmailListener {
	return &CarRentalBookingConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *CarRentalBookingConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	confirmationEvent := event.(*events.CarRentalBookingConfirmationEvent)

	m.EmailAction.SendAgentCarRentalConfirmation(confirmationEvent.CarRentalBookingId, confirmationEvent.RequestedByUserId, confirmationEvent.BookingStatusBeforeConfirmation)
}

type AdminCarRentalBookingConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAdminCarRentalBookingConfirmationEmailListener(context *rrcontext.Context) *AdminCarRentalBookingConfirmationEmailListener {
	return &AdminCarRentalBookingConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AdminCarRentalBookingConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	confirmationEvent := event.(*events.CarRentalBookingConfirmationEvent)

	m.EmailAction.SendAdminCarRentalConfirmation(confirmationEvent.CarRentalBookingId, confirmationEvent.RequestedByUserId, "")
}
