package model

type AttractionBookingConfirmation struct {
	Booking       *AttractionBookingDb

	Failed    bool
	Confirmed bool
}
