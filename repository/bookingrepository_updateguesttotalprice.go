package repository

func (m *BookingRepository) UpdateGuestTotalPrice(bookingId int, guestTotalPrice float32) bool {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update bookings set guest_total_price = ? where id = ?`, guestTotalPrice, bookingId)

	return err.Error == nil
}
