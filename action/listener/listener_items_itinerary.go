package listener

import (
	"roomres/action/email"
	"roomres/events"
	"roomres/rrcontext"
)

type ItineraryFailureEmailListener struct {
	Context *rrcontext.Context

	EmailAction *email.EmailAction
}

func NewItineraryFailureEmailListener(context *rrcontext.Context) *ItineraryFailureEmailListener {
	return &ItineraryFailureEmailListener{
		Context: context,

		EmailAction: email.NewEmailAction(context),
	}
}

func (m *ItineraryFailureEmailListener) ReceiveEvent(event events.IEvent) {

	itineraryFailureEvent := event.(*events.ItineraryFailureEvent)

	switch itineraryFailureEvent.ItineraryFailureType {

	case events.ItineraryFailureTypeNewEnum:
		m.EmailAction.AdminItineraryNew(itineraryFailureEvent.ItineraryId)
	case events.ItineraryFailureTypeItineraryHoldEnum:
		m.EmailAction.AdminItineraryHoldFailed(itineraryFailureEvent.ItineraryId)
	case events.ItineraryFailureTypeBookingHoldEnum:

		if itineraryFailureEvent.BookingId > 0 {
			m.EmailAction.AdminBookingHoldFailed(itineraryFailureEvent.ItineraryId, itineraryFailureEvent.BookingId)
		} else if itineraryFailureEvent.TransferBookingId > 0 {
			m.EmailAction.AdminTransferBookingHoldFailed(itineraryFailureEvent.ItineraryId, itineraryFailureEvent.TransferBookingId)
		} else if itineraryFailureEvent.AttractionBookingId > 0 {
			m.EmailAction.AdminAttractionBookingHoldFailed(itineraryFailureEvent.ItineraryId, itineraryFailureEvent.AttractionBookingId)
		} else if itineraryFailureEvent.CarRentalBookingId > 0 {
			m.EmailAction.AdminCarRentalBookingHoldFailed(itineraryFailureEvent.ItineraryId, itineraryFailureEvent.CarRentalBookingId)
		} else {
			m.EmailAction.AdminItineraryHoldFailed(itineraryFailureEvent.ItineraryId)
		}
	}

}
