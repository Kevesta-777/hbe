package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type AgentCancellationConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentCancellationConfirmationEmailListener(context *rrcontext.Context) *AgentCancellationConfirmationEmailListener {
	return &AgentCancellationConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentCancellationConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	agentRequestedCancellationEvent := event.(*events.AgentRequestedCancellationEvent)

	m.EmailAction.SendAgentCancelationRequest(agentRequestedCancellationEvent.BookingId, agentRequestedCancellationEvent.RequestedByUserId)
}

type AgentBookingConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentBookingConfirmationEmailListener(context *rrcontext.Context) *AgentBookingConfirmationEmailListener {
	return &AgentBookingConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentBookingConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	bookingConfirmationEvent := event.(*events.BookingConfirmationEvent)

	m.EmailAction.SendAgentConfirmation(bookingConfirmationEvent.BookingId, bookingConfirmationEvent.RequestedByUserId, bookingConfirmationEvent.BookingStatusBeforeConfirmation)
}

type AdminBookingConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAdminBookingConfirmationEmailListener(context *rrcontext.Context) *AdminBookingConfirmationEmailListener {
	return &AdminBookingConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AdminBookingConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	bookingConfirmationEvent := event.(*events.BookingConfirmationEvent)

	m.EmailAction.SendAdminConfirmation(bookingConfirmationEvent.BookingId, bookingConfirmationEvent.RequestedByUserId, "", "")
}

type AgentBookingHoldConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentBookingHoldConfirmationEmailListener(context *rrcontext.Context) *AgentBookingHoldConfirmationEmailListener {
	return &AgentBookingHoldConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentBookingHoldConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	bookingHoldConfirmationEvent := event.(*events.BookingHoldConfirmationEvent)

	m.EmailAction.SendAgentBookingHoldConfirmation(bookingHoldConfirmationEvent.BookingId, bookingHoldConfirmationEvent.RequestedByUserId)
}

type AgentBookingDeferConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAgentBookingDeferConfirmationEmailListener(context *rrcontext.Context) *AgentBookingDeferConfirmationEmailListener {
	return &AgentBookingDeferConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AgentBookingDeferConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	bookingDeferConfirmationEvent := event.(*events.BookingDeferConfirmationEvent)

	m.EmailAction.SendAgentDeferConfirmation(bookingDeferConfirmationEvent.BookingId, bookingDeferConfirmationEvent.RequestedByUserId)
}

type AdminBookingDeferConfirmationEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAdminBookingDeferConfirmationEmailListener(context *rrcontext.Context) *AdminBookingDeferConfirmationEmailListener {
	return &AdminBookingDeferConfirmationEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AdminBookingDeferConfirmationEmailListener) ReceiveEvent(event events.IEvent) {

	bookingDeferConfirmationEvent := event.(*events.BookingDeferConfirmationEvent)

	m.EmailAction.SendAdminConfirmation(bookingDeferConfirmationEvent.BookingId, bookingDeferConfirmationEvent.RequestedByUserId, "", "")
}

type AdminBookingFailedEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewAdminBookingFailedEmailListener(context *rrcontext.Context) *AdminBookingFailedEmailListener {
	return &AdminBookingFailedEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *AdminBookingFailedEmailListener) ReceiveEvent(event events.IEvent) {

	bookingFailedEvent := event.(*events.BookingFailedEvent)

	m.EmailAction.SendAdminConfirmation(bookingFailedEvent.BookingId, bookingFailedEvent.RequestedByUserId, bookingFailedEvent.Message, bookingFailedEvent.Subject)
}
