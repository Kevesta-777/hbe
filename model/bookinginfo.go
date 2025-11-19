package model

import (
	"roomres/hbemodels/models"
	"roomres/repository"
)

type BookingInfo struct {
	BookingId       int
	RRBooking       *repository.Booking
	SupplierBooking *models.BookingInfoResponse
}
