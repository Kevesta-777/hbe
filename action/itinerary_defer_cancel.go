package action

import (
	"fmt"
	. "github.com/ahmetb/go-linq"
	"roomres/repository"
)

func (m *ItineraryAction) ChargeDeferredCancel(itinerary *repository.Itinerary) {

	itinerary = m.LoadItinerary(itinerary.Id)

	// bookings
	From(itinerary.Bookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.Bookings)

	//transfers
	From(itinerary.TransferBookings).Where(func(i interface{}) bool {

		return i.(*repository.TransferBooking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.TransferBookings)

	//attractions
	From(itinerary.AttractionBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.AttractionBookings)

	//carrental
	From(itinerary.CarRentalBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.CarRentalBookings)

	//multidays tour
	From(itinerary.MultiTourBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.MultiTourBookings)

	for _, booking := range itinerary.Bookings {
		//m.BookingRepository.UpdateBookingStatus(booking.BookingId, repository.BookingStatusItineraryReadyToAutoCancel)
		m.BookingRepository.UpdateBookingStatus(booking.BookingId, repository.BookingStatusItineraryTMP)
	}

	for _, booking := range itinerary.TransferBookings {

		//booking.Status = repository.BookingStatusItineraryReadyToAutoCancel
		booking.Status = repository.BookingStatusItineraryTMP

		m.TransferBookingRepository.Save(booking)
	}

	for _, booking := range itinerary.AttractionBookings {

		//m.BookingRepository.UpdateBookingStatus(booking.BookingId, repository.BookingStatusItineraryReadyToAutoCancel)
		m.BookingRepository.UpdateBookingStatus(booking.BookingId, repository.BookingStatusItineraryTMP)
	}

	for _, booking := range itinerary.CarRentalBookings {

		//m.BookingRepository.UpdateBookingStatus(booking.BookingId, repository.BookingStatusItineraryReadyToAutoCancel)
		m.BookingRepository.UpdateBookingStatus(booking.BookingId, repository.BookingStatusItineraryTMP)
	}

	for _, booking := range itinerary.MultiTourBookings {

		//m.BookingRepository.UpdateBookingStatus(booking.BookingId, repository.BookingStatusItineraryReadyToAutoCancel)
		m.BookingRepository.UpdateBookingStatus(booking.BookingId, repository.BookingStatusItineraryTMP)
	}

	m.BookingItineraryRepository.UpdateStatus(itinerary.Id, repository.ItineraryStatusExpired)
	fmt.Println("ChargeDeferredCancel Processed -> ", itinerary.Id)
}
