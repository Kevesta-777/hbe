package listener

import (
	"encoding/json"
	"log"
	"roomres/events"
)

var EventCreators = map[events.EventType]func(payload []byte) events.IEvent{

	events.AgentRequestedCancellationEventEnum: func(payload []byte) events.IEvent {

		event := &events.AgentRequestedCancellationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.BookingConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.BookingConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.BookingHoldConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.BookingHoldConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.BookingFailedEventEnum: func(payload []byte) events.IEvent {

		event := &events.BookingFailedEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.ItineraryFailedEventEnum: func(payload []byte) events.IEvent {

		event := &events.ItineraryFailureEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.TransferBookingConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.TransferBookingConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.TransferBookingHoldConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.TransferBookingHoldConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.TransferBookingCancellationEventEnum: func(payload []byte) events.IEvent {

		event := &events.TransferBookingCancellationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.BookingDeferConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.BookingDeferConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.TransferBookingDeferConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.TransferBookingDeferConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.AttractionBookingConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.AttractionBookingConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.AttractionBookingHoldConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.AttractionBookingHoldConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.AttractionBookingCancellationEventEnum: func(payload []byte) events.IEvent {

		event := &events.AttractionBookingCancellationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.AttractionBookingDeferConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.AttractionBookingDeferConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.CarRentalBookingConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.CarRentalBookingConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.CarRentalBookingHoldConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.CarRentalBookingHoldConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	// events.CarRentalBookingCancellationEventEnum: func(payload []byte) events.IEvent {

	// 	event := &events.CarRentalBookingCancellationEvent{}

	// 	err := json.Unmarshal(payload, &event)

	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}

	// 	return event
	// },

	events.CarRentalBookingDeferConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.CarRentalBookingDeferConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.MultiTourBookingConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.MultiTourBookingConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.MultiTourBookingDepositConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.MultiTourBookingDepositConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.MultiTourBookingHoldConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.MultiTourBookingHoldConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},

	events.MultiTourBookingDeferConfirmationEventEnum: func(payload []byte) events.IEvent {

		event := &events.MultiTourBookingDeferConfirmationEvent{}

		err := json.Unmarshal(payload, &event)

		if err != nil {
			log.Fatal(err)
		}

		return event
	},
}
