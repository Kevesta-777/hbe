package model

import "roomres/repository"

type TransferBookingConfirmation struct {

	Booking *repository.TransferBooking

	BookingResult *TransferBookingResult

	Failed bool
	Confirmed bool
}