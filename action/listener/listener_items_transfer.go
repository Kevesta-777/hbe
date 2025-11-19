package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type TransferBookingConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewTransferBookingConfirmationEmailListener(context *rrcontext.Context) *TransferBookingConfirmationEmailListener {
	return &TransferBookingConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *TransferBookingConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	transferbookingConfirmationEvent := event.(*events.TransferBookingConfirmationEvent)

	m.EmailAction.SendTransferConfirmation(transferbookingConfirmationEvent.TransferBookingId, transferbookingConfirmationEvent.BookingStatusBeforeConfirmation)
}

type TransferBookingHoldConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewTransferBookingHoldConfirmationEmailListener(context *rrcontext.Context) *TransferBookingHoldConfirmationEmailListener {
	return &TransferBookingHoldConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *TransferBookingHoldConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	transferBookingHoldConfirmationEvent := event.(*events.TransferBookingHoldConfirmationEvent)
	m.EmailAction.SendTransferBookingHoldConfirmation(transferBookingHoldConfirmationEvent.TransferBookingId)
}

type TransferBookingCancellationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewTransferBookingCancellationEmailListener(context *rrcontext.Context) *TransferBookingCancellationEmailListener {
	return &TransferBookingCancellationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *TransferBookingCancellationEmailListener) ReceiveEvent(event events.IEvent) {

	transferbookingCancellationEvent := event.(*events.TransferBookingCancellationEvent)

	m.EmailAction.SendTransCancelationRequest(transferbookingCancellationEvent.TransferBookingId)
}

type AgentTransferBookingDeferConfirmationListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentTransferBookingDeferConfirmationListener(context *rrcontext.Context) *AgentTransferBookingDeferConfirmationListener {
	return &AgentTransferBookingDeferConfirmationListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentTransferBookingDeferConfirmationListener) ReceiveEvent(event events.IEvent) {

	transferBookingDeferConfirmationEvent := event.(*events.TransferBookingDeferConfirmationEvent)

	m.EmailAction.SendAgentTransferDeferConfirmation(transferBookingDeferConfirmationEvent.TransferBookingId)
}

type AdminTransferBookingDeferConfirmationListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAdminTransferBookingDeferConfirmationListener(context *rrcontext.Context) *AdminTransferBookingDeferConfirmationListener {
	return &AdminTransferBookingDeferConfirmationListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AdminTransferBookingDeferConfirmationListener) ReceiveEvent(event events.IEvent) {

	transferBookingDeferConfirmationEvent := event.(*events.TransferBookingDeferConfirmationEvent)

	m.EmailAction.SendAdminTransferConfirmation(transferBookingDeferConfirmationEvent.TransferBookingId, transferBookingDeferConfirmationEvent.RequestedByUserId, "")
}
