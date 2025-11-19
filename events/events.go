package events

type Event struct {
	EventType EventType
	Payload   string
}

type IEvent interface {
	GetEventType() EventType
}

type EventType int

const (
	AgentRequestedCancellationEventEnum      EventType = 1
	BookingConfirmationEventEnum             EventType = 2
	BookingFailedEventEnum                   EventType = 3
	BookingHoldConfirmationEventEnum         EventType = 4
	HoldFinalizationEventEnum                EventType = 5
	ItineraryFailedEventEnum                 EventType = 6
	TransferBookingConfirmationEventEnum     EventType = 7
	TransferBookingHoldConfirmationEventEnum EventType = 8
	TransferBookingCancellationEventEnum     EventType = 9

	BookingDeferConfirmationEventEnum         EventType = 10
	TransferBookingDeferConfirmationEventEnum EventType = 11

	AttractionBookingConfirmationEventEnum      EventType = 12
	AttractionBookingHoldConfirmationEventEnum  EventType = 13
	AttractionBookingCancellationEventEnum      EventType = 14
	AttractionBookingDeferConfirmationEventEnum EventType = 15

	CarRentalBookingConfirmationEventEnum      EventType = 16
	CarRentalBookingHoldConfirmationEventEnum  EventType = 17
	CarRentalBookingCancellationEventEnum      EventType = 18
	CarRentalBookingDeferConfirmationEventEnum EventType = 19

	MultiTourBookingConfirmationEventEnum        EventType = 20
	MultiTourBookingHoldConfirmationEventEnum    EventType = 21
	MultiTourBookingCancellationEventEnum        EventType = 22
	MultiTourBookingDeferConfirmationEventEnum   EventType = 23
	MultiTourBookingDepositConfirmationEventEnum EventType = 24
)
