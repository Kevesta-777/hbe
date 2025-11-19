package model

type MultiTourBookingConfirmation struct {
	Booking *MultiTourBookingDb

	Failed    bool
	Confirmed bool
}
