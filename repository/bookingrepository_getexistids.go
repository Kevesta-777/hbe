package repository

func (m *BookingRepository) ListCreatedPayAtHotelBookingsByIds(bookingIds []int) []*Booking {

	ormDb := m.GetConnection()

	var bookings []*Booking

	ormDb.Where(`provider_id = 23 and status = 100 and id in (?)`, bookingIds).Find(&bookings)

	for _, booking := range bookings {
		m.Decode(booking)
	}

	return bookings
}
