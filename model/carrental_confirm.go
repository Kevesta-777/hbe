package model

type CarRentalBookingConfirmation struct {
	Booking *CarRentalBookingDb

	Failed    bool
	Confirmed bool
}
