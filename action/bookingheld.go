package action

import (
	"roomres/model"
	"roomres/repository"
)

func (m *BookingAction) GetHeldBookings(searchItem *repository.BookingHeldSearch) ([]*model.BookingHeld, int, error) {

	bookings, totalCount, err := m.BookingRepository.GetHeldBookings(searchItem)

	bookingHelds := []*model.BookingHeld{}

	for _, booking := range bookings {
		bookingHeld := &model.BookingHeld{}

		bookingHeld.Id = booking.Id
		bookingHeld.BookingRef = booking.BookingRef
		bookingHeld.Status = booking.Status
		bookingHeld.RoomType = booking.RoomType
		bookingHeld.CheckIn = booking.CheckIn
		bookingHeld.CheckOut = booking.CheckOut
		bookingHeld.CustomerName = booking.CustomerName
		bookingHeld.Total = booking.Total
		bookingHeld.ProductTypeId = booking.ProductTypeId
		bookingHeld.ItineraryCode = booking.ItineraryCode
		bookingHeld.HotelName = booking.HotelName
		bookingHeld.AgencyName = booking.AgencyName
		bookingHeld.ProviderName = booking.ProviderName
		bookingHeld.ItineraryCancellactionDeadline = booking.ItineraryCancellactionDeadline

		bookingHelds = append(bookingHelds, bookingHeld)
	}

	return bookingHelds, totalCount, err
}
