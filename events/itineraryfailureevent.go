package events

type ItineraryFailureEvent struct {
	RequestedByUserId   int
	ItineraryId         int
	BookingId           int
	TransferBookingId   int
	AttractionBookingId int
	CarRentalBookingId  int
	MultiTourBookingId  int

	ItineraryFailureType ItineraryFailureType
}

func (m *ItineraryFailureEvent) GetEventType() EventType {
	return ItineraryFailedEventEnum
}

type ItineraryFailureType int

const (
	ItineraryFailureTypeNewEnum           ItineraryFailureType = 1
	ItineraryFailureTypeItineraryHoldEnum ItineraryFailureType = 2
	ItineraryFailureTypeBookingHoldEnum   ItineraryFailureType = 3
)
